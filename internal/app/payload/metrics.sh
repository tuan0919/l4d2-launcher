#!/bin/bash
# Theo dõi máy và game. node_exporter đo phần cứng, plugin launcher_metrics đo trong game, còn vòng lặp
# ở đây gom lại mỗi 3 giây và giữ lịch sử 7 ngày. Mọi thứ chỉ nghe ở 127.0.0.1, app đọc qua SSH.
GAME=${GAME:-/root/l4d2-server/left4dead2}
MET_DIR=${MET_DIR:-/var/lib/l4d2-metrics}                  # lịch sử
MET_PROM=${MET_PROM:-/var/lib/prometheus/node-exporter}    # node_exporter đọc các file .prom ở đây
MET_URL=${MET_URL:-http://127.0.0.1:9100/metrics}
MET_BIN=/usr/local/lib/l4d2-metrics.sh

metrics_setup() { # $1 = thư mục có metrics.sh và launcher_metrics.smx
  local log=/var/log/l4d2-metrics-setup.log unit=/etc/systemd/system
  export DEBIAN_FRONTEND=noninteractive NEEDRESTART_MODE=a NEEDRESTART_SUSPEND=1
  # Có file này trước khi cài thì exporter không mở cổng ra ngoài dù chỉ một lúc.
  mkdir -p $unit/prometheus-node-exporter.service.d "$MET_DIR" &&
  cat > $unit/prometheus-node-exporter.service.d/l4d2.conf <<UNIT || return 1
[Service]
ExecStart=
ExecStart=/usr/bin/prometheus-node-exporter --web.listen-address=127.0.0.1:9100 --collector.textfile.directory=$MET_PROM --collector.disable-defaults --collector.cpu --collector.diskstats --collector.filesystem --collector.loadavg --collector.meminfo --collector.netdev --collector.stat --collector.textfile --collector.time --collector.uname --collector.vmstat
UNIT
  if ! dpkg -s prometheus-node-exporter >/dev/null 2>&1; then
    local get="apt-get -y -o DPkg::Lock::Timeout=90 --no-install-recommends install prometheus-node-exporter"
    $get > $log 2>&1 </dev/null || { apt-get -o DPkg::Lock::Timeout=90 update >> $log 2>&1 </dev/null; $get >> $log 2>&1 </dev/null; } ||
      { echo "Ubuntu chưa cài được bộ đo phần cứng, thử lại sau vài phút." >&2; return 1; }
  fi
  mkdir -p "$MET_PROM" && install -m 755 "$1/metrics.sh" $MET_BIN || return 1
  cat > $unit/l4d2-metrics.service <<UNIT || return 1
[Unit]
Description=L4D2 Launcher metrics
After=network.target

[Service]
ExecStart=/bin/bash $MET_BIN loop
Restart=always
RestartSec=5
Nice=10
MemoryMax=64M

[Install]
WantedBy=multi-user.target
UNIT
  systemctl daemon-reload
  systemctl enable prometheus-node-exporter l4d2-metrics >/dev/null 2>&1
  systemctl restart prometheus-node-exporter l4d2-metrics ||
    { echo "Bộ đo đã cài nhưng không chạy được." >&2; return 1; }
  if [ -d "$GAME/addons/sourcemod/plugins" ]; then
    install -m 644 "$1/launcher_metrics.smx" "$GAME/addons/sourcemod/plugins/launcher_metrics.smx" || return 1
    screen -S l4d2 -p 0 -X stuff $'sm plugins load launcher_metrics\nsm plugins reload launcher_metrics\n' >/dev/null 2>&1 </dev/null
  fi
  return 0
}

metrics_read() { # in số liệu mới nhất theo định dạng Prometheus
  [ -e /etc/systemd/system/l4d2-metrics.service ] || { echo "SETUP=need"; return 0; }
  curl -fsS -m 5 "$MET_URL" 2>/dev/null | LC_ALL=C grep -E '^(l4d2_|node_memory_(MemTotal|MemAvailable|SwapTotal|SwapFree)_bytes|node_filesystem_(size|avail)_bytes\{.*mountpoint="/"|node_load(1|5|15) |node_boot_time_seconds|node_time_seconds)' ||
    { echo "Bộ đo trên máy chủ không trả lời." >&2; return 1; }
}

# Mỗi dòng lịch sử: giờ, CPU ‰, RAM ‰, CPU game ‰ của một nhân, byte vào/giây, byte ra/giây, tickrate x10,
# khựng lâu nhất (ms), số người, số entity. -1 là không đo được, ví dụ game đang ngủ.
metrics_history() { # <số giây gần nhất> <số giây mỗi điểm>: trung bình từng khoảng, riêng cột khựng và số người lấy cao nhất
  [ -f "$MET_DIR/history" ] || return 0
  tail -n $(($1 / 15 + 20)) "$MET_DIR/history" | awk -v from=$(($(date +%s) - $1)) -v step="$2" '
    function out(i, s) { if (at == "") return
      s = at; for (i = 2; i <= 10; i++) s = s " " (n[i] ? (i == 8 || i == 9 ? v[i] : sprintf("%.0f", v[i] / n[i])) : -1)
      print s; split("", v); split("", n) }
    NF == 10 && $1 >= from { b = $1 - $1 % step; if (b != at) { out(); at = b }
      for (i = 2; i <= 10; i++) if ($i >= 0) { if (i == 8 || i == 9) { if ($i > v[i] + 0) v[i] = $i + 0; else v[i] += 0 } else v[i] += $i; n[i]++ } }
    END { out() }'
}

log_read() { # console | errors | system
  local f
  case "$1" in
    console) f=$GAME/console.log ;;
    errors) f=$(ls -t "$GAME"/addons/sourcemod/logs/errors_*.log 2>/dev/null | head -n1) ;;
    system) { journalctl -u l4d2 -u l4d2-metrics -n 60 --no-pager -o short-iso
              journalctl -k -n 400 --no-pager -o short-iso | grep -iE 'out of memory|oom-kill|killed process|segfault|I/O error' | tail -n 20
            } 2>/dev/null | grep -v '^-- ' | sort; return 0 ;;
  esac
  [ -f "$f" ] && tail -c 24576 "$f" | iconv -c -f utf-8 -t utf-8 | tr -d '\000-\010\013-\037'
  return 0
}

