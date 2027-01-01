#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
SRC="$ROOT/retro/coco3"
OUT="$ROOT/retro/build/coco3"
QA="$OUT/qa"
XROAR="$ROOT/retro/build/coco3-tools/prefix/bin/xroar"

mkdir -p "$QA"
rm -f "$QA"/*.png "$QA"/qa_saves.dsk

# Build fresh CoCo 3 images
"$SRC/build_coco3.sh"

# Copy clean 160KB SAVES.DSK for QA
cp "$OUT/SAVES.DSK" "$QA/qa_saves.dsk"

run_qa_session() {
    local label="$1"
    local load_slot="$2"
    local script="$3"
    shift 3
    local shots=("$@")

    echo "==> CoCo 3 QA Session: $label (load_slot=$load_slot, ${#shots[@]} screenshots)"
    uv run --no-project python "$SRC/mkdisk.py" qa "$QA/qa_saves.dsk" \
        --load-slot "$load_slot" --script "$script"

    HOME=/tmp SDL_RENDER_DRIVER=software xvfb-run -a -s "-screen 0 800x600x24" \
        uv run --no-project python - "$XROAR" "$OUT" "$QA" "$label" "${shots[@]}" << 'PYEOF'
import os, re, select, signal, subprocess, sys, time

xroar, out_dir, qa_dir, label = sys.argv[1:5]
shots = sys.argv[5:]

cmd = [
    "stdbuf", "-oL", "-eL",
    xroar, "-ui", "sdl", "-machine", "coco3", "-ram", "512",
    "-tv-input", "rgb", "-vo-picture", "underscan",
    "-extbas", f"{out_dir}/coco3_boot.rom",
    "-cart", "rsdos", "-cart-rom", f"{out_dir}/fdc_stub.rom", "-no-cart-autorun",
    "-load-fd0", f"{out_dir}/KALYRIA.DSK",
    "-load-fd1", f"{qa_dir}/qa_saves.dsk",
    "-ao", "null", "-no-ratelimit", "-debug-fdc", "1",
]
proc = subprocess.Popen(cmd, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True, bufsize=1)
marker_idx = 0
t0 = time.time()
last_act = t0
done = False
last_lines = []

try:
    while True:
        now = time.time()
        if now - t0 > 40 or now - last_act > 12:
            subprocess.run(["import", "-window", "root", f"{qa_dir}/debug_timeout.png"], check=False)
            print(f"TIMEOUT in {label} (elapsed={now-t0:.1f}s idle={now-last_act:.1f}s markers={marker_idx}/{len(shots)})", file=sys.stderr)
            print("Last FDC lines:\n" + "".join(last_lines[-15:]), file=sys.stderr)
            break
        r, _, _ = select.select([proc.stdout], [], [], 0.25)
        if not r:
            if proc.poll() is not None:
                break
            continue
        line = proc.stdout.readline()
        if not line:
            break
        last_act = time.time()
        last_lines.append(line)
        # Detect c3_qa_mark() writing Drive 1 Track 34 ($22) Sector 18 ($12)
        if "TR=22 SR=12" in line and "write-sector" in line:
            if marker_idx < len(shots):
                name = shots[marker_idx]
                time.sleep(0.06)
                proc.send_signal(signal.SIGSTOP)
                out_png = f"{qa_dir}/{name}.png"
                subprocess.run(["import", "-window", "root", out_png], check=True)
                proc.send_signal(signal.SIGCONT)
                print(f"  [QA] Captured {name}.png ({os.path.getsize(out_png)} B) at t={time.time()-t0:.2f}s", flush=True)
                marker_idx += 1
            else:
                print(f"  [QA] Received final QA_DONE marker at t={time.time()-t0:.2f}s!", flush=True)
                done = True
                time.sleep(0.25)
                proc.send_signal(signal.SIGINT)
                break
finally:
    if proc.poll() is None:
        proc.terminate()
    try:
        proc.wait(timeout=3)
    except subprocess.TimeoutExpired:
        proc.kill()
        proc.wait()

if not done:
    sys.exit(f"ERROR: {label} did not reach final QA_DONE (markers={marker_idx}/{len(shots)})")
PYEOF

    # Verify QA_DONE persisted in Track 34 Sector 18 (LBA 629) of qa_saves.dsk!
    uv run --no-project python - "$QA/qa_saves.dsk" << 'PYEOF'
import sys
data = open(sys.argv[1], "rb").read()
sec = data[629*256 : 630*256]
tag = sec.split(b"\x00", 1)[0].decode("latin1", errors="replace")
print(f"  [QA] Drive 1 LBA 629 marker = {tag!r}")
if tag != "QA_DONE":
    sys.exit(f"ERROR: Expected QA_DONE in LBA 629, got {tag!r}")
PYEOF
}

# Run 1: Title -> New Game (Ardasha #4, native doctrine) -> Dynamic Map -> Council Hall ->
#        Marshal Door -> Ledger -> Save Slot 1 -> End Year 1 -> Year Summary -> Quit!
# Note: scr_setup_new: '4' previews Ardasha, '\n' picks Ardasha, '\n' picks native doctrine.
#       scr_show_map: '\n' enters Council Hall.
#       council_hall: '3' opens Marshal, '\e' returns, 'l' opens Ledger, '\n' returns,
#       's' opens Save/Load modal -> '1' Save -> '1' Slot 1 -> '\n' default name -> '\n' notice,
#       '0' End Year -> 'y' confirm -> Year 1 Summary -> '\n' -> Spring Y2 Briefing ('\n') ->
#       Council Hall -> 'q' Quit -> 'n' don't save -> 'q' Quit title!
run_qa_session "Run 1 (Full Gameplay + Save)" 0 \
    '@01_TITLE;14\n\n@02_MAP;\n@03_HALL;3@04_MARSH;\el@05_LEDGR;\ns11\n0y@06_YEAR1;\n\nqnq' \
    01_TITLE 02_MAP 03_HALL 04_MARSH 05_LEDGR 06_YEAR1

# Verify K3SV saved world exists in Drive 1 Slot 1 (LBA 18)!
uv run --no-project python - "$QA/qa_saves.dsk" << 'PYEOF'
import struct, sys
data = open(sys.argv[1], "rb").read()
hdr = data[18*256 : 19*256]
magic = hdr[0:4]
if magic != b"K3SV":
    sys.exit(f"ERROR: Slot 1 LBA 18 magic is {magic!r}, expected b'K3SV'!")
dlen = struct.unpack(">H", hdr[4:6])[0]
name = hdr[6:16].split(b"\x00", 1)[0].decode("latin1", errors="replace")
wmagic = hdr[16:20]
print(f"  [QA] Verified Drive 1 Slot 1 Save: magic=K3SV len={dlen} name={name!r} world_magic={wmagic!r}")
if wmagic != b"K3WR":
    sys.exit(f"ERROR: Unexpected World magic {wmagic!r}")
PYEOF

# Run 2: Auto-load Drive 1 Slot 1 via K3QA load_slot=1 -> verify restored Dynamic Map & Quit!
run_qa_session "Run 2 (Reload Drive 1 Save)" 1 \
    '@07_LOAD;\nqn' \
    07_LOAD

echo "==> ALL COCO 3 512K QA CHECKS PASSED!"
ls -lh "$QA"/*.png
