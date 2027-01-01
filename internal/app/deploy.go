package app

import (
	"archive/tar"
	"bytes"
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"l4d2-launcher/internal/cloudfly"
	"l4d2-launcher/internal/remote"
	"l4d2-launcher/internal/steam"
	"l4d2-launcher/internal/store"
)

//go:embed payload
var payloadFS embed.FS

// Step là một bước hiển thị trên thanh tiến trình.
type Step struct {
	Key   string `json:"key"`
	Title string `json:"title"`
}

var (
	createSteps = []Step{
		{"key", "Tạo khoá truy cập riêng"},
		{"create", "Tạo máy trên CloudFly"},
		{"boot", "Chờ máy khởi động"},
	}
	installSteps = []Step{
		{"connect", "Kết nối tới máy"},
		{"prepare", "Chuẩn bị Ubuntu"},
		{"steamcmd", "Cài SteamCMD"},
		{"game", "Tải Left 4 Dead 2 (~5 GB)"},
		{"sourcemod", "Cài SourceMod và plugin"},
		{"fastdl", "Cài FastDL"},
		{"start", "Khởi động server game"},
		{"finish", "Kiểm tra trên máy chủ"},
		{"verify", "Kiểm tra từ máy bạn"},
	}
)

// stepsFor trả các bước của một lần deploy. fromDisk: game chép từ ổ lưu trữ.
func stepsFor(kind string, fromDisk bool) (out []Step) {
	if kind == "adopt" { // nhận server có sẵn: không cài gì
		return []Step{}
	}
	only := contentSteps(kind)
	if kind != "update" && only == nil {
		out = append(out, createSteps...)
	}
	for _, s := range installSteps {
		if only != nil && !onlyStep(only, s.Key) {
			continue
		}
		if only != nil && s.Key == "sourcemod" {
			s.Title = "Cập nhật plugin từ GitHub"
		} else if only != nil && s.Key == "fastdl" {
			s.Title = "Cập nhật nội dung FastDL từ GitHub"
		}
		if s.Key == "game" && fromDisk {
			s.Title = "Chép game từ ổ lưu trữ"
		} else if s.Key == "game" && kind == "update" {
			s.Title = "Kiểm tra game, chỉ tải phần mới"
		}
		out = append(out, s)
	}
	return
}

// onlyStep: bước nào có mặt khi chỉ cập nhật nội dung. Chỉ plugin mới cần khởi động lại game.
func onlyStep(only []string, key string) bool {
	switch key {
	case "connect", "prepare":
		return true
	case "start", "finish", "verify":
		return slices.Contains(only, "sourcemod")
	}
	return slices.Contains(only, key)
}

const firewallHint = "Vào my.cloudfly.vn → Cloud Firewall, cho phép chiều vào (ingress) TCP 22, TCP 80 và UDP+TCP 27015."

// start chạy deploy ở nền. Gọi lại cho deploy đang chạy thì không làm gì.
func (a *App) start(deployID string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if _, ok := a.running[deployID]; ok {
		return
	}
	ctx, cancel := context.WithCancel(a.ctx)
	j := &job{cancel: cancel, done: make(chan struct{})}
	a.st.View(func(s *store.State) {
		if d := s.Deploy(deployID); d != nil {
			j.serverID = d.ServerID
		}
	})
	a.running[deployID] = j
	go func() {
		defer func() {
			cancel()
			a.mu.Lock()
			if a.running[deployID] == j { // có thể đã là lần thử lại
				delete(a.running, deployID)
			}
			a.mu.Unlock()
			close(j.done)
		}()
		err := a.run(ctx, deployID)
		if a.ctx.Err() != nil {
			return // app đang tắt: giữ trạng thái "running" để lần mở sau chạy tiếp
		}
		if err != nil {
			a.logf(deployID, "LỖI: %v", err)
		} else {
			a.logf(deployID, "Hoàn tất.")
		}
		// Kết quả hiện ra là bấm Thử lại hay quản lý được ngay, nên thôi giữ chỗ trong cùng một lần khoá.
		a.mu.Lock()
		delete(a.running, deployID)
		now := time.Now()
		a.st.Update(func(s *store.State) {
			d := s.Deploy(deployID)
			if d == nil || d.Status == store.Stopped {
				return
			}
			d.EndedAt = &now
			if err != nil {
				d.Status, d.Message = store.Failed, err.Error()
			} else {
				d.Status, d.Message = store.Success, "Hoàn tất"
			}
		})
		a.mu.Unlock()
		a.refreshSoon()
	}()
}

