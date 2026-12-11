#!/usr/bin/env bash
# Sample host, gateway, k6 and storage-container resource use once per second until SIGTERM.
#
#   collect.sh --out-dir DIR --port PORT --config C1|C2|C3 [--k6-name k6-ablation]
#
# CSVs (timestamped, used by summarize.js):
#   host-cpu.csv        overall host CPU, 100% = all cores busy
#   gateway.csv         gateway process CPU (100% = one core) and RSS
#   containers.csv      docker container CPU (100% = one core) and memory
# Raw logs: mpstat, pidstat, streaming docker stats.
#   procs.tsv           every process using >= 0.5% of a core each second, classified (procs.py)
set -euo pipefail

OUT= PORT= CONFIG= K6_NAME=k6-ablation
while [ $# -gt 0 ]; do
  case "$1" in
    --out-dir) OUT="$2"; shift 2 ;;
    --port) PORT="$2"; shift 2 ;;
    --config) CONFIG="$2"; shift 2 ;;
    --k6-name) K6_NAME="$2"; shift 2 ;;
    *) echo "unknown argument $1" >&2; exit 2 ;;
  esac
done
[ -n "$OUT" ] && [ -n "$PORT" ] && [ -n "$CONFIG" ] || { echo "usage: collect.sh --out-dir DIR --port PORT --config C1|C2|C3" >&2; exit 2; }
mkdir -p "$OUT"

CLK=$(getconf CLK_TCK)
PAGE=$(getconf PAGESIZE)
NCPU=$(nproc)

listener_pid() {
  ss -lptn "sport = :$PORT" 2>/dev/null | sed -n 's/.*pid=\([0-9]*\).*/\1/p' | head -n1
}

cgroup_of() {
  local id dir
  id="$(docker inspect -f '{{.Id}}' "$1" 2>/dev/null)" || return 1
  dir="/sys/fs/cgroup/system.slice/docker-${id}.scope"
  [ -d "$dir" ] && printf '%s\n' "$dir"
}

# Names that belong to the system under test for this configuration.
sut_names() {
  if [ "$CONFIG" = C1 ]; then
    printf '%s\n' c1-mongo
  else
    printf '%s\n' \
      peer0.regulator.libchain.com peer1.regulator.libchain.com \
      peer0.libchaindev.libchain.com peer1.libchaindev.libchain.com \
      orderer.libchain.com
    # The chaincode containers of this configuration only (libchain-c2 or libchain-c3).
    docker ps --format '{{.Names}}' | grep -F "libchain-$(tr 'C' 'c' <<<"$CONFIG")_" || true
  fi
}

host_sample() { awk '/^cpu /{idle=$5+$6; t=0; for(i=2;i<=NF;i++) t+=$i; print t, idle}' /proc/stat; }

proc_sample() {
  local pid="$1" line rest
  [ -r "/proc/$pid/stat" ] || return 1
  line="$(cat "/proc/$pid/stat")"
  rest="${line#*)} "
  # shellcheck disable=SC2086
  set -- $rest
  # $14 utime, $15 stime relative to the start of /proc/pid/stat = fields 12,13 here after "(comm)"
  # After stripping pid and comm: $1=state ... $12=utime $13=stime $22=rss
  printf '%s %s\n' "$(( ${12} + ${13} ))" "${22}"
}

cgroup_sample() {
  local dir="$1" usage mem
  [ -r "$dir/cpu.stat" ] && [ -r "$dir/memory.current" ] || return 1
  usage="$(awk '/^usage_usec/{print $2}' "$dir/cpu.stat")"
  mem="$(cat "$dir/memory.current")"
  printf '%s %s\n' "$usage" "$mem"
}

GW_PID="$(listener_pid || true)"
if [ -z "$GW_PID" ]; then
  echo "no process listening on :$PORT" >&2
  exit 1
fi
printf 'pid=%s port=%s config=%s ncpu=%s\n' "$GW_PID" "$PORT" "$CONFIG" "$NCPU" >"$OUT/collect.meta"

echo 'timestamp,cpu_pct,ncpu' >"$OUT/host-cpu.csv"
echo 'timestamp,pid,cpu_pct,rss_bytes' >"$OUT/gateway.csv"
echo 'timestamp,name,cpu_pct,mem_bytes,kind' >"$OUT/containers.csv"

