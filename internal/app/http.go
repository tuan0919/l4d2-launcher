package app

import (
	"context"
	"crypto/subtle"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"l4d2-launcher/internal/cloudfly"
	"l4d2-launcher/internal/steam"
	"l4d2-launcher/internal/store"
)

//go:embed ui
var uiFS embed.FS

// gate chỉ cho qua đúng cửa sổ đã được cấp khoá: chặn trang web lạ và chương trình
// khác trên máy gọi vào cổng cục bộ (sai Host/Origin hoặc không có cookie).
func gate(cookie, secret, host string, next http.Handler) http.Handler {
	eq := func(s string) bool { return subtle.ConstantTimeCompare([]byte(s), []byte(secret)) == 1 }
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != host {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		if o := r.Header.Get("Origin"); o != "" && o != "http://"+host {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		if k := r.URL.Query().Get("k"); k != "" && r.Method == http.MethodGet && r.URL.Path == "/" && eq(k) {
			http.SetCookie(w, &http.Cookie{Name: cookie, Value: secret, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode})
			// Trang trung gian cùng site: cookie Strict không được gửi theo redirect từ nơi khác tới.
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Referrer-Policy", "no-referrer")
			io.WriteString(w, `<!doctype html><script>location.replace("/")</script>`)
			return
		}
		if c, err := r.Cookie(cookie); err != nil || !eq(c.Value) {
			http.Error(w, "Hãy mở trang này từ app L4D2 Launcher.", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// ---- Gói cấu hình ----

type Plan struct {
	ID         string  `json:"id"`
	Title      string  `json:"title"`
	Note       string  `json:"note"`
	Group      int     `json:"group"`
	VCPUs      int     `json:"vcpus"`
	RAM        int     `json:"ram"`
	Disk       int     `json:"disk"`
	Price      float64 `json:"price"`
	Region     string  `json:"region"`
	RegionName string  `json:"region_name"`
	Image      string  `json:"image"`
	Error      string  `json:"error"`
}

var plans = []Plan{
	{ID: "eco", Title: "Tiết kiệm", Note: "Dòng Standard, ổ SSD. Hợp chơi nhóm bạn 4–8 người.", Group: 1, VCPUs: 2, RAM: 4, Disk: 40},
	{ID: "fast", Title: "CPU nhanh", Note: "Dòng Premium, ổ NVMe. Hợp server nhiều quái, nhiều plugin.", Group: 2, VCPUs: 2, RAM: 4, Disk: 40},
	{ID: "max", Title: "Dư sức", Note: "Dòng Premium, gấp đôi tài nguyên. Hợp server đông người.", Group: 2, VCPUs: 4, RAM: 8, Disk: 60},
}

func (p Plan) spec() cloudfly.Spec {
	return cloudfly.Spec{Region: p.Region, ImageName: p.Image, FlavorGroup: p.Group, VCPUs: p.VCPUs, RAM: p.RAM, Disk: p.Disk}
}

type regionView struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Disk bool   `json:"disk"` // có ổ lưu trữ dùng được
	Game bool   `json:"game"` // ổ đó đã có sẵn bản game, cài nhanh hơn
}

type quoted struct {
	Plans     []Plan       `json:"plans"`
	Regions   []regionView `json:"regions"`
	Region    string       `json:"region"`
	CanCreate bool         `json:"can_create"`
	Hardware  []hardware   `json:"hardware"`
	DiskStep  int          `json:"disk_step"`
}

// quote hỏi các khu vực đang bán, image Ubuntu và giá thật cho từng gói ở một khu vực.
// region rỗng: ưu tiên nơi có ổ lưu trữ dùng được, rồi tới khu vực CloudFly gợi ý.
// Không gửi flavor_group khi hỏi: kèm tham số đó CloudFly chỉ trả về một khu vực.
func (a *App) quote(ctx context.Context, list []Plan, region string) (*quoted, error) {
	api := a.api()
	o, err := api.Options(ctx, 0, "")
	if err != nil {
		return nil, err
	}
	vols, _ := api.Volumes(ctx) // không đọc được thì tải game từ Steam
	known := a.knownDisks()
	out := &quoted{Hardware: hardwares, DiskStep: diskStep, CanCreate: o.CanCreate == nil || *o.CanCreate}
	first, disk, asked, name := "", "", false, map[string]string{}
	for _, r := range o.Regions {
		if !r.Available {
			continue
		}
		v := regionView{ID: r.ID, Name: r.Description}
		if d := pickDisk(vols, known, r.ID, ""); d != nil {
			v.Disk, v.Game = true, known[d.ID].Build != ""
		}
		out.Regions = append(out.Regions, v)
		name[r.ID] = r.Description
		asked = asked || r.ID == region
		if first == "" || r.ID == o.Selected {
			first = r.ID
		}
		if v.Disk && (disk == "" || r.ID == o.Selected) {
			disk = r.ID
		}
	}
	switch {
	case first == "":
		return nil, errors.New("CloudFly tạm hết chỗ, chưa có khu vực nào nhận máy mới")
	case region != "" && !asked:
		return nil, bad("CloudFly không còn nhận máy mới ở khu vực này. Hãy chọn khu vực khác.")
	case region != "":
	case disk != "":
		region = disk
	default:
		region = first
	}
	out.Region = region
	if region != o.Selected {
		if o, err = api.Options(ctx, 0, region); err != nil {
			return nil, err
		}
	}
	image, err := o.UbuntuImage()
	if err != nil {
		return nil, err
	}
	for _, p := range list {
		p.Region, p.RegionName, p.Image = region, name[region], image
		if p.Price, err = api.Price(ctx, p.spec()); err != nil {
			p.Error = err.Error()
		}
		out.Plans = append(out.Plans, p)
	}
	return out, nil
}

// ---- API cục bộ ----

type httpErr struct {
	code int
	msg  string
}

func (e httpErr) Error() string { return e.msg }

func bad(f string, args ...any) error { return httpErr{400, fmt.Sprintf(f, args...)} }

// Handler trả giao diện + API, đã bọc kiểm tra phiên. host là địa chỉ đang lắng nghe.
func (a *App) Handler(host, secret string) http.Handler {
	ui, _ := fs.Sub(uiFS, "ui")
	mux := http.NewServeMux()
	mux.Handle("/", http.FileServerFS(ui))
	// up giống h nhưng không giới hạn dung lượng gửi lên.
	up := func(pattern string, f func(r *http.Request) (any, error)) {
		mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			v, err := f(r)
			code := http.StatusOK
			if err != nil {
				code = http.StatusBadGateway
				var he httpErr
				if errors.As(err, &he) {
					code = he.code
				}
				v = map[string]any{"error": err.Error(), "totp": errors.Is(err, cloudfly.ErrTOTP)}
			} else if v == nil {
				v = map[string]bool{"ok": true}
			}
			writeJSON(w, code, v)
		})
	}
	h := func(pattern string, f func(r *http.Request) (any, error)) {
		up(pattern, func(r *http.Request) (any, error) {
			r.Body = http.MaxBytesReader(nil, r.Body, 1<<20)
			return f(r)
		})
	}
	mux.HandleFunc("GET /prefs.js", a.prefsJS)
	h("POST /api/prefs", a.setPrefs)
	h("GET /api/state", a.getState)
	h("POST /api/refresh", func(*http.Request) (any, error) { a.refreshSoon(); return nil, nil })
	h("POST /api/token", a.setToken)
	h("DELETE /api/token", a.clearToken)
	h("GET /api/plans", func(r *http.Request) (any, error) {
		return a.quote(r.Context(), plans, r.URL.Query().Get("region"))
	})
	h("GET /api/price", a.customPrice)
	h("GET /api/changelog", func(*http.Request) (any, error) { return changelog, nil })
	h("POST /api/update/check", a.checkNow)
	h("POST /api/update/open", a.openRelease)
	h("POST /api/deploys", a.createDeploy)
	h("GET /api/deploys/{id}/log", a.getLog)
	h("POST /api/deploys/{id}/retry", a.retryDeploy)
	h("POST /api/servers/{id}/power", a.power)
	h("POST /api/servers/{id}/restart-game", a.restartGame)
	h("POST /api/servers/{id}/update", a.updateServer)
	h("POST /api/servers/{id}/content", a.updateContent)
	h("POST /api/servers/{id}/play", func(r *http.Request) (any, error) {
		sv, err := a.server(r)
		if err != nil {
			return nil, err
		}
		if net.ParseIP(sv.IP) == nil {
			return nil, bad("Server chưa có địa chỉ IP.")
		}
		u := "steam://connect/" + net.JoinHostPort(sv.IP, a.opt.GamePort)
		if sv.GamePass != "" {
			u += "/" + url.PathEscape(string(sv.GamePass))
		}
		return nil, a.opt.OpenURL(u)
	})
	h("POST /api/open-portal", func(*http.Request) (any, error) {
		return nil, a.opt.OpenURL("https://my.cloudfly.vn/")
	})
	h("POST /api/topup", a.topUp)
	h("GET /api/topup/{id}", a.topUpStatus)
	h("POST /api/topup/{id}/open", a.openInvoice)
	h("DELETE /api/servers/{id}", a.deleteServer)
	h("POST /api/adopt", a.adopt)
	h("GET /api/servers/{id}/plugins", a.listPlugins)
	h("POST /api/servers/{id}/plugins/switch", a.switchPlugin)
	up("POST /api/servers/{id}/plugins", a.addPlugin)
	h("DELETE /api/servers/{id}/plugins", a.removePlugin)
	up("POST /api/servers/{id}/addons", a.addAddon)
	h("GET /api/servers/{id}/addons", a.listAddons)
	h("DELETE /api/servers/{id}/addons/{name}", a.removeAddon)
	h("POST /api/workshop/resolve", a.resolveWorkshop)
	mux.HandleFunc("POST /api/servers/{id}/workshop", a.addWorkshop)
	h("GET /api/servers/{id}/workshop", a.browseWorkshop)
	h("POST /api/workshop/{id}/open", a.openWorkshop)
	h("POST /api/servers/{id}/console", a.runConsole)
	h("GET /api/servers/{id}/people", a.getPeople)
	h("POST /api/servers/{id}/people", a.setPeople)
	h("GET /api/servers/{id}/servercfg", a.getServerCfg)
	h("GET /api/servers/{id}/servercfg/live", a.liveServerCfg)
	h("POST /api/servers/{id}/servercfg", a.setServerCfg)
	h("POST /api/servers/{id}/maxplayers", a.setMaxPlayers)
	h("POST /api/servers/{id}/map", a.changeMap)
	h("GET /api/servers/{id}/cvars", a.listCvars)
	h("POST /api/servers/{id}/cvars", a.writeCvars)
	h("GET /api/servers/{id}/cvars/raw", a.getRawCfg)
	h("POST /api/servers/{id}/cvars/raw", a.setRawCfg)
	h("GET /api/servers/{id}/live", a.liveMetrics)
	h("GET /api/servers/{id}/history", a.metricsHistory)
	h("GET /api/servers/{id}/log", a.serverLog)
	h("POST /api/servers/{id}/metrics", a.setupMetrics)
	h("GET /api/servers/{id}/data", a.listData)
	h("POST /api/servers/{id}/data", a.patchData)
	return gate("l4d2_launcher", secret, host, mux)
}

func decode(r *http.Request, v any) error {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil && err != io.EOF {
		return bad("Dữ liệu gửi lên không hợp lệ.")
	}
	return nil
}

func (a *App) server(r *http.Request) (sv store.Server, err error) {
	err = httpErr{404, "Không tìm thấy server."}
	a.st.View(func(s *store.State) {
		if p := s.Server(r.PathValue("id")); p != nil {
			sv, err = *p, nil
		}
	})
	return
}

type serverView struct {
	ID           string      `json:"id"`
	Name         string      `json:"name"`
	InstanceName string      `json:"instance_name"`
	IP           string      `json:"ip"`
	Port         string      `json:"port"`
	RegionName   string      `json:"region_name"`
	Spec         string      `json:"spec"`
	PricePerHour float64     `json:"price_per_hour"`
	CreatedAt    time.Time   `json:"created_at"`
	Status       string      `json:"status"`
	Ready        bool        `json:"ready"`
	HasMachine   bool        `json:"has_machine"`
	MaybeMachine bool        `json:"maybe_machine"`
	GamePass     string      `json:"game_pass"`
	Info         *steam.Info `json:"info"`
	DeployID     string      `json:"deploy_id"` // deploy đang chạy hoặc lỗi gần nhất
	DeployStatus string      `json:"deploy_status"`
}

type deployView struct {
	store.Deploy
	Steps []Step  `json:"steps"`
	Cost  float64 `json:"cost"` // ước tính
}

func specText(sv *store.Server) string {
	return fmt.Sprintf("%d vCPU · %d GB RAM · %d GB", sv.VCPUs, sv.RAM, sv.Disk)
}

func (a *App) getState(*http.Request) (any, error) {
	a.refresh()
	now := time.Now()
	hasToken, burn := false, 0.0
	servers, deploys := []serverView{}, []deployView{}
	a.liveMu.Lock()
	wallet, info, disks, foreign := a.wallet, a.info, a.disks, []foreignView{}
	for _, x := range a.foreign {
		foreign = append(foreign, foreignView{x.ID, x.Name, x.IP, x.Status, x.Created})
	}
	live := map[string]any{"api_error": a.apiErr, "wallet_error": a.walletErr, "disk_error": a.diskErr, "others": a.others, "refreshed_at": a.refreshed, "refreshing": a.refreshing}
	a.liveMu.Unlock()
	live["update"], live["content"] = a.updateState(a.Prefs().Seen), a.contentState()
	a.st.View(func(s *store.State) {
		hasToken = s.Token != ""
		live["disks"] = diskViews(disks, s)
		for _, p := range s.Servers {
			v := serverView{ID: p.ID, Name: p.Name, InstanceName: p.InstanceName, IP: p.IP, Port: a.opt.GamePort, RegionName: p.RegionName,
				Spec: specText(p), PricePerHour: p.PricePerHour, CreatedAt: p.CreatedAt, Status: p.Status, Ready: p.Ready,
				HasMachine: p.InstanceID != "" && p.Status != gone, MaybeMachine: p.InstanceID == "" && p.CreateSent,
				GamePass: string(p.GamePass), Info: info[p.ID]}
			if v.HasMachine {
				burn += p.PricePerHour
			}
			for _, d := range s.Deploys { // cũ → mới: bản cuối cùng thắng
				if d.ServerID == p.ID {
					v.DeployID, v.DeployStatus = d.ID, d.Status
				}
			}
			servers = append(servers, v)
		}
		for i := len(s.Deploys) - 1; i >= 0; i-- { // mới nhất lên đầu
			d := *s.Deploys[i]
			v := deployView{Deploy: d, Steps: stepsFor(d.Kind, d.FromDisk)}
			if d.BilledFrom != nil {
				end := now
				if d.MachineGoneAt != nil {
					end = *d.MachineGoneAt
				}
				v.Cost = math.Max(0, end.Sub(*d.BilledFrom).Hours()) * d.PricePerHour
			}
			deploys = append(deploys, v)
		}
	})
	live["has_token"], live["servers"], live["deploys"], live["burn_per_hour"], live["foreign"] = hasToken, servers, deploys, burn, foreign
	if wallet != nil {
		w := map[string]any{"main": wallet.Main, "bonus": wallet.Bonus, "currency": wallet.Currency}
		if burn > 0 {
			w["hours_left"] = math.Max(0, wallet.Main/burn)
		}
		live["wallet"] = w
	}
	return live, nil
}

func (a *App) setToken(r *http.Request) (any, error) {
	var in struct {
		Token string `json:"token"`
	}
	if err := decode(r, &in); err != nil {
		return nil, err
	}
	tok := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(in.Token), "Token "))
	if !regexp.MustCompile(`^[A-Za-z0-9._-]{20,200}$`).MatchString(tok) {
		return nil, bad("API key không đúng định dạng. Hãy chép lại nguyên dòng từ CloudFly.")
	}
	api := cloudfly.New(a.opt.APIBase, tok)
	if err := api.CheckToken(r.Context()); err != nil {
		return nil, err
	}
	o, err := api.Options(r.Context(), 0, "")
	if err != nil {
		return nil, err
	}
	id := o.Client.ID.String()
	mixed := false
	a.st.View(func(s *store.State) { mixed = len(s.Servers) > 0 && s.ClientID != "" && s.ClientID != id })
	if mixed {
		return nil, bad("Key này thuộc tài khoản CloudFly khác với các server đang quản lý. Hãy dùng key của tài khoản cũ, hoặc xoá các server đó trước.")
	}
	if err := a.st.Update(func(s *store.State) {
		if s.Token == "" && s.Prefs.Seen == "" { // mới cài thì không có gì gọi là "mới"
			s.Prefs.Seen = Version
		}
		s.Token, s.ClientID = store.Secret(tok), id
	}); err != nil {
		return nil, err
	}
	a.liveMu.Lock()
	a.wallet = nil
	a.liveMu.Unlock()
	a.refreshSoon()
	return nil, nil
}

