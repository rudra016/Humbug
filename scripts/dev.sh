#!/usr/bin/env bash
# Local dev stack manager. Runs every service in the background on fixed ports,
# with logs in .logs/<service>.log. See AGENTS.md for who may run what.
#
#   scripts/dev.sh up                start db, migrate, then api, worker, web, bot
#   scripts/dev.sh down              stop api, worker, web, bot (db keeps running)
#   scripts/dev.sh status            what is running, plus health checks
#   scripts/dev.sh restart <svc>     restart one service: api | worker | web | bot
#   scripts/dev.sh logs <svc> [n]    last n log lines (default 80)
set -euo pipefail
cd "$(dirname "$0")/.."
ROOT=$(pwd)

LOG_DIR=.logs
SERVICES=(api worker web bot)
BOT_PORT=9999 # apps/demobot, the local test bot (needs GROQ_API_KEY)
WEB_PORT=3000
API_PORT=8080
mkdir -p "$LOG_DIR"

pidfile() { echo "$LOG_DIR/$1.pid"; }

running() {
  local f; f=$(pidfile "$1")
  [[ -f $f ]] && kill -0 "$(cat "$f")" 2>/dev/null
}

# This repo's api, worker, web or bot processes that dev.sh isn't tracking,
# such as a worker left from an earlier start: it would keep taking jobs with
# old code. Matched by command and by working directory, since other repos run
# the same commands. Both halves of a `go run` count: its compiled binary
# (under a go-build directory) can outlive it. Prints "pid service" lines; $1 limits it to one service.
strays() {
  local only=${1:-} tracked=" " s pid pgid cmd name cwd
  for s in "${SERVICES[@]}"; do running "$s" && tracked+="$(cat "$(pidfile "$s")") "; done
  ps -axo pid=,pgid=,command= | while read -r pid pgid cmd; do
    case $cmd in
      "go run ./cmd/api"|*/go-build*/api) name=api ;;
      "go run ./cmd/worker"|*/go-build*/worker) name=worker ;;
      "go run ./apps/demobot"|*/go-build*/demobot) name=bot ;;
      *"/.bin/next dev"*) name=web ;; # its next-server children end with it
      *) continue ;;
    esac
    [[ -z $only || $only == "$name" ]] || continue
    [[ $tracked == *" $pgid "* ]] && continue
    cwd=$(lsof -a -d cwd -p "$pid" -Fn 2>/dev/null | sed -n 's/^n//p')
    [[ $cwd == "$ROOT" || $cwd == "$ROOT"/* ]] || continue
    echo "$pid $name"
  done
}

kill_strays() {
  local pid name
  strays "${1:-}" | while read -r pid name; do
    kill -TERM "$pid" 2>/dev/null || continue
    for _ in $(seq 1 50); do kill -0 "$pid" 2>/dev/null || break; sleep 0.1; done
    kill -KILL "$pid" 2>/dev/null || true
    echo "  $name: stopped a stray process (pid $pid) that dev.sh wasn't tracking"
  done
}

port_busy() { lsof -nP -iTCP:"$1" -sTCP:LISTEN >/dev/null 2>&1; }

# Each service runs in its own process group so stop() can end the whole tree
# (npm → next → workers, go run → binary).
spawn() {
  local name=$1; shift
  perl -e 'setpgrp(0,0); exec @ARGV or die "exec failed: $!"' -- "$@" >"$LOG_DIR/$name.log" 2>&1 &
  echo $! >"$(pidfile "$name")"
}

start() {
  local name=$1
  kill_strays "$name"
  if running "$name"; then echo "  $name: already running (pid $(cat "$(pidfile "$name")"))"; return; fi
  case $name in
    api)
      if port_busy $API_PORT; then echo "  api: port $API_PORT is taken by another process, not starting"; return 1; fi
      spawn api bash -c 'cd apps/api && exec go run ./cmd/api' ;;
    worker)
      spawn worker bash -c 'cd apps/api && exec go run ./cmd/worker' ;;
    web)
      if port_busy $WEB_PORT; then echo "  web: port $WEB_PORT is taken by another process, not starting"; return 1; fi
      spawn web bash -c "cd apps/web && exec ../../node_modules/.bin/next dev -p $WEB_PORT" ;;
    bot)
      if port_busy $BOT_PORT; then echo "  bot: port $BOT_PORT is taken by another process, not starting"; return 1; fi
      spawn bot bash -c 'exec go run ./apps/demobot' ;;
    *) echo "unknown service: $name (api | worker | web | bot)"; return 2 ;;
  esac
  echo "  $name: started (pid $(cat "$(pidfile "$name")")), log $LOG_DIR/$name.log"
}

stop() {
  local name=$1 f pid
  f=$(pidfile "$name")
  if running "$name"; then
    pid=$(cat "$f")
    kill -TERM -- "-$pid" 2>/dev/null || kill -TERM "$pid" 2>/dev/null || true
    for _ in $(seq 1 50); do kill -0 "$pid" 2>/dev/null || break; sleep 0.1; done
    kill -KILL -- "-$pid" 2>/dev/null || true
    echo "  $name: stopped"
  else
    echo "  $name: not running"
  fi
  rm -f "$f"
}

wait_http() {
  local url=$1 tries=${2:-120}
  for _ in $(seq 1 "$tries"); do curl -fsS -o /dev/null "$url" 2>/dev/null && return 0; sleep 0.5; done
  return 1
}

status() {
  for s in "${SERVICES[@]}"; do
    if running "$s"; then echo "  $s: running (pid $(cat "$(pidfile "$s")"))"; else echo "  $s: stopped"; fi
  done
  strays | while read -r pid name; do
    echo "  $name: STRAY pid $pid, not started by dev.sh (scripts/dev.sh restart $name stops it)"
  done
  printf "  db:  "; docker compose ps --status running --services 2>/dev/null | grep -q postgres && echo "running (:54320)" || echo "stopped"
  printf "  api health: "; curl -fsS "localhost:$API_PORT/healthz" 2>/dev/null || printf "unreachable"; echo
  printf "  web: "; curl -fsS -o /dev/null -w "HTTP %{http_code}" "localhost:$WEB_PORT/" 2>/dev/null || printf "unreachable"; echo
  printf "  bot: "; curl -fsS "localhost:$BOT_PORT/healthz" 2>/dev/null || printf "unreachable"; echo
}

case ${1:-} in
  up)
    echo "db:"; docker compose up -d --wait >/dev/null && echo "  postgres: up (:54320)"
    echo "migrate:"; (cd apps/api && go run ./cmd/migrate 2>&1 | tail -1 | sed 's/^/  /')
    echo "services:"; for s in "${SERVICES[@]}"; do start "$s" || true; done
    wait_http "localhost:$API_PORT/healthz" && echo "  api: healthy" || echo "  api: not healthy yet, see $LOG_DIR/api.log"
    wait_http "localhost:$WEB_PORT/" && echo "  web: serving http://localhost:$WEB_PORT" || echo "  web: not ready yet, see $LOG_DIR/web.log"
    ;;
  down)    for s in bot web worker api; do stop "$s"; done; kill_strays ;;
  status)  status ;;
  restart)
    [[ -n ${2:-} ]] || { echo "usage: $0 restart <api|worker|web|bot>"; exit 2; }
    stop "$2"; start "$2"
    if [[ $2 == api ]]; then
      if wait_http "localhost:$API_PORT/healthz"; then echo "  api: healthy"; else echo "  api: not healthy, see $LOG_DIR/api.log"; exit 1; fi
    fi
    ;;
  logs)
    [[ -n ${2:-} ]] || { echo "usage: $0 logs <api|worker|web|bot> [lines]"; exit 2; }
    tail -n "${3:-80}" "$LOG_DIR/$2.log" ;;
  *) sed -n '2,10p' "$0"; exit 2 ;;
esac
