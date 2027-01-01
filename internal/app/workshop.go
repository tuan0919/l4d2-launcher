package app

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"l4d2-launcher/internal/remote"
	"l4d2-launcher/internal/store"
)

// Steam Workshop của Left 4 Dead 2: tìm, xem thông tin và tải addon.

const (
	workshopApp = 550
	maxWorkshop = 60
)

type workshopItem struct {
	ID      string   `json:"id"`
	Title   string   `json:"title"`
	Size    int64    `json:"fileSize"`
	Preview string   `json:"preview"`
	Subs    int64    `json:"subs"`
	Updated int64    `json:"updated"`
	Tags    []string `json:"tags"`
	About   string   `json:"about"`
}

var (
	reWorkshopLink = regexp.MustCompile(`(?:[?&]id=|^)(\d{5,20})(?:$|[&#])`)
	reBrowseItem   = regexp.MustCompile(`"publishedfileid\\*":\\*"(\d{5,20})`)
	reBrowseLink   = regexp.MustCompile(`sharedfiles/filedetails/\?id=(\d{5,20})`)
	reBrowseTotal  = regexp.MustCompile(`"total_count\\*":(\d+)`)
	reBBCode       = regexp.MustCompile(`\[/?[a-zA-Z0-9*]+(?:=[^\]]*)?\]`)
	reWorkshopID   = regexp.MustCompile(`^\d{5,20}$`)
	noWorkshop     = "Không tìm thấy addon Left 4 Dead 2 nào từ các link này."
)

