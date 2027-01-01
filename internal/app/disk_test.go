package app

import (
	"strings"
	"testing"
	"time"

	"l4d2-launcher/internal/fake"
	"l4d2-launcher/internal/store"
)

const testDisk = "48217a0d-0000-4d1f-9000-000000000001"

// secondPC là một bản app khác cùng tài khoản, dữ liệu riêng, như mở ở máy tính khác.
func (r *rig) secondPC() *rig {
	b := &rig{t: r.t, w: r.w, dir: r.t.TempDir()}
	b.boot()
	r.t.Cleanup(func() { b.a.Close(); b.srv.Close() })
	b.must("POST", "/api/token", `{"token":"`+fake.Token+`"}`)
	return b
}

func (r *rig) disks() (out []diskView) {
	r.t.Helper()
	r.a.doRefresh(r.t.Context())
	return r.state().Disks
}

// Lần đầu tải từ Steam rồi cất vào ổ; xoá máy; lần sau lấy game từ ổ. Ổ luôn được trả lại.
func TestDiskAcrossServers(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.w.Volumes = []*fake.Volume{{ID: testDisk, Name: "volume_1", Region: "THU-02"}}
	if g := r.disks(); len(g) != 1 || g[0].Game != nil || g[0].Price != 40000 || g[0].AttachedTo != "" {
		t.Fatalf("ổ mới: %+v", g)
	}
	// Không chọn khu vực: app tự về nơi có ổ.
	if q := r.must("GET", "/api/plans", ""); !strings.Contains(q, `"region":"THU-02","can_create"`) {
		t.Fatalf("không ưu tiên khu vực có ổ: %s", q)
	}
	for i, fromDisk := range []bool{false, true} {
		r.must("POST", "/api/deploys", newBody)
		s := r.wait("deploy xong", finished(store.Success))
		game := ""
		for _, st := range s.Deploys[0].Steps {
			if st.Key == "game" {
				game = st.Title
			}
		}
		if r.w.Region != "THU-02" || r.w.Attaches != i+1 || r.w.Volumes[0].On != "" || strings.Contains(game, "ổ lưu trữ") != fromDisk {
			t.Fatalf("lần %d: khu %s, gắn %d lần, còn gắn %q, bước %q", i, r.w.Region, r.w.Attaches, r.w.Volumes[0].On, game)
		}
		if g := r.disks()[0].Game; g == nil || g.Build != "123" || g.GameGB != 4.5 || g.TotalGB != 40 {
			t.Fatalf("thông tin ổ: %+v", g)
		}
		if i == 0 { // server đã có game: cập nhật không đụng tới ổ
			r.must("POST", "/api/servers/"+s.Servers[0].ID+"/update", "")
			r.wait("cập nhật xong", func(s stateJSON) bool { return len(s.Deploys) == 2 && s.Deploys[0].Status == store.Success })
			if r.w.Attaches != 1 {
				t.Fatal("cập nhật mà vẫn gắn ổ")
			}
		}
		r.must("DELETE", "/api/servers/"+s.Servers[0].ID, `{"confirm":"Nhà 'Tuấn' $(id)"}`)
	}
}

// Ổ trục trặc kiểu gì thì server vẫn cài xong.
func TestDiskTroubleNeverBlocks(t *testing.T) {
	t.Parallel()
	for name, breakIt := range map[string]func(*fake.World){
		"không gắn được":  func(w *fake.World) { w.AttachFails = true },
		"không tháo được": func(w *fake.World) { w.DiskStuck = true },
		"máy khác giữ":    func(w *fake.World) { w.Volumes[0].On = "may-khac" },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := newRig(t)
			r.w.Volumes = []*fake.Volume{{ID: testDisk, Name: "volume_1", Region: "THU-02"}}
			breakIt(r.w)
			r.must("POST", "/api/deploys", strings.Replace(newBody, "{", `{"region":"THU-02",`, 1))
			r.wait("deploy xong", finished(store.Success))
			if on := r.w.Volumes[0].On; name == "máy khác giữ" && on != "may-khac" {
				t.Fatalf("đụng vào ổ của máy khác: %q", on)
			}
			if name != "không tháo được" {
				return
			}
			r.w.Lock()
			r.w.DiskStuck = false
			r.w.Unlock()
			if g := r.disks(); g[0].AttachedTo != "" {
				t.Fatalf("app không tự tháo lại: %+v", g[0])
			}
		})
	}
}

func TestPlansRegion(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	if q := r.must("GET", "/api/plans?region=THU-02", ""); !strings.Contains(q, `"region":"THU-02","can_create"`) || strings.Contains(q, "HET-01") {
		t.Fatalf("khu vực: %s", q)
	}
	if code, _ := r.call("GET", "/api/plans?region=HET-01", ""); code != 400 {
		t.Fatalf("khu vực hết chỗ: %d", code)
	}
}

