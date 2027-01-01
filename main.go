// L4D2 Launcher: app Windows giúp tự dựng server Left 4 Dead 2 trên CloudFly.
package main

import (
	"crypto/rand"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"sync/atomic"
	"time"
	"unsafe"

	webview2 "github.com/jchv/go-webview2"
	"golang.org/x/sys/windows"

	"l4d2-launcher/internal/app"
)

const title = "L4D2 Launcher"

func main() {
	dir := flag.String("data", "", "thư mục dữ liệu (mặc định %APPDATA%\\L4D2Launcher)")
	apiBase := flag.String("api", "", "địa chỉ API CloudFly khác (dùng để thử nghiệm)")
	addr := flag.String("addr", "127.0.0.1:0", "địa chỉ giao diện cục bộ")
	noWindow := flag.Bool("no-window", false, "không mở cửa sổ, chỉ in địa chỉ (dùng để thử nghiệm)")
	flag.Parse()

	if *dir == "" {
		base, err := os.UserConfigDir()
		if err != nil {
			fatal(err)
		}
		*dir = filepath.Join(base, "L4D2Launcher")
	}
	// Hai app cùng theo dõi một deploy sẽ giẫm chân nhau.
	if !*noWindow {
		name, _ := windows.UTF16PtrFromString("Local\\L4D2Launcher")
		if _, err := windows.CreateMutex(nil, false, name); err == windows.ERROR_ALREADY_EXISTS {
			message("App đang mở sẵn rồi. Hãy tìm cửa sổ L4D2 Launcher trên thanh tác vụ.")
			return
		}
	}
	a, err := app.New(app.Options{Dir: *dir, APIBase: *apiBase, OpenURL: openURL, OnTheme: titleBar, UpdateRepo: app.UpdateRepo, ContentAPI: app.ContentAPI})
	if err != nil {
		fatal(err)
	}
	defer a.Close()

	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		fatal(err)
	}
	host, secret := ln.Addr().String(), rand.Text()
	srv := &http.Server{Handler: a.Handler(host, secret), ReadHeaderTimeout: 10 * time.Second}
	go srv.Serve(ln)
	defer srv.Close()
	url := "http://" + host + "/?k=" + secret

	if *noWindow {
		fmt.Println(url)
		c := make(chan os.Signal, 1)
		signal.Notify(c, os.Interrupt)
		<-c
		return
	}
	window(url, *dir, a.Prefs().Dark)
}

var hwnd atomic.Uintptr

// titleBar cho thanh tiêu đề Windows cùng màu sáng/tối với giao diện.
func titleBar(dark bool) {
	h := hwnd.Load()
	if h == 0 {
		return
	}
	var v int32
	if dark {
		v = 1
	}
	const useImmersiveDarkMode = 20 // máy Windows cũ không hiểu thì bỏ qua
	windows.DwmSetWindowAttribute(windows.HWND(h), useImmersiveDarkMode, unsafe.Pointer(&v), uint32(unsafe.Sizeof(v)))
}

// window mở cửa sổ app và chỉ trả về khi người dùng đóng nó.
func window(url, dir string, dark bool) {
	// App khai báo nhận biết DPI hệ thống nên phải tự nhân kích thước theo tỉ lệ màn hình.
	dpi, _, _ := windows.NewLazySystemDLL("user32.dll").NewProc("GetDpiForSystem").Call()
	px := func(n int) int { return n * int(max(dpi, 96)) / 96 }
	w := webview2.NewWithOptions(webview2.WebViewOptions{
		DataPath:  filepath.Join(dir, "webview"),
		AutoFocus: true,
		WindowOptions: webview2.WindowOptions{
			Title: title, Width: uint(px(1120)), Height: uint(px(780)), IconId: 1, Center: true,
		},
	})
	if w != nil {
		defer w.Destroy()
		hwnd.Store(uintptr(w.Window()))
		titleBar(dark)
		w.SetSize(px(860), px(600), webview2.HintMin)
		w.Navigate(url)
		w.Run()
		return
	}
	// Máy thiếu WebView2: dùng Edge ở chế độ app, hồ sơ riêng để biết lúc nào cửa sổ đóng.
	for _, env := range []string{"ProgramFiles(x86)", "ProgramFiles"} {
		edge := filepath.Join(os.Getenv(env), "Microsoft", "Edge", "Application", "msedge.exe")
		if _, err := os.Stat(edge); err == nil {
			if exec.Command(edge, "--app="+url, "--user-data-dir="+filepath.Join(dir, "edge"), "--no-first-run").Run() == nil {
				return
			}
		}
	}
	if err := openURL(url); err != nil {
		fatal(err)
	}
	message("Giao diện đã mở trong trình duyệt.\n\nBấm OK khi bạn muốn tắt app.")
}

func openURL(u string) error {
	verb, _ := windows.UTF16PtrFromString("open")
	target, err := windows.UTF16PtrFromString(u)
	if err != nil {
		return err
	}
	if err := windows.ShellExecute(0, verb, target, nil, nil, windows.SW_SHOWNORMAL); err != nil {
		return fmt.Errorf("Windows không mở được liên kết: %w", err)
	}
	return nil
}

func message(s string) {
	t, _ := windows.UTF16PtrFromString(title)
	m, _ := windows.UTF16PtrFromString(s)
	windows.MessageBox(0, m, t, windows.MB_OK|windows.MB_ICONINFORMATION|windows.MB_SETFOREGROUND)
}

func fatal(err error) {
	message("Không khởi động được app:\n\n" + err.Error())
	os.Exit(1)
}
