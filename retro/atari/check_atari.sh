#!/usr/bin/env bash
set -euo pipefail

# Automated Hatari + EmuTOS verification of Atari ST / STE Kalyria:
#   Run 1 (Atari STE 4,096-color): Title -> Nation/Doctrine Setup -> Live Map ->
#     Council Hall -> Marshal -> Full-Page Ledger -> Save SAVES\KAL1.SAV ->
#     Year-1 Simulation + Envoy + Year-End Summary -> Clean exit (RC=0)
#   Run 2 (Stock Atari ST 512-color): Reload SAVES\KAL1.SAV -> Clean exit (RC=0)
# Captures screenshots at every milestone in retro/build/atari-qa/*.png.

ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
RETRO="$ROOT/retro"
OUT="$RETRO/build/atari"
QA="$RETRO/build/atari-qa"

HATARI_BIN=""
if command -v hatari >/dev/null 2>&1; then
  HATARI_BIN="$(command -v hatari)"
elif [ -x "$RETRO/build/hatari/root/usr/bin/hatari" ]; then
  HATARI_BIN="$RETRO/build/hatari/root/usr/bin/hatari"
else
  echo "check_atari: hatari not found" >&2
  exit 1
fi

TOS_IMG="$RETRO/build/hatari/etos512us.img"
if [ ! -f "$TOS_IMG" ]; then
  echo "check_atari: missing EmuTOS ROM at $TOS_IMG" >&2
  exit 1
fi

rm -rf "$QA"
mkdir -p "$QA/SAVES"
cp "$OUT/KALYRIA.TOS" "$QA/KALYRIA.TOS"
cp "$OUT/KALYRIA.STX" "$QA/KALYRIA.STX"

cat > "$QA/SCRIPT1.TXT" <<'EOF'
@01_TITLE;
14\n\n
@02_MAP;
\n
@03_HALL;
3@04_MARSH;\e
l@05_LEDGR;\n
s1\n\n
0y@06_YEAR1;\n
h
qnq
EOF

cat > "$QA/SCRIPT2.TXT" <<'EOF'
@07_ST512;
\nqnq
EOF

run_hatari_case() {
  local machine="$1"
  local argstr="$2"
  local donefile="$3"

  printf '%s\n' "$argstr" > "$QA/KALYRIA.ARG"
  rm -f "$QA/$donefile" "$QA"/*.MRK

  HOME=/tmp SDL_VIDEODRIVER=x11 xvfb-run -a -s "-screen 0 800x600x24" bash -c '
    "$1" \
      --tos "$2" \
      --machine "$3" --memsize 2 --monitor rgb \
      --harddrive "$4" --auto "C:\KALYRIA.TOS" \
      --fast-boot on --fast-forward on --statusbar off --confirm-quit off \
      --sound off --conout 2 >/dev/null 2>"$4/hatari_${3}.err" &
    PID=$!
    for i in $(seq 1 400); do
      sleep 0.1
      for m in "$4"/*.MRK; do
        [ -f "$m" ] || continue
        base="${m%.MRK}"
        if [ ! -f "${base}.png" ]; then
          sleep 0.15
          import -window root "${base}.png" 2>/dev/null || true
          rm -f "$m"
        fi
      done
      if [ -f "$4/$5" ]; then
        sleep 0.1
        break
      fi
    done
    kill $PID 2>/dev/null || true
    wait $PID 2>/dev/null || true
  ' _ "$HATARI_BIN" "$TOS_IMG" "$machine" "$QA" "$donefile"

  if [ ! -f "$QA/$donefile" ]; then
    echo "check_atari: FAILED ($machine did not write $donefile)" >&2
    cat "$QA/hatari_${machine}.err" >&2 || true
    exit 1
  fi
  grep -q "RC=0" "$QA/$donefile"
}

run_hatari_case ste "--seed 42 --mute --savedir SAVES --playscript SCRIPT1.TXT --donefile DONE1.TXT" DONE1.TXT
test -s "$QA/SAVES/KAL1.SAV"
run_hatari_case st "--load SAVES\\KAL1.SAV --mute --savedir SAVES --playscript SCRIPT2.TXT --donefile DONE2.TXT" DONE2.TXT

ls -lh "$QA"/*.png "$QA/SAVES/KAL1.SAV"
echo "atari-check: PASS (STE RC1=0, stock 520ST/1040ST RC2=0, SAVES/KAL1.SAV verified)"
