package app

import (
	"context"
	"strconv"
	"strings"
	"time"

	"l4d2-launcher/internal/cloudfly"
	"l4d2-launcher/internal/remote"
	"l4d2-launcher/internal/store"
)

// Ổ lưu trữ (Block Storage của CloudFly) giữ một bản game sạch. Máy mới chép game từ đó
// thay vì tải lại từ Steam. App chỉ gắn ổ trong lúc cài máy chưa có game, xong là tháo ra,
// nên xoá máy không ảnh hưởng gì tới ổ. Mọi trục trặc về ổ chỉ làm cài chậm hơn.

const gameDir = "/root/l4d2-server"

// pickDisk chọn ổ dùng được cho máy instanceID ở khu vực region: ổ đang rảnh (hoặc đã gắn
// sẵn vào chính máy này), ưu tiên ổ đã có bản game. instanceID rỗng = máy chưa tạo.
func pickDisk(vols []cloudfly.Volume, known map[string]store.Disk, region, instanceID string) (best *cloudfly.Volume) {
	for i := range vols {
		v := &vols[i]
		if v.Region.ID != region || known[v.ID].Foreign || !diskAlive(v) {
			continue
		}
		mine := v.Attached != nil && instanceID != "" && v.Attached.ID == instanceID
		if v.Attached != nil && !mine {
			continue
		}
		if mine {
			return v
		}
		if best == nil || (known[best.ID].Build == "" && known[v.ID].Build != "") {
			best = v
		}
	}
	return
}

func diskAlive(v *cloudfly.Volume) bool {
	return v.Service.Status == "" || v.Service.Status == "active"
}

func (a *App) knownDisks() map[string]store.Disk {
	m := map[string]store.Disk{}
	a.st.View(func(s *store.State) {
		for k, v := range s.Disks {
			m[k] = v
		}
	})
	return m
}

// openDisk gắn ổ lưu trữ vào máy nếu lần cài này cần tới bản game trên đó.
func (a *App) openDisk(ctx context.Context, conn *remote.Conn, id string) {
	_, sv, err := a.snapshot(id)
	if err != nil {
		return
	}
	// Cần ổ khi máy chưa có game, hoặc vừa tải xong mà chưa kịp cất. Bộ cài đang chạy thì để yên.
	q := remote.Quote(a.opt.RemoteDir)
	out, err := conn.Run(ctx, `if systemctl is-active l4d2-install | grep -q ^acti; then echo DISK=busy
elif [ ! -x `+gameDir+`/srcds_run ] || [ -e `+q+`/moi-tai ] || [ -e `+q+`/dang-chep ]; then echo DISK=need; fi`, nil)
	if err != nil || strings.TrimSpace(string(out)) != "DISK=need" {
		return
	}
	api := a.api()
	vols, err := api.Volumes(ctx)
	if err != nil {
		a.logf(id, "Không xem được ổ lưu trữ (%v), sẽ tải game từ Steam.", err)
		return
	}
	v := pickDisk(vols, a.knownDisks(), sv.Region, sv.InstanceID)
	if v == nil {
		a.logf(id, "Không có ổ lưu trữ rảnh ở %s, sẽ tải game từ Steam.", sv.RegionName)
		return
	}
	// Ghi trước khi gắn: app có tắt giữa chừng thì lần sau vẫn biết phải tháo ổ nào.
	if err := a.st.Update(func(s *store.State) {
		d := s.Deploy(id)
		d.DiskID, d.FromDisk = v.ID, s.Disks[v.ID].Build != ""
	}); err != nil {
		return
	}
	if v.Attached == nil {
		a.logf(id, "Gắn ổ lưu trữ %s vào máy.", v.Name)
		for try := 1; ; try++ {
			if err = api.AttachVolume(ctx, v.ID, sv.InstanceID); err == nil || try == 3 || sleep(ctx, a.opt.Poll) != nil {
				break
			}
		}
		if err != nil {
			a.logf(id, "Chưa gắn được ổ lưu trữ (%v), sẽ tải game từ Steam.", err)
			a.st.Update(func(s *store.State) { s.Deploy(id).DiskID, s.Deploy(id).FromDisk = "", false })
		}
		a.refreshSoon() // để tab Ổ lưu trữ hiện đúng ngay
	}
}

// closeDisk đọc lại tình trạng ổ bộ cài ghi ra rồi tháo ổ khỏi máy.
func (a *App) closeDisk(ctx context.Context, conn *remote.Conn, id string) {
	d, sv, err := a.snapshot(id)
	if err != nil || d.DiskID == "" {
		return
	}
	rctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	out, err := conn.Run(rctx, `[ "$(systemctl is-active l4d2-install)" = active ] && echo BUSY=1; cat `+remote.Quote(a.opt.RemoteDir)+`/disk 2>/dev/null; exit 0`, nil)
	cancel()
	if err == nil {
		disk, src, busy := parseDisk(string(out))
		if busy {
			return // bộ cài còn đang dùng ổ; lần thử lại sau sẽ bám theo
		}
		if disk != nil {
			a.st.Update(func(s *store.State) {
				if s.Disks == nil {
					s.Disks = map[string]store.Disk{}
				}
				s.Disks[d.DiskID] = *disk
				s.Deploy(id).FromDisk = src == "disk"
			})
		}
	}
	for try := 1; ; try++ {
		if err = a.detach(ctx, d.DiskID, sv.InstanceID); err == nil {
			a.st.Update(func(s *store.State) { s.Deploy(id).DiskID = "" })
			a.logf(id, "Đã tháo ổ lưu trữ khỏi máy.")
			a.refreshSoon()
			return
		}
		if try == 5 || sleep(ctx, a.opt.Poll) != nil {
			a.logf(id, "Chưa tháo được ổ lưu trữ (%v). App sẽ tự thử lại; server vẫn chạy bình thường.", err)
			return
		}
	}
}