func (a *App) clearToken(*http.Request) (any, error) {
	busy := false
	a.st.View(func(s *store.State) {
		for _, d := range s.Deploys {
			busy = busy || d.Status == store.Running
		}
	})
	if busy {
		return nil, bad("Đang có deploy chạy, chờ xong rồi hãy gỡ key.")
	}
	err := a.st.Update(func(s *store.State) { s.Token = "" })
	a.liveMu.Lock()
	a.wallet, a.apiErr, a.walletErr = nil, "", ""
	a.liveMu.Unlock()
	return nil, err
}

var reGamePass = regexp.MustCompile(`^[A-Za-z0-9_-]{0,32}$`)

func checkName(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" || utf8.RuneCountInString(s) > 48 || len(s) > 96 {
		return "", bad("Tên server cần từ 1 đến 48 ký tự.")
	}
	for _, r := range s {
		if unicode.IsControl(r) || strings.ContainsRune("\"\\;%", r) {
			return "", bad(`Tên server không được chứa " \ ; %%`)
		}
	}
	return s, nil
}

func (a *App) createDeploy(r *http.Request) (any, error) {
	var in struct {
		Name     string  `json:"name"`
		Plan     string  `json:"plan"`
		Group    int     `json:"group"` // bốn số này chỉ dùng khi Plan là "custom"
		VCPUs    int     `json:"vcpus"`
		RAM      int     `json:"ram"`
		Disk     int     `json:"disk"`
		Region   string  `json:"region"`
		Password string  `json:"password"`
		Admins   string  `json:"admins"`
		Price    float64 `json:"price"` // giá người dùng đã nhìn thấy và đồng ý
	}
	if err := decode(r, &in); err != nil {
		return nil, err
	}
	name, err := checkName(in.Name)
	if err != nil {
		return nil, err
	}
	if !reGamePass.MatchString(in.Password) {
		return nil, bad("Mật khẩu vào server chỉ gồm chữ không dấu, số, - và _, tối đa 32 ký tự.")
	}
	var admins []string
	for _, f := range strings.FieldsFunc(in.Admins, func(r rune) bool { return unicode.IsSpace(r) || r == ',' }) {
		id, err := steam.ParseID(f)
		if err != nil {
			return nil, bad("SteamID quản trị: %v.", err)
		}
		admins = append(admins, id)
	}
	var want []Plan
	if in.Plan == customPlan {
		p, err := customised(in.Group, in.VCPUs, in.RAM, in.Disk)
		if err != nil {
			return nil, err
		}
		want = []Plan{p}
	}
	for _, p := range plans {
		if p.ID == in.Plan {
			want = []Plan{p}
		}
	}
	if len(want) == 0 {
		return nil, bad("Hãy chọn một gói máy.")
	}
	if err := a.oneHere(""); err != nil {
		return nil, err
	}
	if err := a.noOther(r.Context(), a.api(), ""); err != nil {
		a.refreshSoon()
		return nil, err
	}
	q, err := a.quote(r.Context(), want, in.Region)
	if err != nil {
		return nil, err
	}
	p := q.Plans[0]
	if p.Error != "" {
		return nil, bad("%s", p.Error)
	}
	if !q.CanCreate {
		return nil, bad("Số dư CloudFly không đủ để tạo máy. Nạp thêm tiền rồi thử lại.")
	}
	if math.Abs(p.Price-in.Price) > 0.5 {
		return nil, httpErr{409, fmt.Sprintf("Giá vừa đổi thành %.0f đ/giờ. Xem lại rồi bấm tạo lần nữa.", p.Price)}
	}
	sv := &store.Server{ID: randHex(5), Name: name, InstanceName: newInstanceName(), Region: p.Region, RegionName: p.RegionName,
		Image: p.Image, PlanID: p.ID, FlavorGroup: p.Group, VCPUs: p.VCPUs, RAM: p.RAM, Disk: p.Disk, PricePerHour: p.Price,
		GamePass: store.Secret(in.Password), AdminIDs: admins}
	return a.addDeploy(sv, "install")
}