type job struct {
	cancel   context.CancelFunc
	done     chan struct{}
	serverID string
}

// stopJob huỷ deploy đang chạy và chờ nó dừng hẳn.
func (a *App) stopJob(deployID string) {
	a.mu.Lock()
	j := a.running[deployID]
	a.mu.Unlock()
	if j != nil {
		j.cancel()
		<-j.done
	}
}

// resume chạy tiếp các deploy dang dở từ lần mở app trước.
func (a *App) resume() {
	var ids []string
	a.st.View(func(s *store.State) {
		for _, d := range s.Deploys {
			if d.Status == store.Running {
				ids = append(ids, d.ID)
			}
		}
	})
	for _, id := range ids {
		a.logf(id, "Mở lại app, tiếp tục theo dõi.")
		a.start(id)
	}
}

func (a *App) logPath(id, kind string) string {
	return filepath.Join(a.dir, "logs", id+"."+kind+".log")
}

func (a *App) logf(id, format string, args ...any) {
	a.appendLog(a.logPath(id, "app"), []byte(time.Now().Format("15:04:05 ")+fmt.Sprintf(format, args...)+"\n"))
}

func (a *App) appendLog(p string, b []byte) {
	f, err := os.OpenFile(p, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	f.Write(b)
}

func (a *App) setStep(id, step, msg string) {
	changed := false
	a.st.View(func(s *store.State) {
		d := s.Deploy(id)
		changed = d != nil && (d.Step != step || d.Message != msg)
	})
	if !changed {
		return
	}
	a.st.Update(func(s *store.State) {
		if d := s.Deploy(id); d != nil {
			d.Step, d.Message = step, msg
		}
	})
	a.logf(id, "[%s] %s", step, msg)
}

func (a *App) snapshot(deployID string) (d store.Deploy, sv store.Server, err error) {
	err = errors.New("không tìm thấy server của lần deploy này")
	a.st.View(func(s *store.State) {
		dp := s.Deploy(deployID)
		if dp == nil {
			return
		}
		if p := s.Server(dp.ServerID); p != nil {
			d, sv, err = *dp, *p, nil
		}
	})
	return
}

func (a *App) editServer(id string, f func(*store.Server)) error {
	return a.st.Update(func(s *store.State) {
		if p := s.Server(id); p != nil {
			f(p)
		}
	})
}

func sleep(ctx context.Context, d time.Duration) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(d):
		return nil
	}
}

func (a *App) run(ctx context.Context, id string) error {
	d, sv, err := a.snapshot(id)
	if err != nil {
		return err
	}
	api := a.api()
	if d.Kind == "install" {
		if err := a.ensureMachine(ctx, api, id, sv); err != nil {
			return err
		}
	}
	if d, sv, err = a.snapshot(id); err != nil {
		return err
	}
	a.setStep(id, "connect", "Kết nối tới máy "+sv.IP)
	conn, err := a.connect(ctx, sv.ID, 6*time.Minute)
	if err != nil {
		return err
	}
	defer func() { conn.Close() }()
	only := contentSteps(d.Kind)
	if only == nil {
		a.openDisk(ctx, conn, id)
	}
	conn, err = a.install(ctx, conn, id)
	if ctx.Err() == nil && only == nil {
		a.closeDisk(ctx, conn, id) // cài hỏng cũng tháo, để lần sau hay máy khác dùng được ổ
	}
	if err != nil {
		return err
	}
	if only != nil && !onlyStep(only, "verify") { // chỉ FastDL: game không bị đụng tới
		return nil
	}
	a.setStep(id, "verify", "Thử kết nối tới server game từ máy bạn")
	warning := "Server đã cài xong và đang chạy, nhưng máy bạn chưa gọi được cổng game UDP 27015. " + firewallHint
	for i := 0; i < a.opt.VerifyTries; i++ {
		if _, err := steam.Query(ctx, net.JoinHostPort(sv.IP, a.opt.GamePort)); err == nil {
			warning = ""
			break
		}
		if err := sleep(ctx, a.opt.Poll); err != nil {
			return err
		}
	}
	return a.st.Update(func(s *store.State) {
		if p := s.Server(sv.ID); p != nil {
			p.Ready = true
		}
		s.Deploy(id).Warning = warning
	})
}

