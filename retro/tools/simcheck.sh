#!/bin/sh
# simcheck.sh - simulate histories in the Go game and in the port and compare them.
#
#   tools/simcheck.sh <port-sim-program> [years] [seeds...]
#
# Every realm is played from each seed for the given number of years (30 by default) with all
# realms left to themselves. Stops at the first history that differs.
set -u
PORT=$1
YEARS=${2:-30}
shift
[ $# -gt 0 ] && shift
SEEDS=${*:-"1 42 2026"}
HERE=$(cd "$(dirname "$0")/.." && pwd)
REF=$HERE/build/ref/ref386
OUT=$HERE/build/simcheck
mkdir -p "$OUT"
n=0
for seed in $SEEDS; do
    for nation in thalassos orestia kratos ardasha qart_melqart veldria solyma; do
        for doctrine in - roman; do
            name="${nation}_${doctrine}_${seed}"
            "$REF" sim "$nation" "$doctrine" "$seed" "$YEARS" > "$OUT/$name.go.txt" || exit 1
            "$PORT" "$nation" "$doctrine" "$seed" "$YEARS" > "$OUT/$name.port.txt"
            rc=$?
            if [ $rc -ne 0 ]; then
                echo "FAIL $name: the port's sim exited with status $rc"
                exit 1
            fi
            if ! uv run --no-project python "$HERE/tools/cmpworld.py" "$OUT/$name.go.txt" "$OUT/$name.port.txt" > "$OUT/$name.cmp.txt"; then
                echo "FAIL $name"
                cat "$OUT/$name.cmp.txt"
                exit 1
            fi
            n=$((n + 1))
        done
    done
done
echo "histories match the Go game: $n runs of up to $YEARS years"
