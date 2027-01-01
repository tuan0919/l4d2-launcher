package app

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"l4d2-launcher/internal/store"
)

func TestSetIDs(t *testing.T) {
	was := "// ghi chú \"STEAM_1:0:9\"\n\"STEAM_0:1:1\" \"99:z\" // chủ\n\"STEAM_1:0:2\" \"5:b\"\n\"!1.2.3.4\" \"99:z\"\n"
	if got := lineIDs(was, reAdminLine); !slices.Equal(got, []string{"STEAM_1:1:1", "STEAM_1:0:2"}) {
		t.Error(got)
	}
	line := func(id string) string { return id }
	want := "// ghi chú \"STEAM_1:0:9\"\n\"STEAM_0:1:1\" \"99:z\" // chủ\n\"!1.2.3.4\" \"99:z\"\nSTEAM_1:0:3\n"
	if got := setIDs(was, reAdminLine, []string{"STEAM_1:1:1", "STEAM_1:0:3"}, line); got != want {
		t.Errorf("%q", got)
	}
	if got := setIDs("", reBanLine, []string{"STEAM_1:0:3"}, line); got != "STEAM_1:0:3\n" {
		t.Errorf("%q", got)
	}
}

func TestPeopleAndConsole(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.must("POST", "/api/deploys", newBody)
	r.wait("deploy xong", finished(store.Success))
	base := "/api/servers/" + r.state().Servers[0].ID
	file := func(name string) string { r.w.Lock(); defer r.w.Unlock(); return r.w.Game[name] }
	console := func() string {
		r.w.Lock()
		defer r.w.Unlock()
		out := strings.Join(r.w.Console, "|")
		r.w.Console = nil
		return out
	}
	r.w.Lock()
	r.w.Game[adminsPath] = "// SourceMod\n\"STEAM_1:1:1\" \"99:z\"\n\"STEAM_1:0:7\" \"10:bc\"\n"
	cfg := r.w.Game[serverCfg]
	r.w.Unlock()
	console()

	r.must("POST", base+"/people", `{"admins":"STEAM_0:0:7\n76561197960265731"}`)
	if got := file(adminsPath); got != "// SourceMod\n\"STEAM_1:1:1\" \"99:z\"\n\"STEAM_1:0:7\" \"10:bc\"\n" {
		t.Errorf("%q", got)
	}
	var ids []string
	r.a.st.View(func(s *store.State) { ids = s.Servers[0].AdminIDs })
	if len(ids) != 2 || ids[0] != "STEAM_1:0:7" {
		t.Error(ids)
	}
	if c := console(); c != "sm_reloadadmins" || file(serverCfg) != cfg {
		t.Error(c)
	}

	if s := r.must("POST", base+"/people", `{"bans":"STEAM_1:0:50, STEAM_1:0:51"}`); !strings.Contains(s, `"admins":["STEAM_1:1:1","STEAM_1:0:7"]`) || !strings.Contains(s, `"bans":["STEAM_1:0:50","STEAM_1:0:51"]`) {
		t.Error("lưu xong phải trả cả hai danh sách", s)
	}
	if file(bansPath) != "banid 0 STEAM_1:0:50\nbanid 0 STEAM_1:0:51\n" || !strings.HasSuffix(file(serverCfg), "\n"+execBans+"\n") {
		t.Errorf("%q %q", file(bansPath), file(serverCfg))
	}
	if c := console(); c != "exec banned_user.cfg|banid 0 STEAM_1:0:50 kick|banid 0 STEAM_1:0:51 kick" {
		t.Error(c)
	}
	r.must("POST", base+"/people", `{"bans":"STEAM_1:0:51"}`)
	if c := console(); c != "exec banned_user.cfg|removeid STEAM_1:0:50" || strings.Count(file(serverCfg), execBans) != 1 {
		t.Error(c)
	}
	if s := r.must("GET", base+"/people", ""); !strings.Contains(s, `"bans":["STEAM_1:0:51"]`) {
		t.Error(s)
	}
	was := file(bansPath)
	if c, _ := r.call("POST", base+"/people", `{"bans":"STEAM_1:0:51 tuan"}`); c != 400 || file(bansPath) != was {
		t.Error("nhận SteamID sai", c)
	}

	var v struct{ Text string }
	json.Unmarshal([]byte(r.must("POST", base+"/console", `{"cmd":" status "}`)), &v)
	if !strings.HasPrefix(v.Text, "hostname:") || !strings.HasSuffix(v.Text, "#end") {
		t.Errorf("%q", v.Text)
	}
	for _, cmd := range []string{``, `@9`, `a\nb`, strings.Repeat("a", 501)} {
		if c, _ := r.call("POST", base+"/console", `{"cmd":"`+cmd+`"}`); c != 400 {
			t.Errorf("nhận lệnh %.20q", cmd)
		}
	}
}

func TestBrowseWorkshop(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.must("POST", "/api/deploys", newBody)
	r.wait("deploy xong", finished(store.Success))
	base := "/api/servers/" + r.state().Servers[0].ID
	get := func(query string) (v struct {
		Items []workshopItem
		Page  int
		More  bool
	}) {
		t.Helper()
		if err := json.Unmarshal([]byte(r.must("GET", base+"/workshop"+query, "")), &v); err != nil {
			t.Fatal(err)
		}
		return
	}
	v := get("?sort=top&page=2&tag=Weapons")
	if len(v.Items) != 30 || v.Items[0].ID != "1234700" || v.Page != 2 || !v.More {
		t.Errorf("%+v", v)
	}
	if it := v.Items[0]; it.About != "Mô tả addon 1234700" || it.Subs != 12345 || it.Preview == "" || len(it.Tags) != 1 {
		t.Errorf("%+v", it)
	}
	if v := get("?q=rifle&sort=match"); len(v.Items) != 4 || v.More {
		t.Errorf("%+v", v)
	}
	if v := get("?q=https%3A%2F%2Fsteamcommunity.com%2Fsharedfiles%2Ffiledetails%2F%3Fid%3D1234509"); len(v.Items) != 1 || v.Items[0].ID != "1234509" {
		t.Errorf("%+v", v)
	}
	r.must("POST", "/api/workshop/1234509/open", "")
	if r.opened != "https://steamcommunity.com/sharedfiles/filedetails/?id=1234509" {
		t.Error(r.opened)
	}
	if c, _ := r.call("POST", "/api/workshop/12a/open", ""); c != 400 {
		t.Error("mở ID sai")
	}

	// Bản trên Workshop mới hơn file trên máy chủ thì báo, tải lại xong thì hết.
	r.w.Lock()
	r.w.Addons["workshop_1234501.vpk"], r.w.AddonTimes["workshop_1234501.vpk"] = 5, 1700000000
	r.w.Addons["tu_chep.vpk"], r.w.AddonTimes["tu_chep.vpk"] = 5, 1700000000
	r.w.Unlock()
	outdated := func() (names []string) {
		var v struct{ Addons []Addon }
		json.Unmarshal([]byte(r.must("GET", base+"/addons", "")), &v)
		for _, a := range v.Addons {
			if a.Outdated {
				names = append(names, a.Name)
			}
		}
		return
	}
	if got := outdated(); !slices.Equal(got, []string{"workshop_1234501.vpk"}) {
		t.Error(got)
	}
	r.must("POST", base+"/workshop", `{"urls":["1234501"]}`)
	if got := outdated(); got != nil {
		t.Error(got)
	}
}
