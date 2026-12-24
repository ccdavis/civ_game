#!/bin/sh
# Runs on the server, from deploy.sh, in the folder the new files were copied to.
# The first time, it sets everything up. After that it installs the new version, and puts the old one
# back if the new one does not start.
set -eu
NEW=$(cd "$(dirname "$0")" && pwd)
DIR=$HOME/kalyria
SITE=$HOME/sfworthreading.com/kalyria
umask 077

mkdir -p "$DIR/saves" "$DIR/backups"
install -m 700 "$NEW/restart.sh" "$DIR/restart.sh"

if [ ! -f "$DIR/kalyria.env" ]; then
  # Kalyria sends its mail through the same Resend account as X-Satellite.
  KEY=$(grep '^export RESEND_API_KEY=' "$HOME/x-satelite/x-sat.env") || {
    echo "No RESEND_API_KEY was found in ~/x-satelite/x-sat.env. Write $DIR/kalyria.env by hand (see DEPLOY.md)." >&2
    exit 1
  }
  {
    echo '# Settings for the Kalyria server. After a change, run ~/kalyria/restart.sh'
    echo 'export ADDR=127.0.0.1:3001'
    echo 'export PUBLIC_BASE_URL=https://sfworthreading.com/kalyria'
    echo 'export MAIL_FROM="Kalyria <login@sfworthreading.com>"'
    echo "$KEY"
    echo '# How many people may play at once, and how much memory to aim to stay under.'
    echo 'export MAX_PLAYERS=300'
    echo 'export GOMEMLIMIT=250MiB'
  } > "$DIR/kalyria.env"
  echo "Wrote $DIR/kalyria.env."
fi

# Keep a copy of the games as they were before this version, and the last ten such copies.
if [ -f "$DIR/saves/kalyria.db" ]; then
  sqlite3 "$DIR/saves/kalyria.db" ".backup '$DIR/backups/kalyria-$(date +%Y%m%d-%H%M%S).db'"
  ls -1t "$DIR"/backups/kalyria-*.db | tail -n +11 | while read -r OLD; do rm -f "$OLD"; done
fi

[ -f "$DIR/kalyria" ] && cp -p "$DIR/kalyria" "$DIR/kalyria.previous"
install -m 700 "$NEW/kalyria" "$DIR/kalyria.new"
mv "$DIR/kalyria.new" "$DIR/kalyria" # a running program cannot be written over, but it can be replaced
if ! "$DIR/restart.sh"; then
  if [ -f "$DIR/kalyria.previous" ]; then
    echo "Putting the previous version back." >&2
    mv "$DIR/kalyria.previous" "$DIR/kalyria"
    "$DIR/restart.sh" >&2
  fi
  exit 1
fi

# Open the door only once there is someone behind it.
mkdir -p "$SITE"
install -m 644 "$NEW/htaccess" "$SITE/.htaccess"
chmod 755 "$SITE"

if ! crontab -l 2>/dev/null | grep -q '/kalyria/restart.sh'; then
  { crontab -l 2>/dev/null || true; echo '# Start the Kalyria server after a reboot, and see every five minutes that it still runs.'
    echo "@reboot $DIR/restart.sh"
    echo "*/5 * * * * $DIR/restart.sh if-down"; } | crontab -
  echo "Kalyria will start by itself after a reboot or a crash."
fi
