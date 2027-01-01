package app

import (
	"archive/tar"
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"l4d2-launcher/internal/remote"
	"l4d2-launcher/internal/steam"
	"l4d2-launcher/internal/store"
)

// ---- Nói chuyện với server game qua SSH ----

//go:embed payload/game.sh
var gameSH string

// sh nạp thư viện lib rồi chạy call trên máy chủ, qua kết nối dùng chung.
func (a *App) sh(ctx context.Context, sv store.Server, lib, call string, in io.Reader) ([]byte, error) {
	return a.shWithin(ctx, 2*time.Minute, sv, lib, call, in)
}

func (a *App) shWithin(ctx context.Context, limit time.Duration, sv store.Server, lib, call string, in io.Reader) ([]byte, error) {
	conn, err := a.link(ctx, sv)
	if err != nil {
		return nil, err
	}
	// Đóng cửa sổ giữa chừng cũng để lệnh chạy cho xong, không cắt ngang kết nối dùng chung.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), limit)
	defer cancel()
	out, err := conn.Run(ctx, strings.ReplaceAll(lib, "\r", "")+"\n"+call, in)
	if err != nil && !remote.IsExit(err) {
		a.unlink(sv.ID)
	}
	return out, shellErr(err)
}

// shellErr bỏ phần "Process exited…", chỉ giữ câu báo lỗi mà script in ra.
func shellErr(err error) error {
	if err == nil || !remote.IsExit(err) {
		return err
	}
	if _, msg, ok := strings.Cut(err.Error(), ": "); ok {
		return errors.New(msg)
	}
	return errors.New("Lệnh trên máy chủ bị lỗi.")
}

func (a *App) game(ctx context.Context, sv store.Server, call string, in io.Reader) ([]byte, error) {
	return a.sh(ctx, sv, gameSH, call, in)
}

// readFiles đọc các file trong thư mục game; file không có thì vắng mặt trong kết quả.
func (a *App) readFiles(ctx context.Context, sv store.Server, args string) (map[string]string, error) {
	b, err := a.game(ctx, sv, "files_get "+args, nil)
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	for tr := tar.NewReader(bytes.NewReader(b)); ; {
		h, err := tr.Next()
		if err == io.EOF {
			return out, nil
		}
		if err != nil {
			return nil, err
		}
		f, err := io.ReadAll(tr)
		if err != nil {
			return nil, err
		}
		out[h.Name] = string(f)
	}
}

func (a *App) writeFiles(ctx context.Context, sv store.Server, files map[string]string) error {
	var b bytes.Buffer
	tw := tar.NewWriter(&b)
	for _, name := range sortedKeys(files) {
		if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(files[name])), ModTime: time.Now()}); err != nil {
			return err
		}
		io.WriteString(tw, files[name])
	}
	tw.Close()
	_, err := a.game(ctx, sv, "files_put", &b)
	return err
}

// screenEsc: lệnh stuff của screen hiểu riêng ba ký tự này.
var screenEsc = strings.NewReplacer(`\`, `\\`, `^`, `\^`, `$`, `\$`)

func consoleLines(cmds []string) io.Reader {
	var b strings.Builder
	for _, c := range cmds {
		b.WriteString(screenEsc.Replace(strings.Map(func(r rune) rune {
			if unicode.IsControl(r) {
				return ' '
			}
			return r
		}, c)) + "\n")
	}
	return strings.NewReader(b.String())
}

// say gõ lệnh vào console game. Lệnh dạng "@1.5" là chờ 1,5 giây.
func (a *App) say(ctx context.Context, sv store.Server, cmds ...string) error {
	_, err := a.game(ctx, sv, "say", consoleLines(cmds))
	return err
}

// lockFiles để hai lần lưu cùng lúc không ghi đè nhau.
func (a *App) lockFiles(id string) func() {
	mu, _ := a.editing.LoadOrStore(id, &sync.Mutex{})
	mu.(*sync.Mutex).Lock()
	return mu.(*sync.Mutex).Unlock
}

// harmless chặn ký tự có nghĩa đặc biệt với console game và file cấu hình.
func harmless(s string) bool {
	return !strings.ContainsFunc(s, func(r rune) bool { return strings.ContainsRune("\"$`\\;", r) || unicode.IsControl(r) })
}

func checkValues(m map[string]string) error {
	for k, v := range m {
		if !reCvar.MatchString(k) || !harmless(v) {
			return bad(`Giá trị không được chứa " \ ; $ hoặc dấu huyền.`)
		}
	}
	return nil
}

var reCvar = regexp.MustCompile(`^[A-Za-z0-9_]{1,128}$`)

