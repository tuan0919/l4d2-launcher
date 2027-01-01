package app

import (
	"context"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"l4d2-launcher/internal/remote"
	"l4d2-launcher/internal/steam"
	"l4d2-launcher/internal/store"
)

// Danh sách quản trị viên, danh sách cấm, và ô gõ lệnh console.

const (
	adminsPath = "addons/sourcemod/configs/admins_simple.ini"
	bansPath   = "cfg/banned_user.cfg"
	execBans   = "exec banned_user.cfg"
)

var (
	reAdminLine = regexp.MustCompile(`^\s*"([^"]+)"`)
	reBanLine   = regexp.MustCompile(`(?i)^\s*banid\s+[\d.]+\s+"?([^\s"]+)`)
	reExecBans  = regexp.MustCompile(`(?im)^\s*exec\s+"?banned_user(?:\.cfg)?"?\s*(?://.*)?$`)
)

// lineIDs đọc SteamID trên các dòng khớp re. Dòng ghi kiểu khác (tên, IP, ghi chú) bị bỏ qua.
func lineIDs(text string, re *regexp.Regexp) []string {
	ids := []string{}
	for _, l := range strings.Split(text, "\n") {
		if id := lineID(l, re); id != "" && !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	return ids
}

func lineID(line string, re *regexp.Regexp) string {
	m := re.FindStringSubmatch(line)
	if m == nil {
		return ""
	}
	id, _ := steam.ParseID(m[1])
	return id
}

// setIDs bỏ dòng của người không còn trong want và thêm người mới ở cuối.
// Các dòng khác, kể cả quyền riêng của người đang có, được giữ nguyên.
func setIDs(text string, re *regexp.Regexp, want []string, line func(id string) string) string {
	have := lineIDs(text, re)
	var out []string
	for _, l := range strings.Split(strings.TrimRight(text, "\r\n"), "\n") {
		if id := lineID(l, re); id == "" || slices.Contains(want, id) {
			out = append(out, l)
		}
	}
	for _, id := range want {
		if !slices.Contains(have, id) {
			out = append(out, line(id))
		}
	}
	return strings.TrimLeft(strings.Join(out, "\n"), "\n") + "\n"
}

func parseIDs(text string) ([]string, error) {
	ids := []string{}
	for _, f := range strings.FieldsFunc(text, func(r rune) bool { return unicode.IsSpace(r) || r == ',' }) {
		id, err := steam.ParseID(f)
		if err != nil {
			return nil, bad("SteamID: %v.", err)
		}
		if !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	return ids, nil
}

func (a *App) getPeople(r *http.Request) (any, error) {
	sv, err := a.readyServer(r)
	if err != nil {
		return nil, err
	}
	files, err := a.readFiles(r.Context(), sv, adminsPath+" "+bansPath)
	if err != nil {
		return nil, err
	}
	return map[string]any{"admins": lineIDs(files[adminsPath], reAdminLine), "bans": lineIDs(files[bansPath], reBanLine)}, nil
}

// setPeople nhận nguyên danh sách mới, mỗi dòng một SteamID, và trả danh sách sau khi lưu.
// Danh sách không gửi lên thì không đổi.
func (a *App) setPeople(r *http.Request) (any, error) {
	sv, err := a.readyServer(r)
	if err != nil {
		return nil, err
	}
	var in struct{ Admins, Bans *string }
	if err := decode(r, &in); err != nil {
		return nil, err
	}
	var admins, bans []string
	if in.Admins != nil {
		if admins, err = parseIDs(*in.Admins); err != nil {
			return nil, err
		}
	}
	if in.Bans != nil {
		if bans, err = parseIDs(*in.Bans); err != nil {
			return nil, err
		}
	}
	// Game đang tắt thì không nhận lệnh; file đã ghi nên lần chạy sau vẫn áp dụng.
	if in.Admins != nil {
		if err := a.saveAdmins(r.Context(), sv, admins); err != nil {
			return nil, err
		}
		a.say(r.Context(), sv, "sm_reloadadmins")
	}
	if in.Bans != nil {
		cmds, err := a.saveBans(r.Context(), sv, bans)
		if err != nil {
			return nil, err
		}
		a.say(r.Context(), sv, cmds...)
	}
	return a.getPeople(r) // giao diện vẽ lại từ đây, thiếu là ô trống và lần lưu sau xoá mất người cũ
}

func (a *App) saveAdmins(ctx context.Context, sv store.Server, ids []string) error {
	// Bộ cài thêm lại mọi người trong danh sách này ở mỗi lần cập nhật, nên phải sửa cả hai nơi nó đọc.
	if err := a.st.Update(func(s *store.State) {
		if x := s.Server(sv.ID); x != nil {
			x.AdminIDs = ids
		}
	}); err != nil {
		return err
	}
	if _, err := a.sh(ctx, sv, "", `f=`+remote.Quote(a.opt.RemoteDir)+`/install.env; [ ! -f "$f" ] || sed -i "s/^ADMIN_IDS=.*/ADMIN_IDS='`+strings.Join(ids, " ")+`'/" "$f"`, nil); err != nil {
		return err
	}
	defer a.lockFiles(sv.ID)()
	files, err := a.readFiles(ctx, sv, adminsPath)
	if err != nil {
		return err
	}
	return a.writeFiles(ctx, sv, map[string]string{adminsPath: setIDs(files[adminsPath], reAdminLine, ids, func(id string) string { return `"` + id + `" "99:z"` })})
}

// saveBans ghi danh sách cấm và trả các lệnh để áp dụng ngay cho trận đang chơi.
func (a *App) saveBans(ctx context.Context, sv store.Server, ids []string) ([]string, error) {
	// Game không tự đọc banned_user.cfg khi khởi động, phải gọi từ server.cfg.
	if err := a.editServerCfg(ctx, sv, func(s string) string {
		if reExecBans.MatchString(s) {
			return s
		}
		return strings.TrimRight(s, "\r\n") + "\n\n// Danh sách cấm\n" + execBans + "\n"
	}); err != nil {
		return nil, err
	}
	defer a.lockFiles(sv.ID)()
	files, err := a.readFiles(ctx, sv, bansPath)
	if err != nil {
		return nil, err
	}
	was := lineIDs(files[bansPath], reBanLine)
	if err := a.writeFiles(ctx, sv, map[string]string{bansPath: setIDs(files[bansPath], reBanLine, ids, func(id string) string { return "banid 0 " + id })}); err != nil {
		return nil, err
	}
	cmds := []string{execBans}
	for _, id := range was {
		if !slices.Contains(ids, id) {
			cmds = append(cmds, "removeid "+id)
		}
	}
	for _, id := range ids {
		if !slices.Contains(was, id) {
			cmds = append(cmds, "banid 0 "+id+" kick")
		}
	}
	return cmds, nil
}

// runConsole gõ một lệnh vào console game và trả phần nhật ký mới.
func (a *App) runConsole(r *http.Request) (any, error) {
	sv, err := a.readyServer(r)
	if err != nil {
		return nil, err
	}
	var in struct{ Cmd string }
	if err := decode(r, &in); err != nil {
		return nil, err
	}
	cmd := strings.TrimSpace(in.Cmd)
	// Dòng bắt đầu bằng @ là lệnh chờ của game.sh, không phải lệnh console.
	if cmd == "" || len(cmd) > 500 || cmd[0] == '@' || strings.ContainsFunc(cmd, unicode.IsControl) {
		return nil, bad("Lệnh cần viết trên một dòng, tối đa 500 ký tự.")
	}
	out, err := a.game(r.Context(), sv, "console_read 0", consoleLines([]string{cmd}))
	if err != nil {
		return nil, err
	}
	text := strings.TrimSpace(strings.ReplaceAll(strings.ToValidUTF8(string(out), ""), "\r", ""))
	// Game chép lại lệnh vừa gõ ở dòng đầu; giao diện đã hiện lệnh đó rồi.
	if rest, ok := strings.CutPrefix(text+"\n", cmd+"\n"); ok {
		text = strings.TrimSpace(rest)
	}
	return map[string]any{"text": text}, nil
}
