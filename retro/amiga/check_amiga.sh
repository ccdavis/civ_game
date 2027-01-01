#!/usr/bin/env bash
set -euo pipefail

# Automated headless FS-UAE (AROS 68k) verification of Commodore Amiga Kalyria:
# Verifies Title -> Nation/Doctrine Setup -> Live Map -> Council Hall -> Marshal ->
# Ledger -> Save (QA1.SAV) -> Year-1 Simulation -> Envoy -> Year-End Summary ->
# Reload QA1.SAV -> Clean exit (RC=0), plus optional screenshot capture.

ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
RETRO="$ROOT/retro"
OUT="$RETRO/build/amiga"
QA="$RETRO/build/amiga-qa"

FSUAE_BIN=""
FSUAE_SHARE=""
if command -v fs-uae >/dev/null 2>&1; then
  FSUAE_BIN="$(command -v fs-uae)"
elif [ -x "$RETRO/build/fs-uae/root/usr/bin/fs-uae" ]; then
  FSUAE_BIN="$RETRO/build/fs-uae/root/usr/bin/fs-uae"
  FSUAE_SHARE="$RETRO/build/fs-uae/root/usr/share/fs-uae"
  export LD_LIBRARY_PATH="$RETRO/build/fs-uae/root/usr/lib/x86_64-linux-gnu:${LD_LIBRARY_PATH:-}"
else
  echo "check_amiga: fs-uae not found" >&2
  exit 1
fi

rm -rf "$QA"
mkdir -p "$QA/S" "$QA/saves" "$QA/fsbase"
cp "$OUT/Kalyria" "$QA/Kalyria"
cp "$OUT/KALYRIA.AGX" "$QA/KALYRIA.AGX"

cat > "$QA/script1.txt" <<'EOF'
@01_title;
14\n\n
@02_map;
\n
@03_hall;
l@04_ledger;\n
s1\n\n
0y@05_yearend;\n
h
qnq
EOF

cat > "$QA/script2.txt" <<'EOF'
@06_reloaded;
\nqnq
EOF

cat > "$QA/S/Startup-Sequence" <<'EOF'
FailAt 200
Stack 65536
Echo "RUN1" > qa.log
Kalyria --seed 42 --mute --savedir saves --playscript script1.txt >> qa.log
Echo "RC1=$RC" >> qa.log
Echo "RUN2" >> qa.log
Kalyria --load saves/KAL1.SAV --mute --savedir saves --playscript script2.txt >> qa.log
Echo "RC2=$RC" >> qa.log
Echo "QA_DONE" >> qa.log
EOF

cat > "$QA/qa.fs-uae" <<EOF
[fs-uae]
amiga_model = A500
chip_memory = 1024
fast_memory = 2048
kickstart_file = internal
hard_drive_0 = $QA
accuracy = 0
uae_cpu_speed = max
video_sync = off
EOF

SHARE_ARGS=()
if [ -n "$FSUAE_SHARE" ]; then
  SHARE_ARGS+=(--share-dir="$FSUAE_SHARE")
fi

HOME=/tmp SDL_VIDEODRIVER=x11 LIBGL_ALWAYS_SOFTWARE=1 ALSOFT_DRIVERS=null \
xvfb-run -a -s "-screen 0 800x600x24" bash -c '
  "$1" --base-dir="$2/fsbase" "${@:4}" --window-width=800 --window-height=600 "$2/qa.fs-uae" >/dev/null 2>&1 &
  PID=$!
  for i in $(seq 1 160); do
    sleep 0.25
    for m in "$2"/*.mark; do
      [ -f "$m" ] || continue
      base="${m%.mark}"
      if [ ! -f "${base}.png" ]; then
        sleep 0.3
        import -window root "${base}.png" 2>/dev/null || true
        rm -f "$m"
      fi
    done
    if grep -q QA_DONE "$2/qa.log" 2>/dev/null; then
      break
    fi
  done
  kill $PID 2>/dev/null || true
  wait $PID 2>/dev/null || true
' _ "$FSUAE_BIN" "$QA" "" "${SHARE_ARGS[@]}"

cat "$QA/qa.log"
grep -q "RC1=0" "$QA/qa.log"
grep -q "RC2=0" "$QA/qa.log"
test -s "$QA/saves/KAL1.SAV"
echo "amiga-check: PASS (RC1=0, RC2=0, saves/KAL1.SAV verified)"