// ---- cfg/server.cfg ----

const serverCfg = "cfg/server.cfg"

// serverKeys: các ô của server.cfg có trên giao diện, và phần đứng trước tên khi phải thêm mới.
var serverKeys = map[string]string{"sv_contact": "", "sv_tags": "", "sv_search_key": "", "sv_gametypes": "", "sv_region": "",
	"l4d_current_mode": "", "z_difficulty": "", "sv_consistency": "sm_cvar "}

// Giao diện chỉ có một công tắc bắn đồng đội; game thì chia theo độ khó.
var ffFactors = []struct{ name, on string }{
	{"survivor_friendly_fire_factor_expert", "0.5"}, {"survivor_friendly_fire_factor_hard", "0.4"},
	{"survivor_friendly_fire_factor_normal", "0.2"}, {"survivor_friendly_fire_factor_easy", "0"},
}

func pickServer(all map[string]string) map[string]string {
	out := map[string]string{"friendly_fire": "1"}
	for k := range serverKeys {
		if v, ok := all[k]; ok {
			out[k] = v
		}
	}
	for _, f := range ffFactors[:3] {
		if v, ok := all[f.name]; ok {
			if n, err := strconv.ParseFloat(v, 64); err == nil && n == 0 {
				out["friendly_fire"] = "0"
			}
		}
	}
	return out
}

func (a *App) getServerCfg(r *http.Request) (any, error) {
	sv, err := a.readyServer(r)
	if err != nil {
		return nil, err
	}
	files, err := a.readFiles(r.Context(), sv, serverCfg)
	if err != nil {
		return nil, err
	}
	return map[string]any{"config": pickServer(readCfg(files[serverCfg]))}, nil
}

var reLive = regexp.MustCompile(`(?m)^"([^"]+)"\s+=\s+"([^"]*)"`)

// liveServerCfg hỏi thẳng console game các giá trị đang chạy.
func (a *App) liveServerCfg(r *http.Request) (any, error) {
	sv, err := a.readyServer(r)
	if err != nil {
		return nil, err
	}
	ask := sortedKeys(serverKeys)
	for _, f := range ffFactors[:3] {
		ask = append(ask, f.name)
	}
	out, err := a.game(r.Context(), sv, "console_read", consoleLines(ask))
	if err != nil {
		return nil, err
	}
	all := map[string]string{}
	for _, m := range reLive.FindAllStringSubmatch(string(out), -1) {
		all[strings.ToLower(m[1])] = m[2]
	}
	if len(all) == 0 {
		return map[string]any{"config": all}, nil
	}
	return map[string]any{"config": pickServer(all)}, nil
}

func (a *App) editServerCfg(ctx context.Context, sv store.Server, edit func(string) string) error {
	defer a.lockFiles(sv.ID)()
	files, err := a.readFiles(ctx, sv, serverCfg)
	if err != nil {
		return err
	}
	was := files[serverCfg]
	now := edit(was)
	if now == was {
		return nil
	}
	return a.writeFiles(ctx, sv, map[string]string{serverCfg: now})
}

func (a *App) setServerCfg(r *http.Request) (any, error) {
	sv, err := a.readyServer(r)
	if err != nil {
		return nil, err
	}
	var in struct{ Config map[string]string }
	if err := decode(r, &in); err != nil {
		return nil, err
	}
	if err := checkValues(in.Config); err != nil {
		return nil, err
	}
	var cmds []string
	type line struct{ name, val, add string }
	var lines []line
	for _, k := range sortedKeys(in.Config) {
		v := strings.TrimSpace(in.Config[k])
		if k == "friendly_fire" {
			for _, f := range ffFactors {
				val := "0"
				if v == "1" {
					val = f.on
				}
				lines = append(lines, line{f.name, val, "sm_cvar "})
			}
			continue
		}
		add, ok := serverKeys[k]
		if !ok {
			return nil, bad("Dữ liệu gửi lên không hợp lệ.")
		}
		lines = append(lines, line{k, v, add})
	}
	for _, l := range lines {
		cmds = append(cmds, fmt.Sprintf(`sm_cvar %s "%s"`, l.name, l.val))
	}
	if err := a.editServerCfg(r.Context(), sv, func(s string) string {
		for _, l := range lines {
			s = setCfg(s, l.name, l.val, l.add)
		}
		return s
	}); err != nil {
		return nil, err
	}
	a.say(r.Context(), sv, cmds...) // game đang tắt thì lần bật sau tự đọc file
	return nil, nil
}

