#!/usr/bin/env bash
set -euo pipefail

# Launch Kalyria (Commodore Amiga 64-Color EHB + 640px HiRes + Paula 3-Voice) in FS-UAE.
# Any extra flags (--seed N, --load FILE, --mute, --playscript FILE) are forwarded to Kalyria.

RETRO="$(cd "$(dirname "$0")" && pwd)"
OUT="$RETRO/build/amiga"

if [ ! -f "$OUT/Kalyria" ] || [ ! -f "$OUT/KALYRIA.AGX" ]; then
  "$RETRO/amiga/build_amiga.sh"
fi

# Locate fs-uae (prefer system install, fallback to local retro/build/fs-uae/root)
FSUAE_BIN=""
FSUAE_SHARE=""
if command -v fs-uae >/dev/null 2>&1; then
  FSUAE_BIN="$(command -v fs-uae)"
elif [ -x "$RETRO/build/fs-uae/root/usr/bin/fs-uae" ]; then
  FSUAE_BIN="$RETRO/build/fs-uae/root/usr/bin/fs-uae"
  FSUAE_SHARE="$RETRO/build/fs-uae/root/usr/share/fs-uae"
  export LD_LIBRARY_PATH="$RETRO/build/fs-uae/root/usr/lib/x86_64-linux-gnu:${LD_LIBRARY_PATH:-}"
else
  echo "play-amiga: fs-uae not found (install fs-uae or extract under retro/build/fs-uae/root)" >&2
  exit 1
fi

mkdir -p "$OUT/S" "$OUT/saves" "$OUT/fsbase"

ARGS=""
for a in "$@"; do
  ARGS="$ARGS $a"
done

cat > "$OUT/S/Startup-Sequence" <<EOF
FailAt 200
Stack 65536
Kalyria --savedir saves$ARGS
EOF

cat > "$OUT/kalyria.fs-uae" <<EOF
[fs-uae]
amiga_model = A500
chip_memory = 1024
fast_memory = 2048
kickstart_file = internal
hard_drive_0 = $OUT
accuracy = 0
uae_cpu_speed = max
EOF

SHARE_ARGS=()
if [ -n "$FSUAE_SHARE" ]; then
  SHARE_ARGS+=(--share-dir="$FSUAE_SHARE")
fi

# On WSL2 with WSLg, force SDL2 onto XWayland (x11) for reliable keyboard input
# and wire PulseAudio cleanly.
if [[ -d /mnt/wslg ]]; then
  export DISPLAY="${DISPLAY:-:0}"
  export XDG_RUNTIME_DIR="${XDG_RUNTIME_DIR:-/mnt/wslg/runtime-dir}"
  export SDL_VIDEODRIVER="${SDL_VIDEODRIVER:-x11}"
  if [[ -S /mnt/wslg/PulseServer ]]; then
    export PULSE_SERVER="${PULSE_SERVER:-unix:/mnt/wslg/PulseServer}"
    export SDL_AUDIODRIVER="${SDL_AUDIODRIVER:-pulseaudio}"
  fi
fi

exec "$FSUAE_BIN" --base-dir="$OUT/fsbase" "${SHARE_ARGS[@]}" "$OUT/kalyria.fs-uae"
