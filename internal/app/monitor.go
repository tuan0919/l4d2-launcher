package app

import (
	"archive/tar"
	"bytes"
	"context"
	_ "embed"
	"fmt"
	"math"
	"net"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"l4d2-launcher/internal/remote"
	"l4d2-launcher/internal/steam"
	"l4d2-launcher/internal/store"
)

// Tab Theo dõi: đọc số liệu Prometheus và log trên VPS qua SSH, không mở thêm cổng nào.

//go:embed payload/metrics.sh
var metricsSH string

func (a *App) metrics(ctx context.Context, sv store.Server, call string) ([]byte, error) {
	return a.sh(ctx, sv, metricsSH, call, nil)
}

type sample struct {
	name   string
	labels map[string]string
	value  float64
}

// parseProm đọc định dạng chữ của Prometheus, bỏ qua dòng hỏng.
func parseProm(text string) (out []sample) {
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || line[0] == '#' {
			continue
		}
		i := strings.IndexAny(line, "{ ")
		if i < 0 {
			continue
		}
		s, rest, ok := sample{name: line[:i], labels: map[string]string{}}, line[i:], true
		if rest[0] == '{' {
			rest = rest[1:]
			for ok && !strings.HasPrefix(rest, "}") {
				var key, val string
				if key, rest, ok = strings.Cut(rest, `="`); !ok {
					break
				}
				if val, rest, ok = promLabel(rest); ok {
					s.labels[strings.TrimLeft(key, ", ")] = val
				}
			}
			rest = strings.TrimPrefix(rest, "}")
		}
		f := strings.Fields(rest)
		if !ok || len(f) == 0 {
			continue
		}
		v, err := strconv.ParseFloat(f[0], 64)
		if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
			continue
		}
		s.value = v
		out = append(out, s)
	}
	return out
}

// promLabel đọc một giá trị nhãn tới dấu " đóng.
func promLabel(s string) (val, rest string, ok bool) {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		switch {
		case s[i] == '"':
			return b.String(), s[i+1:], true
		case s[i] == '\\' && i+1 < len(s):
			i++
			if s[i] == 'n' {
				b.WriteByte('\n')
			} else {
				b.WriteByte(s[i])
			}
		default:
			b.WriteByte(s[i])
		}
	}
	return "", "", false
}

type person struct {
	ID     string  `json:"id"`
	Name   string  `json:"name"`
	Team   string  `json:"team"` // 1 khán giả, 2 người sống sót, 3 quái
	Bot    bool    `json:"bot"`
	Class  string  `json:"class"`
	State  string  `json:"state"`
	Health float64 `json:"health"`
	Ping   float64 `json:"ping"`
	Loss   float64 `json:"loss"`
	Time   float64 `json:"time"`
}

type live struct {
	Setup  bool               `json:"setup"` // false: máy chủ chưa có bộ đo
	Age    float64            `json:"age"`   // số liệu cũ bao nhiêu giây, tính theo đồng hồ của VPS
	V      map[string]float64 `json:"v"`     // các số đơn lẻ
	Cores  []float64          `json:"cores"`
	Zombie map[string]float64 `json:"infected"`
	Map    string             `json:"map"`
	Mode   string             `json:"mode"`
	Level  string             `json:"difficulty"`
	People []person           `json:"people"`
	Answer bool               `json:"answer"` // game trả lời truy vấn từ bên ngoài, chỉ hỏi khi plugin im lặng
}

// Tên trong Prometheus -> tên ngắn gửi cho giao diện.
var liveNames = map[string]string{
	"node_memory_MemTotal_bytes": "ram_total", "node_memory_MemAvailable_bytes": "ram_free",
	"node_memory_SwapTotal_bytes": "swap_total", "node_memory_SwapFree_bytes": "swap_free",
	"node_filesystem_size_bytes": "disk_total", "node_filesystem_avail_bytes": "disk_free",
	"node_load1": "load1", "node_load5": "load5", "node_load15": "load15",
	"l4d2_host_cpu_percent": "cpu", "l4d2_host_receive_bytes_per_second": "rx", "l4d2_host_transmit_bytes_per_second": "tx",
	"l4d2_process_up": "up", "l4d2_process_cpu_percent": "game_cpu", "l4d2_process_memory_bytes": "game_ram", "l4d2_process_uptime_seconds": "game_uptime",
	"l4d2_plugin_installed": "plugin", "l4d2_plugin_live": "live",
	"l4d2_tickrate": "tickrate", "l4d2_tickrate_target": "tickrate_target", "l4d2_frame_gap_max_ms": "gap", "l4d2_map_seconds": "map_seconds",
	"l4d2_entities": "entities", "l4d2_entities_max": "entities_max",
	"l4d2_players": "players", "l4d2_players_joining": "joining", "l4d2_players_max": "players_max",
}

