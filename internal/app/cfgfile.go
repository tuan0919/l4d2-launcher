package app

import (
	"cmp"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Đọc và sửa file cấu hình của game mà không đụng tới ghi chú, thụt dòng hay các dòng khác.

// ---- File .cfg: mỗi dòng một lệnh ----

// reCfg: thụt dòng + "sm_cvar" nếu có, tên, khoảng trắng, phần còn lại.
var reCfg = regexp.MustCompile(`^(\s*(?:sm_cvar\s+)?)"?([A-Za-z0-9_]+)"?([ \t]+)(\S.*)$`)

type cfgLine struct{ pre, name, gap, val, tail string }

func parseCfgLine(line string) (x cfgLine, ok bool) {
	m := reCfg.FindStringSubmatch(line)
	if m == nil {
		return
	}
	x = cfgLine{pre: m[1], name: m[2], gap: m[3]}
	rest := m[4]
	if strings.HasPrefix(rest, "//") {
		return x, false // chỉ có tên, không có giá trị
	}
	if rest[0] == '"' {
		val, tail, closed := strings.Cut(rest[1:], `"`)
		if !closed {
			val = strings.TrimRight(val, "\r")
		}
		x.val, x.tail = val, tail
		return x, true
	}
	end := len(rest)
	if i := strings.Index(rest, "//"); i >= 0 {
		end = i
	}
	x.val = strings.TrimRight(rest[:end], " \t\r")
	x.tail = rest[len(x.val):]
	return x, true
}

func readCfg(text string) map[string]string {
	out := map[string]string{}
	for _, l := range strings.Split(text, "\n") {
		if x, ok := parseCfgLine(l); ok {
			out[strings.ToLower(x.name)] = x.val
		}
	}
	return out
}

// setCfg đổi mọi dòng đặt giá trị cho name; chưa có dòng nào thì thêm vào cuối (add là phần đứng trước tên).
func setCfg(text, name, val, add string) string {
	lines, found := strings.Split(text, "\n"), false
	for i, l := range lines {
		if x, ok := parseCfgLine(l); ok && strings.EqualFold(x.name, name) {
			lines[i], found = x.pre+x.name+x.gap+`"`+val+`"`+x.tail, true
		}
	}
	text = strings.Join(lines, "\n")
	if found {
		return text
	}
	eol := "\n"
	if strings.Contains(text, "\r\n") {
		eol = "\r\n"
	}
	if text != "" && !strings.HasSuffix(text, "\n") {
		text += eol
	}
	return text + add + name + ` "` + val + `"` + eol
}

type Cvar struct {
	Name  string `json:"name"`
	Value string `json:"value"`
	Desc  string `json:"desc"`
}

// parseCvars đọc file cấu hình của plugin; ghi chú ngay phía trên một ô là mô tả của ô đó.
func parseCvars(text string) (out []Cvar) {
	var desc []string
	for _, l := range strings.Split(text, "\n") {
		l = strings.TrimSpace(l)
		if c, ok := strings.CutPrefix(l, "//"); ok {
			c = strings.TrimSpace(strings.TrimLeft(c, "/"))
			if c != "" && c != "-" && !strings.Contains(c, "This file was auto-generated") && !strings.Contains(c, "ConVars for plugin") {
				desc = append(desc, c)
			}
			continue
		}
		if l == "" {
			continue
		}
		if x, ok := parseCfgLine(l); ok {
			out = append(out, Cvar{x.name, x.val, strings.Join(desc, " | ")})
		}
		desc = nil
	}
	return
}

// ---- File dữ liệu dạng KeyValues ----

type kvNode struct {
	key        string
	kids       []*kvNode
	leaf       bool
	val        string
	from, to   int // vị trí của giá trị trong file, tính cả dấu nháy
	keyAt, end int // vị trí của tên và của dấu } đóng
}

type kvToken struct {
	text     string
	kind     byte // 's' chữ, '{', '}'
	from, to int
}

func kvTokens(s string) (out []kvToken) {
	i := 0
	if strings.HasPrefix(s, "\ufeff") {
		i = 3
	}
	for i < len(s) {
		switch c := s[i]; {
		case c <= ' ':
			i++
		case strings.HasPrefix(s[i:], "//"):
			n := strings.IndexByte(s[i:], '\n')
			if n < 0 {
				return
			}
			i += n
		case c == '{' || c == '}':
			out = append(out, kvToken{string(c), c, i, i + 1})
			i++
		case c == '"':
			n := strings.IndexByte(s[i+1:], '"')
			if n < 0 {
				return
			}
			out = append(out, kvToken{s[i+1 : i+1+n], 's', i, i + n + 2})
			i += n + 2
		default:
			n := strings.IndexFunc(s[i:], func(r rune) bool { return r <= ' ' || r == '{' || r == '}' || r == '"' })
			if n < 0 {
				n = len(s) - i
			}
			out = append(out, kvToken{s[i : i+n], 's', i, i + n})
			i += n
		}
	}
	return
}

func parseKV(s string) *kvNode {
	root := &kvNode{end: len(s)}
	stack, toks := []*kvNode{root}, kvTokens(s)
	for i := 0; i < len(toks); i++ {
		top := stack[len(stack)-1]
		switch t := toks[i]; {
		case t.kind == '}':
			top.end = t.from
			if len(stack) > 1 {
				stack = stack[:len(stack)-1]
			}
		case t.kind == 's' && i+1 < len(toks) && toks[i+1].kind == '{':
			n := &kvNode{key: t.text, keyAt: t.from, end: len(s)}
			top.kids = append(top.kids, n)
			stack = append(stack, n)
			i++
		case t.kind == 's' && i+1 < len(toks) && toks[i+1].kind == 's':
			v := toks[i+1]
			top.kids = append(top.kids, &kvNode{key: t.text, keyAt: t.from, leaf: true, val: v.text, from: v.from, to: v.to})
			i++
		}
	}
	return root
}

// settings trả các khối con của "Settings", nơi plugin để cấu hình theo số người chơi.
func (n *kvNode) settings() (blocks []*kvNode) {
	for level := []*kvNode{n}; len(level) > 0; {
		var next []*kvNode
		for _, x := range level {
			if strings.EqualFold(x.key, "Settings") {
				for _, k := range x.kids {
					if !k.leaf {
						blocks = append(blocks, k)
					}
				}
				return
			}
			next = append(next, x.kids...)
		}
		level = next
	}
	return
}

func dataBlocks(text string) []string {
	names := []string{}
	for _, b := range parseKV(text).settings() {
		names = append(names, b.key)
	}
	rank := func(s string) (int, int) {
		if s == "default" {
			return 0, 0
		}
		if n, err := strconv.Atoi(s); err == nil {
			return 1, n
		}
		return 2, 0
	}
	slices.SortStableFunc(names, func(a, b string) int {
		x, m := rank(a)
		y, n := rank(b)
		return cmp.Or(cmp.Compare(x, y), cmp.Compare(m, n), strings.Compare(a, b))
	})
	return names
}

func findBlock(text, block string) *kvNode {
	for _, b := range parseKV(text).settings() {
		if b.key == block {
			return b
		}
	}
	return nil
}

func blockValues(text, block string) map[string]string {
	b := findBlock(text, block)
	if b == nil {
		return nil
	}
	out := map[string]string{}
	for _, k := range b.kids {
		if k.leaf {
			out[k.key] = k.val
		}
	}
	return out
}

// patchBlock đổi các ô trong một khối, ô chưa có thì thêm vào cuối khối. false: không có khối đó.
func patchBlock(text, block string, changes map[string]string) (string, bool) {
	b := findBlock(text, block)
	if b == nil {
		return text, false
	}
	type edit struct {
		from, to int
		text     string
	}
	var edits []edit
	seen, indent := map[string]bool{}, ""
	for _, k := range b.kids {
		if at := strings.LastIndexByte(text[:k.keyAt], '\n') + 1; indent == "" && strings.TrimSpace(text[at:k.keyAt]) == "" {
			indent = text[at:k.keyAt]
		}
		if v, ok := changes[k.key]; ok && k.leaf {
			edits, seen[k.key] = append(edits, edit{k.from, k.to, `"` + v + `"`}), true
		}
	}
	eol := "\n"
	if strings.Contains(text, "\r\n") {
		eol = "\r\n"
	}
	at := strings.LastIndexByte(text[:b.end], '\n') + 1 // đầu dòng của dấu }
	head := ""
	if strings.TrimSpace(text[at:b.end]) != "" {
		at, head = b.end, eol // dấu } nằm chung dòng với thứ khác
	} else if indent == "" {
		indent = text[at:b.end] + "    "
	}
	add := ""
	for _, k := range sortedKeys(changes) {
		if !seen[k] {
			add += indent + `"` + k + `"  "` + changes[k] + `"` + eol
		}
	}
	if add != "" {
		edits = append(edits, edit{at, at, head + add})
	}
	slices.SortFunc(edits, func(x, y edit) int { return y.from - x.from }) // sửa từ cuối lên để vị trí không lệch
	for _, e := range edits {
		text = text[:e.from] + e.text + text[e.to:]
	}
	return text, true
}

func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}
