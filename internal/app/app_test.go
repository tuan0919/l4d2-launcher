package app

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"l4d2-launcher/internal/fake"
	"l4d2-launcher/internal/store"
)

type rig struct {
	t      *testing.T
	w      *fake.World
	a      *App
	dir    string
	srv    *httptest.Server
	opened string
	opts   func(*Options) // chỉnh thêm trước khi mở app
}

func newRig(t *testing.T) *rig {
	r := &rig{t: t, w: fake.New(), dir: t.TempDir()}
	t.Cleanup(r.w.Close)
	r.boot()
	t.Cleanup(func() { r.a.Close(); r.srv.Close() })
	r.must("POST", "/api/token", `{"token":"`+fake.Token+`"}`)
	return r
}

func (r *rig) boot() {
	o := Options{Dir: r.dir, APIBase: r.w.API.URL, SteamAPI: r.w.Steam.URL, WorkshopURL: r.w.Steam.URL, QRBase: r.w.QR.URL, SSHPort: r.w.SSHPort, GamePort: r.w.GamePort,
		Poll: 15 * time.Millisecond, VerifyTries: 1, DiskWait: time.Nanosecond, OpenURL: func(u string) error { r.opened = u; return nil }}
	if r.opts != nil {
		r.opts(&o)
	}
	a, err := New(o)
	if err != nil {
		r.t.Fatal(err)
	}
	r.a = a
	r.srv = httptest.NewUnstartedServer(nil)
	r.srv.Config.Handler = a.Handler(r.srv.Listener.Addr().String(), "bi-mat")
	r.srv.Start()
}

func (r *rig) call(method, path, body string) (int, string) {
	req, _ := http.NewRequest(method, r.srv.URL+path, strings.NewReader(body))
	req.AddCookie(&http.Cookie{Name: "l4d2_launcher", Value: "bi-mat"})
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		r.t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b)
}

func (r *rig) must(method, path, body string) string {
	r.t.Helper()
	code, out := r.call(method, path, body)
	if code != 200 {
		r.t.Fatalf("%s %s: %d %s", method, path, code, out)
	}
	return out
}

type stateJSON struct {
	Wallet  *struct{ Main float64 }
	Burn    float64 `json:"burn_per_hour"`
	Others  int
	Servers []serverView
	Disks   []diskView
	Foreign []foreignView
	Deploys []deployView
}

func (r *rig) state() (s stateJSON) {
	if err := json.Unmarshal([]byte(r.must("GET", "/api/state", "")), &s); err != nil {
		r.t.Fatal(err)
	}
	return
}

func (r *rig) wait(what string, ok func(stateJSON) bool) stateJSON {
	r.t.Helper()
	for end := time.Now().Add(20 * time.Second); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
		if s := r.state(); ok(s) {
			return s
		}
	}
	s := r.state()
	r.t.Fatalf("hết giờ chờ %s; deploys=%+v", what, s.Deploys)
	return s
}

const newBody = `{"name":"Nhà 'Tuấn' $(id)","plan":"eco","password":"abc","admins":"76561197960265731","price":500}`

func finished(st string) func(stateJSON) bool {
	return func(s stateJSON) bool { return len(s.Deploys) > 0 && s.Deploys[0].Status == st }
}

func TestDeployToDelete(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.must("POST", "/api/deploys", newBody)
	s := r.wait("deploy xong", finished(store.Success))
	d := s.Deploys[0]
	if d.Warning != "" || d.IP != "127.0.0.1" || d.BilledFrom == nil || d.Cost <= 0 || s.Burn != 500 {
		t.Fatalf("lịch sử/chi phí sai: %+v burn=%v", d, s.Burn)
	}
	r.w.Lock()
	env, files := r.w.Env, len(r.w.Files)
	r.w.Unlock()
	for _, want := range []string{`SERVER_NAME='Nhà '\''Tuấn'\'' $(id)'`, `ADMIN_IDS='STEAM_1:1:1'`, `SERVER_PASSWORD='abc'`} {
		if !strings.Contains(env, want) {
			t.Errorf("install.env thiếu %s:\n%s", want, env)
		}
	}
	if files < 5 || !strings.HasPrefix(r.w.Files["install.sh"], "#!/bin/bash\n") {
		t.Errorf("bộ cài thiếu file: %d", files)
	}
	if log := r.must("GET", "/api/deploys/"+d.ID+"/log", ""); strings.Count(log, "[finish] bước") != 1 || !strings.Contains(log, "[prepare] bước") {
		t.Errorf("nhật ký VPS thiếu hoặc lặp: %s", log)
	}
	if b, _ := os.ReadFile(filepath.Join(r.dir, "state.json")); bytes.Contains(b, []byte(fake.Token)) || bytes.Contains(b, []byte("PRIVATE KEY")) {
		t.Error("state.json lộ bí mật")
	}
	r.wait("số dư và thông tin game", func(s stateJSON) bool { return s.Wallet != nil && s.Wallet.Main == 85000 && s.Servers[0].Info != nil })

	id := s.Servers[0].ID

	// Xoá: sai tên bị chặn, cần 2FA thì hỏi, xong thì giữ lịch sử và ngừng tính tiền.
	r.w.NeedTOTP = true
	if code, _ := r.call("DELETE", "/api/servers/"+id, `{"confirm":"sai"}`); code != 400 {
		t.Fatalf("xoá với tên sai: %d", code)
	}
	name, _ := json.Marshal(s.Servers[0].Name)
	if code, out := r.call("DELETE", "/api/servers/"+id, `{"confirm":`+string(name)+`}`); code == 200 || !strings.Contains(out, `"totp":true`) {
		t.Fatalf("thiếu 2FA mà vẫn xoá: %d %s", code, out)
	}
	r.must("DELETE", "/api/servers/"+id, `{"confirm":`+string(name)+`,"totp":"123456"}`)
	s = r.state()
	if len(s.Servers) != 0 || len(s.Deploys) != 1 || s.Deploys[0].MachineGoneAt == nil || s.Burn != 0 {
		t.Fatalf("sau khi xoá: %+v", s)
	}
	if len(r.w.Machines) != 0 || len(r.w.Keys) != 0 {
		t.Fatalf("còn sót trên CloudFly: %v %v", r.w.Machines, r.w.Keys)
	}
}