func readLive(text string) live {
	out := live{Setup: true, V: map[string]float64{}, Cores: []float64{}, Zombie: map[string]float64{}, People: []person{}}
	people, core := map[string]*person{}, map[int]float64{}
	var now, boot, at float64
	for _, s := range parseProm(text) {
		if k := liveNames[s.name]; k != "" {
			out.V[k] = s.value
			continue
		}
		if field, ok := strings.CutPrefix(s.name, "l4d2_player_"); ok {
			p := people[s.labels["id"]]
			if p == nil {
				p = &person{ID: s.labels["id"], Name: s.labels["name"]}
				people[p.ID] = p
			}
			switch field {
			case "info":
				p.Team, p.Bot, p.Class, p.State = s.labels["team"], s.labels["bot"] == "1", s.labels["class"], s.labels["state"]
			case "health":
				p.Health = s.value
			case "ping_ms":
				p.Ping = s.value
			case "loss_percent":
				p.Loss = s.value
			case "connected_seconds":
				p.Time = s.value
			}
			continue
		}
		switch s.name {
		case "node_time_seconds":
			now = s.value
		case "node_boot_time_seconds":
			boot = s.value
		case "l4d2_collected_at_seconds":
			at = s.value
			out.V["at"] = at
		case "l4d2_host_core_percent":
			if n, err := strconv.Atoi(s.labels["cpu"]); err == nil {
				core[n] = s.value
			}
		case "l4d2_infected":
			out.Zombie[s.labels["class"]] = s.value
		case "l4d2_game_info":
			out.Map, out.Mode, out.Level = s.labels["map"], s.labels["mode"], s.labels["difficulty"]
		}
	}
	out.Age, out.V["uptime"] = max(0, now-at), max(0, now-boot)
	for n := 0; n < len(core); n++ {
		out.Cores = append(out.Cores, core[n])
	}
	for _, p := range people {
		if p.Team != "" {
			out.People = append(out.People, *p)
		}
	}
	slices.SortFunc(out.People, func(a, b person) int { // người sống sót trước, người thật trước máy
		rank := func(p person) int {
			n := map[string]int{"2": 0, "4": 0, "3": 2, "1": 4}[p.Team]
			if p.Bot {
				n++
			}
			return n
		}
		if d := rank(a) - rank(b); d != 0 {
			return d
		}
		x, _ := strconv.Atoi(a.ID)
		y, _ := strconv.Atoi(b.ID)
		return x - y
	})
	return out
}

func (a *App) liveMetrics(r *http.Request) (any, error) {
	sv, err := a.readyServer(r)
	if err != nil {
		return nil, err
	}
	b, err := a.metrics(r.Context(), sv, "metrics_read")
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(string(b)) == "SETUP=need" {
		return live{}, nil
	}
	out := readLive(string(b))
	if out.V["up"] == 1 && out.V["live"] == 0 { // đang ngủ, đang nạp map hay bị treo: hỏi thẳng game
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if i, err := steam.Query(ctx, net.JoinHostPort(sv.IP, a.opt.GamePort)); err == nil {
			out.Answer, out.Map = true, i.Map
			out.V["players"] = float64(i.Players)
		}
	}
	return out, nil
}

// Khoảng xem -> số giây, số giây mỗi điểm.
var histRanges = map[string][2]int{"live": {300, 15}, "1h": {3600, 30}, "6h": {21600, 120}, "24h": {86400, 480}, "7d": {604800, 3600}}

func (a *App) metricsHistory(r *http.Request) (any, error) {
	sv, err := a.readyServer(r)
	if err != nil {
		return nil, err
	}
	rg, ok := histRanges[r.URL.Query().Get("range")]
	if !ok {
		return nil, bad("Khoảng thời gian không hợp lệ.")
	}
	b, err := a.metrics(r.Context(), sv, fmt.Sprintf("metrics_history %d %d", rg[0], rg[1]))
	if err != nil {
		return nil, err
	}
	return map[string]any{"step": rg[1], "seconds": rg[0], "rows": readHistory(string(b))}, nil
}

// readHistory: giờ, CPU %, RAM %, CPU game %, vào, ra, tickrate, khựng ms, số người, entity; null là không đo được.
func readHistory(text string) [][]*float64 {
	out := [][]*float64{}
	for _, line := range strings.Split(text, "\n") {
		f := strings.Fields(line)
		if len(f) != 10 {
			continue
		}
		row := make([]*float64, 10)
		for i, s := range f {
			v, err := strconv.ParseFloat(s, 64)
			if err != nil || v < 0 {
				continue
			}
			if i == 1 || i == 2 || i == 3 || i == 6 {
				v /= 10
			}
			row[i] = &v
		}
		if row[0] != nil {
			out = append(out, row)
		}
	}
	return out
}

func (a *App) serverLog(r *http.Request) (any, error) {
	sv, err := a.readyServer(r)
	if err != nil {
		return nil, err
	}
	kind := r.URL.Query().Get("kind")
	if !slices.Contains([]string{"console", "errors", "system"}, kind) {
		return nil, bad("Loại log không hợp lệ.")
	}
	b, err := a.metrics(r.Context(), sv, "log_read "+kind)
	return map[string]string{"text": strings.ToValidUTF8(string(b), "")}, err
}

// setupMetrics cài bộ đo cho server dựng bằng bản app cũ, hoặc cài lại khi bộ đo hỏng.
func (a *App) setupMetrics(r *http.Request) (any, error) {
	sv, err := a.readyServer(r)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	for _, name := range []string{"metrics.sh", "launcher_metrics.smx"} {
		b, err := payloadFS.ReadFile("payload/" + name)
		if err != nil {
			return nil, err
		}
		if strings.HasSuffix(name, ".sh") {
			b = bytes.ReplaceAll(b, []byte("\r"), nil)
		}
		tw.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(b))})
		tw.Write(b)
	}
	tw.Close()
	dir := remote.Quote(a.opt.RemoteDir + "/metrics")
	_, err = a.shWithin(r.Context(), 6*time.Minute, sv, metricsSH, fmt.Sprintf("mkdir -p %s && tar -xf - -C %s && metrics_setup %s", dir, dir, dir), &buf)
	return nil, err
}
