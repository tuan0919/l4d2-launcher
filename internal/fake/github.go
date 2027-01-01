package fake

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

// SHA là mã commit giả của một tiêu đề trong kho.
func SHA(repo, title string) string {
	h := sha1.Sum([]byte(repo + title))
	return hex.EncodeToString(h[:])
}

// Push thêm một commit mới vào kho ("plugins" hoặc "fastdl").
func (w *World) Push(repo, title string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.Commits[repo] = append([]string{title}, w.Commits[repo]...)
}

func (w *World) github(rw http.ResponseWriter, r *http.Request) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.NoGitHub {
		http.Error(rw, "{}", 403)
		return
	}
	key := ""
	switch {
	case strings.HasSuffix(r.URL.Path, "/l4d2-sourcemod/commits"):
		key = "plugins"
	case strings.HasSuffix(r.URL.Path, "/l4d2-fastdl-contents/commits"):
		key = "fastdl"
	default:
		http.NotFound(rw, r)
		return
	}
	out := []any{}
	for i, title := range w.Commits[key] {
		out = append(out, map[string]any{"sha": SHA(key, title), "commit": map[string]any{"message": title + "\n\nChi tiết.",
			"committer": map[string]any{"date": time.Now().Add(-time.Duration(i) * time.Hour)}}})
	}
	json.NewEncoder(rw).Encode(out)
}
