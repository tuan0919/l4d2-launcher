#!/bin/bash
# Các việc trên thư mục game mà app gửi qua SSH: đọc và ghi config, gõ lệnh vào console, addon.
# Đường dẫn luôn tính từ thư mục left4dead2.
GAME=${GAME:-/root/l4d2-server/left4dead2}
cd "$GAME" 2>/dev/null || { echo "Chưa có thư mục game." >&2; exit 1; }
shopt -s nullglob nocaseglob
VPK=1437209140 # 4 byte đầu của mọi file .vpk

say() { # mỗi dòng ở stdin là một lệnh console; dòng "@2" là chờ 2 giây
  local l
  while IFS= read -r l; do
    if [ "${l:0:1}" = @ ]; then sleep "${l:1}"; continue; fi
    screen -S l4d2 -p 0 -X stuff "$l"$'\n' >/dev/null 2>&1 </dev/null ||
      { echo "Game đang tắt nên không nhận lệnh. Khởi động lại game ở tab Máy chủ rồi thử lại." >&2; return 1; }
    sleep 0.06
  done
}

console_read() { # [số byte cũ in kèm]; gõ các lệnh ở stdin rồi in phần console.log mới
  local n old=${1:-100}
  n=$(stat -c%s console.log 2>/dev/null) || { echo "Game chưa ghi nhật ký console." >&2; return 1; }
  say || return 1
  sleep 1.5
  tail -c +$((n > old ? n - old + 1 : 1)) console.log | head -c 32768
}

files_get() { # đóng gói tar các file có thật, bỏ qua file thiếu
  local f have=()
  for f in "$@"; do [ -f "$f" ] && have+=("$f"); done
  [ ${#have[@]} -gt 0 ] || return 0
  tar -chf - -- "${have[@]}" || [ $? = 1 ] # 1: file đổi trong lúc đọc
}

files_put() { # nhận tar ở stdin; đứt giữa chừng thì tar báo lỗi và không file nào bị đổi
  local f
  tmp=$(mktemp -d .launcher-put.XXXXXX) || return 1
  trap 'rm -rf "$tmp"' EXIT
  tar -xf - -C "$tmp" --no-same-owner 2>/dev/null || { echo "Gửi file bị đứt giữa chừng, hãy thử lại." >&2; return 1; }
  while IFS= read -r -d '' f; do
    mkdir -p "$(dirname "$f")" || return 1
    [ ! -f "$f" ] || cp -p "$f" "$f.bak" || return 1
    chmod 644 "$tmp/$f" && mv -f "$tmp/$f" "$f" || return 1
  done < <(cd "$tmp" && find . -type f -printf '%P\0')
}

plugin_reload() { # nạp lại một plugin để nó đọc lại file dữ liệu; game tắt thì bỏ qua
  local p
  p=$(find addons/sourcemod/plugins -name "$1.smx" -not -path '*/disabled/*' -printf '%P\n' | head -n1)
  [ -z "$p" ] || printf 'sm plugins unload "%s"\nsm plugins load "%s"\n' "$p" "$p" | say 2>/dev/null
  return 0
}

addon_list() { # <kích thước> <ngày sửa> <mục lục vpk nếu có map: gzip + base64> <tên>
  local f s v t h b
  [ -f addons/workshop_addons.json ] && printf 'manifest\t%s\n' "$(base64 -w0 addons/workshop_addons.json)"
  for f in addons/*.vpk; do
    [ -f "$f" ] || continue
    b=; read -r s v t < <(od -An -tu4 -N12 "$f")
    case "$v" in 1) h=12 ;; 2) h=28 ;; *) h=0 ;; esac
    if [ "$s" = $VPK ] && [ $h -gt 0 ] && [ "${t:-0}" -lt 67108864 ] && vpk_tree "$f" $h "$t" | LC_ALL=C grep -qzxa maps; then
      b=$(vpk_tree "$f" $h "$t" | gzip -1 | base64 -w0)
    fi
    printf '%s\t%s\t%s\n' "$(stat -c $'%s\t%Y' "$f")" "$b" "${f#addons/}"
  done
}
vpk_tree() { dd if="$1" iflag=skip_bytes,count_bytes skip="$2" count="$3" bs=1M status=none 2>/dev/null; }

addon_remove() {
  [ -f "addons/$1" ] || { echo "Không còn file này trên server." >&2; return 1; }
  rm -f "addons/$1"
  echo update_addon_paths | say 2>/dev/null
  return 0
}

workshop_get() { # <id> <số byte>; in "p <byte đã tải>" mỗi giây, rồi "f <tên file>" cho từng addon
  local id=$1 pid f n=0 name
  mkdir -p /root/l4d2-launcher
  find /root/l4d2-launcher -maxdepth 1 -name 'ws.*' -mmin +720 -exec rm -rf {} +
  tmp=$(mktemp -d /root/l4d2-launcher/ws.XXXXXX) || return 1
  trap 'rm -rf "$tmp"' EXIT
  [ "$(df -PB1 . | awk 'NR==2{print $4}')" -gt $(($2 + 1073741824)) ] || { echo "Ổ đĩa trên máy chủ không đủ chỗ." >&2; return 1; }
  /root/steamcmd.sh +force_install_dir "$tmp" +login anonymous +workshop_download_item 550 "$id" validate +quit > "$tmp/log" 2>&1 </dev/null &
  pid=$!
  while kill -0 $pid 2>/dev/null; do
    echo "p $(du -sb "$tmp/steamapps" 2>/dev/null | cut -f1)" || { kill $pid; return 1; }
    sleep 1
  done
  # Tên file do người đăng đặt nên không dùng tới; chỉ giữ file đúng là .vpk.
  while IFS= read -r -d '' f; do
    [ "$(od -An -tu4 -N4 "$f" | tr -d ' ')" = $VPK ] || continue
    n=$((n + 1)); name=workshop_$id.vpk
    [ $n = 1 ] || name=workshop_${id}_part$n.vpk
    chmod 644 "$f" && mv -f "$f" "addons/$name" && echo "f $name" || return 1
  done < <(find "$tmp/steamapps/workshop/content" -type f -print0 2>/dev/null | sort -z)
  [ $n -gt 0 ] && return 0
  tr -d '\r' < "$tmp/log" | grep -a 'ERROR' | tail -n1 >&2
  echo "Steam không cho tải addon này (ID $id)." >&2
  return 1
}