// errBroken: CloudFly nhận lệnh nhưng không dựng được máy (thường do khu vực đó hết chỗ).
var errBroken = errors.New("CloudFly báo máy bị lỗi khi tạo")

// ensureMachine đưa server tới lúc có máy chạy và có IP. Máy CloudFly dựng hỏng thì xoá rồi
// tạo lại, vì máy đó không bao giờ dùng được.
func (a *App) ensureMachine(ctx context.Context, api *cloudfly.Client, id string, sv store.Server) error {
	for try := 1; ; try++ {
		err := a.oneMachine(ctx, api, id, sv)
		if !errors.Is(err, errBroken) {
			return err
		}
		a.logf(id, "CloudFly không dựng được máy %s. Xoá máy hỏng này.", sv.InstanceName)
		if err := a.dropBroken(ctx, api, id, sv.ID); err != nil {
			return fmt.Errorf("CloudFly báo máy bị lỗi khi tạo và app chưa xoá được máy hỏng: %w. Hãy bấm Xoá server rồi tạo lại", err)
		}
		if try == 3 {
			return errors.New("CloudFly không dựng được máy sau 3 lần thử, có thể khu vực này đang hết chỗ. App đã xoá máy hỏng. Bấm Thử lại sau ít phút, hoặc xoá server này rồi tạo ở khu vực hay gói khác")
		}
		a.st.View(func(s *store.State) {
			if p := s.Server(sv.ID); p != nil {
				sv = *p
			}
		})
	}
}

// dropBroken xoá máy dựng hỏng, chờ CloudFly xoá hẳn rồi mới cho phép tạo máy khác.
func (a *App) dropBroken(ctx context.Context, api *cloudfly.Client, id, serverID string) error {
	var sv store.Server
	a.st.View(func(s *store.State) {
		if p := s.Server(serverID); p != nil {
			sv = *p
		}
	})
	if err := api.Delete(ctx, sv.InstanceID, ""); err != nil && !cloudfly.IsNotFound(err) {
		return err
	}
	for i := 0; ; i++ {
		in, err := api.FindByName(ctx, sv.InstanceName)
		if err != nil {
			return err
		}
		if in == nil {
			break
		}
		if i == 30 {
			return errors.New("CloudFly chưa xoá xong")
		}
		if err := sleep(ctx, a.opt.Poll); err != nil {
			return err
		}
	}
	return a.st.Update(func(s *store.State) {
		if p := s.Server(serverID); p != nil {
			p.InstanceID, p.CreateSent = "", false
		}
		s.Deploy(id).BilledFrom = nil
	})
}

