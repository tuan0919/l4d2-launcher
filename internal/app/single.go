package app

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"regexp"
	"strings"
	"time"

	"l4d2-launcher/internal/cloudfly"
	"l4d2-launcher/internal/remote"
	"l4d2-launcher/internal/store"
)

// Mỗi tài khoản CloudFly chỉ có một server L4D2, dù app được mở ở bao nhiêu máy tính.
// Danh sách máy trên CloudFly là nơi duy nhất mọi bản app cùng nhìn thấy, nên app nhận ra
// server của nhau qua tên máy: "l4d2-" và 8 ký tự hex.
var reInstance = regexp.MustCompile(`^l4d2-[0-9a-f]{8}$`)

func newInstanceName() string { return "l4d2-" + randHex(4) }

// appMachines lọc các máy do L4D2 Launcher tạo, trừ máy tên except.
func appMachines(list []cloudfly.Instance, except string) (out []cloudfly.Instance) {
	for _, in := range list {
		if reInstance.MatchString(in.Name) && in.Name != except && !strings.Contains(in.Status, "DELETED") {
			out = append(out, in)
		}
	}
	return
}

func errOther(in cloudfly.Instance) error {
	if in.IP == "" { // máy đang được dựng
		in.IP = "—"
	}
	return httpErr{409, fmt.Sprintf("Tài khoản CloudFly này đã có một server L4D2 (%s, IP %s). Mỗi tài khoản chỉ chạy một server: hãy quản lý server đó ở tab Máy chủ, hoặc xoá nó trước khi tạo mới.", in.Name, in.IP)}
}

// noOther báo lỗi nếu tài khoản đã có server L4D2 khác. Không đọc được danh sách thì không cho tạo.
func (a *App) noOther(ctx context.Context, api *cloudfly.Client, except string) error {
	list, err := api.List(ctx)
	if err != nil {
		return err
	}
	if o := appMachines(list, except); len(o) > 0 {
		return errOther(o[0])
	}
	return nil
}

// yield xử lý lúc hai máy tính cùng bấm tạo: cả hai đều thấy tài khoản trống nên đều tạo được.
// Kiểm tra lúc máy vừa lên, khi danh sách của CloudFly chắc chắn đã có đủ cả hai.
// Máy tạo trước được giữ; bản app có máy tạo sau tự xoá máy mình vừa tạo (chưa có gì trên đó).
func (a *App) yield(ctx context.Context, api *cloudfly.Client, id string, sv store.Server) error {
	list, err := api.List(ctx)
	if err != nil {
		return err
	}
	var mine *cloudfly.Instance
	for i := range list {
		if list[i].ID == sv.InstanceID {
			mine = &list[i]
		}
	}
	if mine == nil {
		return nil
	}
	for _, o := range appMachines(list, sv.InstanceName) {
		if o.Created > mine.Created || (o.Created == mine.Created && o.ID > mine.ID) {
			continue
		}
		a.logf(id, "Một máy tính khác vừa tạo server %s trước. Xoá máy %s vừa tạo ở đây.", o.Name, sv.InstanceName)
		for try := 1; ; try++ {
			if err = api.Delete(ctx, sv.InstanceID, ""); err == nil || cloudfly.IsNotFound(err) || try == 3 || sleep(ctx, a.opt.Poll) != nil {
				break
			}
		}
		if err != nil && !cloudfly.IsNotFound(err) {
			return fmt.Errorf("tài khoản này vừa có server khác (%s) tạo từ máy tính khác, nhưng chưa xoá được máy thừa %s: %w. Hãy bấm Xoá server ở đây", o.Name, sv.InstanceName, err)
		}
		now := time.Now()
		a.st.Update(func(s *store.State) {
			if p := s.Server(sv.ID); p != nil {
				p.Status = gone
			}
			markGone(s, sv.ID, now)
		})
		return fmt.Errorf("một máy tính khác vừa tạo server %s trước, nên app đã xoá máy vừa tạo ở đây. Mỗi tài khoản chỉ chạy một server", o.Name)
	}
	return nil
}

type foreignView struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	IP        string `json:"ip"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
}

// adopt nhận quản lý server L4D2 của tài khoản mà bản app này không tạo ra (cài lại Windows,
// hoặc đổi máy tính). CloudFly cho mật khẩu root; app dùng nó đúng một lần để thêm khoá riêng.
func (a *App) adopt(r *http.Request) (any, error) {
	var in struct {
		ID string `json:"id"`
	}
	if err := decode(r, &in); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(r.Context(), 90*time.Second)
	defer cancel()
	api := a.api()
	list, err := api.List(ctx)
	if err != nil {
		return nil, err
	}
	found := false
	for _, x := range appMachines(list, "") {
		found = found || x.ID == in.ID
	}
	if !found {
		return nil, httpErr{404, "Không tìm thấy server này trên CloudFly."}
	}
	if err := a.oneHere(""); err != nil {
		return nil, err
	}
	m, err := api.Get(ctx, in.ID)
	if err != nil {
		return nil, err
	}
	if m.Status != "ACTIVE" || m.IP == "" {
		return nil, bad("Máy này đang tắt hoặc chưa khởi động xong. Bật máy trên my.cloudfly.vn rồi thử lại.")
	}
	user, pass, err := api.Login(ctx, in.ID)
	if err != nil {
		return nil, err
	}
	if user == "" {
		user = "root"
	}
	priv, pub, err := remote.NewKey(m.Name + "-" + randHex(2))
	if err != nil {
		return nil, err
	}
	c, err := remote.Dial(ctx, remote.Target{Addr: net.JoinHostPort(m.IP, a.opt.SSHPort), User: user, PrivateKey: priv, Password: pass})
	if remote.IsAuth(err) {
		return nil, bad("Máy chủ không nhận mật khẩu CloudFly đang lưu (có thể đã bị đổi). Hãy quản lý từ máy tính đã tạo server, hoặc xoá server này rồi tạo lại.")
	}
	if err != nil {
		return nil, fmt.Errorf("không kết nối được tới máy chủ: %w", err)
	}
	defer c.Close()
	out, err := c.Run(ctx, `cd `+remote.Quote(a.opt.RemoteDir)+` 2>/dev/null || exit 0
