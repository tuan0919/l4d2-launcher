// Package app: lõi của L4D2 Launcher (API cục bộ cho giao diện + engine deploy).
package app

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"sync"
	"time"

	"l4d2-launcher/internal/cloudfly"
	"l4d2-launcher/internal/remote"
	"l4d2-launcher/internal/steam"
	"l4d2-launcher/internal/store"
)

// Options: giá trị rỗng dùng mặc định thật; test và máy chủ giả lập ghi đè.
type Options struct {
	Dir         string
	APIBase     string
	SSHPort     string
	GamePort    string
	RemoteDir   string
	Payload     fs.FS
	SteamAPI    string
	WorkshopURL string
	Poll        time.Duration
	VerifyTries int
	DiskWait    time.Duration // chờ bao lâu mới tháo lại ổ của lần deploy đã dừng
	QRBase      string        // nơi tải ảnh mã QR, chỉ đổi khi chạy thử
	OpenURL     func(string) error
	UpdateRepo  string          // nơi hỏi bản mới, để trống thì không kiểm tra
	ContentAPI  string          // nơi hỏi commit mới của plugin và FastDL, để trống thì không kiểm tra
	ContentTick time.Duration   // nhịp xem có tự cập nhật plugin, FastDL được chưa
	OnTheme     func(dark bool) // đổi màu thanh tiêu đề cửa sổ
}

type App struct {
	opt    Options
	dir    string
	st     *store.Store
	ctx    context.Context
	cancel context.CancelFunc

	mu      sync.Mutex
	running map[string]*job
	links   map[string]*link
	linking sync.Map // server ID -> *sync.Mutex
	editing sync.Map // server ID -> *sync.Mutex, giữ khi đang sửa file cấu hình
	items   sync.Map // ID Workshop -> cachedItem
	paying  sync.Mutex

	liveMu     sync.Mutex
	refreshing bool
	refreshed  time.Time
	wallet     *cloudfly.Wallet
	disks      []cloudfly.Volume   // mọi ổ lưu trữ của tài khoản
	foreign    []cloudfly.Instance // server L4D2 của tài khoản mà bản app này không quản lý
	diskErr    string
	walletErr  string
	apiErr     string
	update     updateView
	repos      map[string]*repoState // kho nội dung -> kết quả hỏi GitHub
	revs       map[string]*revState  // server ID -> commit đang dùng
	tried      map[string]string     // server ID + kho -> commit đã tự thử
	others     int                   // số máy trong tài khoản không do app tạo
	info       map[string]*steam.Info
}

func New(o Options) (*App, error) {
	if o.SSHPort == "" {
		o.SSHPort = "22"
	}
	if o.GamePort == "" {
		o.GamePort = "27015"
	}
	if o.RemoteDir == "" {
		o.RemoteDir = "/root/l4d2-launcher"
	}
	if o.WorkshopURL == "" {
		o.WorkshopURL = "https://steamcommunity.com"
	}
	if o.SteamAPI == "" {
		o.SteamAPI = "https://api.steampowered.com"
	}
	if o.Payload == nil {
		o.Payload, _ = fs.Sub(payloadFS, "payload")
	}
	if o.Poll == 0 {
		o.Poll = 6 * time.Second
	}
	if o.DiskWait == 0 {
		o.DiskWait = 20 * time.Minute
	}
	if o.VerifyTries == 0 {
		o.VerifyTries = 8
	}
	if o.ContentTick == 0 {
		o.ContentTick = time.Minute
	}
	st, err := store.Open(o.Dir)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Join(o.Dir, "logs"), 0o700); err != nil {
		return nil, err
	}
	a := &App{opt: o, dir: o.Dir, st: st, running: map[string]*job{}, links: map[string]*link{}, info: map[string]*steam.Info{},
		repos: map[string]*repoState{}, revs: map[string]*revState{}, tried: map[string]string{}}
	a.ctx, a.cancel = context.WithCancel(context.Background())
	a.resume()
	if o.UpdateRepo != "" {
		go a.watchUpdates()
	}
	if o.ContentAPI != "" {
		go a.watchContent()
	}
	return a, nil
}

// Close dừng theo dõi; bộ cài trên VPS vẫn chạy và lần mở sau sẽ bám lại.
func (a *App) Close() {
	a.cancel()
	a.mu.Lock()
	var js []*job
	for _, j := range a.running {
		js = append(js, j)
	}
	a.mu.Unlock()
	for _, j := range js {
		select {
		case <-j.done:
		case <-time.After(3 * time.Second):
		}
	}
}

func (a *App) api() *cloudfly.Client {
	var tok string
	a.st.View(func(s *store.State) { tok = string(s.Token) })
	return cloudfly.New(a.opt.APIBase, tok)
}