func (a *App) oneMachine(ctx context.Context, api *cloudfly.Client, id string, sv store.Server) error {
	if sv.SSHKeyID == 0 {
		a.setStep(id, "key", "Tạo khoá truy cập riêng cho server này")
		name := sv.InstanceName + "-" + randHex(2)
		priv, pub, err := remote.NewKey(name)
		if err != nil {
			return err
		}
		keyID, err := api.AddSSHKey(ctx, name, pub)
		if err != nil {
			return err
		}
		if err := a.editServer(sv.ID, func(p *store.Server) { p.PrivateKey, p.SSHKeyID = store.Secret(priv), keyID }); err != nil {
			return err
		}
		sv.SSHKeyID = keyID
	}
	if sv.InstanceID == "" {
		a.setStep(id, "create", "Gửi lệnh tạo máy")
		if !sv.CreateSent {
			if err := a.noOther(ctx, api, sv.InstanceName); err != nil {
				return err
			}
			// Ghi cờ TRƯỚC khi gọi: app có tắt giữa chừng cũng không tạo máy thứ hai.
			if err := a.editServer(sv.ID, func(p *store.Server) { p.CreateSent = true }); err != nil {
				return err
			}
			err := api.Create(ctx, cloudfly.Spec{Region: sv.Region, ImageName: sv.Image, FlavorGroup: sv.FlavorGroup,
				VCPUs: sv.VCPUs, RAM: sv.RAM, Disk: sv.Disk}, sv.InstanceName, sv.SSHKeyID)
			var ae *cloudfly.Error
			if errors.Is(err, cloudfly.ErrTOTP) || (errors.As(err, &ae) && ae.Status < 500) {
				// CloudFly từ chối rõ ràng: chắc chắn chưa có máy nào.
				a.editServer(sv.ID, func(p *store.Server) { p.CreateSent = false })
				return err
			}
			if err != nil {
				a.logf(id, "Không rõ CloudFly đã nhận lệnh chưa (%v), tìm máy theo tên.", err)
			}
		}
		var found *cloudfly.Instance
		for i := 0; i < 30 && found == nil; i++ {
			in, err := api.FindByName(ctx, sv.InstanceName)
			if err != nil {
				return err
			}
			if found = in; found == nil {
				if err := sleep(ctx, a.opt.Poll); err != nil {
					return err
				}
			}
		}
		if found == nil {
			return fmt.Errorf("đã gửi lệnh tạo nhưng chưa thấy máy %q trên CloudFly. Kiểm tra my.cloudfly.vn; "+
				"bấm Thử lại chỉ tìm máy này, không tạo thêm máy mới", sv.InstanceName)
		}
		now := time.Now()
		if err := a.st.Update(func(s *store.State) {
			if p := s.Server(sv.ID); p != nil {
				p.InstanceID, p.CreatedAt = found.ID, now
			}
			s.Deploy(id).BilledFrom = &now
		}); err != nil {
			return err
		}
		sv.InstanceID = found.ID
	}

	a.setStep(id, "boot", "Chờ máy khởi động (thường 1–3 phút)")
	for deadline := time.Now().Add(12 * time.Minute); ; {
		in, err := api.Get(ctx, sv.InstanceID)
		if err != nil {
			return err
		}
		if in.Status == "ERROR" && sv.IP == "" { // máy chưa từng chạy, chưa có gì trên đó
			return errBroken
		}
		if in.Status == "ERROR" {
			return errors.New("CloudFly báo máy bị lỗi. Liên hệ hỗ trợ CloudFly, hoặc xoá server này rồi tạo lại")
		}
		if in.Status == "ACTIVE" && !in.Busy() && in.IP != "" {
			if sv.IP == "" { // máy lên lần đầu, chưa có gì trên đó
				if err := a.yield(ctx, api, id, sv); err != nil {
					return err
				}
			}
			return a.st.Update(func(s *store.State) {
				if p := s.Server(sv.ID); p != nil {
					p.IP, p.Status = in.IP, in.Status
				}
				s.Deploy(id).IP = in.IP
			})
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("máy chưa sẵn sàng sau 12 phút (trạng thái %s). Bấm Thử lại để chờ tiếp", in.Status)
		}
		if err := sleep(ctx, a.opt.Poll); err != nil {
			return err
		}
	}
}

