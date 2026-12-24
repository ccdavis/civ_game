#!/bin/sh
# Start the Kalyria server, stopping the one that is running if there is one.
#   restart.sh           run by deploy.sh after installing a new version, and by cron after a reboot
#   restart.sh if-down   run by cron every few minutes: does nothing if the server is running
set -eu
DIR=$HOME/kalyria
cd "$DIR"
umask 077 # the database holds players' email addresses

# One of these at a time, or a check by cron could start a second server in the middle of a restart.
exec 9> restart.lock
flock -w 60 9

# The number in kalyria.pid may by now belong to some other program, so make sure it is ours.
PID=$(cat kalyria.pid 2>/dev/null || true)
if [ -n "$PID" ] && [ "$(readlink "/proc/$PID/exe" 2>/dev/null | sed 's/ (deleted)$//')" != "$(readlink -f "$DIR")/kalyria" ]; then
  PID=
fi

if [ "${1:-}" = if-down ]; then
  # While here, keep the log from growing without end.
  if [ "$(stat -c %s kalyria.log 2>/dev/null || echo 0)" -gt 5000000 ]; then
    cp kalyria.log kalyria.log.old
    : > kalyria.log
  fi
  [ -z "$PID" ] || exit 0
  echo "$(date '+%Y/%m/%d %H:%M:%S') The server was not running. Starting it." >> kalyria.log
fi

if [ -n "$PID" ]; then
  kill "$PID"
  for _ in 1 2 3 4 5 6 7 8 9 10; do
    kill -0 "$PID" 2>/dev/null || break
    sleep 1
  done
fi

. ./kalyria.env
# The other sites on this machine come first, so Kalyria is "nice" to them.
nice -n 5 setsid ./kalyria --web --addr "$ADDR" --save-dir "$DIR/saves" < /dev/null >> kalyria.log 2>&1 9>&- &
echo $! > kalyria.pid

for _ in 1 2 3 4 5 6 7 8 9 10; do
  sleep 1
  kill -0 "$(cat kalyria.pid)" 2>/dev/null || break
  if curl -fsS -o /dev/null "http://$ADDR/kalyria/api/state" 2>/dev/null; then
    [ "${1:-}" = if-down ] || echo "Kalyria is running (pid $(cat kalyria.pid))."
    exit 0
  fi
done
echo "Kalyria did not start. The end of its log:" >&2
tail -n 20 kalyria.log >&2
exit 1
