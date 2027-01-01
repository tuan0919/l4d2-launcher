// mock chạy giao diện thật với CloudFly và VPS giả lập. Không tốn tiền.
//
//	go run ./cmd/mock -data C:\duong\dan\tam
package main

import (
	"flag"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"time"

	"l4d2-launcher/internal/app"
	"l4d2-launcher/internal/fake"
)

func main() {
	dir := flag.String("data", "", "thư mục dữ liệu tạm")
	addr := flag.String("addr", "127.0.0.1:8787", "địa chỉ giao diện")
	step := flag.Duration("step", time.Second, "nhịp giả lập")
	fail := flag.String("fail", "", "bước sẽ lỗi một lần, vd game")
	totp := flag.Bool("totp", false, "xoá máy cần mã 123456")
	game := flag.String("game", "", "thư mục l4d2-sourcemod để lấy plugin và cấu hình thật")
	full := flag.Bool("full", false, "ổ lưu trữ đã có sẵn bản game")
	other := flag.Bool("other", false, "tài khoản đã có server tạo từ máy tính khác")
	pay := flag.Duration("pay", 12*time.Second, "hoá đơn nạp tiền tự được trả sau chừng này")
	next := flag.String("update", "", "giả vờ đã có bản mới này, vd 1.1.0")
	monitor := flag.String("monitor", "", "none: server chưa có bộ đo, asleep: game đang nghỉ vì không có ai")
	push := flag.Duration("push", 0, "sau chừng này GitHub có commit plugin và FastDL mới")
	flag.Parse()
	if *dir == "" {
		*dir, _ = os.MkdirTemp("", "l4d2-mock")
	}
	w := fake.New()
	w.StepTime, w.FailStep, w.NeedTOTP = *step, *fail, *totp
	w.PayAfter = *pay
	w.NoMetrics, w.Asleep = *monitor == "none", *monitor == "asleep"
	w.Volumes = []*fake.Volume{{ID: "48217a0d-0000-4d1f-9000-000000000001", Name: "volume_1", Region: "THU-02", Game: *full}}
	if *other {
		w.Machines = []*fake.Machine{{ID: "may-cu", Name: "l4d2-0a1b2c3d", Status: "ACTIVE", Region: "THU-02", Born: time.Now().Add(-26 * time.Hour)}}
	}
	if *game != "" {
		w.Plugins = map[string]*fake.Plugin{}
		filepath.WalkDir(*game, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			rel, _ := filepath.Rel(*game, p)
			rel = filepath.ToSlash(rel)
			if q, ok := strings.CutPrefix(rel, "addons/sourcemod/plugins/"); ok {
				if i, _ := d.Info(); strings.HasSuffix(q, ".smx") && !strings.HasPrefix(q, "disabled") {
					w.Plugins[q] = &fake.Plugin{Size: int(i.Size()), On: true}
				}
			} else if strings.HasSuffix(rel, ".cfg") && (strings.HasPrefix(rel, "cfg/") || strings.HasPrefix(rel, "addons/sourcemod/data/")) {
				b, _ := os.ReadFile(p)
				w.Game[rel] = string(b)
			}
			return nil
		})
	}
	if *push > 0 {
		time.AfterFunc(*push, func() {
			w.Push("plugins", "Sửa lỗi Tank đứng yên")
			w.Push("plugins", "Thêm plugin <b>thử</b>")
			w.Push("fastdl", "Thêm âm thanh điệu nhảy mới")
		})
	}
	repo := ""
	if *next != "" {
		l := fmt.Sprintf(`[{"version":%q,"date":"2027-02-01","important":%v,"vi":["Thay đổi thử một.","Thay đổi thử hai."],"en":["Test change one.","Test change two."]}]`, *next, strings.HasSuffix(*next, ".0"))
		repo = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, l) })).URL
	}
	a, err := app.New(app.Options{UpdateRepo: repo, ContentAPI: w.GitHub.URL, ContentTick: 5 * time.Second, Dir: *dir, APIBase: w.API.URL, SteamAPI: w.Steam.URL, WorkshopURL: w.Steam.URL, QRBase: w.QR.URL, SSHPort: w.SSHPort, GamePort: w.GamePort, Poll: time.Second,
		OpenURL: func(u string) error { fmt.Println("MỞ", u); return nil }})
	if err != nil {
		panic(err)
	}
	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		panic(err)
	}
	fmt.Printf("http://%s/?k=thu\nAPI key giả: %s\n", ln.Addr(), fake.Token)
	panic(http.Serve(ln, a.Handler(ln.Addr().String(), "thu")))
}