// detach tháo ổ rồi quên việc phải tháo.
func (a *App) detach(ctx context.Context, diskID, instanceID string) error {
	if err := a.api().DetachVolume(ctx, diskID, instanceID); err != nil && !cloudfly.IsNotFound(err) {
		return err
	}
	return a.st.Update(func(s *store.State) {
		for _, d := range s.Deploys {
			if d.DiskID == diskID && d.Status != store.Running {
				d.DiskID = ""
			}
		}
	})
}

// forgetDisk quên ổ của các lần deploy thuộc server đã xoá.
func forgetDisk(s *store.State, serverID string) {
	for _, d := range s.Deploys {
		if d.ServerID == serverID {
			d.DiskID = ""
		}
	}
}

// detachLeft thử tháo lại các ổ mà lần deploy trước chưa tháo được.
func (a *App) detachLeft(ctx context.Context) {
	left := map[string]string{}
	a.st.View(func(s *store.State) {
		for _, d := range s.Deploys {
			// Chờ 20 phút: app có thể báo lỗi vì mất mạng trong khi bộ cài trên máy vẫn đang dùng ổ.
			if p := s.Server(d.ServerID); d.DiskID != "" && d.Status != store.Running && p != nil && d.EndedAt != nil && time.Since(*d.EndedAt) > a.opt.DiskWait {
				left[d.DiskID] = p.InstanceID
			}
		}
		for _, d := range s.Deploys { // đang có lần deploy dùng ổ thì thôi
			if d.Status == store.Running {
				delete(left, d.DiskID)
			}
		}
	})
	for disk, in := range left {
		a.detach(ctx, disk, in)
	}
}

func parseDisk(out string) (d *store.Disk, src string, busy bool) {
	kv := map[string]string{}
	for _, l := range strings.Split(out, "\n") {
		if k, v, ok := strings.Cut(strings.TrimSpace(l), "="); ok {
			kv[k] = v
		}
	}
	if _, ok := kv["SRC"]; !ok {
		return nil, "", kv["BUSY"] != ""
	}
	gb := func(k string) float64 {
		n, _ := strconv.ParseFloat(kv[k], 64)
		return n / (1 << 20)
	}
	return &store.Disk{Build: kv["BUILD"], SavedAt: kv["SAVED"], GameGB: gb("GAME_KB"), UsedGB: gb("USED_KB"), TotalGB: gb("TOTAL_KB"),
		Foreign: kv["FOREIGN"] != "", Error: kv["ERROR"], SeenAt: time.Now()}, kv["SRC"], kv["BUSY"] != ""
}

// ---- Tab Ổ lưu trữ ----

type diskView struct {
	ID         string      `json:"id"`
	Name       string      `json:"name"`
	Kind       string      `json:"kind"`
	Size       int         `json:"size"`
	Region     string      `json:"region"`
	RegionName string      `json:"region_name"`
	Status     string      `json:"status"`
	AttachedTo string      `json:"attached_to"` // tên máy đang gắn; rỗng = đang rảnh
	Mine       bool        `json:"mine"`        // gắn vào server của app này
	Alive      bool        `json:"alive"`
	PaidUntil  string      `json:"paid_until"`
	AutoRenew  bool        `json:"auto_renew"`
	Price      float64     `json:"price"` // mỗi kỳ, chưa gồm VAT
	Cycle      string      `json:"cycle"`
	Game       *store.Disk `json:"game"` // null = app chưa gắn ổ này lần nào
}

func diskViews(vols []cloudfly.Volume, s *store.State) []diskView {
	out := []diskView{}
	for i := range vols {
		v := &vols[i]
		x := diskView{ID: v.ID, Name: v.Name, Kind: v.Package.Name, Size: v.Size, Region: v.Region.ID, RegionName: v.Region.Name, Status: v.Status,
			Alive: diskAlive(v), PaidUntil: v.Service.PaidUntil, AutoRenew: v.Service.AutoRenew, Price: v.Price(), Cycle: v.Service.Cycle.Name}
		if x.Kind == "" {
			x.Kind = v.Type
		}
		if x.RegionName == "" {
			x.RegionName = v.Region.ID
		}
		if v.Attached != nil {
			x.AttachedTo = v.Attached.Name
			if x.AttachedTo == "" {
				x.AttachedTo = v.Attached.ID
			}
			for _, p := range s.Servers {
				x.Mine = x.Mine || p.InstanceID == v.Attached.ID
			}
		}
		if g, ok := s.Disks[v.ID]; ok {
			x.Game = &g
		}
		out = append(out, x)
	}
	return out
}

func diskEnv(id string) string {
	if id == "" {
		return ""
	}
	return (&cloudfly.Volume{ID: id}).Device()
}
