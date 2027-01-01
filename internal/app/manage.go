package app

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"l4d2-launcher/internal/remote"
	"l4d2-launcher/internal/store"
)

// ---- Chọn giao diện: ngôn ngữ, sáng/tối ----

// prefsJS nạp trước khi trang vẽ, để không nháy sai màu hoặc sai ngôn ngữ.
func (a *App) prefsJS(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	b, _ := json.Marshal(a.Prefs())
	fmt.Fprintf(w, "window.PREFS = %s;\n", b)
}

func (a *App) Prefs() (p store.Prefs) {
	a.st.View(func(s *store.State) { p = s.Prefs })
	if p.Lang == "" {
		p.Lang = "vi"
	}
	if p.Theme == "" {
		p.Theme = "system"
	}
	return
}

func (a *App) setPrefs(r *http.Request) (any, error) {
	p := a.Prefs()
	if err := decode(r, &p); err != nil {
		return nil, err
	}
	if !slices.Contains([]string{"vi", "en"}, p.Lang) || !slices.Contains([]string{"system", "dark", "light"}, p.Theme) || p.Seen != "" && !reVersion.MatchString(p.Seen) {
		return nil, bad("Dữ liệu gửi lên không hợp lệ.")
	}
	if a.opt.OnTheme != nil {
		a.opt.OnTheme(p.Dark)
	}
	return nil, a.st.Update(func(s *store.State) { s.Prefs = p })
}

// ---- Plugin ----

//go:embed payload/keep.sh
var keepSH string

type Plugin struct {
	Path   string `json:"path"` // tính từ thư mục plugins, ví dụ qol/l4d_drop.smx
	Size   int64  `json:"size"`
	On     bool   `json:"on"`
	Own    bool   `json:"own"`    // người dùng tự thêm
	Locked bool   `json:"locked"` // plugin khác phụ thuộc vào nó, không cho tắt
}

// Tên plugin được nhét vào lệnh console của game nên chỉ cho ký tự vô hại.
var rePlugin = regexp.MustCompile(`^([A-Za-z0-9_\-]+/)*[A-Za-z0-9_\-\[\]]([A-Za-z0-9_\-\[\]. ]*[A-Za-z0-9_\-\[\]])?\.smx$`)

func lockedPlugin(p string) bool {
	return strings.HasPrefix(p, "api/") || p == "admin-flatfile.smx" || p == "launcher_metrics.smx"
}

// keep chạy một hàm của keep.sh trên máy chủ.
func (a *App) keep(ctx context.Context, sv store.Server, call string, in io.Reader) ([]byte, error) {
	return a.sh(ctx, sv, "KEEP="+remote.Quote(a.opt.RemoteDir+"/keep")+"\n"+keepSH, call, in)
}

func (a *App) listPlugins(r *http.Request) (any, error) {
	sv, err := a.readyServer(r)
	if err != nil {
		return nil, err
	}
	out, err := a.keep(r.Context(), sv, "plugin_list", nil)
	if err != nil {
		return nil, err
	}
	seen := map[string]*Plugin{}
	var own []string
	for _, line := range strings.Split(string(out), "\n") {
		f := strings.SplitN(strings.TrimRight(line, "\r"), "\t", 3)
		if len(f) != 3 {
			continue
		}
		if f[0] == "own" {
			own = append(own, f[2])
			continue
		}
		size, _ := strconv.ParseInt(f[1], 10, 64)
		if p := seen[f[2]]; p == nil || f[0] == "on" { // có cả hai nơi: bản đang chạy là bản thật
			seen[f[2]] = &Plugin{Path: f[2], Size: size, On: f[0] == "on", Locked: lockedPlugin(f[2])}
		}
	}
	for _, p := range own {
		if seen[p] != nil {
			seen[p].Own = true
		}
	}
	list := make([]*Plugin, 0, len(seen))
	for _, p := range seen {
		list = append(list, p)
	}
	slices.SortFunc(list, func(x, y *Plugin) int { return strings.Compare(strings.ToLower(x.Path), strings.ToLower(y.Path)) })
	return map[string]any{"plugins": list}, nil
}

func (a *App) switchPlugin(r *http.Request) (any, error) {
	sv, err := a.readyServer(r)
	if err != nil {
		return nil, err
	}
	var in struct {
		Path string `json:"path"`
		On   bool   `json:"on"`
	}
	if err := decode(r, &in); err != nil {
		return nil, err
	}
	if !rePlugin.MatchString(in.Path) {
		return nil, bad("Tên file plugin có ký tự không dùng được.")
	}
	if !in.On && lockedPlugin(in.Path) {
		return nil, bad("Plugin này là thư viện nền, tắt đi sẽ làm hỏng các plugin khác.")
	}
	call := "plugin_off "
	if in.On {
		call = "plugin_on "
	}
	_, err = a.keep(r.Context(), sv, call+remote.Quote(in.Path), nil)
	return nil, err
}

