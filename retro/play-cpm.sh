#!/usr/bin/env bash
# Launch Kalyria (Full-Featured CP/M-80 Z80 Edition, Turbo Pascal 3.01A) in RunCPM.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
CPM_OUT="$SCRIPT_DIR/build/cpm"
PLAY_DIR="$SCRIPT_DIR/build/cpm-play"
A0_DIR="$PLAY_DIR/A/0"
RUNCPM="$SCRIPT_DIR/build/cpm-tools/RunCPM-master/RunCPM/RunCPM"

if [[ ! -x "$RUNCPM" ]]; then
  echo "ERROR: RunCPM binary not found at $RUNCPM" >&2
  echo "Build RunCPM under retro/build/cpm-tools/RunCPM-master/RunCPM first." >&2
  exit 1
fi

if [[ ! -f "$CPM_OUT/KALYRIA.COM" || ! -f "$CPM_OUT/KALYRIA.000" || ! -f "$CPM_OUT/KALYRIA.STR" ]]; then
  echo "Building Kalyria CP/M-80 binaries..."
  uv run --no-project python "$SCRIPT_DIR/cpm/build_cpm.py"
fi

mkdir -p "$A0_DIR"
cp -f "$CPM_OUT/KALYRIA.COM" "$A0_DIR/KALYRIA.COM"
cp -f "$CPM_OUT/KALYRIA.000" "$A0_DIR/KALYRIA.000"
cp -f "$CPM_OUT/KALYRIA.STR" "$A0_DIR/KALYRIA.STR"

cat <<EOF
==============================================================================
  KALYRIA: CHRONICLES OF THE LONG DESCENT -- Full CP/M-80 (Z80) Edition
==============================================================================
  Files    : KALYRIA.COM (38 KB) + KALYRIA.000 (102 KB) + KALYRIA.STR (10 KB)
  TPA      : \$D000 (52 KB) -- CP/M 2.2 (180K+ floppy) & CP/M 3.0 (256K+ M:)
  Saves    : $A0_DIR/*.SAV
  Commands : At A0>, type  KALYRIA         (default: 22-line pager, Plain TTY)
                     or    KALYRIA NOPAGE  (disable 22-line pager for tall TTYs)
             Inside Kalyria, press [T] to cycle Plain/ANSI/ADM-3A/VT52 mode.
             On 256K+ CP/M 3.0 hardware, copy all 3 files to M: for RAM-disk speed.
             At A0>, type  EXIT  to leave RunCPM.
==============================================================================
EOF

cd "$PLAY_DIR"
exec "$RUNCPM"