func TestOneServer(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.must("POST", "/api/deploys", newBody)
	if code, out := r.call("POST", "/api/deploys", newBody); code != 409 {
		t.Fatalf("cùng app, server thứ hai: %d %s", code, out)
	}
	s := r.wait("deploy xong", finished(store.Success))

	// Máy tính khác: thấy server, không tạo được, nhận quản lý được, rồi xoá được.
	b := r.secondPC()
	if code, out := b.call("POST", "/api/deploys", newBody); code != 409 || !strings.Contains(out, "đã có một server") {
		t.Fatalf("máy tính khác, server thứ hai: %d %s", code, out)
	}
	b.a.doRefresh(t.Context())
	f := b.state().Foreign
	if len(f) != 1 || f[0].Name != r.w.Machines[0].Name {
		t.Fatalf("không thấy server từ máy tính khác: %+v", f)
	}
	if code, _ := b.call("POST", "/api/adopt", `{"id":"may-la"}`); code != 404 {
		t.Fatalf("nhận máy lạ: %d", code)
	}
	b.must("POST", "/api/adopt", `{"id":"`+f[0].ID+`"}`)
	b.a.doRefresh(t.Context())
	got := b.state()
	if len(got.Servers) != 1 || got.Servers[0].Name != "Nhà cũ" || !got.Servers[0].Ready || len(got.Foreign) != 0 || got.Deploys[0].Kind != "adopt" || got.Burn != 500 {
		t.Fatalf("sau khi nhận: %+v", got)
	}
	b.must("GET", "/api/servers/"+got.Servers[0].ID+"/plugins", "") // khoá riêng dùng được
	if code, _ := b.call("POST", "/api/adopt", `{"id":"`+f[0].ID+`"}`); code != 409 {
		t.Fatal("nhận hai lần")
	}
	b.must("DELETE", "/api/servers/"+got.Servers[0].ID, `{"confirm":"Nhà cũ"}`)

	// Bên kia đã xoá: app đầu tự hiểu máy không còn và cho tạo lại.
	r.a.doRefresh(t.Context())
	r.must("POST", "/api/deploys", newBody)
	r.wait("tạo lại xong", func(x stateJSON) bool { return len(x.Deploys) == 2 && x.Deploys[0].Status == store.Success })
	if r.w.Creates != 2 || len(r.w.Machines) != 1 {
		t.Fatalf("số máy sai: %d %v (trước đó %v)", r.w.Creates, r.w.Machines, s.Servers)
	}
}

// Hai máy tính cùng bấm tạo một lúc: chỉ máy tạo trước ở lại.
func TestRaceKeepsFirstMachine(t *testing.T) {
	t.Parallel()
	for _, later := range []time.Duration{-3 * time.Second, 3 * time.Second} {
		r := newRig(t)
		r.w.OnCreate = func() {
			r.w.OnCreate = nil
			r.w.Machines = append(r.w.Machines, &fake.Machine{ID: "may-kia", Name: "l4d2-0a1b2c3d", Status: "ACTIVE", Region: "THU-01", Born: time.Now().Add(later)})
		}
		r.must("POST", "/api/deploys", newBody)
		if later > 0 { // máy kia tạo sau: mình giữ máy
			r.wait("deploy xong", finished(store.Success))
			if len(r.w.Machines) != 2 {
				t.Fatal("xoá nhầm máy của người khác")
			}
			continue
		}
		s := r.wait("nhường", finished(store.Failed))
		if len(r.w.Machines) != 1 || r.w.Machines[0].ID != "may-kia" || s.Deploys[0].MachineGoneAt == nil || !strings.Contains(s.Deploys[0].Message, "máy tính khác") {
			t.Fatalf("không nhường: %+v %+v", r.w.Machines, s.Deploys[0])
		}
	}
}

// CloudFly nhận lệnh nhưng dựng máy hỏng: app tự xoá rồi tạo lại, quá 3 lần thì dừng mà không để lại máy.
func TestBrokenMachine(t *testing.T) {
	for _, broken := range []int{2, 3} {
		r := newRig(t)
		r.w.Broken = broken
		r.must("POST", "/api/deploys", newBody)
		if broken == 3 {
			s := r.wait("dừng sau 3 lần", finished(store.Failed))
			if len(r.w.Machines) != 0 || s.Burn != 0 || !strings.Contains(s.Deploys[0].Message, "3 lần") {
				t.Fatalf("còn máy hỏng: %+v %+v", r.w.Machines, s.Deploys[0])
			}
			r.must("POST", "/api/deploys/"+s.Deploys[0].ID+"/retry", "")
		}
		r.wait("deploy xong", finished(store.Success))
		if len(r.w.Machines) != 1 || r.w.Creates != broken+1 {
			t.Fatalf("máy: %+v, số lần tạo %d", r.w.Machines, r.w.Creates)
		}
	}
}

func TestParseDisk(t *testing.T) {
	d, src, busy := parseDisk("SRC=disk\nFOREIGN=\nERROR=\nBUILD=9\nSAVED=x\nGAME_KB=1048576\n")
	if d == nil || src != "disk" || busy || d.GameGB != 1 || d.Foreign {
		t.Fatalf("%+v %s %v", d, src, busy)
	}
	if d, _, busy := parseDisk("BUSY=1\n"); d != nil || !busy {
		t.Fatal("BUSY")
	}
}
