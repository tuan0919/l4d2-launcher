#!/bin/bash
set -e

L4D2_DIR=${L4D2_DIR:-"/root/l4d2-server"}
REPO_URL="https://github.com/tuan0919/l4d2-sourcemod.git"
CLONE_DIR="/root/l4d2-sourcemod"

echo "=========================================="
echo "    Setting up SourceMod...               "
echo "=========================================="

if command -v dos2unix &> /dev/null; then
  # Ensure the script itself doesn't have CR/LF issues which can cause bugs
  echo "[SM] Ensuring script execution environment..."
fi

if [ -d "$CLONE_DIR/.git" ]; then
    echo "[SM] Updating existing repository..."
    cd "$CLONE_DIR"
    git fetch --all
    git reset --hard origin/main
    git pull
else
    echo "[SM] Cloning repository..."
    rm -rf "$CLONE_DIR"
    git clone "$REPO_URL" "$CLONE_DIR"
fi

echo "[SM] Cleaning up old logic directories in $L4D2_DIR..."
# Remove old runtime artifacts so the server matches the repo state exactly.
mkdir -p "$L4D2_DIR/left4dead2"
rm -rf "$L4D2_DIR/left4dead2/addons/sourcemod/plugins" 2>/dev/null || true
rm -rf "$L4D2_DIR/left4dead2/addons/sourcemod/extensions" 2>/dev/null || true
rm -rf "$L4D2_DIR/left4dead2/addons/sourcemod/bin" 2>/dev/null || true
rm -rf "$L4D2_DIR/left4dead2/addons/sourcemod/scripting" 2>/dev/null || true

echo "[SM] Copying new SourceMod files to $L4D2_DIR/left4dead2..."
rsync -a \
  --exclude='.git' \
  --exclude='README.md' \
  --exclude='addons/sourcemod/plugins/disabled/***' \
  --exclude='l4d2-sourcemod/addons/sourcemod/plugins/disabled/***' \
  "$CLONE_DIR/" "$L4D2_DIR/left4dead2/"

echo "[SM] Removing disabled plugin binaries and stale active copies..."
find "$CLONE_DIR/addons/sourcemod/plugins/disabled" -type f -name '*.smx' -print0 2>/dev/null | while IFS= read -r -d '' disabled_plugin; do
  plugin_name=$(basename "$disabled_plugin")
  find "$L4D2_DIR/left4dead2/addons/sourcemod/plugins" -type f -name "$plugin_name" -print -delete 2>/dev/null || true
done

find "$L4D2_DIR/left4dead2" -type f -path "*/addons/sourcemod/plugins/disabled/*.smx" -print -delete 2>/dev/null || true

echo "[SM] Removing legacy notifier cfg files that can override canonical values..."
rm -f \
  "$L4D2_DIR/left4dead2/cfg/sourcemod/tuan_notifier_unified_throwable.cfg" \
  "$L4D2_DIR/left4dead2/cfg/sourcemod/tuan_notifier_unified_explosion.cfg"

echo "[SM] SourceMod setup complete!"

echo "[SM] Cleaning legacy tickrate_enabler artifacts (use L4DToolZ tickrate instead)..."
rm -f "$L4D2_DIR/left4dead2/addons/tickrate_enabler.vdf"
rm -f "$L4D2_DIR/left4dead2/addons/tickrate_enabler/tickrate_enabler.so"
rm -f "$L4D2_DIR/left4dead2/addons/tickrate_enabler/tickrate_enabler.dll"
