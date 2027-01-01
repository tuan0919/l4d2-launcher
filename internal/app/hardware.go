package app

import (
	"net/http"
	"strconv"
)

// Cấu hình tự chọn: người dùng kéo CPU, RAM, ổ đĩa thay vì lấy gói có sẵn.

const customPlan = "custom"

// hardware là khoảng cho phép của một dòng máy. Mức cao nhất lấy theo bảng giá cloudfly.vn/pricing.
// Mức thấp nhất là để chạy được game: bộ cài cần 22 GB trống nên ổ 20 GB không đủ.
type hardware struct {
	Group int    `json:"group"`
	Title string `json:"title"`
	VCPUs [2]int `json:"vcpus"`
	RAM   [2]int `json:"ram"`
	Disk  [2]int `json:"disk"`
}

const diskStep = 20

var hardwares = []hardware{
	{Group: 1, Title: "Standard, ổ SSD", VCPUs: [2]int{1, 24}, RAM: [2]int{2, 64}, Disk: [2]int{40, 1200}},
	{Group: 2, Title: "Premium, ổ NVMe", VCPUs: [2]int{1, 32}, RAM: [2]int{2, 96}, Disk: [2]int{40, 1000}},
}

// customised dựng gói máy từ số người dùng chọn, từ chối số ngoài khoảng cho phép.
func customised(group, vcpus, ram, disk int) (Plan, error) {
	for _, h := range hardwares {
		if h.Group != group {
			continue
		}
		in := func(n int, lim [2]int) bool { return n >= lim[0] && n <= lim[1] }
		switch {
		case !in(vcpus, h.VCPUs):
			return Plan{}, bad("Số vCPU phải từ %d tới %d.", h.VCPUs[0], h.VCPUs[1])
		case !in(ram, h.RAM):
			return Plan{}, bad("RAM phải từ %d tới %d GB.", h.RAM[0], h.RAM[1])
		case !in(disk, h.Disk) || disk%diskStep != 0:
			return Plan{}, bad("Ổ đĩa phải từ %d tới %d GB, mỗi nấc %d GB.", h.Disk[0], h.Disk[1], diskStep)
		}
		return Plan{ID: customPlan, Group: group, VCPUs: vcpus, RAM: ram, Disk: disk}, nil
	}
	return Plan{}, bad("Hãy chọn dòng máy.")
}

// customPrice chỉ hỏi giá để hiện lên lúc đang kéo; lúc tạo máy createDeploy hỏi lại từ đầu.
func (a *App) customPrice(r *http.Request) (any, error) {
	q := r.URL.Query()
	num := func(k string) int { n, _ := strconv.Atoi(q.Get(k)); return n }
	p, err := customised(num("group"), num("vcpus"), num("ram"), num("disk"))
	if err != nil {
		return nil, err
	}
	p.Region, p.Image = q.Get("region"), q.Get("image")
	if p.Region == "" || p.Image == "" {
		return nil, bad("Hãy chọn nơi đặt máy.")
	}
	if p.Price, err = a.api().Price(r.Context(), p.spec()); err != nil {
		return nil, err
	}
	return p, nil
}
