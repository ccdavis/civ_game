#!/usr/bin/env python3
"""Package Kalyria CoCo 3 512K multi-bank floppy images & helper files.

Outputs under build_dir:
  - KALYRIA.DSK : 720 KB DS/DD JVC floppy (2-byte JVC header 0x12 0x02 + 80x2x18x256B)
                  LBA 0 = K3DS header + 5 bank segments (Kernel + 4x24KB Overlays)
                  LBA 1..N = sequential segment sectors
                  LBA c3x_start.. = KALYRIA.C3X (32-color art & dynamic map pack)
  - SAVES.DSK   : 160 KB SS/DD headerless JVC floppy (35x1x18x256B) for 6x8KB save slots
                  (+ optional Track 34 Sector 1 LBA 612 K3QA automated QA script)
  - fdc_stub.rom: 8 KB zero-filled dummy cartridge ROM for XRoar -cart rsdos
"""
import argparse
import os
import re
import struct
import sys


def gen_kernel_syms(map_path: str, out_asm: str) -> None:
    seen = set()
    lines = ["        SECTION ksyms,bss"]
    with open(map_path, "r") as f:
        for line in f:
            m = re.match(r"Symbol:\s+(\S+)\s+\([^)]+\)\s+=\s+([0-9A-Fa-f]+)", line)
            if not m:
                continue
            name, hexaddr = m.group(1), m.group(2)
            # Only export valid 6809 identifier symbols (skip \02section markers & local labels)
            if not re.match(r"^[A-Za-z_][A-Za-z0-9_]*$", name):
                continue
            if (name.startswith("L0") or name.startswith("L1")
                    or name.startswith("funcend_") or name.startswith("funcsize_")
                    or name in ("program_start", "program_end", "start", "initgl_start",
                                "initgl_end", "constructors_start", "constructors_end",
                                "destructors_start", "destructors_end", "_main")):
                continue
            if name in seen:
                continue
            seen.add(name)
            lines.append(f"{name:32s} EQU ${hexaddr.upper()}")
            lines.append(f"        EXPORT {name}")
    lines.append("        ENDSECTION")
    with open(out_asm, "w") as f:
        f.write("\n".join(lines) + "\n")
    print(f"Exported {len(seen)} resident kernel symbols -> {out_asm}")


def build_disks(args) -> None:
    segments = [
        ("kernel",    args.kernel,   0x3D, 94),  # $A000-$FDFF (max 23.5 KB)
        ("ov_sim_a",  args.ov_sim_a, 0x27, 96),  # $4000-$9FFF (max 24 KB)
        ("ov_sim_b",  args.ov_sim_b, 0x2A, 96),  # $4000-$9FFF (max 24 KB)
        ("ov_doors_a",args.ov_da,    0x2D, 96),  # $4000-$9FFF (max 24 KB)
        ("ov_doors_b",args.ov_db,    0x3A, 96),  # $4000-$9FFF (max 24 KB)
    ]

    seg_blobs = []
    total_code_secs = 0
    for name, path, bank, max_secs in segments:
        data = open(path, "rb").read()
        nsec = (len(data) + 255) // 256
        if nsec > max_secs:
            sys.exit(f"ERROR: {name} is {len(data)} bytes ({nsec} sectors) > max {max_secs} sectors!")
        padded = data + b"\x00" * (nsec * 256 - len(data))
        seg_blobs.append((name, bank, nsec, padded))
        total_code_secs += nsec
        print(f"  Segment {name:10s}: {len(data):5d} B ({nsec:2d}/{max_secs} secs) -> banks ${bank:02X}..${bank+(nsec+31)//32-1:02X}")

    c3x_data = open(args.c3x, "rb").read()
    c3x_secs = (len(c3x_data) + 255) // 256
    c3x_padded = c3x_data + b"\x00" * (c3x_secs * 256 - len(c3x_data))
    c3x_start_lba = 1 + total_code_secs

    # 720 KB DS/DD floppy: 80 cyl * 2 heads * 18 sec * 256 B = 2880 sectors = 737,280 B
    TOTAL_SECS_720K = 80 * 2 * 18
    used_secs = c3x_start_lba + c3x_secs
    if used_secs > TOTAL_SECS_720K:
        sys.exit(f"ERROR: Disk overflow ({used_secs} > {TOTAL_SECS_720K} sectors)")

    # Build LBA 0 K3DS header
    hdr = bytearray(256)
    hdr[0:4] = b"K3DS"
    struct.pack_into(">HHBB", hdr, 4, c3x_start_lba, c3x_secs, len(seg_blobs), 0)
    off = 10
    for _, bank, nsec, _ in seg_blobs:
        struct.pack_into(">HBB", hdr, off, nsec, bank, 0)
        off += 4

    disk = bytearray(TOTAL_SECS_720K * 256)
    disk[0:256] = hdr
    lba = 1
    for _, _, nsec, padded in seg_blobs:
        disk[lba * 256 : (lba + nsec) * 256] = padded
        lba += nsec
    disk[c3x_start_lba * 256 : (c3x_start_lba + c3x_secs) * 256] = c3x_padded

    # Write JVC with 2-byte header: [sectors_per_track=18, sides=2]
    with open(args.out_dsk, "wb") as f:
        f.write(bytes([18, 2]))
        f.write(disk)
    print(f"Wrote {args.out_dsk}: {used_secs}/{TOTAL_SECS_720K} sectors used (C3X @ LBA {c3x_start_lba}, {c3x_secs} secs)")

    # Create blank 160 KB SS/DD SAVES.DSK (35 * 1 * 18 * 256 = 161,280 B, headerless JVC) if missing or forced
    if args.out_saves and (args.force_saves or not os.path.exists(args.out_saves)):
        with open(args.out_saves, "wb") as f:
            f.write(b"\x00" * (35 * 18 * 256))
        print(f"Wrote blank 160KB {args.out_saves}")

    # Create 8 KB dummy FDC cartridge ROM for XRoar -cart rsdos
    if args.fdc_stub:
        with open(args.fdc_stub, "wb") as f:
            f.write(b"\x00" * 8192)


