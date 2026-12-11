#!/usr/bin/env bash
# Start repeat.sh only once the host is quiet.
#
#   setsid nohup launch-quiet.sh <run-prefix> [repeat.sh arguments...] >results/<run-prefix>.log 2>&1 </dev/null &
#
# Waits until the Claude desktop app has exited, then two more minutes, so that the run does not
# share the CPU with it. Records which desktop processes are still running when the run starts.
set -euo pipefail
PERF_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PREFIX="${1:?usage: $0 <run-prefix> [repeat.sh arguments...]}"
shift
cd "$PERF_DIR"
echo "launch-quiet: waiting for the Claude desktop app to exit ($(date -u +%FT%TZ))"
while pgrep -x claude-desktop >/dev/null; do sleep 30; done
echo "launch-quiet: Claude desktop app exited ($(date -u +%FT%TZ)); starting in 120 s"
sleep 120
echo "launch-quiet: tracker-miner-fs-3 is $(systemctl --user is-active tracker-miner-fs-3.service 2>/dev/null || true)"
echo "launch-quiet: desktop processes at start:"
pgrep -a -x 'gnome-shell|tracker-miner-f|claude-desktop|firefox|code|chrome' || echo "  (none of the listed)"
echo "launch-quiet: starting repeat.sh ($(date -u +%FT%TZ))"
exec "$PERF_DIR/repeat.sh" "$PREFIX" "$@"