echo "ADOPT=$(systemctl is-active l4d2-install)"
grep ^RESULT= state 2>/dev/null
[ -f install.env ] && . ./install.env
printf 'NAME=%s\nPASS=%s\nADMINS=%s\n' "${SERVER_NAME:-}" "${SERVER_PASSWORD:-}" "${ADMIN_IDS:-}"`, nil)
	if err != nil {
		return nil, err
	}
	kv := map[string]string{}
	for _, l := range strings.Split(string(out), "\n") {
		if k, v, ok := strings.Cut(l, "="); ok {
			kv[k] = v
		}
	}
	if kv["ADOPT"] == "active" || kv["ADOPT"] == "activating" {
		return nil, bad("Server này đang được cài từ một máy tính khác. Chờ cài xong rồi thử lại.")
	}
	if _, err := c.Run(ctx, `umask 077; mkdir -p ~/.ssh && f=~/.ssh/authorized_keys && { [ -z "$(tail -c1 "$f" 2>/dev/null)" ] || echo >> "$f"; } && printf '%s\n' `+remote.Quote(pub)+` >> "$f"`, nil); err != nil {
		return nil, err
	}

	sv := &store.Server{ID: randHex(5), Name: kv["NAME"], InstanceName: m.Name, InstanceID: m.ID, IP: m.IP, Region: m.Region, RegionName: m.RegionObj.Name,
		PlanID: "", FlavorGroup: m.Flavor.Group.ID, VCPUs: m.Flavor.VCPUs, RAM: m.Flavor.RAM, Disk: m.Flavor.Disk, CreatedAt: machineBorn(m.Created),
		SSHUser: user, HostKey: c.HostKey, PrivateKey: store.Secret(priv), GamePass: store.Secret(kv["PASS"]), AdminIDs: strings.Fields(kv["ADMINS"]),
		CreateSent: true, Ready: kv["RESULT"] == "ok", Status: m.Status}
	if sv.Name == "" {
		sv.Name = m.Name
	}
	if sv.RegionName == "" {
		sv.RegionName = m.Region
	}
	if m.Flavor.Group.ID != 0 {
		// Giá chỉ để ước tính; không hỏi được thì để 0.
		if o, err := api.Options(ctx, 0, m.Region); err == nil {
			if img, err := o.UbuntuImage(); err == nil {
				sv.Image = img
				sv.PricePerHour, _ = api.Price(ctx, cloudfly.Spec{Region: m.Region, ImageName: img, FlavorGroup: sv.FlavorGroup, VCPUs: sv.VCPUs, RAM: sv.RAM, Disk: sv.Disk})
			}
		}
	}
	now := time.Now()
	born := sv.CreatedAt
	d := &store.Deploy{ID: now.Format("20060102-150405-") + randHex(2), ServerID: sv.ID, ServerName: sv.Name, Kind: "adopt", Status: store.Success, Message: "Hoàn tất",
		IP: sv.IP, Spec: specText(sv), RegionName: sv.RegionName, PricePerHour: sv.PricePerHour, StartedAt: now, EndedAt: &now, BilledFrom: &born}
	if err := a.oneHere("", sv, d); err != nil {
		return nil, err
	}
	a.refreshSoon()
	if !sv.Ready { // máy có rồi nhưng chưa cài xong: cài tiếp
		return a.addDeploy(sv, "update")
	}
	return map[string]string{"server": sv.ID}, nil
}

// machineBorn đọc giờ tạo CloudFly trả về (giờ Việt Nam).
func machineBorn(s string) time.Time {
	t, err := time.ParseInLocation("2006-01-02 15:04:05", s, time.FixedZone("ICT", 7*3600))
	if err != nil {
		return time.Now()
	}
	return t
}

var errOne = errors.New("App đang quản lý một server rồi. Mỗi tài khoản chỉ chạy một server: hãy xoá server cũ trước khi tạo mới.")

// oneHere báo lỗi nếu app đang giữ một server khác còn máy. Có add thì ghi thêm luôn trong
// cùng một lần khoá, để hai yêu cầu tới cùng lúc không lọt cả hai.
func (a *App) oneHere(except string, add ...any) error {
	var clash bool
	check := func(s *store.State) {
		for _, p := range s.Servers {
			clash = clash || (p.ID != except && p.Status != gone)
		}
	}
	if len(add) == 0 {
		a.st.View(check)
	} else if err := a.st.Update(func(s *store.State) {
		if check(s); clash {
			return
		}
		for _, x := range add {
			switch x := x.(type) {
			case *store.Server:
				s.Servers = append(s.Servers, x)
			case *store.Deploy:
				s.Deploys = append(s.Deploys, x)
			}
		}
	}); err != nil {
		return err
	}
	if clash {
		return httpErr{409, errOne.Error()}
	}
	return nil
}
