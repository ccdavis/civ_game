#!/usr/bin/env python3
"""build_tp7.py - Build and optionally benchmark Kalyria with Turbo Pascal 7.0 in 640 KB DOSBox.

Usage:
    uv run --no-project python retro/pascal/build_tp7.py <variant> [--bench]
    variant: tp7 (flat 8086 Q21.10 fixed-point) | tp7ovr (Overlay 96K buf, Q21.10 fixed-point) | all
"""

import os
import shutil
import subprocess
import sys
import time

ROOT = os.path.abspath(os.path.join(os.path.dirname(__file__), ".."))
TP_DIR = os.path.join(ROOT, "build", "tp7comp", "tp", "TP")
DOS_ENV = {"PATH": "/usr/bin:/bin", "SDL_VIDEODRIVER": "dummy", "SDL_AUDIODRIVER": "dummy"}


def run_dosbox(cmds, timeout_s=90):
    args = ["timeout", str(timeout_s), "dosbox", "-conf", os.path.join(ROOT, "dos640.conf")]
    for c in cmds:
        args += ["-c", c]
    args += ["-c", "exit"]
    return subprocess.run(args, env=DOS_ENV, capture_output=True)


def build(variant: str):
    defs = {"tp7": "", "tp7ovr": "OVERLAY"}[variant]
    out = os.path.join(ROOT, "build", variant)
    src = os.path.join(out, "src")
    if os.path.exists(src):
        shutil.rmtree(src)
    os.makedirs(src, exist_ok=True)
    for fn in ("KALYRIA.EXE", "KALYRIA.OVR"):
        p = os.path.join(out, fn)
        if os.path.exists(p):
            os.remove(p)

    gfx_src = os.path.join(ROOT, "pascal", "KALYRIA.GFX")
    inc_src = os.path.join(ROOT, "pascal", "KMapGeo.inc")
    if not (os.path.exists(gfx_src) and os.path.exists(inc_src)):
        subprocess.run(
            ["go", "run", "./retro/tools/mkgfx", "-out", gfx_src, "-inc", inc_src],
            cwd=os.path.dirname(ROOT),
            check=True,
        )
    shutil.copy2(gfx_src, os.path.join(out, "KALYRIA.GFX"))

    subprocess.run(
        ["uv", "run", "--no-project", "python", os.path.join(ROOT, "pascal", "mkpstr.py"),
         os.path.join(ROOT, "pascal"), src, os.path.join(out, "KALYPAS.STR")],
        check=True,
    )

    dflag = f"/D{defs}" if defs else ""
    tpc = r"c:\bin\tpc.exe"
    flags = f"/L -$D- -$L- {dflag} /UC:\\UNITS /ED:\\"
    run_dosbox([
        f"mount c {TP_DIR}",
        f"mount d {out}",
        "d:",
        "cd src",
        f"{tpc} {flags} /B KSIM.PAS > D:\\B1.LOG",
        f"{tpc} {flags} /M KALYRIA.PAS > D:\\B2.LOG",
    ])

    b1 = open(os.path.join(out, "B1.LOG"), errors="replace").read()
    b2 = open(os.path.join(out, "B2.LOG"), errors="replace").read()
    b2_sum = [l.strip() for l in b2.splitlines() if "bytes code" in l or "Error" in l]
    b1_err = [l.strip() for l in b1.splitlines() if "Error" in l]
    exe_p = os.path.join(out, "KALYRIA.EXE")
    ovr_p = os.path.join(out, "KALYRIA.OVR")
    str_p = os.path.join(out, "KALYPAS.STR")
    gfx_p = os.path.join(out, "KALYRIA.GFX")
    exe_sz = os.path.getsize(exe_p) if os.path.exists(exe_p) else 0
    ovr_sz = os.path.getsize(ovr_p) if os.path.exists(ovr_p) else 0
    str_sz = os.path.getsize(str_p) if os.path.exists(str_p) else 0
    gfx_sz = os.path.getsize(gfx_p) if os.path.exists(gfx_p) else 0
    print(
        f"=== {variant} === EXE={exe_sz} ({exe_sz/1024:.1f} KB) "
        f"OVR={ovr_sz} ({ovr_sz/1024:.1f} KB) STR={str_sz} ({str_sz/1024:.1f} KB) "
        f"GFX={gfx_sz} ({gfx_sz/1024:.1f} KB)"
    )
    if b1_err:
        print("  B1 errors:", b1_err)
    print("  TPC:", b2_sum)
    if exe_sz == 0:
        print(b1[-1200:])
        print(b2[-1200:])
        sys.exit(1)
    return out


def bench(out: str):
    for kind, seed, yrs, fn in [("tour", 3, 10, "TOUR3.IN"), ("random", 3, 10, "RAND3.IN"), ("random", 42, 20, "RAND42.IN")]:
        raw = subprocess.check_output(
            ["uv", "run", "--no-project", "python", os.path.join(ROOT, "tools", "mkplay.py"), kind, str(seed), str(yrs)]
        )
        with open(os.path.join(out, fn), "wb") as f:
            f.write(raw.replace(b"\r\n", b"\n").replace(b"\n", b"\r\n"))

    for fn, outfn, seed in [("TOUR3.IN", "TOUR3.OUT", 3), ("RAND3.IN", "RAND3.OUT", 3), ("RAND42.IN", "RAND42.OUT", 42)]:
        t0 = time.time()
        run_dosbox([
            f"mount d {out}",
            "d:",
            f"KALYRIA.EXE --seed {seed} --mem < {fn} > {outfn}",
        ], timeout_s=120)
        dt = time.time() - t0
        txt = open(os.path.join(out, outfn), errors="replace").read()
        lines = txt.splitlines()
        mem = [l.strip() for l in lines if "TP7 MEM" in l]
        yrs = [l.strip() for l in lines if "  YEAR " in l and "CHRONICLE" in l]
        errs = [l.strip() for l in lines if "Runtime error" in l or "Fatal" in l or "Overlay init" in l]
        print(f"  {fn:9s}: {dt:5.2f}s | {len(lines):5d} lines | {len(yrs):3d} yrs | {mem} | errs={errs}")
        if errs or len(yrs) == 0:
            sys.exit(1)


def main():
    if len(sys.argv) < 2:
        print("Usage: build_tp7.py <tp7|tp7ovr|all> [--bench]")
        sys.exit(2)
    target = sys.argv[1]
    do_bench = "--bench" in sys.argv[2:]
    targets = ["tp7", "tp7ovr"] if target == "all" else [target]
    for v in targets:
        out = build(v)
        if do_bench:
            bench(out)


if __name__ == "__main__":
    main()
