#!/bin/sh
# playcheck.sh - play the same scripted games in the Go game and in the port and compare every
# character they print.
#
#   tools/playcheck.sh <port-program> [years] [seeds...]
#
# Lines of the Go game's output that only report where it wrote an SVG map are dropped, since
# the port has no SVG map.
set -u
PORT=$1
YEARS=${2:-12}
shift
[ $# -gt 0 ] && shift
SEEDS=${*:-"1 2 3 4 5 6"}
HERE=$(cd "$(dirname "$0")/.." && pwd)
GO=$HERE/build/ref/kalyria386
# A fresh directory for every run, so that saves left by an earlier run cannot change what the
# load menu lists.
OUT=$HERE/build/playcheck/run.$$
mkdir -p "$OUT"
case "$PORT" in /*) ;; *) PORT=$(pwd)/$PORT ;; esac
n=0
for seed in $SEEDS; do
    for kind in tour random; do
        name="${kind}_${seed}"
        uv run --no-project python "$HERE/tools/mkplay.py" "$kind" "$seed" "$YEARS" > "$OUT/$name.in"
        # Each program plays in its own directory, so that both name their saves alike. Both
        # outputs pass through the same filter (which also ends the last line with a newline).
        mkdir -p "$OUT/$name.go" "$OUT/$name.port"
        (cd "$OUT/$name.go" && "$GO" --no-color --seed "$seed" --save-dir saves --map-dir maps < "$OUT/$name.in") \
            | grep -v -e 'SVG map saved to' -e 'reference map written to' > "$OUT/$name.go.txt"
        (cd "$OUT/$name.port" && "$PORT" --seed "$seed" --save-dir saves < "$OUT/$name.in" > "$OUT/$name.port.raw")
        rc=$?
        if [ $rc -ne 0 ]; then
            echo "FAIL $name: the port exited with status $rc"
            tail -5 "$OUT/$name.port.raw"
            exit 1
        fi
        grep -v -e 'SVG map saved to' -e 'reference map written to' "$OUT/$name.port.raw" > "$OUT/$name.port.txt"
        if ! cmp -s "$OUT/$name.go.txt" "$OUT/$name.port.txt"; then
            echo "FAIL $name: output differs (go: $(wc -l < "$OUT/$name.go.txt") lines, port: $(wc -l < "$OUT/$name.port.txt") lines)"
            diff "$OUT/$name.go.txt" "$OUT/$name.port.txt" | head -24
            exit 1
        fi
        n=$((n + 1))
    done
done
echo "played games match the Go game: $n scripts"
