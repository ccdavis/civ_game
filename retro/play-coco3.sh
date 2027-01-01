#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
OUT="$ROOT/retro/build/coco3"
XROAR="$ROOT/retro/build/coco3-tools/prefix/bin/xroar"

if [ ! -x "$XROAR" ]; then
    echo "XRoar not found at $XROAR. Run 'make -C retro coco3' first." >&2
    exit 1
fi
if [ ! -f "$OUT/KALYRIA.DSK" ] || [ ! -f "$OUT/coco3_boot.rom" ]; then
    echo "Building CoCo 3 Kalyria disk image..."
    "$ROOT/retro/coco3/build_coco3.sh"
fi

# On WSL2 with WSLg, force SDL2 onto XWayland (x11) for reliable keyboard input
# and route audio through WSLg's PulseAudio socket cleanly.
if [[ -d /mnt/wslg ]]; then
    export DISPLAY="${DISPLAY:-:0}"
    export XDG_RUNTIME_DIR="${XDG_RUNTIME_DIR:-/mnt/wslg/runtime-dir}"
    export SDL_VIDEODRIVER="${SDL_VIDEODRIVER:-x11}"
    if [[ -S /mnt/wslg/PulseServer ]]; then
        export PULSE_SERVER="${PULSE_SERVER:-unix:/mnt/wslg/PulseServer}"
        export SDL_AUDIODRIVER="${SDL_AUDIODRIVER:-pulseaudio}"
    fi
fi

AO_ARGS=(-ao sdl -ao-rate 44100 -ao-fragment-frames 1024 -ao-buffer-frames 4096)
EXTRA_ARGS=()
for arg in "$@"; do
    case "$arg" in
        --mute) AO_ARGS=(-ao null) ;;
        *)      EXTRA_ARGS+=("$arg") ;;
    esac
done

echo "Launching Kalyria for Tandy Color Computer 3 (512K, RGB 225-line GIME + 6-bit DAC)..."
exec "$XROAR" \
    -ui sdl \
    -machine coco3 \
    -ram 512 \
    -tv-input rgb \
    -vo-picture underscan \
    -extbas "$OUT/coco3_boot.rom" \
    -cart rsdos \
    -cart-rom "$OUT/fdc_stub.rom" \
    -no-cart-autorun \
    -load-fd0 "$OUT/KALYRIA.DSK" \
    -load-fd1 "$OUT/SAVES.DSK" \
    "${AO_ARGS[@]}" \
    "${EXTRA_ARGS[@]}"