func (a *App) addDeploy(sv *store.Server, kind string) (any, error) {
	d := &store.Deploy{ID: time.Now().Format("20060102-150405-") + randHex(2), ServerID: sv.ID, ServerName: sv.Name, Kind: kind,
		Status: store.Running, IP: sv.IP, Spec: specText(sv), RegionName: sv.RegionName, StartedAt: time.Now()}
	if kind == "install" {
		d.PricePerHour = sv.PricePerHour
	}
	var clash, second bool
	if err := a.st.Update(func(s *store.State) {
		for _, x := range s.Deploys {
			clash = clash || (x.ServerID == sv.ID && x.Status == store.Running)
		}
		if kind == "install" { // kiểm tra trong cùng một lần khoá: bấm hai lần cũng chỉ ra một server
			for _, p := range s.Servers {
				second = second || (p.ID != sv.ID && p.Status != gone)
			}
		}
		if clash || second {
			return
		}
		if s.Server(sv.ID) == nil {
			s.Servers = append(s.Servers, sv)
		}
		s.Deploys = append(s.Deploys, d)
	}); err != nil {
		return nil, err
	}
	if second {
		return nil, httpErr{409, errOne.Error()}
	}
	if clash {
		return nil, bad("Server này đang có một lần deploy chạy.")
	}
	a.start(d.ID)
	return map[string]string{"id": d.ID}, nil
}