// connect thử SSH tới khi được hoặc hết giờ, rồi ghim host key ở lần đầu.
func (a *App) connect(ctx context.Context, serverID string, wait time.Duration) (*remote.Conn, error) {
	var sv store.Server
	a.st.View(func(s *store.State) {
		if p := s.Server(serverID); p != nil {
			sv = *p
		}
	})
	if sv.IP == "" {
		return nil, errors.New("server chưa có địa chỉ IP")
	}
	t := remote.Target{Addr: net.JoinHostPort(sv.IP, a.opt.SSHPort), User: sv.SSHUser,
		PrivateKey: string(sv.PrivateKey), HostKey: sv.HostKey}
	if t.User == "" {
		t.User = "root"
	}
	denied := 0
	for deadline := time.Now().Add(wait); ; {
		c, err := remote.Dial(ctx, t)
		if err == nil {
			if sv.HostKey == "" || sv.SSHUser != t.User {
				err = a.editServer(serverID, func(p *store.Server) { p.HostKey, p.SSHUser = c.HostKey, t.User })
			}
			return c, err
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if errors.Is(err, remote.ErrHostKey) {
			return nil, err
		}
		if remote.IsAuth(err) {
			// Máy mới có thể chưa kịp nạp khoá; vài lần không được thì hỏi CloudFly tài khoản đăng nhập.
			if denied++; denied == 4 {
				u, p, lerr := a.api().Login(ctx, sv.InstanceID)
				if lerr == nil && u != "" {
					t.User, t.Password = u, p
				}
			}
		}
		if time.Now().After(deadline) {
			if remote.IsAuth(err) {
				return nil, errors.New("máy chủ từ chối khoá đăng nhập của app")
			}
			return nil, fmt.Errorf("không kết nối được cổng 22 của %s. %s (%v)", sv.IP, firewallHint, err)
		}
		if err := sleep(ctx, a.opt.Poll); err != nil {
			return nil, err
		}
	}
}

func (a *App) bundle(sv store.Server, runID, diskID string, only []string) (*bytes.Buffer, error) {
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	add := func(name string, mode int64, b []byte) error {
		// Bộ cài chạy trên Linux: bỏ CR nếu file được checkout trên Windows.
		b = bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n"))
		if err := tw.WriteHeader(&tar.Header{Name: name, Mode: mode, Size: int64(len(b)), ModTime: time.Now()}); err != nil {
			return err
		}
		_, err := tw.Write(b)
		return err
	}
	err := fs.WalkDir(a.opt.Payload, ".", func(p string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() {
			return err
		}
		b, err := fs.ReadFile(a.opt.Payload, p)
		if err != nil {
			return err
		}
		return add(path.Clean(p), 0o700, b)
	})
	if err != nil {
		return nil, err
	}
	var env strings.Builder
	for _, kv := range [][2]string{
		{"RUN_ID", runID}, {"SERVER_NAME", sv.Name}, {"SERVER_PASSWORD", string(sv.GamePass)},
		{"ADMIN_IDS", strings.Join(sv.AdminIDs, " ")}, {"PUBLIC_IP", sv.IP},
		{"GAME_DISK", diskEnv(diskID)}, {"ONLY", strings.Join(only, " ")},
	} {
		env.WriteString(kv[0] + "=" + remote.Quote(kv[1]) + "\n")
	}
	if err := add("install.env", 0o600, []byte(env.String())); err != nil {
		return nil, err
	}
	return &buf, tw.Close()
}

type remoteStatus struct {
	active              bool
	run, step, res, msg string
	log                 []byte
}

func (a *App) remoteStatus(ctx context.Context, c *remote.Conn, offset int64) (*remoteStatus, error) {
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	out, err := c.Run(ctx, fmt.Sprintf(`cd %s 2>/dev/null || exit 0
echo "UNIT=$(systemctl is-active l4d2-install)"
cat state 2>/dev/null
echo "@@LOG"
[ -f install.log ] && tail -c +%d install.log | head -c 262144
exit 0`, remote.Quote(a.opt.RemoteDir), offset+1), nil)
	if err != nil {
		return nil, err
	}
	head, log, _ := bytes.Cut(out, []byte("@@LOG\n"))
	r := &remoteStatus{log: log}
	for _, l := range strings.Split(string(head), "\n") {
		k, v, _ := strings.Cut(strings.TrimRight(l, "\r"), "=")
		switch k {
		case "UNIT":
			r.active = v == "active" || v == "activating"
		case "RUN":
			r.run = v
		case "STEP":
			r.step = v
		case "RESULT":
			r.res = v
		case "MSG":
			r.msg = v
		}
	}
	return r, nil
}

// install khởi chạy (hoặc bám lại) bộ cài trên VPS và theo dõi tới khi xong.
// Trả về kết nối hiện hành vì có thể đã phải nối lại.
func (a *App) install(ctx context.Context, conn *remote.Conn, id string) (*remote.Conn, error) {
	d, sv, err := a.snapshot(id)
	if err != nil {
		return conn, err
	}
	logFile := a.logPath(id, "vps")
	reconnect := func() error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		a.logf(id, "Mất kết nối, đang nối lại. Việc cài trên máy chủ vẫn chạy.")
		conn.Close()
		nc, err := a.connect(ctx, sv.ID, 15*time.Minute)
		if err == nil {
			conn = nc
		}
		return err
	}
	var st *remoteStatus
	for try := 0; ; try++ {
		if st, err = a.remoteStatus(ctx, conn, 1<<40); err != nil {
			if try >= 5 {
				return conn, err
			}
			if err := reconnect(); err != nil {
				return conn, err
			}
		} else if !st.active || st.run != "" || try >= 5 {
			break
		}
		// Bộ cài vừa khởi động, chưa kịp ghi trạng thái: hỏi lại.
		if err := sleep(ctx, a.opt.Poll); err != nil {
			return conn, err
		}
	}
	runID := d.RunID
	switch {
	case st.active && st.run != "":
		runID = st.run // bộ cài vẫn chạy trên VPS: bám theo, không chạy chồng
	case runID != "" && st.run == runID && (st.res == "ok" || st.res == "error"):
		// xong trong lúc app tắt: vòng lặp dưới sẽ đọc kết quả
	default:
		runID = randHex(6)
		b, err := a.bundle(sv, runID, d.DiskID, contentSteps(d.Kind))
		if err != nil {
			return conn, err
		}
		dir := remote.Quote(a.opt.RemoteDir)
		if _, err := conn.Run(ctx, "mkdir -p "+dir+" && chmod 700 "+dir+" && tar -xf - -C "+dir, b); err != nil {
			return conn, fmt.Errorf("gửi bộ cài lên máy chủ: %w", err)
		}
		os.Remove(logFile)
		if err := a.st.Update(func(s *store.State) { s.Deploy(id).RunID = runID }); err != nil {
			return conn, err
		}
		if _, err := conn.Run(ctx, "cd "+dir+` && rm -f state && : > install.log && systemctl reset-failed l4d2-install 2>/dev/null
systemd-run --quiet --collect --unit=l4d2-install /bin/bash -c 'cd "$0" && exec bash install.sh >> install.log 2>&1' `+dir, nil); remote.IsExit(err) {
			return conn, fmt.Errorf("chạy bộ cài trên máy chủ: %w", err)
		}
		// Lỗi khác là đứt mạng, không rõ bộ cài đã chạy chưa: vòng lặp dưới nối lại và xem.
	}

	idle := 0
	for {
		if err := sleep(ctx, a.opt.Poll); err != nil {
			return conn, err
		}
		var offset int64
		if fi, err := os.Stat(logFile); err == nil {
			offset = fi.Size()
		}
		st, err := a.remoteStatus(ctx, conn, offset)
		if err != nil {
			if err := reconnect(); err != nil {
				return conn, err
			}
			continue
		}
		if len(st.log) > 0 {
			a.appendLog(logFile, st.log)
		}
		if st.run == runID {
			if st.step != "" && st.res == "running" {
				a.setStep(id, st.step, st.msg)
			}
			if len(st.log) >= 262144 {
				continue // còn log, đọc nốt rồi mới kết luận
			}
			switch st.res {
			case "ok":
				return conn, nil
			case "error":
				a.setStep(id, st.step, st.msg)
				return conn, errors.New(st.msg)
			}
		}
		if st.active {
			idle = 0
		} else if idle++; idle >= 3 {
			return conn, errors.New("bộ cài trên máy chủ dừng đột ngột (có thể máy vừa khởi động lại). Bấm Thử lại để chạy tiếp")
		}
	}
}
