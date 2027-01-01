package fake

import (
	"archive/tar"
	"bufio"
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"
)

var reSetCvar = regexp.MustCompile(`^sm_cvar (\w+) "?([^"]*)"?$`)

// game làm đúng phần việc của game.sh mà app nhìn thấy được.
func (w *World) game(cmd string, ch ssh.Channel) uint32 {
	cmd = strings.TrimSuffix(strings.ReplaceAll(cmd, `'\''`, "'"), "'")
	call, args, _ := strings.Cut(cmd[strings.LastIndex(cmd, "\n")+1:], " ")
	say := func() (n int) {
		for sc := bufio.NewScanner(ch); sc.Scan(); n++ {
			w.Console = append(w.Console, sc.Text())
		}
		return
	}
	switch call {
	case "files_get":
		pats := strings.Fields(args)
		if strings.HasPrefix(args, "'") {
			pats = []string{strings.Trim(args, "'")}
		}
		tw := tar.NewWriter(ch)
		for name, text := range w.Game {
			if slices.ContainsFunc(pats, func(p string) bool { ok, _ := path.Match(p, name); return ok }) {
				tw.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(text))})
				io.WriteString(tw, text)
			}
		}
		tw.Close()
	case "files_put":
		for tr := tar.NewReader(ch); ; {
			h, err := tr.Next()
			if err != nil {
				return 0
			}
			b, _ := io.ReadAll(tr)
			w.Game[h.Name] = string(b)
		}
	case "say":
		say()
	case "console_read":
		at := len(w.Console)
		say()
		for _, name := range w.Console[at:] {
			val := ""
			for _, l := range strings.Split(w.Game["cfg/server.cfg"], "\n") {
				if f := strings.Fields(strings.TrimPrefix(strings.TrimSpace(l), "sm_cvar ")); len(f) > 1 && f[0] == name {
					val = strings.Trim(f[1], `"`)
				}
			}
			for _, l := range w.Console[:at] {
				if m := reSetCvar.FindStringSubmatch(l); m != nil && m[1] == name {
					val = m[2]
				}
			}
			fmt.Fprintf(ch, "\"%s\" = \"%s\"\n notify\n", name, val)
		}
	case "plugin_reload":
		w.Console = append(w.Console, "reload "+args)
	case "addon_list":
		if m, ok := w.Game["addons/workshop_addons.json"]; ok {
			fmt.Fprintf(ch, "manifest\t%s\n", base64.StdEncoding.EncodeToString([]byte(m)))
		}
		for name, size := range w.Addons {
			tree := ""
			if strings.HasPrefix(name, "workshop_") {
				tree = mapTree(strings.TrimSuffix(name, ".vpk"))
			}
			fmt.Fprintf(ch, "%d\t%d\t%s\t%s\n", size, time.Now().Unix(), tree, name)
		}
	case "addon_remove":
		name := strings.Trim(args, "'")
		if _, ok := w.Addons[name]; !ok {
			fmt.Fprintln(ch.Stderr(), "Không còn file này trên server.")
			return 1
		}
		delete(w.Addons, name)
	case "workshop_get":
		id, size, _ := strings.Cut(args, " ")
		if strings.HasSuffix(id, "404") {
			fmt.Fprintln(ch.Stderr(), "Steam không cho tải addon này (ID "+id+").")
			return 1
		}
		n, _ := strconv.Atoi(size)
		for i := range 5 {
			fmt.Fprintf(ch, "p %d\n", n*i/4)
			w.mu.Unlock()
			time.Sleep(w.StepTime)
			w.mu.Lock()
		}
		w.Addons["workshop_"+id+".vpk"] = n
		fmt.Fprintf(ch, "f workshop_%s.vpk\n", id)
	}
	return 0
}

// mapTree là mục lục .vpk có một map và một ảnh, đã nén như game.sh gửi về.
func mapTree(name string) string {
	entry := append(make([]byte, 16), 0xff, 0xff)
	entry[4] = 3 // 3 byte preload nằm ngay sau mục
	var t, z bytes.Buffer
	t.WriteString("vtf\x00materials/maps\x00anh\x00" + string(entry) + "abc\x00\x00")
	t.WriteString("bsp\x00maps\x00" + name + "\x00" + string(entry) + "abc\x00\x00\x00")
	g := gzip.NewWriter(&z)
	g.Write(t.Bytes())
	g.Close()
	return base64.StdEncoding.EncodeToString(z.Bytes())
}

// steamAPI giả: ID 900… là bộ sưu tập hai addon, ID 800… là addon của game khác.
func steamAPI(rw http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	var out []string
	coll := strings.Contains(r.URL.Path, "GetCollectionDetails")
	for i := 0; r.Form.Has(fmt.Sprintf("publishedfileids[%d]", i)); i++ {
		id := r.Form.Get(fmt.Sprintf("publishedfileids[%d]", i))
		switch {
		case coll && strings.HasPrefix(id, "900"):
			out = append(out, fmt.Sprintf(`{"publishedfileid":%q,"result":1,"children":[{"publishedfileid":"1234501","filetype":0},{"publishedfileid":"1234502","filetype":0}]}`, id))
		case coll:
			out = append(out, fmt.Sprintf(`{"publishedfileid":%q,"result":9}`, id))
		default:
			app := 550
			if strings.HasPrefix(id, "800") {
				app = 4000
			}
			out = append(out, fmt.Sprintf(`{"publishedfileid":%q,"result":1,"consumer_app_id":%d,"title":"Addon %s","file_size":"350000000"}`, id, app, id))
		}
	}
	key := map[bool]string{true: "collectiondetails", false: "publishedfiledetails"}[coll]
	fmt.Fprintf(rw, `{"response":{"result":1,%q:[%s]}}`, key, strings.Join(out, ","))
}
