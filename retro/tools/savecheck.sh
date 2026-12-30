#!/bin/sh
# savecheck.sh - check that saving and loading loses nothing: histories in which the world is
# saved, thrown away and read back after every year must match the Go game's.
#
#   tools/savecheck.sh <savetest program> [years]
set -u
PROG=$(cd "$(dirname "$1")" && pwd)/$(basename "$1")
YEARS=${2:-30}
HERE=$(cd "$(dirname "$0")/.." && pwd)
OUT=$HERE/build/savecheck/run.$$
mkdir -p "$OUT"
cd "$OUT" || exit 1
n=0
for cfg in "orestia roman 42" "kratos - 7" "thalassos - 1234" "ardasha persian 99" "qart_melqart - 5" "veldria - 31" "solyma greek 12345"; do
    set -- $cfg
    "$HERE/build/ref/ref386" sim "$1" "$2" "$3" "$YEARS" > ref.txt
    if ! "$PROG" "$1" "$2" "$3" "$YEARS" > out.txt 2> err.txt; then
        echo "FAIL saved history $cfg: $(cat err.txt)"
        exit 1
    fi
    if ! uv run --no-project python "$HERE/tools/cmpworld.py" ref.txt out.txt > cmp.txt; then
        echo "FAIL saved history $cfg"
        head -12 cmp.txt
        exit 1
    fi
    n=$((n + 1))
done
echo "saved games ($(basename "$PROG")): $n histories of $YEARS years, saved and reloaded every year, match the Go game; $(sed -n 's/^savetest: //p' err.txt)"