export LC_ALL=C S_TIME_FORMAT=ISO
mpstat -P ALL 1 >"$OUT/host-mpstat.log" 2>&1 &
MPSTAT_PID=$!
pidstat -hur -p "$GW_PID" 1 >"$OUT/gateway-pidstat.log" 2>&1 &
PIDSTAT_PID=$!
# Docker 28 still emits ANSI cursor-home sequences even when redirected; this log is
# evidence only. summarize.js reads the cgroup CSV, which is timestamped at 1 Hz.
docker stats --format '{{.Name}},{{.CPUPerc}},{{.MemUsage}},{{.MemPerc}}' >"$OUT/docker-stats.log" 2>&1 &
DSTATS_PID=$!
# Every process on the host, so that load outside the system under test is on record.
python3 "$(dirname "$0")/procs.py" "$OUT" "$GW_PID" >"$OUT/procs.err" 2>&1 &
PROCS_PID=$!

PREV_HOST= PREV_IDLE= PREV_GW= PREV_NS=
declare -A PREV_CG

cleanup() {
  kill "$MPSTAT_PID" "$PIDSTAT_PID" "$DSTATS_PID" "$PROCS_PID" 2>/dev/null || true
  wait "$MPSTAT_PID" "$PIDSTAT_PID" "$DSTATS_PID" "$PROCS_PID" 2>/dev/null || true
}
trap 'cleanup; exit 0' EXIT TERM INT

while :; do
  ts="$(date -u +%Y-%m-%dT%H:%M:%S)"
  now_ns="$(date +%s%N)"

  read -r htot hidle <<<"$(host_sample)"
  if [ -n "${PREV_HOST:-}" ]; then
    dt=$((htot - PREV_HOST)); di=$((hidle - PREV_IDLE))
    if [ "$dt" -gt 0 ]; then
      awk -v dt="$dt" -v di="$di" -v n="$NCPU" -v ts="$ts" 'BEGIN{printf "%s,%.2f,%s\n", ts, 100*(1-di/dt), n}' >>"$OUT/host-cpu.csv"
    fi
  fi
  PREV_HOST=$htot; PREV_IDLE=$hidle

  if gw="$(proc_sample "$GW_PID")"; then
    read -r gticks grss <<<"$gw"
    if [ -n "${PREV_GW:-}" ] && [ -n "${PREV_NS:-}" ]; then
      dticks=$((gticks - PREV_GW))
      dns=$((now_ns - PREV_NS))
      if [ "$dns" -gt 0 ]; then
        awk -v t="$dticks" -v ns="$dns" -v clk="$CLK" -v rss="$grss" -v page="$PAGE" -v ts="$ts" -v pid="$GW_PID" \
          'BEGIN{printf "%s,%s,%.2f,%d\n", ts, pid, 100*t/clk/(ns/1e9), rss*page}' >>"$OUT/gateway.csv"
      fi
    fi
    PREV_GW=$gticks
  fi

  names="$(sut_names; docker ps --format '{{.Names}}' | grep -Fx "$K6_NAME" || true)"
  while IFS= read -r name; do
    [ -n "$name" ] || continue
    dir="$(cgroup_of "$name" || true)"
    [ -n "$dir" ] || continue
    sample="$(cgroup_sample "$dir" || true)"
    [ -n "$sample" ] || continue
    read -r usage mem <<<"$sample"
    prev="${PREV_CG[$name]:-}"
    kind=storage
    [ "$name" = "$K6_NAME" ] && kind=k6
    if [ -n "$prev" ] && [ -n "${PREV_NS:-}" ]; then
      dus=$((usage - prev))
      dns=$((now_ns - PREV_NS))
      if [ "$dns" -gt 0 ]; then
        awk -v u="$dus" -v ns="$dns" -v mem="$mem" -v ts="$ts" -v n="$name" -v k="$kind" \
          'BEGIN{printf "%s,%s,%.2f,%s,%s\n", ts, n, 100*u/(ns/1000), mem, k}' >>"$OUT/containers.csv"
      fi
    fi
    PREV_CG[$name]=$usage
  done <<<"$names"

  PREV_NS=$now_ns
  sleep 1
done
