package app

import (
	"bytes"
	"cmp"
	"compress/gzip"
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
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
	Preview    string   `json:"preview"`
	Updated    int64    `json:"updated"` // lần cập nhật gần nhất trên Workshop
	Outdated   bool     `json:"outdated"`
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
	Updated    int64  `json:"updated,omitempty"` // bản Workshop đã tải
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
	list, have, ids := []Addon{}, map[string]int64{}, []string{}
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
			// File tải từ trước chưa ghi bản nào thì lấy ngày file nằm trên máy chủ.
			at, _ := strconv.ParseInt(f[1], 10, 64)
			have[x.Name] = max(at, m.Items[x.Name].Updated)
		}
		if x.WorkshopID != "" && !slices.Contains(ids, x.WorkshopID) {
			ids = append(ids, x.WorkshopID)
		}
		list = append(list, x)
	}
	// Hỏi Steam tên, ảnh và ngày cập nhật; không được thì hiện những gì đã biết.
	info := a.workshopInfo(ctx, ids)
	for i := range list {
		x := &list[i]
		it, ok := info[x.WorkshopID]
		if !ok {
			continue
		}
		x.Title, x.Preview, x.Updated = cmp.Or(x.Title, it.Title), it.Preview, it.Updated
		at, ours := have[x.Name]
		x.Outdated = ours && it.Updated > at
	}
	for i := range list {
		list[i].Title = cmp.Or(list[i].Title, list[i].Name)
	}
	return list, nil
}

type cachedItem struct {
	workshopItem
	at time.Time
}

// workshopInfo đọc thông tin addon từ Steam và nhớ 10 phút, để mở lại tab không phải hỏi lại.
func (a *App) workshopInfo(ctx context.Context, ids []string) map[string]workshopItem {
	out, ask := map[string]workshopItem{}, []string{}
	for _, id := range ids {
		v, ok := a.items.Load(id)
		if ok {
			out[id] = v.(cachedItem).workshopItem
		}
		if !ok || time.Since(v.(cachedItem).at) > 10*time.Minute {
			ask = append(ask, id)
		}
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	for part := range slices.Chunk(ask, 100) {
		items, err := a.workshopItems(ctx, part)
		if err != nil {
			break
		}
		for _, it := range items {
			a.items.Store(it.ID, cachedItem{it, time.Now()})
			out[it.ID] = it
		}
	}
	return out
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
