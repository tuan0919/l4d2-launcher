package app

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Phiên bản, nhật ký cập nhật và việc tự kiểm tra bản mới.
// Bản đầu tiên trong changelog.json chính là phiên bản của app. Mỗi bản phát hành trên GitHub
// đính kèm changelog.json của nó, app tải file đó về để biết đã có bản mới hơn chưa.

// UpdateRepo là nơi phát hành app.
const UpdateRepo = "https://github.com/tuan0919/l4d2-launcher"

//go:embed changelog.json
var changelogJSON []byte

type release struct {
	Version   string   `json:"version"`
	Date      string   `json:"date"`
	Important bool     `json:"important"` // báo nổi bật, không cho ẩn
	Vi        []string `json:"vi"`
	En        []string `json:"en"`
}

var (
	changelog = func() []release {
		l, err := parseChangelog(changelogJSON)
		if err != nil {
			panic(err)
		}
		return l
	}()
	Version = changelog[0].Version

	reVersion = regexp.MustCompile(`^(\d{1,5})\.(\d{1,5})\.(\d{1,5})$`)
)

func parseChangelog(b []byte) ([]release, error) {
	var l []release
	if err := json.Unmarshal(b, &l); err != nil {
		return nil, err
	}
	if len(l) == 0 {
		return nil, errors.New("changelog: empty")
	}
	for _, r := range l {
		if !reVersion.MatchString(r.Version) {
			return nil, fmt.Errorf("changelog: version %q", r.Version)
		}
	}
	return l, nil
}

// newer cho biết bản x có mới hơn bản y không. Chuỗi không phải phiên bản coi như cũ nhất.
func newer(x, y string) bool {
	a, b := reVersion.FindStringSubmatch(x), reVersion.FindStringSubmatch(y)
	if a == nil || b == nil {
		return a != nil
	}
	for i := 1; i < 4; i++ {
		m, _ := strconv.Atoi(a[i])
		n, _ := strconv.Atoi(b[i])
		if m != n {
			return m > n
		}
	}
	return false
}

func since(l []release, version string) []release {
	out := []release{}
	for _, r := range l {
		if newer(r.Version, version) {
			out = append(out, r)
		}
	}
	return out
}

type updateView struct {
	Version   string    `json:"version"`
	Enabled   bool      `json:"enabled"`
	CheckedAt time.Time `json:"checked_at"`
	Error     string    `json:"error"`
	News      []release `json:"news"`   // các bản mới hơn bản đang chạy
	Unseen    []release `json:"unseen"` // thay đổi của bản đang chạy mà người dùng chưa xem
}

func (a *App) updateState(seen string) updateView {
	a.liveMu.Lock()
	defer a.liveMu.Unlock()
	v := a.update
	v.Version, v.Enabled = Version, a.opt.UpdateRepo != ""
	if v.News == nil {
		v.News = []release{}
	}
	if v.Unseen = []release{}; seen != Version {
		if v.Unseen = since(changelog, seen); seen == "" {
			v.Unseen = changelog[:1]
		}
	}
	return v
}

func (a *App) watchUpdates() {
	for {
		wait := 6 * time.Hour
		if a.checkUpdate(a.ctx) != nil {
			wait = 30 * time.Minute
		}
		select {
		case <-a.ctx.Done():
			return
		case <-time.After(wait):
		}
	}
}

func (a *App) checkUpdate(ctx context.Context) error {
	news, err := a.fetchNews(ctx)
	a.liveMu.Lock()
	defer a.liveMu.Unlock()
	a.update.Error = ""
	if err != nil { // giữ kết quả lần trước, chỉ ghi lỗi
		a.update.Error = err.Error()
		return err
	}
	a.update.News, a.update.CheckedAt = news, time.Now()
	return nil
}

func (a *App) fetchNews(ctx context.Context) ([]release, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", a.opt.UpdateRepo+"/releases/latest/download/changelog.json", nil)
	if err != nil {
		return nil, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, errors.New("Không kết nối được tới GitHub để kiểm tra bản mới.")
	}
	defer resp.Body.Close()
	if resp.StatusCode == 404 {
		return nil, errors.New("Chưa có bản phát hành nào trên GitHub để so sánh.")
	}
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("GitHub trả lỗi HTTP %d khi kiểm tra bản mới.", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, errors.New("Không kết nối được tới GitHub để kiểm tra bản mới.")
	}
	l, err := parseChangelog(b)
	if err != nil {
		return nil, errors.New("Dữ liệu phiên bản trên GitHub không đọc được.")
	}
	return since(l, Version), nil
}

func (a *App) checkNow(r *http.Request) (any, error) {
	var errs []error
	if a.opt.ContentAPI != "" {
		errs = append(errs, a.checkContent(r.Context()))
	}
	if a.opt.UpdateRepo != "" {
		errs = append(errs, a.checkUpdate(r.Context()))
	}
	if errs == nil {
		return nil, bad("Bản chạy thử này không kiểm tra bản mới.")
	}
	if err := errors.Join(errs...); err != nil {
		first, _, _ := strings.Cut(err.Error(), "\n") // hai kho cùng mất mạng thì một câu là đủ
		return nil, bad("%s", first)
	}
	return a.updateState(a.Prefs().Seen), nil
}

// openRelease mở trang tải. Địa chỉ cố định trong app, không lấy từ dữ liệu tải về.
func (a *App) openRelease(*http.Request) (any, error) {
	return nil, a.opt.OpenURL(strings.TrimSuffix(UpdateRepo, "/") + "/releases/latest")
}