// steamAPI gọi một API công khai của Steam, không cần key.
func (a *App) steamAPI(ctx context.Context, method, count string, ids []string, out any) error {
	form := url.Values{count: {strconv.Itoa(len(ids))}}
	for i, id := range ids {
		form.Set(fmt.Sprintf("publishedfileids[%d]", i), id)
	}
	req, err := http.NewRequestWithContext(ctx, "POST", a.opt.SteamAPI+"/ISteamRemoteStorage/"+method+"/v1/", strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	fail := errors.New("Không hỏi được Steam Workshop. Kiểm tra mạng rồi thử lại.")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fail
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 || json.NewDecoder(io.LimitReader(resp.Body, 16<<20)).Decode(out) != nil {
		return fail
	}
	return nil
}

// workshopItems đọc thông tin các addon, giữ nguyên thứ tự của ids.
func (a *App) workshopItems(ctx context.Context, ids []string) ([]workshopItem, error) {
	var v struct {
		Response struct {
			Details []struct {
				ID      string      `json:"publishedfileid"`
				Result  int         `json:"result"`
				App     int         `json:"consumer_app_id"`
				Title   string      `json:"title"`
				About   string      `json:"description"`
				Size    json.Number `json:"file_size"`
				Preview string      `json:"preview_url"`
				Updated int64       `json:"time_updated"`
				Subs    int64       `json:"subscriptions"`
				Tags    []struct {
					Tag string `json:"tag"`
				} `json:"tags"`
			} `json:"publishedfiledetails"`
		} `json:"response"`
	}
	out := []workshopItem{}
	if len(ids) == 0 {
		return out, nil
	}
	if err := a.steamAPI(ctx, "GetPublishedFileDetails", "itemcount", ids, &v); err != nil {
		return nil, err
	}
	for _, d := range v.Response.Details {
		if d.Result != 1 || d.App != workshopApp {
			continue
		}
		it := workshopItem{ID: d.ID, Title: strings.TrimSpace(d.Title), Preview: d.Preview, Subs: d.Subs, Updated: d.Updated, Tags: []string{}}
		it.Size, _ = d.Size.Int64()
		for _, t := range d.Tags {
			it.Tags = append(it.Tags, t.Tag)
		}
		about := []rune(strings.Join(strings.Fields(reBBCode.ReplaceAllString(d.About, " ")), " "))
		if len(about) > 400 {
			about = append(about[:400], '…')
		}
		it.About = string(about)
		out = append(out, it)
	}
	slices.SortStableFunc(out, func(a, b workshopItem) int { return slices.Index(ids, a.ID) - slices.Index(ids, b.ID) })
	return out, nil
}

// resolve đổi link addon và link bộ sưu tập thành danh sách addon.
func (a *App) resolve(ctx context.Context, urls []string) ([]workshopItem, error) {
	var ids []string
	add := func(id string) {
		if !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	for _, u := range urls {
		if m := reWorkshopLink.FindStringSubmatch(strings.TrimSpace(u)); m != nil {
			add(m[1])
		}
	}
	if len(ids) == 0 {
		return nil, bad("%s", noWorkshop)
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	var v struct {
		Response struct {
			Details []struct {
				ID       string `json:"publishedfileid"`
				Children []struct {
					ID   string `json:"publishedfileid"`
					Type int    `json:"filetype"`
				} `json:"children"`
			} `json:"collectiondetails"`
		} `json:"response"`
	}
	if err := a.steamAPI(ctx, "GetCollectionDetails", "collectioncount", ids, &v); err != nil {
		return nil, err
	}
	for _, c := range v.Response.Details {
		if len(c.Children) == 0 {
			continue
		}
		ids = slices.DeleteFunc(ids, func(id string) bool { return id == c.ID })
		for _, k := range c.Children {
			if k.Type == 0 {
				add(k.ID)
			}
		}
	}
	if len(ids) == 0 {
		return nil, bad("%s", noWorkshop)
	}
	if len(ids) > maxWorkshop {
		return nil, bad("Mỗi lần tải tối đa %d addon.", maxWorkshop)
	}
	items, err := a.workshopItems(ctx, ids)
	if err == nil && len(items) == 0 {
		err = bad("%s", noWorkshop)
	}
	return items, err
}

func (a *App) resolveWorkshop(r *http.Request) (any, error) {
	var in struct{ URLs []string }
	if err := decode(r, &in); err != nil {
		return nil, err
	}
	items, err := a.resolve(r.Context(), in.URLs)
	return map[string]any{"items": items}, err
}

// lineWriter gọi f cho từng dòng nhận được.
type lineWriter struct {
	buf []byte
	f   func(string)
}

func (w *lineWriter) Write(p []byte) (int, error) {
	w.buf = append(w.buf, p...)
	for {
		i := bytes.IndexByte(w.buf, '\n')
		if i < 0 {
			return len(p), nil
		}
		w.f(string(w.buf[:i]))
		w.buf = w.buf[i+1:]
	}
}

// addWorkshop tải addon từ Workshop thẳng về máy chủ, báo tiến độ mỗi dòng một JSON.
func (a *App) addWorkshop(w http.ResponseWriter, r *http.Request) {
	enc := json.NewEncoder(w)
	w.Header().Set("Content-Type", "application/x-ndjson")
	w.Header().Set("Cache-Control", "no-store")
	send := func(v map[string]any) { enc.Encode(v); http.NewResponseController(w).Flush() }
	maps, err := a.fetchWorkshop(r, send)
	if err != nil {
		send(map[string]any{"error": err.Error()})
		return
	}
	send(map[string]any{"maps": maps})
}

func (a *App) fetchWorkshop(r *http.Request, send func(map[string]any)) ([]string, error) {
	sv, err := a.readyServer(r)
	if err != nil {
		return nil, err
	}
	var in struct{ URLs []string }
	if err := decode(r, &in); err != nil {
		return nil, err
	}
	items, err := a.resolve(r.Context(), in.URLs)
	if err != nil {
		return nil, err
	}
	// Kết nối riêng: tải lâu, và đóng cửa sổ thì chỉ cắt đúng việc này.
	c, err := a.serverConn(r.Context(), sv.ID)
	if err != nil {
		return nil, err
	}
	defer c.Close()
	got := map[string]workshopItem{}
	var failed error
	for i, it := range items {
		at := map[string]any{"index": i + 1, "total": len(items), "title": cmp.Or(it.Title, it.ID), "size": it.Size}
		send(at)
		out := &lineWriter{f: func(l string) {
			if n, ok := strings.CutPrefix(l, "p "); ok {
				at["done"], _ = strconv.ParseInt(n, 10, 64)
				send(at)
			} else if f, ok := strings.CutPrefix(l, "f "); ok {
				got[f] = it
			}
		}}
		if err := c.Stream(r.Context(), strings.ReplaceAll(gameSH, "\r", "")+"\nworkshop_get "+it.ID+" "+strconv.FormatInt(it.Size, 10), nil, out); err != nil {
			failed = fmt.Errorf("%s: %w", cmp.Or(it.Title, it.ID), shellErr(err))
			break
		}
	}
	maps := []string{}
	if len(got) > 0 { // một cái lỗi thì các cái đã tải trước đó vẫn dùng được
		a.editManifest(r.Context(), sv, func(m map[string]manifestItem) {
			for f, it := range got {
				m[f] = manifestItem{it.ID, it.Title, it.Updated}
			}
		})
		a.say(r.Context(), sv, "update_addon_paths")
		if list, err := a.addons(r.Context(), sv); err == nil {
			for _, x := range list {
				if _, ok := got[x.Name]; ok {
					maps = append(maps, x.Maps...)
				}
			}
		}
	}
	slices.Sort(maps) // map đầu chiến dịch đứng trước
	return maps, failed
}

// ---- Duyệt Workshop ----

var browseSorts = map[string]string{"trend": "trend", "top": "totaluniquesubscribers", "new": "mostrecent", "updated": "lastupdated", "match": "textsearch"}

// browseWorkshop mở trang danh sách của Steam rồi hỏi API công khai chi tiết từng addon. Máy chủ
// mở trang hộ vì nhiều nhà mạng trong nước không phân giải được steamcommunity.com.
func (a *App) browseWorkshop(r *http.Request) (any, error) {
	sv, err := a.readyServer(r)
	if err != nil {
		return nil, err
	}
	q := r.URL.Query()
	text := strings.TrimSpace(q.Get("q"))
	if len(text) > 120 {
		return nil, bad("Từ khoá quá dài.")
	}
	if reWorkshopLink.MatchString(text) { // dán thẳng link hay ID
		items, err := a.resolve(r.Context(), []string{text})
		return map[string]any{"items": items, "page": 1, "more": false}, err
	}
	page, _ := strconv.Atoi(q.Get("page"))
	page = min(max(page, 1), 500)
	sort := cmp.Or(browseSorts[q.Get("sort")], "trend")
	if sort == "textsearch" && text == "" {
		sort = "trend"
	}
	v := url.Values{"appid": {strconv.Itoa(workshopApp)}, "browsesort": {sort}, "section": {"readytouseitems"}, "p": {strconv.Itoa(page)}, "numperpage": {"30"}}
	if text != "" {
		v.Set("searchtext", text)
	}
	if sort == "trend" {
		v.Set("days", "90")
	}
	if tag := q.Get("tag"); tag != "" && len(tag) < 40 {
		v.Set("requiredtags[]", tag)
	}
	html, err := a.fetchPage(r.Context(), sv, a.opt.WorkshopURL+"/workshop/browse/?"+v.Encode())
	if err != nil {
		return nil, err
	}
	ids, total := browseIDs(html)
	items, err := a.workshopItems(r.Context(), ids)
	return map[string]any{"items": items, "page": page, "more": total > page*30}, err
}

// browseIDs đọc dữ liệu JSON Steam nhúng trong trang. Link trong trang chỉ để dự phòng, vì mô tả của
// addon cũng chứa link sang addon khác.
func browseIDs(html string) (ids []string, total int) {
	found := reBrowseItem.FindAllStringSubmatch(html, -1)
	if len(found) == 0 {
		found = reBrowseLink.FindAllStringSubmatch(html, -1)
	}
	for _, m := range found {
		if !slices.Contains(ids, m[1]) && len(ids) < 50 {
			ids = append(ids, m[1])
		}
	}
	if m := reBrowseTotal.FindStringSubmatch(html); m != nil {
		total, _ = strconv.Atoi(m[1])
	} else if len(ids) >= 30 {
		total = 1 << 30
	}
	return
}

func (a *App) fetchPage(ctx context.Context, sv store.Server, u string) (string, error) {
	b, err := a.sh(ctx, sv, "", "curl -fsSL -m 20 --max-filesize 8000000 -A 'Mozilla/5.0' -H 'Accept-Language: en' "+remote.Quote(u)+" 2>/dev/null", nil)
	if err == nil && len(b) > 0 {
		return string(b), nil
	}
	fail := errors.New("Không mở được trang Workshop của Steam từ máy chủ. Thử lại sau, hoặc dán link addon vào ô tìm kiếm.")
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", u, nil)
	if err != nil {
		return "", fail
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fail
	}
	defer resp.Body.Close()
	if b, err = io.ReadAll(io.LimitReader(resp.Body, 8<<20)); err != nil || resp.StatusCode != 200 {
		return "", fail
	}
	return string(b), nil
}

func (a *App) openWorkshop(r *http.Request) (any, error) {
	id := r.PathValue("id")
	if !reWorkshopID.MatchString(id) {
		return nil, bad("Thao tác không hợp lệ.")
	}
	return nil, a.opt.OpenURL("https://steamcommunity.com/sharedfiles/filedetails/?id=" + id)
}
