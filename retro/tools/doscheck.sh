#!/bin/sh
# doscheck.sh - run the DOS programs in DOSBox and compare them with the Go game.
#
#   tools/doscheck.sh <dir holding kalyria.exe and sim.exe> [dosbox configuration] [label]
#
# The configuration defaults to dosbox.conf (a 386 with 4 MB); give another to test with less
# memory, and a label for the report.
# Simulates histories with sim.exe and plays scripted games with kalyria.exe, as simcheck.sh
# and playcheck.sh do for the Linux build. DOSBox must be installed (the program "dosbox").
set -u
BIN=$(cd "$1" && pwd)
HERE=$(cd "$(dirname "$0")/.." && pwd)
REF=$HERE/build/ref
CONF=${2:-$HERE/dosbox.conf}
LABEL=${3:-dos32}
OUT=$HERE/build/doscheck/run.$$
mkdir -p "$OUT"
cp "$BIN/kalyria.exe" "$BIN/sim.exe" "$OUT/"
[ -f "$BIN/savetest.exe" ] && cp "$BIN/savetest.exe" "$OUT/"
[ -f "$BIN/KALYRIA.STR" ] && cp "$BIN/KALYRIA.STR" "$OUT/"
dos() {
    # Run the given DOS command lines in $OUT, unattended.
    args=""
    for c in "$@"; do args="$args -c \"$c\""; done
    eval "SDL_VIDEODRIVER=dummy SDL_AUDIODRIVER=dummy timeout -s KILL 600 dosbox -conf \"$CONF\" -c \"mount c $OUT\" -c \"c:\" $args -c exit" > /dev/null 2>&1
}
# The DOS program prints the few characters beyond ASCII as ASCII; do the same to the Go text.
ascii() {
    sed -e 's/\xE2\x80\x94/--/g' -e 's/\xE2\x80\x93/-/g' -e 's/\xE2\x80\xA2/*/g' -e "s/\xE2\x80\x99/'/g" -e 's/\xE2\x88\x92/-/g'
}
# The DOS program names its save files differently (short names ending .sav, where the Go
# game's end .json, and DOS lists them in capitals); write every save file's name as <save>.
savenames() {
    sed -E -e 's/[A-Za-z0-9_-]+\.(json|sav|SAV)/<save>/g'
}
n=0
for cfg in "orestia roman 42" "kratos - 7" "thalassos - 1234"; do
    set -- $cfg
    "$REF/ref386" sim "$1" "$2" "$3" 30 > "$OUT/sim.go.txt"
    dos "sim.exe $1 $2 $3 30 > SIM.OUT"
    tr -d '\r' < "$OUT/SIM.OUT" > "$OUT/sim.dos.txt"
    if ! uv run --no-project python "$HERE/tools/cmpworld.py" "$OUT/sim.go.txt" "$OUT/sim.dos.txt" > "$OUT/sim.cmp.txt"; then
        echo "FAIL history $cfg"
        cat "$OUT/sim.cmp.txt"
        exit 1
    fi
    n=$((n + 1))
done
echo "$LABEL: $n histories of 30 years match the Go game"
if [ -f "$OUT/savetest.exe" ]; then
    n=0
    for cfg in "orestia roman 42" "solyma greek 12345"; do
        set -- $cfg
        "$REF/ref386" sim "$1" "$2" "$3" 20 > "$OUT/save.go.txt"
        dos "savetest.exe $1 $2 $3 20 > SAVE.OUT"
        tr -d '\r' < "$OUT/SAVE.OUT" > "$OUT/save.dos.txt"
        if ! uv run --no-project python "$HERE/tools/cmpworld.py" "$OUT/save.go.txt" "$OUT/save.dos.txt" > "$OUT/save.cmp.txt"; then
            echo "FAIL saved history $cfg"
            cat "$OUT/save.cmp.txt" "$OUT/ERR.TXT" 2>/dev/null | head -12
            exit 1
        fi
        n=$((n + 1))
    done
    echo "$LABEL: $n histories of 20 years, saved and reloaded every year, match the Go game; $(tr -d '\r' < "$OUT/ERR.TXT" | sed -n 's/^savetest: //p')"
fi
n=0
for seed in 3 8; do
    for kind in tour random; do
        uv run --no-project python "$HERE/tools/mkplay.py" "$kind" "$seed" 10 > "$OUT/PLAY.IN"
        mkdir -p "$OUT/go.$kind.$seed"
        (cd "$OUT/go.$kind.$seed" && "$REF/kalyria386" --no-color --seed "$seed" --save-dir saves --map-dir maps < "$OUT/PLAY.IN") \
            | grep -v -e 'SVG map saved to' -e 'reference map written to' | ascii | savenames > "$OUT/play.go.txt"
        dos "set KALYERR=ERR.TXT" "kalyria.exe --seed $seed < PLAY.IN > PLAY.OUT"
        tr -d '\r' < "$OUT/PLAY.OUT" | grep -v -e 'SVG map saved to' | savenames > "$OUT/play.dos.txt"
        if ! cmp -s "$OUT/play.go.txt" "$OUT/play.dos.txt"; then
            echo "FAIL played game $kind $seed: output differs"
            diff "$OUT/play.go.txt" "$OUT/play.dos.txt" | head -16
            cat "$OUT/ERR.TXT" 2>/dev/null
            exit 1
        fi
        n=$((n + 1))
    done
done
echo "$LABEL: $n played games match the Go game"