func (a *App) retryDeploy(r *http.Request) (any, error) {
	id, msg := r.PathValue("id"), ""
	if err := a.st.Update(func(s *store.State) {
		d := s.Deploy(id)
		if d == nil || d.Status != store.Failed {
			msg = "Chỉ thử lại được lần deploy đang lỗi."
			return
		}
		if p := s.Server(d.ServerID); p == nil || p.Status == gone {
			msg = "Máy của lần deploy này không còn nữa."
			return
		}
		for _, x := range s.Deploys {
			if x.ServerID == d.ServerID && (x.Status == store.Running || x.StartedAt.After(d.StartedAt)) {
				msg = "Đã có lần deploy mới hơn cho server này."
				return
			}
		}
		d.Status, d.Message, d.Warning, d.EndedAt, d.RunID = store.Running, "Thử lại", "", nil, ""
	}); err != nil {
		return nil, err
	}
	if msg != "" {
		return nil, bad("%s", msg)
	}
	a.logf(id, "Thử lại.")
	a.start(id)
	return nil, nil
}

func (a *App) updateServer(r *http.Request) (any, error) {
	sv, err := a.server(r)
	if err != nil {
		return nil, err
	}
	if !sv.Ready || sv.Status == gone {
		return nil, bad("Server chưa cài xong, chưa cập nhật được.")
	}
	return a.addDeploy(&sv, "update")
}

