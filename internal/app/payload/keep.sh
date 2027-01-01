#!/bin/bash
# Giữ lựa chọn của người dùng (plugin tắt/bật, plugin tự thêm, config đã sửa) qua mỗi lần cập nhật.
# install.sh nạp file này; app cũng gửi thẳng nội dung file này qua SSH khi quản lý plugin.
#
#   $KEEP/off/<đường dẫn>.smx   plugin đang tắt (dời khỏi thư mục plugins)
#   $KEEP/own/<tên>.smx         plugin người dùng tự thêm
#   $KEEP/edit/{mine,base}/...  config đã sửa, chờ trộn vào bản mới
KEEP=${KEEP:-/root/l4d2-launcher/keep}
GAME=${GAME:-/root/l4d2-server/left4dead2}
REPO=${REPO:-/root/l4d2-sourcemod}
PLUGINS=$GAME/addons/sourcemod/plugins

console() { # gõ một lệnh vào console game; server tắt thì bỏ qua
  screen -S l4d2 -p 0 -X stuff "$1"$'\n' >/dev/null 2>&1 || true
}

plugin_list() {
  mkdir -p "$KEEP/off" "$KEEP/own"
  [ -d "$PLUGINS" ] || { echo "Chưa có thư mục plugin." >&2; return 1; }
  find "$PLUGINS" -name '*.smx' -not -path '*/disabled/*' -printf 'on\t%s\t%P\n'
  find "$KEEP/off" -name '*.smx' -printf 'off\t%s\t%P\n'
  find "$KEEP/own" -name '*.smx' -printf 'own\t%s\t%P\n'
}

plugin_off() {
  [ -f "$PLUGINS/$1" ] || return 0
  console "sm plugins unload \"$1\""
  mkdir -p "$(dirname "$KEEP/off/$1")"
  mv -f "$PLUGINS/$1" "$KEEP/off/$1"
}

plugin_on() {
  [ -f "$KEEP/off/$1" ] || return 0
  mkdir -p "$(dirname "$PLUGINS/$1")"
  mv -f "$KEEP/off/$1" "$PLUGINS/$1"
  console "sm plugins load \"$1\""
}

plugin_add() { # nội dung file ở stdin
  mkdir -p "$KEEP/own" "$PLUGINS"
  local tmp; tmp=$(mktemp "$KEEP/own/.up.XXXXXX")
  cat > "$tmp"
  [ "$(head -c4 "$tmp")" = FFPS ] || { rm -f "$tmp"; echo "File tải lên bị hỏng." >&2; return 1; }
  chmod 644 "$tmp"
  mv -f "$tmp" "$KEEP/own/$1"
  rm -f "$KEEP/off/$1"
  console "sm plugins unload \"$1\""
  cp -f "$KEEP/own/$1" "$PLUGINS/$1"
  console "sm plugins load \"$1\""
}

plugin_remove() { # chỉ gỡ plugin người dùng tự thêm
  [ -f "$KEEP/own/$1" ] || { echo "Plugin này không phải do bạn thêm." >&2; return 1; }
  console "sm plugins unload \"$1\""
  rm -f "$KEEP/own/$1" "$KEEP/off/$1" "$PLUGINS/$1"
}

# Áp lại sau khi setup_sourcemod.sh dựng thư mục plugins mới.
plugin_apply() {
  local f p
  mkdir -p "$KEEP/off" "$KEEP/own" "$PLUGINS"
  for f in "$KEEP"/own/*.smx; do [ -f "$f" ] && cp -f "$f" "$PLUGINS/"; done
  (cd "$KEEP/off" && find . -name '*.smx' -printf '%P\0') | while IFS= read -r -d '' p; do
    if [ -f "$PLUGINS/$p" ]; then mv -f "$PLUGINS/$p" "$KEEP/off/$p" # giữ bản mới nhất, vẫn tắt
    else rm -f "$KEEP/off/$p"; fi # bộ plugin mới không còn plugin này
  done
}

# Trước khi cập nhật: chép ra các config khác với bản gốc đang dùng.
config_save() {
  [ -d "$KEEP/edit" ] && return 0 # lần cập nhật trước dở dang, bản đã lưu mới là bản đúng
  [ -d "$REPO/.git" ] && [ -d "$PLUGINS" ] || return 0
  local f
  rm -rf "$KEEP/edit.tmp"; mkdir -p "$KEEP/edit.tmp"
  (cd "$REPO" && git ls-files -z -- cfg addons/sourcemod/data addons/sourcemod/configs) | while IFS= read -r -d '' f; do
    case "$f" in *.cfg|*.txt|*.ini) ;; *) continue ;; esac
    [ -f "$GAME/$f" ] && [ -f "$REPO/$f" ] || continue
    cmp -s <(tr -d '\r' < "$REPO/$f") <(tr -d '\r' < "$GAME/$f") && continue
    mkdir -p "$KEEP/edit.tmp/base/$(dirname "$f")" "$KEEP/edit.tmp/mine/$(dirname "$f")"
    tr -d '\r' < "$REPO/$f" > "$KEEP/edit.tmp/base/$f"
    tr -d '\r' < "$GAME/$f" > "$KEEP/edit.tmp/mine/$f"
  done
  mv "$KEEP/edit.tmp" "$KEEP/edit"
}

# Sau khi cập nhật: trộn chỉnh sửa vào bản mới; chỗ nào cả hai cùng sửa thì giữ của người dùng.
config_restore() {
  [ -d "$KEEP/edit" ] || return 0
  [ -d "$KEEP/edit/mine" ] && (cd "$KEEP/edit/mine" && find . -type f -printf '%P\0') | while IFS= read -r -d '' f; do
    [ -f "$GAME/$f" ] || continue
    tr -d '\r' < "$GAME/$f" > "$KEEP/edit/new"
    if git merge-file -q --ours "$KEEP/edit/mine/$f" "$KEEP/edit/base/$f" "$KEEP/edit/new"; then
      cat "$KEEP/edit/mine/$f" > "$GAME/$f"
      echo "Giữ chỉnh sửa: $f"
    fi
  done
  rm -rf "$KEEP/edit"
}
