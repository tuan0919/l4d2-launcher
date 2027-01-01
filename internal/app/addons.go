package app

import (
	"bytes"
	"cmp"
	"compress/gzip"
	"context"
	"encoding/base64"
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

type Addon struct {
	Name       string   `json:"name"`
	Title      string   `json:"displayName"`
	WorkshopID string   `json:"workshopId"`
	Type       string   `json:"type"` // map | addon
	Size       int64    `json:"size"`
	Maps       []string `json:"maps"`
}

const manifestPath = "addons/workshop_addons.json"

// manifest nhớ tên thật của các addon Workshop, vì file trên máy chủ chỉ mang số ID.
type manifest struct {
	Version   int                     `json:"version"`
	UpdatedAt time.Time               `json:"updatedAt"`
	Items     map[string]manifestItem `json:"items"`
}

type manifestItem struct {
	WorkshopID string `json:"workshopId"`
	Title      string `json:"title"`
}

var reWorkshopFile = regexp.MustCompile(`^workshop_(\d+)(?:_part\d+)?\.vpk$`)

func (a *App) listAddons(r *http.Request) (any, error) {
	sv, err := a.readyServer(r)
	if err != nil {
		return nil, err
	}
	list, err := a.addons(r.Context(), sv)
	return map[string]any{"addons": list}, err
}

func (a *App) addons(ctx context.Context, sv store.Server) ([]Addon, error) {
	out, err := a.game(ctx, sv, "addon_list", nil)
	if err != nil {
		return nil, err
	}
	var m manifest
	list, unknown := []Addon{}, []string{}
	for _, line := range strings.Split(string(out), "\n") {
		if b, ok := strings.CutPrefix(line, "manifest\t"); ok {
			b, _ := base64.StdEncoding.DecodeString(b)
			json.Unmarshal(b, &m)
			continue
		}
		f := strings.SplitN(line, "\t", 4)
		if len(f) != 4 {
			continue
		}
		x := Addon{Name: f[3], Type: "addon", Maps: vpkMaps(f[2])}
		x.Size, _ = strconv.ParseInt(f[0], 10, 64)
		if len(x.Maps) > 0 {
			x.Type = "map"
		}
		x.WorkshopID, x.Title = m.Items[x.Name].WorkshopID, m.Items[x.Name].Title
		if w := reWorkshopFile.FindStringSubmatch(x.Name); w != nil {
			x.WorkshopID = w[1]
			if t, ok := a.titles.Load(w[1]); ok && x.Title == "" {
				x.Title = t.(string)
			}
			if x.Title == "" {
				unknown = append(unknown, w[1])
			}
		}
		list = append(list, x)
	}
	if len(unknown) > 0 { // hỏi tên trên Steam; không được thì hiện tên file
		ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		items, _ := a.workshopItems(ctx, unknown)
		for _, it := range items {
			a.titles.Store(it.ID, it.Title)
			for i := range list {
				if list[i].WorkshopID == it.ID && list[i].Title == "" {
					list[i].Title = it.Title
				}
			}
		}
	}
	for i := range list {
		list[i].Title = cmp.Or(list[i].Title, list[i].Name)
	}
	return list, nil
}

// vpkMaps tìm các map trong mục lục của file .vpk (gzip + base64, rỗng nếu file không có map).
func vpkMaps(b64 string) []string {
	maps := []string{}
	b, err := base64.StdEncoding.DecodeString(b64)
	if err != nil || len(b) == 0 {
		return maps
	}
	z, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		return maps
	}
	tree, _ := io.ReadAll(io.LimitReader(z, 64<<20))
	next := func() (string, bool) {
		s, rest, ok := bytes.Cut(tree, []byte{0})
		tree = rest
		return string(s), ok && len(s) > 0
	}
	for {
		ext, ok := next()
		if !ok {
			break
		}
		for {
			dir, ok := next()
			if !ok {
				break
			}
			for {
				name, ok := next()
				if !ok {
					break
				}
				if len(tree) < 18 { // crc(4) preload(2) archive(2) offset(4) length(4) 0xffff(2)
					tree = nil
					break
				}
				skip := 18 + int(tree[4]) + int(tree[5])<<8
				tree = tree[min(skip, len(tree)):]
				if strings.EqualFold(ext, "bsp") && strings.EqualFold(strings.Trim(dir, "/ "), "maps") {
					maps = append(maps, name)
				}
			}
		}
	}
	slices.Sort(maps)
	return maps
}

func (a *App) removeAddon(r *http.Request) (any, error) {
	sv, err := a.readyServer(r)
	if err != nil {
		return nil, err
	}
	name := r.PathValue("name")
	if !reAnyAddon.MatchString(name) {
		return nil, httpErr{404, "Thao tác không hợp lệ."}
	}
	if _, err := a.game(r.Context(), sv, "addon_remove "+remote.Quote(name), nil); err != nil {
		return nil, err
	}
	a.editManifest(r.Context(), sv, func(m map[string]manifestItem) { delete(m, name) }) // chỉ là tên hiển thị
	return nil, nil
}

func (a *App) editManifest(ctx context.Context, sv store.Server, edit func(map[string]manifestItem)) error {
	defer a.lockFiles(sv.ID)()
	files, err := a.readFiles(ctx, sv, manifestPath)
	if err != nil {
		return err
	}
	var m manifest
	json.Unmarshal([]byte(files[manifestPath]), &m)
	if m.Items == nil {
		m.Items = map[string]manifestItem{}
	}
	edit(m.Items)
	m.Version, m.UpdatedAt = 1, time.Now().UTC()
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return a.writeFiles(ctx, sv, map[string]string{manifestPath: string(b)})
}

// ---- Steam Workshop ----

type workshopItem struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Size  int64  `json:"fileSize"`
}

const maxWorkshop = 60

var (
	reWorkshopLink = regexp.MustCompile(`(?:[?&]id=|^)(\d{5,20})(?:$|[&#])`)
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

func (a *App) workshopItems(ctx context.Context, ids []string) (out []workshopItem, err error) {
	var v struct {
		Response struct {
			Details []struct {
				ID     string      `json:"publishedfileid"`
				Result int         `json:"result"`
				App    int         `json:"consumer_app_id"`
				Title  string      `json:"title"`
				Size   json.Number `json:"file_size"`
			} `json:"publishedfiledetails"`
		} `json:"response"`
	}
	if err := a.steamAPI(ctx, "GetPublishedFileDetails", "itemcount", ids, &v); err != nil {
		return nil, err
	}
	for _, d := range v.Response.Details {
		if d.Result == 1 && d.App == 550 {
			n, _ := d.Size.Int64()
			out = append(out, workshopItem{d.ID, strings.TrimSpace(d.Title), n})
		}
	}
	return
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
				m[f] = manifestItem{it.ID, it.Title}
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
