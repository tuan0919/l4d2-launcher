#!/bin/bash
# Cài / cập nhật server L4D2 trên VPS Ubuntu. Chạy bằng root, tách khỏi phiên SSH
# (systemd-run) nên app trên Windows có thể tắt giữa chừng.
#
# Đầu vào : ./install.env (RUN_ID, SERVER_NAME, SERVER_PASSWORD, ADMIN_IDS, PUBLIC_IP,
#           GAME_DISK = ổ lưu trữ vừa gắn vào máy, rỗng nếu không có,
#           ONLY = "sourcemod", "fastdl" hoặc cả hai: chỉ cập nhật phần đó, rỗng là cài đầy đủ)
# Đầu ra  : ./state (RUN/STEP/RESULT/MSG), ./disk (tình trạng ổ lưu trữ) và ./install.log
# Mọi bước đều chạy lại được: hỏng ở đâu, bấm "Thử lại" là chạy tiếp.
set -uo pipefail
cd "$(dirname "$(readlink -f "$0")")"
BASE="$PWD"
# shellcheck disable=SC1091
. ./install.env

export HOME=/root
export L4D2_DIR=/root/l4d2-server
export DEBIAN_FRONTEND=noninteractive NEEDRESTART_MODE=a NEEDRESTART_SUSPEND=1
GAME="$L4D2_DIR/left4dead2"
STEP=prepare

write_state() { # $1=RESULT $2=MSG
  printf 'RUN=%s\nSTEP=%s\nRESULT=%s\nMSG=%s\n' "$RUN_ID" "$STEP" "$1" "${2:-}" > state.tmp
  mv -f state.tmp state
}
step() { STEP="$1"; echo; echo "=== [$STEP] $2"; write_state running "$2"; }
fail() { echo "!!! $1"; write_state error "$1"; exit 1; }
retry() { # $1=số lần, phần còn lại là lệnh
  local n="$1" i; shift
  for i in $(seq 1 "$n"); do
    "$@" && return 0
    echo "--- Lần $i/$n chưa được, thử lại sau $((i * 10)) giây"
    sleep $((i * 10))
  done
  return 1
}
has() { [ -z "${ONLY:-}" ] || [[ " $ONLY " == *" $1 "* ]]; }
revive() { [ -z "${ONLY:-}" ] || systemctl start l4d2; } # cập nhật nội dung bị lỗi: bật lại game vừa dừng
. ./content.sh
. ./disk.sh
trap disk_close EXIT
rm -f disk
apt_get() { apt-get -o DPkg::Lock::Timeout=600 -y "$@"; }

# ---------------------------------------------------------------- prepare
step prepare "Chuẩn bị Ubuntu"
[ "$(id -u)" = 0 ] || fail "Bộ cài cần quyền root."
command -v cloud-init >/dev/null && timeout 300 cloud-init status --wait >/dev/null 2>&1
if [ -d /root/l4d2-webapp ]; then # bản cũ của app cài thêm web quản trị; giờ app tự làm hết
  echo "Gỡ web quản trị không còn dùng."
  systemctl disable --now pm2-root 2>/dev/null
  command -v pm2 >/dev/null && pm2 kill >/dev/null 2>&1
  rm -f /etc/systemd/system/pm2-root.service; systemctl daemon-reload
  apt_get purge nodejs >/dev/null 2>&1
  rm -f /etc/apt/sources.list.d/nodesource.*
  rm -rf /usr/lib/node_modules /root/.pm2 /root/.npm /root/l4d2-webapp
fi
if [ -e dang-chep ]; then rm -rf "$L4D2_DIR" dang-chep; fi # lần trước dừng khi đang chép game
free_gb=$(df -BG --output=avail /root | tail -1 | tr -dc 0-9)
if [ ! -x "$L4D2_DIR/srcds_run" ] && [ "$free_gb" -lt 22 ]; then
  fail "Ổ đĩa chỉ còn ${free_gb} GB trống, cần ít nhất 22 GB."
fi
pkgs="ca-certificates curl zstd git rsync screen unzip bzip2 nginx ufw lib32gcc-s1 lib32stdc++6 lib32z1 libc6-i386"
if ! dpkg -s $pkgs >/dev/null 2>&1; then # đủ gói rồi thì khỏi phải chờ Ubuntu tự cập nhật xong
  dpkg --add-architecture i386
  retry 4 apt_get update || fail "Không cập nhật được danh sách gói Ubuntu."
  retry 3 apt_get install $pkgs || fail "Không cài được các gói cần thiết."
