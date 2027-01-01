package app

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"l4d2-launcher/internal/fake"
	"l4d2-launcher/internal/store"
)

type contentRig struct{ *rig }

func (r contentRig) look() (v contentView) {
	var s struct{ Content contentView }
	json.Unmarshal([]byte(r.must("GET", "/api/state", "")), &s)
	return s.Content
}

func (r contentRig) until(what string, ok func(contentView) bool) contentView {
	r.t.Helper()
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
		if v := r.look(); ok(v) {
			return v
		}
	}
	r.t.Fatalf("hết giờ chờ %s (%v): %+v", what, r.kinds(), r.look())
	return contentView{}
}

// contentServer dựng một server đã cài xong, có người đang chơi, với phần theo dõi GitHub đang chạy.
func contentServer(t *testing.T) (contentRig, string) {
	t.Parallel()
	r := contentRig{newRig(t)}
	r.must("POST", "/api/deploys", newBody)
	id := r.wait("deploy xong", finished(store.Success)).Servers[0].ID
	r.a.Close()
	r.srv.Close()
	r.opts = func(o *Options) { o.ContentAPI, o.ContentTick = r.w.GitHub.URL, 20*time.Millisecond }
	r.boot()
	r.until("đọc commit trên máy chủ", func(v contentView) bool { return v.Servers[id]["plugins"].Rev != "" && v.Repos["fastdl"].Head != nil })
	return r, id
}

func (r contentRig) kinds() (out []string) {
	for _, d := range r.state().Deploys {
		out = append(out, d.Kind+":"+d.Status)
	}
	return
}

func TestAutoContent(t *testing.T) {
	r, id := contentServer(t)
	if v := r.look(); v.Servers[id]["plugins"].Count != 0 || v.Servers[id]["fastdl"].Count != 0 {
		t.Fatalf("vừa cài xong mà đã báo chậm: %+v", v)
	}
	// Có người chơi: FastDL lên ngay, plugin phải chờ.
	r.w.Push("plugins", "P1")
	r.w.Push("plugins", "P2")
	r.w.Push("fastdl", "F1")
	r.must("POST", "/api/update/check", "")
	v := r.until("FastDL tự cập nhật", func(v contentView) bool {
		return v.Servers[id]["fastdl"].Rev == fake.SHA("fastdl", "F1") && v.Wait[id] == "players"
	})
	if p := v.Servers[id]["plugins"]; p.Count != 2 || strings.Join(p.News, ",") != "P2,P1" {
		t.Errorf("phải thấy hai thay đổi của plugin: %+v", p)
	}
	d := r.state().Deploys[0]
	if d.Kind != "fastdl" || d.Status != store.Success || len(d.Steps) != 3 || strings.Contains(r.w.Env, "sourcemod") {
		t.Errorf("chỉ FastDL thì không được đụng tới game: %+v", d)
	}
	// Hết người chơi: plugin lên.
	r.w.Lock()
	r.w.Asleep = true
	r.w.Unlock()
	r.until("plugin tự cập nhật", func(v contentView) bool { return v.Servers[id]["plugins"].Rev == fake.SHA("plugins", "P2") })
	if k := strings.Join(r.kinds(), " "); k != "plugins:success fastdl:success install:success" {
		t.Errorf("sai các lần deploy: %s", k)
	}
	if strings.Contains(r.w.Env, "fastdl") {
		t.Error("cập nhật plugin không cần chạy lại FastDL")
	}
}

func TestContentManualAndRetry(t *testing.T) {
	r, id := contentServer(t)
	r.must("POST", "/api/prefs", `{"manual_content":true}`)
	r.w.Lock()
	r.w.Asleep = true
	r.w.Unlock()
	r.w.Push("plugins", "P1")
	r.w.Push("fastdl", "F1")
	r.must("POST", "/api/update/check", "")
	r.until("thấy bản mới", func(v contentView) bool {
		return v.Servers[id]["plugins"].Count == 1 && v.Servers[id]["fastdl"].Count == 1
	})
	time.Sleep(200 * time.Millisecond) // mười nhịp
	if n := len(r.state().Deploys); n != 1 {
		t.Fatalf("đã tắt tự động mà vẫn cập nhật: %v", r.kinds())
	}
	// Tự động mà hỏng thì chỉ thử một lần.
	r.w.Lock()
	r.w.FailStep = "sourcemod"
	r.w.Unlock()
	r.must("POST", "/api/prefs", `{"manual_content":false}`)
	v := r.until("báo lần tự động bị lỗi", func(v contentView) bool { return v.Wait[id] == "tried" })
	time.Sleep(200 * time.Millisecond)
	if k := strings.Join(r.kinds(), " "); k != "content:failed install:success" || v.Servers[id]["plugins"].Count != 1 {
		t.Fatalf("lỗi thì phải dừng và vẫn báo còn chậm: %s %+v", k, v)
	}
	// Bấm tay thì chạy lại được cả hai.
	r.must("POST", "/api/servers/"+id+"/content", "")
	r.until("bấm tay cập nhật xong", func(v contentView) bool {
		return v.Servers[id]["plugins"].Count == 0 && v.Servers[id]["fastdl"].Count == 0 && v.Servers[id]["plugins"].Rev == fake.SHA("plugins", "P1")
	})
}

func TestContentCheckErrors(t *testing.T) {
	r, _ := contentServer(t)
	r.w.Lock()
	r.w.NoGitHub = true
	r.w.Unlock()
	if code, out := r.call("POST", "/api/update/check", ""); code != 400 || !strings.Contains(out, "giới hạn số lần") {
		t.Errorf("GitHub chặn mà không báo rõ: %d %s", code, out)
	}
	if v := r.look(); v.Repos["plugins"].Head == nil || v.Repos["plugins"].Error == "" {
		t.Errorf("lỗi thì phải giữ kết quả cũ: %+v", v.Repos)
	}
}

func TestAhead(t *testing.T) {
	l := []commit{{SHA: "c"}, {SHA: "b"}, {SHA: "a"}}
	for rev, want := range map[string]int{"c": 0, "a": 2, "x": -1, "": 0} {
		if n, _ := ahead(l, rev); n != want {
			t.Errorf("%q: %d, phải là %d", rev, n, want)
		}
	}
}