const maxLog = 200 << 10

func (a *App) getLog(r *http.Request) (any, error) {
	id, ok := r.PathValue("id"), false
	a.st.View(func(s *store.State) { ok = s.Deploy(id) != nil })
	if !ok {
		return nil, httpErr{404, "Không tìm thấy lần deploy này."}
	}
	tail := func(kind string) string {
		f, err := os.Open(a.logPath(id, kind))
		if err != nil {
			return ""
		}
		defer f.Close()
		if fi, err := f.Stat(); err == nil && fi.Size() > maxLog {
			f.Seek(-maxLog, io.SeekEnd)
		}
		b, _ := io.ReadAll(f)
		return strings.ToValidUTF8(string(b), "")
	}
	return map[string]string{"app": tail("app"), "vps": tail("vps")}, nil
}

func (a *App) power(r *http.Request) (any, error) {
	sv, err := a.server(r)
	if err != nil {
		return nil, err
	}
	var in struct{ Action, TOTP string }
	if err := decode(r, &in); err != nil {
		return nil, err
	}
	if in.Action != "start" && in.Action != "stop" && in.Action != "reboot" {
		return nil, bad("Thao tác không hợp lệ.")
	}
	if sv.InstanceID == "" {
		return nil, bad("Server này chưa có máy.")
	}
	if err := a.api().Power(r.Context(), sv.InstanceID, in.Action, in.TOTP); err != nil {
		return nil, err
	}
	a.unlink(sv.ID)
	a.refreshSoon()
	return nil, nil
}