fi
if [ "$(swapon --show --noheadings | wc -l)" = 0 ] && [ ! -e /swapfile ]; then
  if fallocate -l 2G /swapfile && chmod 600 /swapfile && mkswap /swapfile >/dev/null && swapon /swapfile; then
    echo '/swapfile none swap sw 0 0' >> /etc/fstab
  else
    rm -f /swapfile; echo "Bỏ qua swap."
  fi
fi
ufw allow 22/tcp    >/dev/null || fail "Không cấu hình được tường lửa."
ufw allow 80/tcp    >/dev/null
ufw allow 27015/udp >/dev/null
ufw allow 27015/tcp >/dev/null
ufw --force enable  >/dev/null || fail "Không bật được tường lửa."

if [ -n "${ONLY:-}" ]; then # chỉ cập nhật nội dung: không đụng tới game
  [ -x "$L4D2_DIR/srcds_run" ] || fail "Máy chủ chưa có game. Bấm Cập nhật ở trang Server để cài lại."
else

# ---------------------------------------------------------------- steamcmd
step steamcmd "Cài SteamCMD"
[ -z "${GAME_DISK:-}" ] || disk_open "$GAME_DISK"
restoring=
if [ ! -x "$L4D2_DIR/srcds_run" ] && disk_ready; then # chép game ngay trong lúc cài SteamCMD
  echo "Bắt đầu chép game từ ổ lưu trữ."
  ( trap - EXIT; disk_restore ) & restoring=$!
fi
if [ ! -x /root/steamcmd.sh ]; then
  retry 4 bash -o pipefail -c 'curl -fsSL https://steamcdn-a.akamaihd.net/client/installer/steamcmd_linux.tar.gz | tar -xz -C /root' \
    || fail "Không tải được SteamCMD."
fi
retry 3 /root/steamcmd.sh +quit || echo "SteamCMD tự cập nhật chưa xong, sẽ thử tiếp ở bước sau."
mkdir -p /root/.steam/sdk32
ln -sf /root/linux32/steamclient.so /root/.steam/sdk32/steamclient.so

# ---------------------------------------------------------------- game
systemctl stop l4d2 2>/dev/null
if [ -n "$restoring" ]; then
  step game "Chép game từ ổ lưu trữ"
  if wait "$restoring"; then disk_src=disk; echo "Đã chép xong game từ ổ lưu trữ."
  else disk_note "bản game trên ổ bị hỏng, tải lại từ Steam."; fi
fi
if [ -x "$L4D2_DIR/srcds_run" ]; then step game "Kiểm tra game, chỉ tải phần mới"
else step game "Tải Left 4 Dead 2 từ Steam (khoảng 5 GB, bước lâu nhất)"; fi
fetch_game() { # $1 = windows | linux, $2 = validate để đọc lại toàn bộ file game
  local out="$BASE/steamcmd.out"
  /root/steamcmd.sh +force_install_dir "$L4D2_DIR" +@sSteamCmdForcePlatformType "$1" \
    +login anonymous +app_update 222860 ${2:-} +quit 2>&1 | tee "$out"
  grep -qE "Success! App '222860' (fully installed|already up to date)" "$out"
}
# Tài khoản ẩn danh tải thẳng bản Linux sẽ gặp "Invalid platform"; phải tải lượt
# "windows" trước rồi mới chuyển sang "linux". Máy đã có game thì chỉ hỏi Steam có bản mới không:
# đọc lại 10 GB trên ổ đĩa chậm mất hàng giờ, nên chỉ làm khi cách nhanh bị lỗi.
updated=
[ -x "$L4D2_DIR/srcds_run" ] && fetch_game linux && updated=1
if [ ! -x "$L4D2_DIR/srcds_run" ]; then
  retry 5 fetch_game windows validate || fail "Steam không tải được game (lượt 1). Bấm Thử lại sau vài phút."
  touch moi-tai
fi
[ -n "$updated" ] || retry 5 fetch_game linux validate || fail "Steam không tải được game (lượt 2). Bấm Thử lại sau vài phút."
[ -x "$L4D2_DIR/srcds_run" ] || fail "Tải xong nhưng thiếu file chạy server."
# moi-tai: game còn nguyên bản, chưa có plugin nào, nên được phép cất vào ổ lưu trữ.
if [ -e moi-tai ] && disk_mounted; then
  if ! disk_ready || ! grep -qx "BUILD=$(game_build)" "$DISK_DIR/ready"; then
    step game "Cất bản game vào ổ lưu trữ để lần sau cài nhanh"
    disk_save
  fi
