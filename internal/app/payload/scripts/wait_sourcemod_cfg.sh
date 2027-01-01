#!/bin/bash
set -e

L4D2_DIR=${L4D2_DIR:-"/root/l4d2-server"}
CFG_DIR="$L4D2_DIR/left4dead2/cfg/sourcemod"
INTERVAL_SECONDS=${WAIT_CFG_INTERVAL_SECONDS:-2}
MAX_ATTEMPTS=${WAIT_CFG_MAX_ATTEMPTS:-30}
STABLE_POLLS_REQUIRED=${WAIT_CFG_STABLE_POLLS_REQUIRED:-3}

previous_count=""
stable_polls=0
attempt=0

while [ "$attempt" -lt "$MAX_ATTEMPTS" ]; do
  attempt=$((attempt + 1))

  if [ -d "$CFG_DIR" ]; then
    current_count=$(find "$CFG_DIR" -maxdepth 1 -type f -name '*.cfg' | wc -l)
  else
    current_count=0
  fi

  if [ "$current_count" -gt 0 ]; then
    if [ "$current_count" = "$previous_count" ]; then
      stable_polls=$((stable_polls + 1))
    else
      stable_polls=1
      previous_count="$current_count"
    fi

    if [ "$stable_polls" -ge "$STABLE_POLLS_REQUIRED" ]; then
      echo "[OK] SourceMod cfg directory stabilized with $current_count file(s)."
      exit 0
    fi
  else
    stable_polls=0
    previous_count=""
  fi

  echo "[WAIT] cfg/sourcemod not stable yet (attempt $attempt/$MAX_ATTEMPTS, files=$current_count, stable=$stable_polls/$STABLE_POLLS_REQUIRED)"
  sleep "$INTERVAL_SECONDS"
done

echo "[WAIT] Timed out waiting for cfg/sourcemod to stabilize."
exit 1
