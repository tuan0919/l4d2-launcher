package app

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"

	"l4d2-launcher/internal/remote"
	"l4d2-launcher/internal/steam"
	"l4d2-launcher/internal/store"
)

// Tự lấy plugin và nội dung FastDL mới. Mỗi kho trên GitHub được hỏi danh sách commit, so với commit
// đang dùng trên máy chủ (rev_read trong payload/content.sh), có bản mới thì chạy một lần deploy chỉ
// gồm phần đó. FastDL cập nhật được ngay; plugin phải khởi động lại game nên chờ tới lúc không có ai chơi.

//go:embed payload/content.sh
var contentSH string

// ContentAPI là API của GitHub.
const ContentAPI = "https://api.github.com"

const perPage = 30 // số commit mỗi lần hỏi

// contentRepo: key cũng là loại deploy khi chỉ cập nhật kho đó; step là phần tương ứng của install.sh.
type contentRepo struct{ key, repo, step string }

var contentRepos = []contentRepo{
	{"plugins", "tuan0919/l4d2-sourcemod", "sourcemod"},
	{"fastdl", "tuan0919/l4d2-fastdl-contents", "fastdl"},
}

// contentSteps là các phần của bộ cài cần chạy. Rỗng nghĩa là cài đầy đủ.
func contentSteps(kind string) (out []string) {
	for _, r := range contentRepos {
		if kind == r.key || kind == "content" {
			out = append(out, r.step)
		}
	}
	return
}

type commit struct {
	SHA   string    `json:"sha"`
	Date  time.Time `json:"date"`
	Title string    `json:"title"`
}

type repoState struct {
	commits []commit // mới nhất trước
	at      time.Time
	err     string
}

type revState struct {
	after string // lần deploy gần nhất lúc đọc: có deploy mới thì đọc lại
	revs  map[string]string
	retry time.Time // đọc lỗi thì chờ tới lúc này
	asked bool      // đã hỏi lại GitHub vì commit trên máy chủ không có trong danh sách
	wait  string    // vì sao chưa tự cập nhật: "players" | "silent" | "tried"
}

type contentView struct {
	Enabled bool                            `json:"enabled"`
	Repos   map[string]repoView             `json:"repos"`
	Servers map[string]map[string]aheadView `json:"servers"` // server ID -> kho -> tình trạng
	Wait    map[string]string               `json:"wait"`
}

type repoView struct {
	Head      *commit   `json:"head"`
	CheckedAt time.Time `json:"checked_at"`
	Error     string    `json:"error"`
}

type aheadView struct {
	Rev   string   `json:"rev"`   // commit đang dùng
	Count int      `json:"count"` // số commit mới hơn, -1 là nhiều hơn số đã hỏi
	News  []string `json:"news"`  // tiêu đề các commit mới
}

// ahead đếm số commit mới hơn rev.
func ahead(l []commit, rev string) (n int, news []string) {
	news = []string{}
	if rev == "" || len(l) == 0 {
		return 0, news
	}
	for i, c := range l {
		if c.SHA == rev {
			return i, news
		}
		news = append(news, c.Title)
	}
	return -1, news
}

func (a *App) contentState() contentView {
	a.liveMu.Lock()
	defer a.liveMu.Unlock()
	v := contentView{Enabled: a.opt.ContentAPI != "", Repos: map[string]repoView{}, Servers: map[string]map[string]aheadView{}, Wait: map[string]string{}}
	for _, r := range contentRepos {
		rv := repoView{}
		if s := a.repos[r.key]; s != nil {
			rv.CheckedAt, rv.Error = s.at, s.err
			if len(s.commits) > 0 {
				rv.Head = &s.commits[0]
			}
		}
		v.Repos[r.key] = rv
	}
	for id, s := range a.revs {
		if s.revs == nil {
			continue
		}
		m := map[string]aheadView{}
		for _, r := range contentRepos {
			av := aheadView{Rev: s.revs[r.key], News: []string{}}
			if x := a.repos[r.key]; x != nil {
				av.Count, av.News = ahead(x.commits, av.Rev)
			}
			m[r.key] = av
		}
		v.Servers[id], v.Wait[id] = m, s.wait
	}
	return v
}

