# Ổ lưu trữ giữ bản game sạch (chưa có plugin, cấu hình hay mật khẩu nào) để máy mới chép ra
# thay vì tải lại từ Steam. install.sh nạp file này; mọi lỗi ở đây chỉ làm chậm, không làm hỏng
# việc cài: không dùng được ổ thì tải từ Steam.
#
# Trên ổ: l4d2-base-v1/{0..7}.tar.zst và file "ready" (ghi sau cùng) chứa BUILD và SAVED.
# 8 phần đọc song song: ổ HDD của CloudFly đọc một luồng chỉ được ~64 MB/s, 8 luồng ~260 MB/s.
DISK_MNT=/mnt/l4d2-game
DISK_LABEL=l4d2game
DISK_DIR="$DISK_MNT/l4d2-base-v1"
DISK_PARTS=8
disk_error= disk_foreign= disk_src=

game_build() { sed -nE 's/^\s*"buildid"\s+"([0-9]+)".*/\1/p' "$L4D2_DIR/steamapps/appmanifest_222860.acf" 2>/dev/null | head -1; }
disk_mounted() { mountpoint -q "$DISK_MNT"; }
disk_ready() { disk_mounted && [ -s "$DISK_DIR/ready" ]; }
disk_note() { disk_error="$1"; echo "--- Ổ lưu trữ: $1"; }

disk_open() { # $1 = đường dẫn ổ
  local dev i
  for i in $(seq 1 60); do [ -b "$1" ] && break; sleep 1; done
  [ -b "$1" ] || { disk_note "không thấy ổ trên máy này."; return 1; }
  dev=$(readlink -f "$1")
  disk_mounted && umount "$DISK_MNT"
  if [ -z "$(wipefs -n "$dev" 2>&1)" ]; then # trống hoàn toàn: không có phân vùng hay định dạng nào
    echo "Ổ lưu trữ còn trống, định dạng để dùng."
    mkfs.ext4 -q -F -m 0 -L "$DISK_LABEL" "$dev" || { disk_note "không định dạng được."; return 1; }
  elif [ "$(blkid -p -s LABEL -o value "$dev" 2>/dev/null)" != "$DISK_LABEL" ]; then
    disk_foreign=1; disk_note "có dữ liệu khác, app không đụng tới."; return 1
  fi
  echo 8192 > "/sys/block/$(basename "$dev")/queue/read_ahead_kb" 2>/dev/null
  mkdir -p "$DISK_MNT"
  mount -o noatime "$dev" "$DISK_MNT" 2>/dev/null || { e2fsck -p "$dev"; mount -o noatime "$dev" "$DISK_MNT"; } ||
    { disk_note "không mở được."; return 1; }
}

disk_restore() { # chép game từ ổ ra máy; hỏng thì bỏ cả hai bản để tải lại từ Steam
  touch "$BASE/dang-chep"
  mkdir -p "$L4D2_DIR"
  if seq 0 $((DISK_PARTS - 1)) | xargs -P "$DISK_PARTS" -I{} bash -c \
      'set -o pipefail; zstd -dcq "$2/{}.tar.zst" | tar -xf - --no-same-owner -C "$1"' _ "$L4D2_DIR" "$DISK_DIR" &&
      [ -x "$L4D2_DIR/srcds_run" ]; then
    touch "$BASE/moi-tai"; rm -f "$BASE/dang-chep"
    return 0
  fi
  rm -rf "$L4D2_DIR" "$BASE/dang-chep"; rm -f "$DISK_DIR/ready"
  return 1
}

disk_save() { # cất bản game vừa tải; chỉ gọi khi chưa cài plugin nào
  local new="$DISK_DIR.new" lists
  rm -rf "$new"
  [ "$(df -BM --output=avail "$DISK_MNT" | tail -1 | tr -dc 0-9)" -ge 6500 ] || rm -rf "$DISK_DIR"
  mkdir -p "$new" && lists=$(mktemp -d) || { disk_note "không ghi được."; return 1; }
  # Chia đều theo dung lượng để 8 phần chép ra xong gần như cùng lúc.
  (cd "$L4D2_DIR" && find . \( ! -type d -o -empty \) -printf '%s\t%P\n') | sort -rn |
    awk -F'\t' -v d="$lists" -v n="$DISK_PARTS" '{ m = 0; for (i = 1; i < n; i++) if (s[i]+0 < s[m]+0) m = i; s[m] += $1 + 4096; print $2 > (d "/" m) }'
  if seq 0 $((DISK_PARTS - 1)) | xargs -P 2 -I{} bash -c \
      'set -o pipefail; tar -C "$1" -cf - --no-recursion -T "$2/{}" | zstd -q -3 > "$3/{}.tar.zst"' _ "$L4D2_DIR" "$lists" "$new" &&
      sync -f "$new" && printf 'BUILD=%s\nSAVED=%s\n' "$(game_build)" "$(date -u +%FT%TZ)" > "$new/ready" &&
      rm -rf "$DISK_DIR" && mv "$new" "$DISK_DIR" && sync -f "$DISK_MNT"; then
    rm -rf "$lists"; return 0
  fi
  rm -rf "$lists" "$new"; disk_note "không cất được bản game (ổ đầy hoặc lỗi ghi)."
  return 1
}

disk_close() { # ghi lại tình trạng ổ cho app rồi tháo ra, an toàn khi gọi nhiều lần
  [ -n "${GAME_DISK:-}" ] || return 0
  {
    printf 'SRC=%s\nFOREIGN=%s\nERROR=%s\n' "$disk_src" "$disk_foreign" "$disk_error"
    if disk_mounted; then
      [ -s "$DISK_DIR/ready" ] && cat "$DISK_DIR/ready" && echo "GAME_KB=$(du -sk "$DISK_DIR" | cut -f1)"
      df -k --output=used,size "$DISK_MNT" | awk 'NR == 2 { print "USED_KB=" $1 "\nTOTAL_KB=" $2 }'
    fi
  } > "$BASE/disk.tmp"
  if disk_mounted; then umount "$DISK_MNT" || umount -l "$DISK_MNT"; fi
  mv -f "$BASE/disk.tmp" "$BASE/disk"
  GAME_DISK=
}