metrics_tick() { # đo một lần: đặt các biến m_* và ghi file .prom
  local l a i t idle dt di cores='' pid='' st rx=0 tx=0 tmp=$MET_PROM/.l4d2.$$ now=$EPOCHSECONDS us=${EPOCHREALTIME/[.,]/} src=$GAME/addons/sourcemod/data/launcher_metrics.prom
  while read -r l a; do
    case $l in cpu*) ;; *) break ;; esac
    set -- $a
    t=$(($1 + $2 + $3 + $4 + $5 + $6 + $7 + $8)) idle=$(($4 + $5))
    dt=$((t - ${p_t[$l]:-$t})) di=$((idle - ${p_i[$l]:-$idle})) p_t[$l]=$t p_i[$l]=$idle
    i=0; [ $dt -gt 0 ] && i=$(((dt - di) * 1000 / dt)); [ $i -ge 0 ] || i=0
    if [ $l = cpu ]; then m_cpu=$i m_dt=$dt m_n=0
    else m_n=$((m_n + 1)); cores+="l4d2_host_core_percent{cpu=\"${l#cpu}\"} $((i / 10)).$((i % 10))"$'\n'; fi
  done < /proc/stat

  m_game=-1 m_rss=0 m_up=0
  pid=$(pidof -s srcds_linux) && st=$(< /proc/$pid/stat) 2>/dev/null && [ -n "$st" ] && {
    set -- ${st##*) }
    m_up=1 t=$((${12} + ${13})) m_start=${20} m_rss=$((${22} * 4096)) m_game=0
    [ "$pid" = "$p_pid" ] && [ $m_dt -gt 0 ] && m_game=$(((t - p_g) * m_n * 1000 / m_dt))
    p_pid=$pid p_g=$t
  }
  while IFS=': ' read -r l a; do
    case $l in lo | Inter-* | face*) continue ;; esac
    set -- $a; rx=$((rx + $1)) tx=$((tx + $9))
  done < /proc/net/dev
  m_rx=0 m_tx=0 dt=$((us - ${p_us:-us}))
  [ $dt -gt 0 ] && m_rx=$(((rx - p_rx) * 1000000 / dt)) m_tx=$(((tx - p_tx) * 1000000 / dt))
  [ $m_rx -ge 0 ] || m_rx=0; [ $m_tx -ge 0 ] || m_tx=0
  p_us=$us p_rx=$rx p_tx=$tx

  m_ram=0 t=0
  while read -r l a i; do
    case $l in MemTotal:) t=$a ;; MemAvailable:) m_ram=$(((t - a) * 1000 / t)); break ;; esac
  done < /proc/meminfo

  # Plugin ghi đều mỗi 3 giây. File cũ nghĩa là game đang ngủ vì không có ai, đang đổi map hoặc bị treo.
  m_rate=-1 m_gap=-1 m_people=0 m_ents=-1 m_live=0
  if [ $m_up = 1 ] && [ -f "$src" ] && [ $((now - $(stat -c %Y "$src"))) -le 9 ]; then
    m_live=1
    while read -r l a; do
      case $l in
        l4d2_tickrate) m_rate=${a/./} ;;
        l4d2_frame_gap_max_ms) m_gap=${a%.*} ;;
        l4d2_players) m_people=$a ;;
        l4d2_entities) m_ents=$a ;;
      esac
    done < "$src"
  fi
  {
    printf 'l4d2_collected_at_seconds %s\nl4d2_host_cpu_percent %s\n%s' $now $((m_cpu / 10)).$((m_cpu % 10)) "$cores"
    printf 'l4d2_host_receive_bytes_per_second %s\nl4d2_host_transmit_bytes_per_second %s\n' $m_rx $m_tx
    printf 'l4d2_process_up %s\nl4d2_plugin_installed %s\nl4d2_plugin_live %s\n' $m_up "$([ -f "$src" ] && echo 1 || echo 0)" $m_live
    if [ $m_up = 1 ]; then
      printf 'l4d2_process_cpu_percent %s\nl4d2_process_memory_bytes %s\n' $((m_game / 10)).$((m_game % 10)) $m_rss
      read -r t _ < /proc/uptime
      printf 'l4d2_process_uptime_seconds %s\n' $((${t%.*} - m_start / 100))
    fi
    if [ $m_live = 1 ]; then iconv -c -f utf-8 -t utf-8 "$src"; fi # một ký tự hỏng là node_exporter bỏ cả file
  } > "$tmp" && chmod 644 "$tmp" && mv -f "$tmp" "$MET_PROM/l4d2.prom"
}

