package app

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"l4d2-launcher/internal/store"
)

func TestManage(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.must("POST", "/api/deploys", newBody)
	id := r.state().Servers[0].ID
	base := "/api/servers/" + id
	reject := func(code int, method, path, body string) {
		t.Helper()
		if c, out := r.call(method, base+path, body); c != code {
			t.Errorf("%s %s %q: %d %s, cần %d", method, path, body, c, out, code)
		}
	}
	reject(400, "GET", "/plugins", "") // chưa cài xong
	r.wait("deploy xong", finished(store.Success))

	list := func() map[string]Plugin {
		var v struct{ Plugins []Plugin }
		json.Unmarshal([]byte(r.must("GET", base+"/plugins", "")), &v)
		out := map[string]Plugin{}
		for _, p := range v.Plugins {
			out[p.Path] = p
		}
		return out
	}
	const legs = "qol/_[L4D2]Survivor_Legs.smx"
	if p := list(); !p[legs].On || !p["api/left4dhooks.smx"].Locked || p[legs].Locked {
		t.Fatalf("danh sách sai: %+v", p)
	}
	r.must("POST", base+"/plugins/switch", `{"path":"`+legs+`","on":false}`)
	if list()[legs].On {
		t.Error("plugin chưa tắt")
	}
	r.must("POST", base+"/plugins/switch", `{"path":"`+legs+`","on":true}`)
	reject(400, "POST", "/plugins/switch", `{"path":"api/left4dhooks.smx","on":false}`)
	for _, p := range []string{"../../x.smx", "/etc/x.smx", "a;b.smx", "a\\\"b.smx", "a$(id).smx", "x.sp", "qol/../x.smx", "..smx", "a^M.smx"} {
		reject(400, "POST", "/plugins/switch", `{"path":"`+p+`","on":false}`)
	}
	r.must("POST", base+"/plugins?name=my_plugin.smx", "FFPSnoi dung")
	if p := list()["my_plugin.smx"]; !p.Own || !p.On || p.Size != 12 {
		t.Errorf("plugin tự thêm sai: %+v", p)
	}
	reject(400, "POST", "/plugins?name=bad.smx", "khong phai plugin")
	reject(400, "POST", "/plugins?name=L4D_drop.smx", "FFPS") // trùng plugin có sẵn
	reject(400, "POST", "/plugins?name=a/b.smx", "FFPS")
	r.must("DELETE", base+"/plugins?path=my_plugin.smx", "")
	reject(502, "DELETE", "/plugins?path=admin-flatfile.smx", "")
	if len(list()) != 4 {
		t.Error("gỡ plugin sai")
	}

	vpk := "\x34\x12\xaa\x55" + strings.Repeat("x", 200_000) // lớn hơn giới hạn 64 KB của API thường
	r.must("POST", base+"/addons?name=B%E1%BA%A3n%20%C4%91%E1%BB%93%20(1).VPK", vpk)
	r.w.Lock()
	if r.w.Addons["Bản đồ (1).vpk"] != len(vpk) {
		t.Errorf("addon lên thiếu: %v", r.w.Addons)
	}
	r.w.Unlock()
	reject(400, "POST", "/addons?name=a.vpk", "khong phai vpk")
	// App phải đọc hết file sai rồi mới trả lời, nếu không trình duyệt chỉ báo đứt kết nối.
	big := strings.NewReader(strings.Repeat("x", 5<<20))
	req, _ := http.NewRequest("POST", r.srv.URL+base+"/addons?name=a.vpk", big)
	req.AddCookie(&http.Cookie{Name: "l4d2_launcher", Value: "bi-mat"})
	if resp, err := http.DefaultClient.Do(req); err != nil || resp.StatusCode != 400 || resp.Close || big.Len() != 0 {
		t.Errorf("file sai cỡ lớn: %v %v, còn %d byte chưa đọc", resp, err, big.Len())
	} else {
		resp.Body.Close()
	}
	reject(400, "POST", "/addons?name=..%2Fa.vpk", vpk)
	reject(400, "POST", "/addons?name=.a.vpk", vpk)

	r.must("POST", base+"/update", "")
	reject(409, "GET", "/plugins", "")
	r.wait("cập nhật xong", finished(store.Success))
	r.must("GET", base+"/plugins", "")
}

func TestPrefs(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	if js := r.must("GET", "/prefs.js", ""); !strings.Contains(js, `"lang":"vi","theme":"system"`) {
		t.Error(js)
	}
	r.must("POST", "/api/prefs", `{"lang":"en"}`)
	r.must("POST", "/api/prefs", `{"theme":"light"}`)
	if c, _ := r.call("POST", "/api/prefs", `{"lang":"</script>"}`); c != 400 {
		t.Error("nhận ngôn ngữ lạ")
	}
	if js := r.must("GET", "/prefs.js", ""); !strings.Contains(js, `"lang":"en","theme":"light"`) {
		t.Error(js)
	}
}
