#!/usr/bin/env bash
set -euo pipefail

# Launch Kalyria (Atari ST / STE 32-Color Split + 640px Med-Res + YM2149) in Hatari.
# Usage:
#   ./play-atari.sh [--machine st|ste] [--seed N] [--load FILE] [--mute] [--playscript FILE]
# Default machine: ste (4,096-color palette; use --machine st for stock 1985 512-color ST).

RETRO="$(cd "$(dirname "$0")" && pwd)"
OUT="$RETRO/build/atari"

MACHINE="ste"
PASS_ARGS=()
while [ $# -gt 0 ]; do
  case "$1" in
    --machine)
      shift
      MACHINE="${1:-ste}"
      ;;
    *)
      PASS_ARGS+=("$1")
      ;;
  esac
  shift || true
done

if [ ! -f "$OUT/KALYRIA.TOS" ] || [ ! -f "$OUT/KALYRIA.STX" ]; then
  "$RETRO/atari/build_atari.sh"
fi

HATARI_BIN=""
if command -v hatari >/dev/null 2>&1; then
  HATARI_BIN="$(command -v hatari)"
elif [ -x "$RETRO/build/hatari/root/usr/bin/hatari" ]; then
  HATARI_BIN="$RETRO/build/hatari/root/usr/bin/hatari"
else
  echo "play-atari: hatari not found (install hatari or extract under retro/build/hatari/root)" >&2
  exit 1
fi

TOS_IMG="$RETRO/build/hatari/etos512us.img"
if [ ! -f "$TOS_IMG" ]; then
  echo "play-atari: missing EmuTOS ROM at $TOS_IMG" >&2
  exit 1
fi

mkdir -p "$OUT/SAVES"
printf '%s\n' "--savedir SAVES ${PASS_ARGS[*]:-}" > "$OUT/KALYRIA.ARG"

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

exec "$HATARI_BIN" \
  --tos "$TOS_IMG" \
  --machine "$MACHINE" \
  --memsize 2 \
  --monitor rgb \
  --harddrive "$OUT" \
  --auto 'C:\KALYRIA.TOS' \
  --fast-boot on \
  --statusbar off