func (a *App) removePlugin(r *http.Request) (any, error) {
	sv, err := a.readyServer(r)
	if err != nil {
		return nil, err
	}
	p := r.URL.Query().Get("path")
	if !rePlugin.MatchString(p) || strings.Contains(p, "/") {
		return nil, bad("Tên file plugin có ký tự không dùng được.")
	}
	_, err = a.keep(r.Context(), sv, "plugin_remove "+remote.Quote(p), nil)
	return nil, err
}

const maxPlugin = 16 << 20

func (a *App) addPlugin(r *http.Request) (any, error) {
	sv, err := a.readyServer(r)
	if err != nil {
		return nil, err
	}
	name := r.URL.Query().Get("name")
	if !strings.HasSuffix(name, ".smx") {
		return nil, bad("Chỉ nhận file plugin đã biên dịch (.smx).")
	}
	if !rePlugin.MatchString(name) || strings.Contains(name, "/") {
		return nil, bad("Tên file plugin có ký tự không dùng được.")
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, maxPlugin+1))
	if err != nil {
		return nil, err
	}
	if len(body) > maxPlugin {
		return nil, bad("File quá lớn.")
	}
	if !bytes.HasPrefix(body, []byte("FFPS")) {
		return nil, bad("File này không phải plugin SourceMod (.smx).")
	}
	v, err := a.listPlugins(r)
	if err != nil {
		return nil, err
	}
	for _, p := range v.(map[string]any)["plugins"].([]*Plugin) {
		if !p.Own && strings.EqualFold(path.Base(p.Path), name) {
			return nil, bad("Bộ plugin có sẵn đã có %s.", name)
		}
	}
	_, err = a.keep(r.Context(), sv, "plugin_add "+remote.Quote(name), bytes.NewReader(body))
	return nil, err
}

// ---- Addon ----

var reAddon = regexp.MustCompile(`^[\p{L}\p{N}_\-\[\]()+,& ][\p{L}\p{N}_\-\[\]()+,& .]*\.vpk$`)

// reAnyAddon: xoá được cả file đặt tên lạ có sẵn trên máy chủ, miễn là nằm ngay trong thư mục addons.
var reAnyAddon = regexp.MustCompile(`(?i)^[^/\\\x00-\x1f.][^/\\\x00-\x1f]*\.vpk$`)

// addAddon đẩy thẳng file .vpk qua SSH: file cả GB vẫn chạy.
func (a *App) addAddon(r *http.Request) (_ any, err error) {
	// Trả lời khi file chưa gửi hết thì trình duyệt chỉ thấy đứt kết nối, mất câu báo lỗi.
	defer func() {
		if err != nil {
			io.Copy(io.Discard, r.Body)
		}
	}()
	sv, err := a.readyServer(r)
	if err != nil {
		return nil, err
	}
	name := r.URL.Query().Get("name")
	if !strings.HasSuffix(strings.ToLower(name), ".vpk") {
		return nil, bad("Chỉ nhận file .vpk.")
	}
	name = name[:len(name)-4] + ".vpk"
	if !reAddon.MatchString(name) {
		return nil, bad("Tên file có ký tự lạ. Hãy đổi tên file rồi thử lại.")
	}
	head := make([]byte, 4)
	if _, err := io.ReadFull(r.Body, head); err != nil || !bytes.Equal(head, []byte{0x34, 0x12, 0xaa, 0x55}) {
		return nil, bad("File này không phải addon Left 4 Dead 2 (.vpk).")
	}
	c, err := a.serverConn(r.Context(), sv.ID)
	if err != nil {
		return nil, err
	}
	defer c.Close()
	// Đứt giữa chừng thì stdin kết thúc sớm: so kích thước để không để lại file cụt.
	_, err = c.Run(r.Context(), fmt.Sprintf(`cd /root/l4d2-server/left4dead2/addons || exit 1
n=%s; size=%d; tmp=.launcher-upload.$$
trap 'rm -f "$tmp"' EXIT
free=$(df -PB1 . | awk 'NR==2{print $4}')
[ "$free" -gt "$((size + 1073741824))" ] || { echo "Ổ đĩa trên máy chủ không đủ chỗ." >&2; exit 1; }
cat > "$tmp" && [ "$(stat -c%%s "$tmp")" = "$size" ] || { echo "Tải lên bị đứt giữa chừng, hãy thử lại." >&2; exit 1; }
chmod 644 "$tmp" && mv -f "$tmp" "$n"
screen -S l4d2 -p 0 -X stuff 'update_addon_paths'$'\n' >/dev/null 2>&1 || true`, remote.Quote(name), r.ContentLength),
		io.MultiReader(bytes.NewReader(head), r.Body))
	return nil, shellErr(err)
}

func (a *App) readyServer(r *http.Request) (store.Server, error) {
	sv, err := a.server(r)
	if err != nil {
		return sv, err
	}
	if !sv.Ready || sv.Status == gone {
		return sv, bad("Server chưa cài xong.")
	}
	a.mu.Lock()
	busy := false
	for _, j := range a.running {
		busy = busy || j.serverID == sv.ID
	}
	a.mu.Unlock()
	if busy {
		return sv, httpErr{409, "Server đang cập nhật, chờ xong rồi thử lại."}
	}
	return sv, nil
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}
