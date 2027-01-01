#!/bin/bash
# Commit đang dùng của từng kho nội dung. install.sh nạp file này; app cũng gửi thẳng qua SSH để đọc.
#   $BASE/rev-plugins, $BASE/rev-fastdl   commit đã áp xong vào server
BASE=${BASE:-/root/l4d2-launcher}

rev_repo() {
  case "$1" in plugins) echo /root/l4d2-sourcemod ;; fastdl) echo /root/l4d2-fastdl-contents ;; esac
}

rev_git() { git -C "$(rev_repo "$1")" rev-parse HEAD 2>/dev/null; }

rev_read() {
  local k
  for k in plugins fastdl; do # máy cài từ bản app cũ chưa có file ghi lại: lấy theo kho
    echo "$k $(cat "$BASE/rev-$k" 2>/dev/null || rev_git "$k")"
  done
}

# Ghi commit cũ trước khi cập nhật, để lần cập nhật dở dang không bị coi là đã xong.
rev_begin() { [ -e "$BASE/rev-$1" ] || rev_git "$1" > "$BASE/rev-$1" || rm -f "$BASE/rev-$1"; }
rev_done() { rev_git "$1" > "$BASE/rev-$1" || rm -f "$BASE/rev-$1"; }