def inject_qa(args) -> None:
    path = args.saves_dsk
    if not os.path.exists(path):
        data = bytearray(35 * 18 * 256)
    else:
        data = bytearray(open(path, "rb").read())
        if len(data) < 35 * 18 * 256:
            data.extend(b"\x00" * (35 * 18 * 256 - len(data)))

    # Write K3QA script at Track 34 Sector 1 (LBA 612)
    sec = bytearray(256)
    sec[0:4] = b"K3QA"
    sec[4] = args.load_slot & 0xFF
    raw_script = args.script.encode("latin1")
    if len(raw_script) > 249:
        sys.exit("ERROR: QA script too long (>249 bytes)")
    sec[5 : 5 + len(raw_script)] = raw_script
    data[612 * 256 : 613 * 256] = sec
    # Clear marker sector at LBA 629
    data[629 * 256 : 630 * 256] = b"\x00" * 256
    with open(path, "wb") as f:
        f.write(data)
    print(f"Injected K3QA script (load_slot={args.load_slot}, {len(raw_script)} bytes) into {path}")


def main() -> None:
    ap = argparse.ArgumentParser()
    sub = ap.add_subparsers(dest="cmd", required=True)

    p_sym = sub.add_parser("ksyms")
    p_sym.add_argument("map_file")
    p_sym.add_argument("out_asm")

    p_dsk = sub.add_parser("disk")
    p_dsk.add_argument("--kernel", required=True)
    p_dsk.add_argument("--ov-sim-a", required=True)
    p_dsk.add_argument("--ov-sim-b", required=True)
    p_dsk.add_argument("--ov-da", required=True)
    p_dsk.add_argument("--ov-db", required=True)
    p_dsk.add_argument("--c3x", required=True)
    p_dsk.add_argument("--out-dsk", required=True)
    p_dsk.add_argument("--out-saves", default="")
    p_dsk.add_argument("--force-saves", action="store_true")
    p_dsk.add_argument("--fdc-stub", default="")

    p_qa = sub.add_parser("qa")
    p_qa.add_argument("saves_dsk")
    p_qa.add_argument("--load-slot", type=int, default=0)
    p_qa.add_argument("--script", required=True)

    args = ap.parse_args()
    if args.cmd == "ksyms":
        gen_kernel_syms(args.map_file, args.out_asm)
    elif args.cmd == "disk":
        build_disks(args)
    elif args.cmd == "qa":
        inject_qa(args)


if __name__ == "__main__":
    main()
