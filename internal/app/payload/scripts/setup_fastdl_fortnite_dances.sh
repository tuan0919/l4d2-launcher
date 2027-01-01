#!/bin/bash
set -euo pipefail

L4D2_DIR=${L4D2_DIR:-"/root/l4d2-server"}
CLONE_DIR=${FASTDL_CLONE_DIR:-${CLONE_DIR:-"/root/l4d2-fastdl-contents"}}
WEB_ROOT=${FASTDL_WEB_ROOT:-${WEB_ROOT:-"/var/www/fastdl/left4dead2"}}
MODULE_DIR="$CLONE_DIR/fortnite_dances"
ASSET_DIRS=(materials models particles sound maps scripts resource media scenes)

sync_asset_tree() {
  local source_base="$1"
  local target_base="$2"
  local exclude_bz2="$3"
  local asset_dir

  for asset_dir in "${ASSET_DIRS[@]}"; do
    if [ ! -d "$source_base/$asset_dir" ]; then
      continue
    fi

    mkdir -p "$target_base/$asset_dir"

    if [ "$exclude_bz2" = "1" ]; then
      rsync -a --exclude='*.bz2' "$source_base/$asset_dir/" "$target_base/$asset_dir/"
    else
      rsync -a "$source_base/$asset_dir/" "$target_base/$asset_dir/"
    fi
  done
}

if [ ! -d "$MODULE_DIR" ]; then
  echo "[FASTDL:fortnite_dances] ERROR: missing module directory: $MODULE_DIR" >&2
  exit 1
fi

echo "[FASTDL:fortnite_dances] Syncing public files..."
mkdir -p "$WEB_ROOT"
sync_asset_tree "$MODULE_DIR" "$WEB_ROOT" "0"

echo "[FASTDL:fortnite_dances] Syncing raw files into game directory..."
mkdir -p "$L4D2_DIR/left4dead2"
sync_asset_tree "$MODULE_DIR" "$L4D2_DIR/left4dead2" "1"

if [ -f "$WEB_ROOT/sound/kodua/fortnite_emotes/ninja_dance_01.mp3.bz2" ]; then
  echo "[FASTDL:fortnite_dances] Sample .bz2 file staged."
else
  echo "[FASTDL:fortnite_dances] WARNING: sample .bz2 file was not staged. Check module content."
fi
