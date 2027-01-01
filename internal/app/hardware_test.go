package app

import (
	"encoding/json"
	"strings"
	"testing"

	"l4d2-launcher/internal/store"
)

func TestCustomHardware(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	var p Plan
	json.Unmarshal([]byte(r.must("GET", "/api/price?group=2&vcpus=3&ram=6&disk=80&region=THU-01&image=Ubuntu-22.04_64bit", "")), &p)
	if p.ID != customPlan || p.Price != 160*3+70*6+3.25*80 {
		t.Fatalf("giá cấu hình tự chọn: %+v", p)
	}
	body := strings.Replace(newBody, `"plan":"eco"`, `"plan":"custom","group":2,"vcpus":3,"ram":6,"disk":80`, 1)
	if code, out := r.call("POST", "/api/deploys", body); code != 409 { // newBody ghi giá 500 của gói eco
		t.Fatalf("giá lệch mà vẫn tạo: %d %s", code, out)
	}
	r.must("POST", "/api/deploys", strings.Replace(body, `"price":500`, `"price":1160`, 1))
	s := r.wait("deploy xong", finished(store.Success))
	if r.w.Spec != "2/3/6/80" || s.Servers[0].Spec != "3 vCPU · 6 GB RAM · 80 GB" || s.Burn != 1160 {
		t.Fatalf("máy tạo ra sai cấu hình: %s %+v", r.w.Spec, s.Servers[0])
	}
}

func TestCustomHardwareLimits(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	for _, spec := range []string{
		`"group":0,"vcpus":2,"ram":4,"disk":40`, `"group":1,"vcpus":0,"ram":4,"disk":40`, `"group":1,"vcpus":25,"ram":4,"disk":40`,
		`"group":1,"vcpus":2,"ram":1,"disk":40`, `"group":1,"vcpus":2,"ram":65,"disk":40`, `"group":1,"vcpus":2,"ram":4,"disk":20`,
		`"group":1,"vcpus":2,"ram":4,"disk":50`, `"group":2,"vcpus":2,"ram":4,"disk":1020`,
	} {
		body := strings.Replace(newBody, `"plan":"eco"`, `"plan":"custom",`+spec, 1)
		if code, out := r.call("POST", "/api/deploys", body); code != 400 {
			t.Errorf("%s: %d %s", spec, code, out)
		}
	}
	if r.w.Creates != 0 {
		t.Fatal("đã tạo máy dù bị từ chối")
	}
}
