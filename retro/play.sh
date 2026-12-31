#!/usr/bin/env bash
# Interactive DOSBox launcher for Kalyria (Turbo Pascal 7.0 16-bit DOS edition).
# Works directly from WSL2 (WSLg GUI + PulseAudio) or native Linux desktop.
#
# Usage:
#   ./retro/play.sh                 (interactive machine picker)
#   ./retro/play.sh tandy           (1984 Tandy 1000: 320x200 16-color GUI + 3-voice PSG)
#   ./retro/play.sh pcjr            (1983 IBM PCjr:   320x200 16-color GUI + 3-voice PSG)
#   ./retro/play.sh pcjr160         (1983 IBM PCjr:   160x200 16-color + 3-voice PSG)
#   ./retro/play.sh cga             (1981 IBM PC CGA: 320x200 4-color GUI + PC Speaker)
#   ./retro/play.sh cga16           (1981 IBM PC CGA: 160x100 16-color tweaked + PC Speaker)
#   ./retro/play.sh ega             (1984 IBM PC EGA: 320x200 16-color GUI + PC Speaker)
#   ./retro/play.sh mda             (1981 IBM PC MDA: 80x25 monochrome text + PC Speaker)
#
# Options (may follow machine name):
#   --setup   Show Kalyria's in-game hardware setup prompt instead of pre-selecting mode
#   --flat    Use the flat zero-overlay build (tp7) instead of overlaid (tp7ovr)
#   Any other flags (e.g. --nosnd, --brief, --seed 42) are forwarded to KALYRIA.EXE.

set -euo pipefail

RETRO_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
VARIANT="tp7ovr"
SHOW_SETUP=0
MACHINE="${1:-}"
if [[ -n "$MACHINE" && "$MACHINE" != --* ]]; then
  shift
else
  MACHINE=""
fi

EXTRA_ARGS=()
for arg in "$@"; do
  case "$arg" in
    --flat)  VARIANT="tp7" ;;
    --setup) SHOW_SETUP=1 ;;
    -h|--help)
      sed -n '2,20p' "$0" | sed 's/^# \{0,1\}//'
      exit 0
      ;;
    *) EXTRA_ARGS+=("$arg") ;;
  esac
done

if [[ -z "$MACHINE" ]]; then
  echo "============================================================"
  echo "  KALYRIA (1981-1985 IBM PC / PCjr / Tandy 1000 Launcher)"
  echo "============================================================"
  echo "  [1] 1984 Tandy 1000    (320x200 16-color GUI + 3-voice sound)"
  echo "  [2] 1983 IBM PCjr      (320x200 16-color GUI + 3-voice sound)"
  echo "  [3] 1981 IBM PC + CGA  (320x200 4-color GUI  + PC Speaker)"
  echo "  [4] 1981 IBM PC + CGA  (160x100 16-color art + PC Speaker)"
  echo "  [5] 1984 IBM PC + EGA  (320x200 16-color GUI + PC Speaker)"
  echo "  [6] 1981 IBM PC + MDA  (Monochrome Text Only + PC Speaker)"
  echo "  [q] Quit"
  read -r -p "Choose vintage machine [1-6, Enter=1]: " pick
  case "${pick,,}" in
    ""|1) MACHINE="tandy" ;;
    2)    MACHINE="pcjr" ;;
    3)    MACHINE="cga" ;;
    4)    MACHINE="cga16" ;;
    5)    MACHINE="ega" ;;
    6)    MACHINE="mda" ;;
    q)    exit 0 ;;
    *)    echo "Unknown choice: $pick" >&2; exit 1 ;;
  esac
fi

case "${MACHINE,,}" in
  tandy|tandy1000)
    CONF="$RETRO_DIR/dostandy.conf"
    DEF_FLAGS=(--gfx=tandy --snd=tandy)
    ;;
  pcjr|jr)
    CONF="$RETRO_DIR/dospcjr.conf"
    DEF_FLAGS=(--gfx=tandy --snd=tandy)
    ;;
  pcjr160|tandy160)
    CONF="$RETRO_DIR/dospcjr.conf"
    DEF_FLAGS=(--gfx=tandy160 --snd=tandy)
    ;;
  cga|cga4|pc|ibmpc)
    CONF="$RETRO_DIR/doscga.conf"
    DEF_FLAGS=(--gfx=cga4 --snd=spk)
    ;;
  cga16)
    CONF="$RETRO_DIR/doscga.conf"
    DEF_FLAGS=(--gfx=cga16 --snd=spk)
    ;;
  ega|vga)
    CONF="$RETRO_DIR/dosega.conf"
    DEF_FLAGS=(--gfx=ega --snd=spk)
    ;;
  mda|mono|hercules|text)
    CONF="$RETRO_DIR/dosmda.conf"
    DEF_FLAGS=(--gfx=none --snd=spk)
    ;;
  *)
    echo "Unknown machine '$MACHINE'. Try: tandy, pcjr, pcjr160, cga, cga16, ega, mda" >&2
    exit 1
    ;;
esac

GAME_DIR="$RETRO_DIR/build/$VARIANT"
if [[ ! -f "$GAME_DIR/KALYRIA.EXE" ]]; then
  echo "Building $VARIANT first..."
  uv run --no-project python "$RETRO_DIR/pascal/build_tp7.py" "$VARIANT"
fi

if ! command -v dosbox >/dev/null 2>&1; then
  echo "Error: 'dosbox' not found. Install with: sudo apt install dosbox" >&2
  exit 1
fi

# On WSL2 with WSLg, make sure GUI display and PulseAudio are wired cleanly.
if [[ -d /mnt/wslg ]]; then
  export DISPLAY="${DISPLAY:-:0}"
  export WAYLAND_DISPLAY="${WAYLAND_DISPLAY:-wayland-0}"
  export XDG_RUNTIME_DIR="${XDG_RUNTIME_DIR:-/mnt/wslg/runtime-dir}"
  if [[ -S /mnt/wslg/PulseServer ]]; then
    export PULSE_SERVER="${PULSE_SERVER:-unix:/mnt/wslg/PulseServer}"
    export SDL_AUDIODRIVER="${SDL_AUDIODRIVER:-pulseaudio}"
  fi
fi

KALY_ARGS=()
if [[ "$SHOW_SETUP" -eq 0 ]]; then
  KALY_ARGS+=("${DEF_FLAGS[@]}")
fi
KALY_ARGS+=("${EXTRA_ARGS[@]}")

echo "Launching Kalyria ($VARIANT) on $MACHINE in DOSBox..."
exec dosbox \
  -conf "$CONF" \
  -conf "$RETRO_DIR/doswin.conf" \
  -c "mount d \"$GAME_DIR\"" \
  -c "d:" \
  -c "KALYRIA.EXE ${KALY_ARGS[*]}" \
  -c "exit"