func randHex(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func (a *App) refreshSoon() {
	a.liveMu.Lock()
	a.refreshed = time.Time{}
	a.liveMu.Unlock()
	a.refresh()
}

// refresh cập nhật số dư và trạng thái máy ở nền, tối đa 30 giây một lần.
func (a *App) refresh() {
	hasToken := false
	a.st.View(func(s *store.State) { hasToken = s.Token != "" })
	a.liveMu.Lock()
	defer a.liveMu.Unlock()
	if !hasToken || a.refreshing || time.Since(a.refreshed) < 30*time.Second {
		return
	}
	a.refreshing = true
	go func() {
		ctx, cancel := context.WithTimeout(a.ctx, time.Minute)
		defer cancel()
		a.doRefresh(ctx)
		a.liveMu.Lock()
		a.refreshing, a.refreshed = false, time.Now()
		a.liveMu.Unlock()
	}()
}

func (a *App) doRefresh(ctx context.Context) {
	api := a.api()
	var clientID string
	var servers []store.Server
	a.st.View(func(s *store.State) {
		clientID = s.ClientID
		for _, p := range s.Servers {
			servers = append(servers, *p)
		}
	})
	w, werr := api.Wallet(ctx, clientID)
	list, lerr := api.List(ctx)
	a.detachLeft(ctx)
	disks, derr := api.Volumes(ctx)

	byID := map[string]cloudfly.Instance{}
	for _, in := range list {
		byID[in.ID] = in
	}
	others := len(list)
	foreign := []cloudfly.Instance{}
	for _, in := range appMachines(list, "") {
		known := false
		for _, sv := range servers {
			known = known || sv.InstanceID == in.ID || sv.InstanceName == in.Name
		}
		if !known {
			foreign = append(foreign, in)
		}
	}
	status := map[string]string{}
	info := map[string]*steam.Info{}
	var wg sync.WaitGroup
	var mu sync.Mutex
	for _, sv := range servers {
		if sv.InstanceID == "" {
			continue
		}
		if lerr == nil {
			if in, ok := byID[sv.InstanceID]; ok {
				others--
				status[sv.ID] = in.Status
			} else if _, err := api.Get(ctx, sv.InstanceID); cloudfly.IsNotFound(err) {
				status[sv.ID] = gone // chỉ kết luận khi API nói rõ 404
			}
		}
		if sv.Ready && sv.IP != "" && status[sv.ID] == "ACTIVE" {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if i, err := steam.Query(ctx, net.JoinHostPort(sv.IP, a.opt.GamePort)); err == nil {
					mu.Lock()
					info[sv.ID] = i
					mu.Unlock()
				}
			}()
		}
	}
	wg.Wait()

	dirty := false
	for _, sv := range servers {
		dirty = dirty || (status[sv.ID] != "" && status[sv.ID] != sv.Status)
	}
	if dirty {
		now := time.Now()
		a.st.Update(func(s *store.State) {
			for _, p := range s.Servers {
				if st := status[p.ID]; st != "" && st != p.Status {
					p.Status = st
					if st == gone {
						markGone(s, p.ID, now)
					}
				}
			}
		})
	}

	a.liveMu.Lock()
	defer a.liveMu.Unlock()
	a.info = info
	a.apiErr, a.walletErr, a.diskErr = "", "", ""
	if derr != nil {
		a.diskErr = derr.Error()
	} else {
		a.disks = disks
	}
	if lerr != nil {
		a.apiErr = lerr.Error()
	} else {
		a.others, a.foreign = others-len(foreign), foreign
	}
	if werr != nil {
		a.walletErr = werr.Error()
	} else {
		a.wallet = w
	}
}

const gone = "GONE" // máy không còn trên CloudFly

func markGone(s *store.State, serverID string, t time.Time) {
	for _, d := range s.Deploys {
		if d.ServerID == serverID && d.BilledFrom != nil && d.MachineGoneAt == nil {
			d.MachineGoneAt = &t
		}
	}
}

// ---- Kết nối SSH dùng chung ----

type link struct {
	conn *remote.Conn
	done <-chan struct{}
}

func (a *App) unlink(serverID string) {
	a.mu.Lock()
	l := a.links[serverID]
	delete(a.links, serverID)
	a.mu.Unlock()
	if l != nil {
		l.conn.Close()
	}
}

// link trả kết nối tới server, dựng mới nếu chưa có hoặc đã đứt.
func (a *App) link(ctx context.Context, sv store.Server) (*remote.Conn, error) {
	mu, _ := a.linking.LoadOrStore(sv.ID, &sync.Mutex{})
	mu.(*sync.Mutex).Lock() // một tab gọi nhiều API cùng lúc cũng chỉ mở một kết nối
	defer mu.(*sync.Mutex).Unlock()
	a.mu.Lock()
	l := a.links[sv.ID]
	a.mu.Unlock()
	if l != nil {
		select {
		case <-l.done:
		default:
			return l.conn, nil
		}
	}
	conn, err := a.connect(ctx, sv.ID, 20*time.Second)
	if err != nil {
		return nil, err
	}
	a.unlink(sv.ID)
	a.mu.Lock()
	a.links[sv.ID] = &link{conn, conn.Watch()}
	a.mu.Unlock()
	return conn, nil
}

func (a *App) serverConn(ctx context.Context, id string) (*remote.Conn, error) {
	return a.connect(ctx, id, 20*time.Second)
}