func (a *App) watchContent() {
	tick := time.NewTicker(a.opt.ContentTick)
	defer tick.Stop()
	for {
		wait := 6 * time.Hour
		if a.checkContent(a.ctx) != nil {
			wait = 30 * time.Minute
		}
		for next := time.Now().Add(wait); time.Now().Before(next); {
			a.contentRound(a.ctx)
			select {
			case <-a.ctx.Done():
				return
			case <-tick.C:
			}
		}
	}
}

// checkContent hỏi GitHub về cả hai kho.
func (a *App) checkContent(ctx context.Context) error {
	errs := make([]error, len(contentRepos))
	var wg sync.WaitGroup
	for i, r := range contentRepos {
		wg.Go(func() {
			l, err := a.fetchCommits(ctx, r.repo)
			a.liveMu.Lock()
			defer a.liveMu.Unlock()
			s := a.repos[r.key]
			if s == nil {
				s = &repoState{}
				a.repos[r.key] = s
			}
			if s.err = ""; err != nil { // giữ kết quả lần trước, chỉ ghi lỗi
				s.err, errs[i] = err.Error(), err
				return
			}
			s.commits, s.at = l, time.Now()
		})
	}
	wg.Wait()
	return errors.Join(errs...)
}

var reSHA = regexp.MustCompile(`^[0-9a-f]{40}$`)

