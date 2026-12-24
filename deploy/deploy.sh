#!/bin/bash
# Build Kalyria and put it on the server. See DEPLOY.md.
set -euo pipefail
cd "$(dirname "$0")/.."
HOST=${KALYRIA_HOST:-sfworthreadingadmin@sfworthreading.com}
URL=https://sfworthreading.com/kalyria/

echo "Testing..."
go vet ./...
go test ./...

OUT=$(mktemp -d)
trap 'rm -rf "$OUT"' EXIT
echo "Building..."
# Without cgo the program needs nothing from the server, not even its C library.
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o "$OUT/kalyria" ./cmd/kalyria
cp deploy/install.sh deploy/restart.sh deploy/htaccess "$OUT/"

echo "Copying to the server..."
REMOTE=$(ssh "$HOST" 'mktemp -d "$HOME/kalyria-upload.XXXXXX"')
scp -qC "$OUT"/* "$HOST:$REMOTE/"
ssh "$HOST" "sh '$REMOTE/install.sh'; RESULT=\$?; rm -rf '$REMOTE'; exit \$RESULT"

echo "Checking $URL ..."
curl -fsS "${URL}api/state" | grep -q '"phase":"login"' || { echo "The server is running but $URL does not show the sign-in page." >&2; exit 1; }
curl -sI "http://${URL#https://}" | grep -qi '^location: https://' || echo "Warning: http:// is not sent on to https://, so signing in from there will not work." >&2
echo "Done. Kalyria is at $URL"
