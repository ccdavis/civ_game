#!/usr/bin/env bash
set -euo pipefail

# Build Kalyria for Commodore Amiga (68000, OCS/ECS 64-color EHB + 640px HiRes + Paula).
# Requires:
#   - retro/build/fpc-m68k/bin/ppcross68k
#   - retro/build/fpc-m68k/units/m68k-amiga/*.ppu
#   - retro/build/m68k-tools/bin/m68k-amiga-{vasmm68k_std,vlink}

ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
RETRO="$ROOT/retro"
FPC="$RETRO/build/fpc-m68k/bin/ppcross68k"
UDIR="$RETRO/build/fpc-m68k/units/m68k-amiga"
OUT="$RETRO/build/amiga"

if [ ! -x "$FPC" ]; then
  echo "build_amiga: missing $FPC (build ppcross68k first)" >&2
  exit 1
fi

export PATH="$RETRO/build/m68k-tools/bin:$PATH"
mkdir -p "$OUT/S" "$OUT/saves"

"$FPC" -Tamiga -Cp68000 -Avasm -XV -O1 \
  -Fu"$UDIR" \
  -Fu"$RETRO/amiga" \
  -Fu"$RETRO/pascal" \
  -Fi"$RETRO/pascal" \
  -Fi"$RETRO/amiga" \
  -FU"$OUT" \
  -o"$OUT/Kalyria" \
  "$RETRO/amiga/Kalyria.pas"

cp "$RETRO/amiga/KALYRIA.AGX" "$OUT/KALYRIA.AGX"

echo "Built Commodore Amiga 68000 binary:"
ls -lh "$OUT/Kalyria" "$OUT/KALYRIA.AGX"