func (a *App) restartGame(r *http.Request) (any, error) {
	sv, err := a.server(r)
	if err != nil {
		return nil, err
	}
	c, err := a.serverConn(r.Context(), sv.ID)
	if err != nil {
		return nil, err
	}
	defer c.Close()
	_, err = c.Run(r.Context(), "systemctl restart l4d2", nil)
	return nil, err
}

// deleteServer xoá máy trên CloudFly (không hoàn tác) rồi bỏ khỏi danh sách; lịch sử được giữ.
func (a *App) deleteServer(r *http.Request) (any, error) {
	sv, err := a.server(r)
	if err != nil {
		return nil, err
	}
	var in struct{ Confirm, TOTP string }
	if err := decode(r, &in); err != nil {
		return nil, err
	}
	if in.Confirm != sv.Name {
		return nil, bad("Tên xác nhận chưa khớp.")
	}
	var active []string
	a.st.View(func(s *store.State) {
		for _, d := range s.Deploys {
			if d.ServerID == sv.ID && d.Status == store.Running {
				active = append(active, d.ID)
			}
		}
	})
	// Dừng engine trước, để nó không tạo máy đúng lúc đang xoá; đọc lại vì có thể vừa có máy.
	for _, id := range active {
		a.stopJob(id)
	}
	if sv, err = a.server(r); err != nil {
		return nil, err
	}
	resume := func(err error) (any, error) {
		for _, id := range active {
			a.st.Update(func(s *store.State) {
				d := s.Deploy(id)
				d.Status, d.EndedAt, d.Message = store.Running, nil, "Tiếp tục sau khi xoá không thành công"
			})
			a.start(id)
		}
		return nil, err
	}
	api := a.api()
	if sv.InstanceID == "" && sv.CreateSent {
		in, err := api.FindByName(r.Context(), sv.InstanceName)
		if err != nil {
			return resume(err)
		}
		if in != nil {
			sv.InstanceID = in.ID
		}
	}
	disk := ""
	if sv.InstanceID != "" && sv.Status != gone {
		a.st.View(func(s *store.State) {
			for _, d := range s.Deploys {
				if d.ServerID == sv.ID && d.DiskID != "" {
					disk = d.DiskID
				}
			}
		})
		if disk != "" { // không tháo được thì vẫn xoá: CloudFly tự trả ổ khi máy mất
			a.detach(r.Context(), disk, sv.InstanceID)
		}
		if err := api.Delete(r.Context(), sv.InstanceID, in.TOTP); err != nil && !cloudfly.IsNotFound(err) {
			return resume(err)
		}
	}
	if sv.SSHKeyID != 0 {
		api.DeleteSSHKey(r.Context(), sv.SSHKeyID) // dọn dẹp; lỗi cũng không ảnh hưởng tiền bạc
	}
	a.unlink(sv.ID)
	now := time.Now()
	err = a.st.Update(func(s *store.State) {
		markGone(s, sv.ID, now)
		forgetDisk(s, sv.ID)
		for i, p := range s.Servers {
			if p.ID == sv.ID {
				s.Servers = append(s.Servers[:i], s.Servers[i+1:]...)
				break
			}
		}
		for _, id := range active {
			d := s.Deploy(id)
			d.Status, d.EndedAt, d.Message = store.Stopped, &now, "Đã huỷ và xoá server"
		}
	})
	a.refreshSoon()
	return nil, err
}
