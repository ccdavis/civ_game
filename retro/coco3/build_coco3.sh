#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
SRC="$ROOT/retro/coco3"
OUT="$ROOT/retro/build/coco3"
INT="$OUT/int"
TOOLS="$ROOT/retro/build/coco3-tools/prefix"
CMOC_LIB="$TOOLS/share/cmoc/lib"
export PATH="$TOOLS/bin:$PATH"

mkdir -p "$OUT" "$INT"

echo "==> [1/6] Assembling open-source CoCo 3 512K Boot ROM..."
lwasm --raw --output="$OUT/coco3_boot.rom" "$SRC/coco3_boot.asm"
ls -lh "$OUT/coco3_boot.rom"

echo "==> [2/6] Compiling Resident Kernel (\$A000-\$FDFF, banks \$3D..\$3F, data @ \$0020)..."
cmoc --void-target --org=A000 --data=0020 --limit=FE00 --no-relocate -O2 --raw \
     -i --intdir="$INT" \
     -o "$OUT/kernel.bin" "$SRC/k_common.c" "$SRC/c3_hw.c"

echo "==> Resident Kernel section summary:"
grep -E "^Section: (start|rodata|rwdata|bss|program_end)" "$OUT/kernel.map"
KSZ=$(stat -c%s "$OUT/kernel.bin")
echo "    kernel.bin = $KSZ bytes (limit 24064 B = \$A000..\$FDFF)"
if [ "$KSZ" -gt 24064 ]; then
    echo "ERROR: kernel.bin exceeds \$FDFF (24064 B)!" >&2
    exit 1
fi
if grep -qE "^Section: rwdata .*length [0-9A-F]*[1-9A-F]" "$OUT/kernel.map"; then
    echo "ERROR: kernel has non-zero rwdata (raw binary only loads code+rodata)!" >&2
    exit 1
fi

echo "==> [3/6] Exporting Resident Kernel symbol table for MMU Overlays..."
uv run --no-project python "$SRC/mkdisk.py" ksyms "$OUT/kernel.map" "$INT/kernel_syms.asm"
lwasm --obj -o "$INT/kernel_syms.o" "$INT/kernel_syms.asm"
lwasm --obj -o "$INT/ov_start.o" "$SRC/ov_start.asm"

cat > "$INT/ov.link" << 'EOF'
section start load 4000
section code
section rodata
section ksyms load 0000
entry 4000
EOF

build_overlay() {
    local name="$1"
    local srcfile="$2"
    echo "==> Building MMU Overlay $name (\$4000-\$9FFF, max 24 KB)..."
    cmoc --void-target --org=4000 --data=0020 --no-relocate -O2 -c \
         -o "$INT/${name}.o" "$srcfile"
    lwlink --format=raw --script="$INT/ov.link" --map="$OUT/${name}.map" \
           -o "$OUT/${name}.bin" \
           "$INT/ov_start.o" "$INT/${name}.o" "$INT/kernel_syms.o" \
           -L"$CMOC_LIB" -lcmoc-std-void -lcmoc-crt-void
    local sz
    sz=$(stat -c%s "$OUT/${name}.bin")
    echo "    $name.bin = $sz bytes (limit 24576 B)"
    if [ "$sz" -gt 24576 ]; then
        echo "ERROR: $name.bin exceeds 24 KB MMU overlay window!" >&2
        exit 1
    fi
    # Verify zero overlay rwdata/bss!
    if grep -qE "^Section: (rwdata|bss) .*length [0-9A-F]*[1-9A-F]" "$OUT/${name}.map"; then
        echo "ERROR: $name has non-zero rwdata/bss! Move mutable statics to Resident Kernel!" >&2
        grep -E "^Section: (rwdata|bss)" "$OUT/${name}.map" >&2
        exit 1
    fi
}

echo "==> [4/6] Compiling & linking 4 x 24KB Hardware MMU Overlays..."
build_overlay ov_sim_a   "$SRC/ov_sim_a.c"
build_overlay ov_sim_b   "$SRC/ov_sim_b.c"
build_overlay ov_doors_a "$SRC/ov_doors_a.c"
build_overlay ov_doors_b "$SRC/ov_doors_b.c"

echo "==> [5/6] Packaging 720KB KALYRIA.DSK + 160KB SAVES.DSK..."
uv run --no-project python "$SRC/mkdisk.py" disk \
    --kernel "$OUT/kernel.bin" \
    --ov-sim-a "$OUT/ov_sim_a.bin" \
    --ov-sim-b "$OUT/ov_sim_b.bin" \
    --ov-da "$OUT/ov_doors_a.bin" \
    --ov-db "$OUT/ov_doors_b.bin" \
    --c3x "$SRC/KALYRIA.C3X" \
    --out-dsk "$OUT/KALYRIA.DSK" \
    --out-saves "$OUT/SAVES.DSK" \
    --fdc-stub "$OUT/fdc_stub.rom"

echo "==> [6/6] CoCo 3 512K Build Complete!"
ls -lh "$OUT/coco3_boot.rom" "$OUT/KALYRIA.DSK" "$OUT/SAVES.DSK" "$OUT/kernel.bin" "$OUT"/ov_*.bin
