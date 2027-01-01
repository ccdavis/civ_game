#!/usr/bin/env bash
set -euo pipefail

# Build Kalyria for Atari ST / STE (68000, Timer-B 32-Color Split + 640px Med-Res + YM2149).
# Requires:
#   - retro/build/fpc-m68k/bin/ppcross68k
#   - retro/build/fpc-m68k/units/m68k-atari/*.ppu
#   - retro/build/m68k-tools/bin/atari-{vasmm68k_std,vlink}

ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
RETRO="$ROOT/retro"
FPC="$RETRO/build/fpc-m68k/bin/ppcross68k"
UDIR="$RETRO/build/fpc-m68k/units/m68k-atari"
OUT="$RETRO/build/atari"

if [ ! -x "$FPC" ]; then
  echo "build_atari: missing $FPC (build ppcross68k first)" >&2
  exit 1
fi

export PATH="$RETRO/build/m68k-tools/bin:$PATH"
mkdir -p "$OUT/SAVES"

"$FPC" -Tatari -Cp68000 -Avasm -XV -O1 -Cs65536 \
  -Fu"$UDIR" \
  -Fu"$RETRO/atari" \
  -Fu"$RETRO/pascal" \
  -Fi"$RETRO/pascal" \
  -Fi"$RETRO/atari" \
  -FU"$OUT" \
  -o"$OUT/KALYRIA.TOS" \
  "$RETRO/atari/Kalyria.pas"

cp "$RETRO/atari/KALYRIA.STX" "$OUT/KALYRIA.STX"

echo "Built Atari ST/STE 68000 binary:"
ls -lh "$OUT/KALYRIA.TOS" "$OUT/KALYRIA.STX"
