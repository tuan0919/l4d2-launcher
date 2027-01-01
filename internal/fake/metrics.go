package fake

import (
	"fmt"
	"io"
	"math"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"
)

// metrics chạy khi exec đang giữ khoá. Nó giả các hàm của metrics.sh, số liệu lên xuống theo giờ thật cho giống máy đang chạy.
func (w *World) metrics(cmd string, ch ssh.Channel) uint32 {
	cmd = strings.TrimSuffix(strings.ReplaceAll(cmd, `'\''`, "'"), "'")
	call := cmd[strings.LastIndex(cmd, "\n")+1:]
	now := time.Now().Unix()
	wave := func(at int64, base, swing, period float64) float64 {
		return base + swing*math.Sin(float64(at)/period)*math.Cos(float64(at)/(period*0.37))
	}
	switch {
	case strings.Contains(call, "metrics_setup"):
		io.Copy(io.Discard, ch)
		if w.NoApt {
			io.WriteString(ch.Stderr(), "Ubuntu chưa cài được bộ đo phần cứng, thử lại sau vài phút.\n")
			return 1
		}
		w.NoMetrics, w.metricsAt = false, now
	case call == "metrics_read" && w.NoMetrics:
		io.WriteString(ch, "SETUP=need\n")
	case call == "metrics_read":
		cpu := wave(now, 38, 14, 9)
		fmt.Fprintf(ch, `l4d2_collected_at_seconds %d
l4d2_host_core_percent{cpu="0"} %.1f
l4d2_host_core_percent{cpu="1"} %.1f
l4d2_host_cpu_percent %.1f
l4d2_host_receive_bytes_per_second %.0f
l4d2_host_transmit_bytes_per_second %.0f
l4d2_plugin_installed 1
l4d2_process_cpu_percent %.1f
l4d2_process_memory_bytes 1.12e+09
l4d2_process_up 1
l4d2_process_uptime_seconds 19380
node_boot_time_seconds %d
node_filesystem_avail_bytes{device="/dev/vda1",fstype="ext4",mountpoint="/"} 2.1e+10
node_filesystem_size_bytes{device="/dev/vda1",fstype="ext4",mountpoint="/"} 4.2e+10
node_load1 0.62
node_load15 0.5
node_load5 0.55
node_memory_MemAvailable_bytes 2.3e+09
node_memory_MemTotal_bytes 4.1e+09
node_memory_SwapFree_bytes 0
node_memory_SwapTotal_bytes 0
node_time_seconds %d.5
`, now-2, cpu*1.5, cpu*0.5, cpu, wave(now, 48e3, 2e4, 7), wave(now, 190e3, 6e4, 7), cpu*1.6, now-200000, now)
		if w.Asleep {
			io.WriteString(ch, "l4d2_plugin_live 0\n")
			return 0
		}
		fmt.Fprintf(ch, `l4d2_plugin_live 1
l4d2_entities 1034
l4d2_entities_max 2048
l4d2_frame_gap_max_ms %.1f
l4d2_game_info{difficulty="Hard",map="c2m1_highway",mode="coop"} 1
l4d2_infected{class="common"} %.0f
l4d2_infected{class="hunter"} 1
l4d2_infected{class="tank"} 1
l4d2_infected{class="witch"} 1
l4d2_map_seconds 754
l4d2_players 3
l4d2_players_joining 1
l4d2_players_max 31
l4d2_tickrate %.1f
l4d2_tickrate_target 100
l4d2_player_connected_seconds{id="2",name="Coach \"B\""} 3720
l4d2_player_connected_seconds{id="5",name="<b>Ellis</b>"} 940
l4d2_player_health{id="2",name="Coach \"B\""} 86
l4d2_player_health{id="5",name="<b>Ellis</b>"} 240
l4d2_player_health{id="7",name="Rochelle"} 31
l4d2_player_health{id="9",name="Tank"} 5200
l4d2_player_info{bot="0",class="",id="2",name="Coach \"B\"",state="alive",team="2"} 1
l4d2_player_info{bot="0",class="",id="5",name="<b>Ellis</b>",state="down",team="2"} 1
l4d2_player_info{bot="1",class="",id="7",name="Rochelle",state="last",team="2"} 1
l4d2_player_info{bot="1",class="tank",id="9",name="Tank",state="alive",team="3"} 1
l4d2_player_loss_percent{id="2",name="Coach \"B\""} 0
l4d2_player_loss_percent{id="5",name="<b>Ellis</b>"} 2.5
l4d2_player_ping_ms{id="2",name="Coach \"B\""} %.0f
l4d2_player_ping_ms{id="5",name="<b>Ellis</b>"} %.0f
`, wave(now, 18, 6, 5), wave(now, 22, 8, 11), wave(now, 99, 1, 4), wave(now, 24, 4, 6), wave(now, 168, 20, 8))
	case strings.HasPrefix(call, "metrics_history "):
		var span, step int64
		fmt.Sscanf(call, "metrics_history %d %d", &span, &step)
		if w.NoMetrics || step == 0 {
			return 0
		}
		for at := (now - span) / step * step; at <= now; at += step {
			if at < w.metricsAt { // bộ đo mới cài, chưa có gì để kể
				continue
			}
			f := float64(span)
			cpu, busy := wave(at, 380, 150, f/22), (at-now+span) < span*3/10 || (at-now+span) > span*45/100
			tick, gap, people, ents := 990.0, wave(at, 20, 7, f/60), 3, 1000
			if !busy { // không có ai, game ngủ
				cpu, tick, gap, people, ents = 40, -1, -1, 0, -1
			}
			fmt.Fprintf(ch, "%d %.0f %.0f %.0f %.0f %.0f %.0f %.0f %d %d\n", at, cpu, wave(at, 440, 30, f/10), cpu*1.6, cpu*130, cpu*520, tick, gap, people, ents)
		}
	case call == "log_read console":
		for i := 12; i > 0; i-- {
			fmt.Fprintf(ch, "[launcher] %s dòng log mẫu số %d <không phải thẻ>\n", time.Unix(now/10*10-int64(i)*10, 0).Format("15:04:05"), i)
		}
	case call == "log_read system":
		io.WriteString(ch, "2027-01-01T08:00:00+0700 l4d2 systemd[1]: Started l4d2.service - Left 4 Dead 2 dedicated server.\n")
	}
	return 0
}