// CloudFly tạo máy nhưng trả lỗi: phải nhận lại máy đó, không tạo máy thứ hai.
func TestLostCreateReplyNeverCreatesTwice(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.w.CreateLost = true
	r.must("POST", "/api/deploys", newBody)
	r.wait("deploy xong", finished(store.Success))
	if r.w.Creates != 1 {
		t.Fatalf("tạo %d máy", r.w.Creates)
	}
}

func TestFailThenRetryKeepsMachine(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.w.FailStep = "game"
	r.must("POST", "/api/deploys", newBody)
	s := r.wait("deploy lỗi", finished(store.Failed))
	if s.Deploys[0].Step != "game" || s.Deploys[0].Message != "Lỗi giả lập" {
		t.Fatalf("%+v", s.Deploys[0])
	}
	r.must("POST", "/api/deploys/"+s.Deploys[0].ID+"/retry", "")
	r.wait("thử lại xong", finished(store.Success))
	if r.w.Creates != 1 || r.w.Installs != 2 {
		t.Fatalf("máy=%d lần cài=%d", r.w.Creates, r.w.Installs)
	}
}

// Tắt app giữa chừng rồi mở lại, kèm đứt mạng: bám lại bộ cài đang chạy, không cài chồng.
func TestRestartAppAndDroppedSSH(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.w.StepTime = 60 * time.Millisecond
	r.must("POST", "/api/deploys", newBody)
	r.wait("đang cài", func(s stateJSON) bool { return s.Deploys[0].Step == "steamcmd" })
	r.a.Close()
	r.srv.Close()
	r.w.Lock()
	r.w.Hangup = true
	r.w.Unlock()
	r.boot()
	if s := r.state(); s.Deploys[0].Status != store.Running {
		t.Fatalf("mất trạng thái: %+v", s.Deploys[0])
	}
	r.wait("deploy xong", finished(store.Success))
	if r.w.Creates != 1 || r.w.Installs != 1 {
		t.Fatalf("máy=%d lần cài=%d", r.w.Creates, r.w.Installs)
	}
}

func TestBlockedGamePortIsWarning(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.w.NoGame = true
	r.must("POST", "/api/deploys", newBody)
	if s := r.wait("deploy xong", finished(store.Success)); !strings.Contains(s.Deploys[0].Warning, "27015") {
		t.Fatalf("thiếu cảnh báo tường lửa: %+v", s.Deploys[0])
	}
}

func TestRejects(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	for body, code := range map[string]int{
		strings.Replace(newBody, `"price":500`, `"price":400`, 1):              409, // giá đã đổi
		strings.Replace(newBody, `"abc"`, `"a\"; quit"`, 1):                    400,
		strings.Replace(newBody, "76561197960265731", "khong-phai-steamid", 1): 400,
		strings.Replace(newBody, `Nhà`, `a;b`, 1):                              400,
	} {
		if got, out := r.call("POST", "/api/deploys", body); got != code {
			t.Errorf("%s: %d %s", body, got, out)
		}
	}
	if r.w.Creates != 0 {
		t.Fatal("đã tạo máy dù bị từ chối")
	}
	for _, edit := range []func(*http.Request){
		func(q *http.Request) { q.Header.Del("Cookie") },
		func(q *http.Request) { q.Host = "evil.example" },
		func(q *http.Request) { q.Header.Set("Origin", "http://evil.example") },
	} {
		req, _ := http.NewRequest("GET", r.srv.URL+"/api/state", nil)
		req.AddCookie(&http.Cookie{Name: "l4d2_launcher", Value: "bi-mat"})
		edit(req)
		if resp, err := http.DefaultClient.Do(req); err != nil || resp.StatusCode != 403 {
			t.Errorf("API cục bộ không chặn: %v %v", resp, err)
		}
	}
}

// Script nhúng phải khớp bản gốc ở ../scripts của repo.
func TestPayloadMatchesRepoScripts(t *testing.T) {
	t.Parallel()
	files, _ := filepath.Glob("payload/scripts/*.sh")
	if len(files) == 0 {
		t.Fatal("thiếu payload/scripts")
	}
	for _, f := range files {
		want, err := os.ReadFile(filepath.Join("../../../scripts", filepath.Base(f)))
		if os.IsNotExist(err) {
			t.Skip("không có thư mục scripts gốc")
		}
		got, _ := os.ReadFile(f)
		if !bytes.Equal(bytes.ReplaceAll(want, []byte("\r"), nil), bytes.ReplaceAll(got, []byte("\r"), nil)) {
			t.Errorf("%s khác bản gốc; chạy lại build.bat", f)
		}
	}
}
