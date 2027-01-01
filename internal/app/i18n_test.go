package app

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

var (
	reViet   = regexp.MustCompile(`[à-ỹđÀ-ỸĐ]`)
	reT      = regexp.MustCompile(`(?:\bt\(|\b[ld]:)\s*('(?:[^'\\]|\\.)*')`)
	reShell  = regexp.MustCompile(`(?m)(?:\bstep \w+|\bfail|\bwarn) "([^"]*)"`)
	reShVar  = regexp.MustCompile(`\$\{?\w+\}?`)
	reNote   = regexp.MustCompile(`disk_note "([^"]*)"`)
	reEcho   = regexp.MustCompile(`echo "([^"]*)" *>&2`)
	reTag    = regexp.MustCompile(`(?s)<[^>]*>`)
	reAttr   = regexp.MustCompile(`(?:placeholder|title|aria-label)="([^"]*)"`)
	reScript = regexp.MustCompile(`(?s)<(script|title)[^>]*>.*?</(script|title)>`)
)

// sourceStrings gom mọi câu tiếng Việt người dùng có thể thấy: từ Go, bộ cài và giao diện.
func sourceStrings(t *testing.T) map[string]string {
	out := map[string]string{} // câu -> nơi dùng
	add := func(s, where string) {
		s = strings.TrimSpace(strings.Join(strings.Fields(s), " "))
		if reViet.MatchString(s) {
			out[s] = where
		}
	}
	for _, dir := range []string{".", "../cloudfly", "../remote", "../steam", "../store"} {
		files, _ := filepath.Glob(filepath.Join(dir, "*.go"))
		for _, f := range files {
			if strings.HasSuffix(f, "_test.go") {
				continue
			}
			tree, err := parser.ParseFile(token.NewFileSet(), f, nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			ast.Inspect(tree, func(n ast.Node) bool {
				if l, ok := n.(*ast.BasicLit); ok && l.Kind == token.STRING {
					s, _ := strconv.Unquote(l.Value)
					if strings.Contains(s, "\n") { // đoạn lệnh shell: chỉ lấy câu báo lỗi
						for _, m := range reEcho.FindAllStringSubmatch(s, -1) {
							add(m[1], f)
						}
						return true
					}
					add(s, f)
				}
				return true
			})
		}
	}
	read := func(f string) string {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	for _, m := range reShell.FindAllStringSubmatch(read("payload/install.sh"), -1) {
		add(reShVar.ReplaceAllString(m[1], "%s"), "install.sh")
	}
	for _, m := range reNote.FindAllStringSubmatch(read("payload/disk.sh"), -1) {
		add(m[1], "disk.sh")
	}
	for _, m := range reEcho.FindAllStringSubmatch(read("payload/keep.sh"), -1) {
		add(reShVar.ReplaceAllString(m[1], "%s"), "keep.sh")
	}
	for _, m := range reEcho.FindAllStringSubmatch(read("payload/metrics.sh"), -1) {
		add(m[1], "metrics.sh")
	}
	for _, f := range []string{"ui/app.js", "ui/manage.js", "ui/workshop.js", "ui/monitor.js"} {
		for _, m := range reT.FindAllStringSubmatch(read(f), -1) {
			out[strings.ReplaceAll(strings.Trim(m[1], "'"), `\'`, "'")] = f // kể cả câu không dấu như "Chung"
		}
	}
	for _, p := range plans { // tên gói có thể không có dấu
		out[p.Title], out[p.Note] = "http.go", "http.go"
	}
	html := reScript.ReplaceAllString(read("ui/index.html"), "")
	for _, m := range reAttr.FindAllStringSubmatch(html, -1) {
		add(m[1], "index.html")
	}
	for _, s := range strings.Split(reTag.ReplaceAllString(html, "\x00"), "\x00") {
		add(strings.ReplaceAll(s, "&amp;", "&"), "index.html")
	}
	return out
}

// TestEnglishCoversEverything chặn việc thêm một câu tiếng Việt mà quên bản tiếng Anh.
func TestEnglishCoversEverything(t *testing.T) {
	src := sourceStrings(t)
	in, _ := json.Marshal(src)
	cmd := exec.Command("node", "../../tools/i18n-check.js")
	cmd.Stdin = strings.NewReader(string(in))
	out, err := cmd.CombinedOutput()
	if err != nil {
		if _, ok := err.(*exec.ExitError); !ok {
			t.Skip("máy này không có Node: ", err)
		}
		lines := strings.Split(strings.TrimSpace(string(out)), "\n")
		sort.Strings(lines)
		t.Fatalf("%d câu chưa có tiếng Anh trong ui/en.js:\n%s", len(lines), strings.Join(lines, "\n"))
	}
}