func (a *App) setMaxPlayers(r *http.Request) (any, error) {
	sv, err := a.readyServer(r)
	if err != nil {
		return nil, err
	}
	var in struct{ Count int }
	if err := decode(r, &in); err != nil {
		return nil, err
	}
	if in.Count < 1 || in.Count > 32 {
		return nil, bad("Nhập số từ 1 đến 32.")
	}
	n := strconv.Itoa(in.Count)
	// server.cfg chạy lại mỗi lần đổi map nên phải ghi vào đó thì mới giữ được.
	if err := a.editServerCfg(r.Context(), sv, func(s string) string {
		return setCfg(setCfg(s, "sv_maxplayers", n, ""), "sv_visiblemaxplayers", n, "")
	}); err != nil {
		return nil, err
	}
	a.say(r.Context(), sv, "sm_cvar sv_maxplayers "+n, "sm_cvar sv_visiblemaxplayers "+n)
	return nil, nil
}

var reMap = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.\-]{0,95}$`)

func (a *App) changeMap(r *http.Request) (any, error) {
	sv, err := a.readyServer(r)
	if err != nil {
		return nil, err
	}
	var in struct{ Map string }
	if err := decode(r, &in); err != nil {
		return nil, err
	}
	if !reMap.MatchString(in.Map) {
		return nil, bad("Tên map có ký tự không dùng được.")
	}
	var cmds []string
	ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
	defer cancel()
	if i, err := steam.Query(ctx, net.JoinHostPort(sv.IP, a.opt.GamePort)); err != nil || i.Players == 0 {
		cmds = append(cmds, "sm_cvar sv_hibernate_when_empty 0", "@2") // server trống đang ngủ, không nhận changelevel
	}
	// Quét lại thư mục addon hai lần: lần đầu có lúc chưa thấy map vừa tải.
	cmds = append(cmds, "update_addon_paths", "@1.5", "update_addon_paths", "@1.5", "changelevel "+in.Map)
	return nil, a.say(r.Context(), sv, cmds...)
}

// ---- Cấu hình plugin (cfg/sourcemod) ----

//go:embed cvar-files.json
var cvarFilesJSON []byte

// cvarFiles cho biết mỗi cvar trên giao diện được ghi vào file nào.
var cvarFiles = sync.OnceValue(func() (m map[string]string) {
	if err := json.Unmarshal(cvarFilesJSON, &m); err != nil {
		panic(err)
	}
	return
})

type cvarFile struct {
	Plugin string `json:"plugin"`
	Path   string `json:"path"`
	Cvars  []Cvar `json:"cvars"`
}

func (a *App) listCvars(r *http.Request) (any, error) {
	sv, err := a.readyServer(r)
	if err != nil {
		return nil, err
	}
	files, err := a.readFiles(r.Context(), sv, "cfg/sourcemod/*.cfg")
	if err != nil {
		return nil, err
	}
	out := []cvarFile{}
	for _, p := range sortedKeys(files) {
		list := slices.DeleteFunc(parseCvars(files[p]), func(c Cvar) bool { // ô nằm nhầm file khác không có tác dụng
			own := cvarFiles()[c.Name]
			return own != "" && own != p
		})
		if len(list) > 0 {
			out = append(out, cvarFile{strings.TrimSuffix(path.Base(p), ".cfg"), p, list})
		}
	}
	return map[string]any{"cvars": out}, nil
}

func (a *App) writeCvars(r *http.Request) (any, error) {
	sv, err := a.readyServer(r)
	if err != nil {
		return nil, err
	}
	var in struct{ Cvars map[string]string }
	if err := decode(r, &in); err != nil {
		return nil, err
	}
	if err := checkValues(in.Cvars); err != nil {
		return nil, err
	}
	rejected, cmds, byFile := []string{}, []string{}, map[string][]string{}
	for _, k := range sortedKeys(in.Cvars) {
		if f := cvarFiles()[k]; f == "" {
			rejected = append(rejected, k)
		} else {
			byFile[f] = append(byFile[f], k)
			cmds = append(cmds, fmt.Sprintf(`sm_cvar %s "%s"`, k, strings.TrimSpace(in.Cvars[k])))
		}
	}
	if len(byFile) > 0 {
		if err := a.saveCvars(r.Context(), sv, byFile, in.Cvars); err != nil {
			return nil, err
		}
		a.say(r.Context(), sv, cmds...)
	}
	return map[string]any{"rejected": rejected}, nil
}

func (a *App) saveCvars(ctx context.Context, sv store.Server, byFile map[string][]string, vals map[string]string) error {
	defer a.lockFiles(sv.ID)()
	files, err := a.readFiles(ctx, sv, strings.Join(sortedKeys(byFile), " "))
	if err != nil {
		return err
	}
	for f, names := range byFile {
		for _, k := range names {
			files[f] = setCfg(files[f], k, strings.TrimSpace(vals[k]), "")
		}
	}
	return a.writeFiles(ctx, sv, files)
}

var reCfgName = regexp.MustCompile(`^[A-Za-z0-9_\[\]()+\- ][A-Za-z0-9_\[\]()+\-. ]*$`)

func rawPath(plugin string) (string, error) {
	if !reCfgName.MatchString(plugin) {
		return "", bad("Tên file cấu hình không hợp lệ.")
	}
	return "cfg/sourcemod/" + plugin + ".cfg", nil
}

func (a *App) readOne(ctx context.Context, sv store.Server, p string) (string, error) {
	files, err := a.readFiles(ctx, sv, remote.Quote(p))
	if err != nil {
		return "", err
	}
	text, ok := files[p]
	if !ok {
		return "", httpErr{404, "Không còn file này trên server."}
	}
	return text, nil
}

func (a *App) getRawCfg(r *http.Request) (any, error) {
	sv, err := a.readyServer(r)
	if err != nil {
		return nil, err
	}
	p, err := rawPath(r.URL.Query().Get("plugin"))
	if err != nil {
		return nil, err
	}
	text, err := a.readOne(r.Context(), sv, p)
	return map[string]string{"content": text}, err
}

func (a *App) setRawCfg(r *http.Request) (any, error) {
	sv, err := a.readyServer(r)
	if err != nil {
		return nil, err
	}
	var in struct{ Plugin, Content string }
	if err := decode(r, &in); err != nil {
		return nil, err
	}
	p, err := rawPath(in.Plugin)
	if err != nil {
		return nil, err
	}
	defer a.lockFiles(sv.ID)()
	if _, err := a.readOne(r.Context(), sv, p); err != nil {
		return nil, err
	}
	return nil, a.writeFiles(r.Context(), sv, map[string]string{p: in.Content})
}

// ---- File dữ liệu theo số người chơi (addons/sourcemod/data) ----

const dataDir = "addons/sourcemod/data/l4dinfectedbots/"

var reDataFile = regexp.MustCompile(`^[A-Za-z0-9_\-][A-Za-z0-9._\-]*\.cfg$`)

func (a *App) listData(r *http.Request) (any, error) {
	sv, err := a.readyServer(r)
	if err != nil {
		return nil, err
	}
	files, err := a.readFiles(r.Context(), sv, dataDir+"*.cfg")
	if err != nil {
		return nil, err
	}
	// Gửi luôn các khối của từng file để khỏi phải hỏi lại khi đổi chế độ chơi.
	type dataFile struct {
		Name   string                       `json:"name"`
		Blocks []string                     `json:"blocks"`
		Values map[string]map[string]string `json:"values"`
	}
	out := []dataFile{}
	for _, p := range sortedKeys(files) {
		name := path.Base(p)
		if !reDataFile.MatchString(name) {
			continue
		}
		f := dataFile{name, dataBlocks(files[p]), map[string]map[string]string{}}
		if len(f.Blocks) == 0 {
			continue
		}
		for _, b := range f.Blocks {
			f.Values[b] = blockValues(files[p], b)
		}
		out = append(out, f)
	}
	return map[string]any{"files": out}, nil
}

func (a *App) patchData(r *http.Request) (any, error) {
	sv, err := a.readyServer(r)
	if err != nil {
		return nil, err
	}
	var in struct {
		File, Block string
		Changes     map[string]string
		Reload      bool
	}
	if err := decode(r, &in); err != nil {
		return nil, err
	}
	if !reDataFile.MatchString(in.File) {
		return nil, bad("Tên file cấu hình không hợp lệ.")
	}
	if err := checkValues(in.Changes); err != nil {
		return nil, err
	}
	if err := func() error {
		defer a.lockFiles(sv.ID)()
		text, err := a.readOne(r.Context(), sv, dataDir+in.File)
		if err != nil {
			return err
		}
		text, ok := patchBlock(text, in.Block, in.Changes)
		if !ok {
			return httpErr{404, "File này không còn mục đang sửa. Hãy mở lại tab Cấu hình."}
		}
		return a.writeFiles(r.Context(), sv, map[string]string{dataDir + in.File: text})
	}(); err != nil {
		return nil, err
	}
	if in.Reload {
		_, err = a.game(r.Context(), sv, "plugin_reload l4dinfectedbots", nil)
	}
	return nil, err
}
