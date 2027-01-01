package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
)

func TestNewer(t *testing.T) {
	for _, c := range []struct {
		x, y string
		want bool
	}{{"1.0.1", "1.0.0", true}, {"1.10.0", "1.9.9", true}, {"2.0.0", "1.9.9", true}, {"1.0.0", "1.0.0", false}, {"1.0.0", "1.0.1", false}, {"x", "1.0.0", false}, {"1.0.0", "", true}} {
		if newer(c.x, c.y) != c.want {
			t.Errorf("newer(%q, %q) phải là %v", c.x, c.y, c.want)
		}
	}
}

// File .exe và nhật ký phải cùng một phiên bản, xếp mới trước, đủ hai ngôn ngữ.
func TestChangelogMatchesExe(t *testing.T) {
	b, err := os.ReadFile("../../winres/winres.json")
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(b), `"`+Version+`.0"`); n != 3 {
		t.Errorf("winres.json chưa đổi sang %s (thấy %d/3 chỗ)", Version, n)
	}
	if !strings.Contains(string(b), `"FileVersion": "`+Version+`"`) || !strings.Contains(string(b), `"ProductVersion": "`+Version+`"`) {
		t.Errorf("winres.json chưa đổi FileVersion/ProductVersion sang %s", Version)
	}
	for i, r := range changelog {
		if i > 0 && !newer(changelog[i-1].Version, r.Version) {
			t.Errorf("changelog.json phải xếp bản mới trước: %s", r.Version)
		}
		if len(r.Vi) == 0 || len(r.Vi) != len(r.En) || r.Date == "" {
			t.Errorf("bản %s thiếu ngày hoặc lệch số dòng vi/en", r.Version)
		}
	}
}

func TestUpdateCheck(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	var body atomic.Value
	body.Store(`[{"version":"99.1.0","important":true,"vi":["a"],"en":["a"]},{"version":"` + Version + `","vi":["b"],"en":["b"]}]`)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		if q.URL.Path != "/releases/latest/download/changelog.json" || body.Load() == "" {
			http.NotFound(w, q)
			return
		}
		w.Write([]byte(body.Load().(string)))
	}))
	defer srv.Close()
	look := func() (v updateView) {
		var s struct{ Update updateView }
		json.Unmarshal([]byte(r.must("GET", "/api/state", "")), &s)
		return s.Update
	}
	if code, _ := r.call("POST", "/api/update/check", ""); code != 400 {
		t.Fatal("không có nơi hỏi bản mới mà vẫn kiểm tra")
	}
	r.a.opt.UpdateRepo = srv.URL
	r.must("POST", "/api/update/check", "")
	if v := look(); v.Version != Version || len(v.News) != 1 || v.News[0].Version != "99.1.0" || !v.News[0].Important {
		t.Fatalf("phải thấy đúng một bản mới: %+v", v)
	}
	for _, s := range []string{"", "<html>", "[]", `[{"version":"<b>"}]`} { // GitHub lỗi thì vẫn giữ kết quả cũ
		body.Store(s)
		if code, _ := r.call("POST", "/api/update/check", ""); code != 400 {
			t.Errorf("%q: phải báo lỗi", s)
		}
		if v := look(); len(v.News) != 1 || v.Error == "" {
			t.Errorf("%q: mất kết quả cũ: %+v", s, v)
		}
	}
	body.Store("")
	if _, out := r.call("POST", "/api/update/check", ""); !strings.Contains(out, "Chưa có bản phát hành") {
		t.Errorf("chưa có bản phát hành mà báo khó hiểu: %s", out)
	}
	if v := look(); len(v.Unseen) != 0 {
		t.Errorf("mới cài mà đã báo có gì mới: %+v", v.Unseen)
	}
	r.must("POST", "/api/prefs", `{"seen":"0.9.0"}`)
	if v := look(); len(v.Unseen) != len(changelog) || v.Unseen[0].Version != Version {
		t.Errorf("vừa lên bản mới phải báo thay đổi: %+v", v.Unseen)
	}
	r.must("POST", "/api/prefs", `{"lang":"en"}`)
	if r.a.Prefs().Seen != "0.9.0" {
		t.Error("đổi ngôn ngữ làm mất bản đã xem")
	}
	if code, _ := r.call("POST", "/api/prefs", `{"seen":"<x>"}`); code != 400 {
		t.Error("nhận phiên bản sai dạng")
	}
}