func (a *App) fetchCommits(ctx context.Context, repo string) ([]commit, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", fmt.Sprintf("%s/repos/%s/commits?sha=main&per_page=%d", a.opt.ContentAPI, repo, perPage), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "l4d2-launcher")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, errors.New("Không kết nối được tới GitHub để kiểm tra bản mới.")
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case 200:
	case 403, 429:
		return nil, errors.New("GitHub đang giới hạn số lần kiểm tra. App sẽ tự thử lại sau.")
	default:
		return nil, fmt.Errorf("GitHub trả lỗi HTTP %d khi kiểm tra bản mới.", resp.StatusCode)
	}
	var in []struct {
		SHA    string `json:"sha"`
		Commit struct {
			Message   string `json:"message"`
			Committer struct {
				Date time.Time `json:"date"`
			} `json:"committer"`
		} `json:"commit"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&in); err != nil || len(in) == 0 {
		return nil, errors.New("Dữ liệu phiên bản trên GitHub không đọc được.")
	}
	var out []commit
	for _, c := range in {
		if !reSHA.MatchString(c.SHA) {
			return nil, errors.New("Dữ liệu phiên bản trên GitHub không đọc được.")
		}
		title, _, _ := strings.Cut(c.Commit.Message, "\n")
		if r := []rune(strings.TrimSpace(title)); len(r) > 120 {
			title = string(r[:120]) + "…"
		}
		out = append(out, commit{c.SHA, c.Commit.Committer.Date, strings.TrimSpace(title)})
	}
	return out, nil
}

// contentRound xem từng server: đọc commit đang dùng nếu chưa biết, rồi tự cập nhật nếu được phép.
func (a *App) contentRound(ctx context.Context) {
	var servers []store.Server
	last, busy, auto := map[string]string{}, map[string]bool{}, false
	a.st.View(func(s *store.State) {
		auto = !s.Prefs.ManualContent
		for _, d := range s.Deploys {
			last[d.ServerID] = d.ID + d.RunID + d.Status
			busy[d.ServerID] = busy[d.ServerID] || d.Status == store.Running
		}
		for _, p := range s.Servers {
			if p.Ready && p.Status == "ACTIVE" && p.IP != "" {
				servers = append(servers, *p)
			}
		}
	})
	for _, sv := range servers {
		if busy[sv.ID] || ctx.Err() != nil {
			continue
		}
		if !a.readRevs(ctx, sv, last[sv.ID]) || !auto {
			continue
		}
		a.autoContent(ctx, sv)
	}
}

// readRevs bảo đảm đã biết commit đang dùng trên máy chủ sau lần deploy gần nhất.
func (a *App) readRevs(ctx context.Context, sv store.Server, after string) bool {
	a.liveMu.Lock()
	s := a.revs[sv.ID]
	if s == nil {
		s = &revState{}
		a.revs[sv.ID] = s
	}
	known, early := s.revs != nil && s.after == after, time.Now().Before(s.retry)
	a.liveMu.Unlock()
	if known || early {
		return known
	}
	out, err := a.sh(ctx, sv, "BASE="+remote.Quote(a.opt.RemoteDir)+"\n"+contentSH, "rev_read", nil)
	revs := map[string]string{}
	for _, line := range strings.Split(string(out), "\n") {
		if k, v, _ := strings.Cut(strings.TrimSpace(line), " "); k != "" && reSHA.MatchString(v) {
			revs[k] = v
		}
	}
	a.liveMu.Lock()
	if err != nil {
		s.retry = time.Now().Add(5 * time.Minute)
		a.liveMu.Unlock()
		return false
	}
	s.revs, s.after, s.wait = revs, after, ""
	stale := false // máy chủ vừa lấy commit mới hơn lần hỏi GitHub trước đó
	for _, r := range contentRepos {
		if x := a.repos[r.key]; x != nil {
			n, _ := ahead(x.commits, revs[r.key])
			stale = stale || n < 0
		}
	}
	ask := stale && !s.asked
	s.asked = stale
	a.liveMu.Unlock()
	if ask {
		a.checkContent(ctx)
	}
	return true
}

func (a *App) autoContent(ctx context.Context, sv store.Server) {
	a.liveMu.Lock()
	want, heads, wait := map[string]bool{}, map[string]string{}, ""
	for _, r := range contentRepos {
		x := a.repos[r.key]
		if x == nil || len(x.commits) == 0 {
			continue
		}
		heads[r.key] = x.commits[0].SHA
		n, _ := ahead(x.commits, a.revs[sv.ID].revs[r.key])
		// Mỗi commit chỉ tự thử một lần: hỏng thì để người dùng xem, không lặp mãi.
		if want[r.key] = n != 0 && a.tried[sv.ID+r.key] != heads[r.key]; n != 0 && !want[r.key] {
			wait = "tried"
		}
	}
	a.liveMu.Unlock()

	if want["plugins"] {
		wait = ""
		if i, err := steam.Query(ctx, net.JoinHostPort(sv.IP, a.opt.GamePort)); err != nil {
			wait = "silent"
		} else if i.Players > 0 {
			wait = "players"
		}
		want["plugins"] = wait == ""
	}
	a.liveMu.Lock()
	a.revs[sv.ID].wait = wait
	a.liveMu.Unlock()

	kind := ""
	switch {
	case want["plugins"] && want["fastdl"]:
		kind = "content"
	case want["plugins"]:
		kind = "plugins"
	case want["fastdl"]:
		kind = "fastdl"
	default:
		return
	}
	if _, err := a.addDeploy(&sv, kind); err != nil {
		return // vừa có lần deploy khác chen vào: lượt sau xem lại
	}
	a.liveMu.Lock()
	for k, on := range want {
		if on {
			a.tried[sv.ID+k] = heads[k]
		}
	}
	a.liveMu.Unlock()
}

// updateContent: người dùng bấm cập nhật plugin và FastDL ngay, không chờ hết người chơi.
func (a *App) updateContent(r *http.Request) (any, error) {
	sv, err := a.readyServer(r)
	if err != nil {
		return nil, err
	}
	return a.addDeploy(&sv, "content")
}