fi
rm -f moi-tai
disk_close
fi

# ---------------------------------------------------------------- sourcemod
if has sourcemod; then
step sourcemod "Cài SourceMod và plugin"
KEEP="$BASE/keep"; . "$BASE/keep.sh"
if [ -n "${ONLY:-}" ]; then # tải về trước, mạng lỗi thì game vẫn chạy bản cũ
  repo=$(rev_repo plugins)
  [ ! -d "$repo/.git" ] || retry 3 git -C "$repo" fetch origin || fail "Không tải được plugin mới từ GitHub. Server vẫn chạy bản cũ."
  systemctl stop l4d2 2>/dev/null
fi
rev_begin plugins
config_save
retry 3 bash "$BASE/scripts/setup_sourcemod.sh" || { revive; fail "Không cài được SourceMod/plugin."; }
config_restore
plugin_apply
mkdir -p "$GAME/addons/sourcemod/configs/hostname"
printf '%s' "$SERVER_NAME" > "$GAME/addons/sourcemod/configs/hostname/server_hostname_27015.txt"
printf 'sv_password "%s"\n' "$SERVER_PASSWORD" > "$GAME/cfg/launcher.cfg"
sed -i -E 's/^(\s*sv_steamgroup\s+)"[0-9]+"/\1""/' "$GAME/cfg/server.cfg"
admins="$GAME/addons/sourcemod/configs/admins_simple.ini"
touch "$admins"; [ -z "$(tail -c1 "$admins")" ] || echo >> "$admins"
for id in $ADMIN_IDS; do
  grep -qF "\"$id\"" "$admins" || printf '"%s" "99:z"\n' "$id" >> "$admins"
done
rev_done plugins
fi

# ---------------------------------------------------------------- fastdl
if has fastdl; then
step fastdl "Cài máy chủ tải nội dung (FastDL)"
rev_begin fastdl
FASTDL_HOST="$PUBLIC_IP" FASTDL_URL="http://$PUBLIC_IP/fastdl/left4dead2" FASTDL_MODULES=fortnite_dances \
  retry 3 bash "$BASE/scripts/setup_fastdl.sh" || { ! has sourcemod || revive; fail "Không cài được FastDL."; }
rev_done fastdl
fi
if ! has sourcemod; then # chỉ FastDL: khỏi khởi động lại game
  write_state ok "Hoàn tất"
  echo "=== XONG"
  exit 0
fi

# Bộ đo cho tab Theo dõi. Hỏng thì server vẫn chạy bình thường, bấm cài lại trong app được.
(. "$BASE/metrics.sh"; metrics_setup "$BASE") || echo "Chưa cài được bộ đo, bỏ qua."

# ---------------------------------------------------------------- start
step start "Khởi động server game"
cat > /etc/systemd/system/l4d2.service <<UNIT
[Unit]
Description=Left 4 Dead 2 dedicated server
Wants=network-online.target
After=network-online.target

[Service]
Type=forking
Environment=HOME=/root
WorkingDirectory=$GAME
ExecStart=/usr/bin/screen -dmS l4d2 ../srcds_run -console -condebug -conclearlog -game left4dead2 -port 27015 -secure +map c2m1_highway +sv_setmax 31 -maxplayers 31 +sv_consistency 0 +exec fastdl.cfg +exec launcher.cfg -tickrate 100
Restart=on-failure
RestartSec=10

[Install]
WantedBy=multi-user.target
UNIT
systemctl daemon-reload
systemctl enable l4d2 >/dev/null 2>&1
systemctl restart l4d2 || fail "Không khởi động được server game."
bash "$BASE/scripts/wait_sourcemod_cfg.sh" || echo "SourceMod chưa sinh đủ file cấu hình, bỏ qua."

# ---------------------------------------------------------------- finish
step finish "Kiểm tra lần cuối"
for _ in $(seq 1 60); do
  ss -lnu | grep -q ':27015 ' && game_ok=1 && break
  sleep 2
done
[ "${game_ok:-0}" = 1 ] || fail "Server game không mở cổng 27015 sau 2 phút."
rm -f "$BASE/steamcmd.out"
write_state ok "Hoàn tất"
echo "=== XONG"
