// Package store giữ trạng thái app trong một file JSON; trường bí mật được mã hoá
// bằng DPAPI nên chỉ đúng tài khoản Windows này đọc được.
package store

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Secret là chuỗi được mã hoá DPAPI khi ghi ra đĩa.
type Secret string

func (s Secret) MarshalJSON() ([]byte, error) {
	if s == "" {
		return []byte(`""`), nil
	}
	enc, err := dpapi([]byte(s), true)
	if err != nil {
		return nil, err
	}
	return json.Marshal(base64.StdEncoding.EncodeToString(enc))
}

func (s *Secret) UnmarshalJSON(b []byte) error {
	var t string
	if err := json.Unmarshal(b, &t); err != nil || t == "" {
		*s = ""
		return err
	}
	raw, err := base64.StdEncoding.DecodeString(t)
	if err != nil {
		return err
	}
	dec, err := dpapi(raw, false)
	if err != nil {
		return fmt.Errorf("không giải mã được dữ liệu (file này thuộc tài khoản Windows khác?): %w", err)
	}
	*s = Secret(dec)
	return nil
}

func dpapi(in []byte, protect bool) ([]byte, error) {
	src := windows.DataBlob{Size: uint32(len(in)), Data: &in[0]}
	var dst windows.DataBlob
	var err error
	if protect {
		err = windows.CryptProtectData(&src, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &dst)
	} else {
		err = windows.CryptUnprotectData(&src, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &dst)
	}
	if err != nil {
		return nil, err
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(dst.Data)))
	return append([]byte(nil), unsafe.Slice(dst.Data, dst.Size)...), nil
}

type Server struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`          // tên hiển thị trong game
	InstanceName string    `json:"instance_name"` // tên máy trên CloudFly
	InstanceID   string    `json:"instance_id"`
	IP           string    `json:"ip"`
	Region       string    `json:"region"`
	RegionName   string    `json:"region_name"`
	Image        string    `json:"image"`
	PlanID       string    `json:"plan_id"`
	FlavorGroup  int       `json:"flavor_group"`
	VCPUs        int       `json:"vcpus"`
	RAM          int       `json:"ram"`
	Disk         int       `json:"disk"`
	PricePerHour float64   `json:"price_per_hour"`
	CreatedAt    time.Time `json:"created_at"` // lúc CloudFly bắt đầu tính tiền
	SSHKeyID     int       `json:"ssh_key_id"`
	SSHUser      string    `json:"ssh_user"`
	HostKey      string    `json:"host_key"`
	PrivateKey   Secret    `json:"private_key"`
	GamePass     Secret    `json:"game_pass"`
	AdminIDs     []string  `json:"admin_ids"`
	// CreateSent: đã gửi lệnh tạo máy. Khi true tuyệt đối không gửi lại, kẻo mất tiền hai máy.
	CreateSent bool   `json:"create_sent"`
	Ready      bool   `json:"ready"`
	Status     string `json:"status"` // trạng thái CloudFly gần nhất
}

const (
	Running = "running"
	Success = "success"
	Failed  = "failed"
	Stopped = "cancelled"
)

// Deploy là một dòng lịch sử; giữ lại cả khi server đã xoá.
type Deploy struct {
	ID           string     `json:"id"`
	ServerID     string     `json:"server_id"`
	ServerName   string     `json:"server_name"`
	Kind         string     `json:"kind"` // install | update | plugins | fastdl | content (cả hai) | adopt (nhận server tạo từ máy tính khác)
	Status       string     `json:"status"`
	Step         string     `json:"step"`
	DiskID       string     `json:"disk_id"`   // ổ lưu trữ app đã gắn cho lần deploy này
	FromDisk     bool       `json:"from_disk"` // game được chép từ ổ lưu trữ
	RunID        string     `json:"run_id"`    // lần chạy bộ cài trên VPS mà deploy này theo dõi
	Message      string     `json:"message"`
	Warning      string     `json:"warning"`
	IP           string     `json:"ip"`
	Spec         string     `json:"spec"`
	RegionName   string     `json:"region_name"`
	PricePerHour float64    `json:"price_per_hour"`
	StartedAt    time.Time  `json:"started_at"`
	EndedAt      *time.Time `json:"ended_at"`
	// Vòng đời máy, để ước tính tiền: tính từ BilledFrom tới MachineGoneAt (hoặc hiện tại).
	BilledFrom    *time.Time `json:"billed_from"`
	MachineGoneAt *time.Time `json:"machine_gone_at"`
}

type State struct {
	Token    Secret    `json:"token"`
	ClientID string    `json:"client_id"`
	Servers  []*Server `json:"servers"`
	Deploys  []*Deploy `json:"deploys"`
	Prefs    Prefs     `json:"prefs"`
	// Disks: điều bộ cài thấy trên từng ổ lưu trữ ở lần gắn gần nhất. Khoá là ID ổ.
	Disks map[string]Disk `json:"disks"`
}

// Disk là tình trạng bản game trên một ổ lưu trữ.
type Disk struct {
	Build   string    `json:"build"`    // số bản game của Valve; rỗng = chưa có bản dùng được
	SavedAt string    `json:"saved_at"` // lúc chép bản này vào ổ
	GameGB  float64   `json:"game_gb"`  // bản game đã nén chiếm bao nhiêu
	UsedGB  float64   `json:"used_gb"`
	TotalGB float64   `json:"total_gb"`
	Foreign bool      `json:"foreign"` // ổ có dữ liệu khác, app không đụng tới
	Error   string    `json:"error"`
	SeenAt  time.Time `json:"seen_at"`
}

// Prefs là lựa chọn giao diện. Dark là màu thật đang hiện (theme "system" thì tuỳ Windows).
type Prefs struct {
	Lang  string `json:"lang"`
	Theme string `json:"theme"`
	Dark  bool   `json:"dark"`
	Seen  string `json:"seen"` // bản gần nhất mà người dùng đã xem nhật ký cập nhật
	// ManualContent: không tự cập nhật plugin, FastDL lên server.
	ManualContent bool `json:"manual_content"`
}

type Store struct {
	mu   sync.Mutex
	path string
	s    State
}

func Open(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	st := &Store{path: filepath.Join(dir, "state.json")}
	b, err := os.ReadFile(st.path)
	if errors.Is(err, os.ErrNotExist) {
		return st, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(b, &st.s); err != nil {
		return nil, fmt.Errorf("đọc %s: %w", st.path, err)
	}
	return st, nil
}

// View cho đọc trạng thái; không giữ con trỏ ra ngoài hàm.
func (st *Store) View(f func(*State)) {
	st.mu.Lock()
	defer st.mu.Unlock()
	f(&st.s)
}

// Update sửa trạng thái rồi ghi đĩa ngay (ghi file tạm + rename).
func (st *Store) Update(f func(*State)) error {
	st.mu.Lock()
	defer st.mu.Unlock()
	f(&st.s)
	b, err := json.MarshalIndent(&st.s, "", "  ")
	if err != nil {
		return err
	}
	tmp := st.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, st.path)
}

func (s *State) Server(id string) *Server {
	for _, x := range s.Servers {
		if x.ID == id {
			return x
		}
	}
	return nil
}

func (s *State) Deploy(id string) *Deploy {
	for _, x := range s.Deploys {
		if x.ID == id {
			return x
		}
	}
	return nil
}