metrics_loop() {
  declare -A p_t p_i
  local k=0 rows=0 c=0 r=0 g=0 gn=0 rx=0 tx=0 tr=0 trn=0 gap=-1 pp=0 en=0 p_pid='' p_g=0 p_us='' p_rx=0 p_tx=0
  mkdir -p "$MET_DIR" "$MET_PROM"
  rm -f "$MET_PROM"/.l4d2.*
  metrics_tick
  while sleep 3; do
    metrics_tick
    k=$((k + 1)) c=$((c + m_cpu)) r=$((r + m_ram)) rx=$((rx + m_rx)) tx=$((tx + m_tx))
    [ $m_game -ge 0 ] && g=$((g + m_game)) gn=$((gn + 1))
    [ $m_live = 1 ] && tr=$((tr + m_rate)) en=$m_ents trn=$((trn + 1))
    [ $m_gap -gt $gap ] && gap=$m_gap; [ $m_people -gt $pp ] && pp=$m_people
    [ $k -ge 5 ] || continue
    [ $gn -gt 0 ] && g=$((g / gn)) || g=-1
    [ $trn -gt 0 ] && tr=$((tr / trn)) || { tr=-1 en=-1; }
    echo "$EPOCHSECONDS $((c / k)) $((r / k)) $g $((rx / k)) $((tx / k)) $tr $gap $pp $en" >> "$MET_DIR/history"
    k=0 c=0 r=0 g=0 gn=0 rx=0 tx=0 tr=0 trn=0 gap=-1 pp=0 en=0 rows=$((rows + 1))
    if [ $((rows % 240)) = 0 ]; then # mỗi giờ cắt bớt, giữ 7 ngày
      tail -n 40320 "$MET_DIR/history" > "$MET_DIR/history.new" && mv -f "$MET_DIR/history.new" "$MET_DIR/history"
    fi
  done
}

if [ "${1:-}" = loop ]; then metrics_loop; fi
