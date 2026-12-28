#!/bin/bash
# Keeps the MAR OTA service (otad) running on superwork.madigi.com (182.16.16.21).
# otad listens on loopback only and is reached through the PHP proxy
# /home/jenico/www/MRA/ota/index.php (superwork-proxy.php), so no extra public
# port is needed. Run from cron: @reboot and every 2 minutes.
set -u
BASE=/home/jenico/ota
DATA=/home/jenico/ota-data
ENV_FILE="$BASE/otad.env"
PIDFILE="$BASE/otad.pid"
LOG="$BASE/logs/otad.log"

mkdir -p "$DATA" "$BASE/logs"
if [ -f "$PIDFILE" ] && kill -0 "$(cat "$PIDFILE")" 2>/dev/null; then
    exit 0
fi
# Match the process name only: a shell whose command line mentions the path
# (for example a deployment command) must not be mistaken for a running otad.
if pgrep -x otad >/dev/null 2>&1; then
    exit 0
fi
# shellcheck disable=SC1090
[ -f "$ENV_FILE" ] && . "$ENV_FILE"
nohup env \
    MAR_OTA_ADDR=127.0.0.1:18090 \
    MAR_OTA_DATA="$DATA" \
    MAR_OTA_PUBLIC_URL="http://superwork.madigi.com/MRA/ota/index.php" \
    "$BASE/otad" >> "$LOG" 2>&1 &
echo $! > "$PIDFILE"
