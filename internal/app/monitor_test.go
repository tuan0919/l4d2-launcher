package app

import (
	"strings"
	"testing"

	"l4d2-launcher/internal/store"
)

func TestParseProm(t *testing.T) {
	got := parseProm("# HELP x\nnode_load1 0.5\nram 2.1e+09 1700000\n" +
		`p{id="2",name="a \"b\" \\ {c} , d=\"1\""} 41` + "\nhỏng{x=\"1 2\nbad NaN\nkhông_có_số\n")
	if len(got) != 3 || got[1].value != 2.1e9 || got[2].value != 41 || got[2].labels["id"] != "2" || got[2].labels["name"] != `a "b" \ {c} , d="1"` {
		t.Fatalf("%+v", got)
	}
}

func TestReadHistory(t *testing.T) {
	got := readHistory("1700000000 385 500 -1 10 20 998 21 3 912\nhỏng\n")
	if len(got) != 1 || *got[0][1] != 38.5 || got[0][3] != nil || *got[0][6] != 99.8 || *got[0][7] != 21 {
		t.Fatalf("%v", got)
	}
}

func TestMonitor(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.must("POST", "/api/deploys", newBody)
	r.wait("deploy xong", finished(store.Success))
	base := "/api/servers/" + r.state().Servers[0].ID
	has := func(text string, parts ...string) {
		t.Helper()
		for _, p := range parts {
			if !strings.Contains(text, p) {
				t.Errorf("thiếu %q:\n%s", p, text)
			}
		}
	}
	set := func(f func()) { r.w.Lock(); defer r.w.Unlock(); f() }
	for _, f := range []string{"metrics.sh", "launcher_metrics.smx"} {
		if r.w.Files[f] == "" {
			t.Errorf("bộ cài thiếu %s", f)
		}
	}

	has(r.must("GET", base+"/history?range=6h", ""), `"step":120`, `null`)
	set(func() { r.w.NoMetrics, r.w.NoApt = true, true })
	has(r.must("GET", base+"/live", ""), `"setup":false`)
	if code, out := r.call("POST", base+"/metrics", ""); code == 200 || !strings.Contains(out, "chưa cài được bộ đo") {
		t.Errorf("cài hỏng mà trả %d %s", code, out)
	}
	set(func() { r.w.NoApt = false })
	r.must("POST", base+"/metrics", "")

	out := r.must("GET", base+"/live", "")
	has(out, `"setup":true`, `"map":"c2m1_highway"`, `"players":3`, `"disk_total":42000000000`, `"witch":1`, `"name":"Coach \"B\""`, `"age":2.5`, `"answer":false`)
	if strings.Index(out, "Ellis") > strings.Index(out, "Rochelle") || strings.Index(out, "Rochelle") > strings.Index(out, `"Tank"`) {
		t.Errorf("sai thứ tự người chơi: %s", out)
	}
	set(func() { r.w.Asleep = true })
	has(r.must("GET", base+"/live", ""), `"answer":true`, `"live":0`, `"players":0`)

	has(out, `"at":1`)
	has(r.must("GET", base+"/history?range=live", ""), `"seconds":300`, `"step":15`)
	has(r.must("GET", base+"/log?kind=console", ""), "dòng log mẫu")
	for _, p := range []string{"/history?range=1", "/log?kind=../etc/passwd"} {
		if code, _ := r.call("GET", base+p, ""); code != 400 {
			t.Errorf("%s: mã %d", p, code)
		}
	}
}
