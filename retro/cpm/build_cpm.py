#!/usr/bin/env python3
"""Build Kalyria for Generic CP/M-80 (Z80) using Borland Turbo Pascal 3.01A under RunCPM.

Sets Compiler Options -> Com-file -> End address D000 (52 KB TPA ceiling) so the
resulting KALYRIA.COM + KALYRIA.000 run safely across 56K/60K/62K/64K CP/M 2.2
and CP/M 3.0 machines (Kaypro, Osborne, TRS-80 Model 4, C128, Amstrad, S-100).
"""
import os
import pty
import re
import select
import shutil
import subprocess
import sys
import time

ROOT = os.path.abspath(os.path.join(os.path.dirname(__file__), "..", ".."))
SRC = os.path.join(ROOT, "retro", "cpm")
TOOLS = os.path.join(ROOT, "retro", "build", "cpm-tools")
RUNCPM = os.path.join(TOOLS, "RunCPM-master", "RunCPM", "RunCPM")
TP3 = os.path.join(TOOLS, "tp301a")
OUT = os.path.join(ROOT, "retro", "build", "cpm")
WORK = os.path.join(OUT, "work")

END_ADDR = "D000"  # 52 KB conservative TPA ceiling for wide CP/M-80 compatibility


def stage_sources(a0: str) -> None:
    for fn in ("TURBO.COM", "TURBO.MSG", "TURBO.OVR"):
        shutil.copy(os.path.join(TP3, fn), os.path.join(a0, fn))
    for fn in sorted(os.listdir(SRC)):
        if fn.upper().endswith((".PAS", ".INC")):
            raw = open(os.path.join(SRC, fn), "rb").read()
            raw = raw.replace(b"\r\n", b"\n").replace(b"\n", b"\r\n")
            open(os.path.join(a0, fn.upper()), "wb").write(raw)


def main() -> None:
    if not os.path.isfile(RUNCPM):
        sys.exit(f"build_cpm: RunCPM binary not found at {RUNCPM}")
    if not os.path.isfile(os.path.join(TP3, "TURBO.COM")):
        sys.exit(f"build_cpm: Turbo Pascal 3.01A not found at {TP3}")

    # Generate external disk prose file KALYRIA.STR & KSTRIDS.INC first
    subprocess.run([sys.executable, os.path.join(SRC, "mkstr.py")], check=True)

    shutil.rmtree(WORK, ignore_errors=True)
    a0 = os.path.join(WORK, "A", "0")
    os.makedirs(a0, exist_ok=True)
    os.makedirs(OUT, exist_ok=True)
    stage_sources(a0)

    master, slave = pty.openpty()
    proc = subprocess.Popen(
        [RUNCPM],
        cwd=WORK,
        stdin=slave,
        stdout=slave,
        stderr=slave,
        close_fds=True,
    )
    os.close(slave)

    def read_until(wait_s: float = 0.4, stop_on: tuple[str, ...] = ()) -> str:
        buf = b""
        t_end = time.time() + wait_s
        while time.time() < t_end:
            r, _, _ = select.select([master], [], [], 0.05)
            if r:
                try:
                    chunk = os.read(master, 4096)
                    if not chunk:
                        break
                    buf += chunk
                    txt = buf.decode("latin1", errors="replace")
                    if stop_on and any(s in txt for s in stop_on):
                        time.sleep(0.05)
                        break
                except OSError:
                    break
        return buf.decode("latin1", errors="replace")

    def send(s: str, wait_s: float = 0.35, stop_on: tuple[str, ...] = ()) -> str:
        os.write(master, s.encode("latin1"))
        return read_until(wait_s, stop_on)

    log = read_until(0.8, ("A0>",))
    log += send("TURBO\r", 1.0, ("(Y/N)?",))
    log += send("Y", 1.0, (">",))
    # Options -> Com-file -> End address D000 -> Quit Options
    log += send("O", 0.5, (">",))
    log += send("C", 0.5, (">",))
    log += send("E", 0.5, ("address:",))
    log += send(END_ADDR + "\r", 0.5, (">",))
    log += send("Q", 0.5, (">",))
    # Main file = KALYRIA, then Compile
    log += send("M", 0.5, ("name:",))
    log += send("KALYRIA\r", 0.6, (">",))
    comp_log = send("C", 12.0, ("Free:", "Press <ESC>", "Error "))
    # Drain any trailing lines from compilation summary
    comp_log += read_until(0.4)
    log += comp_log

    if "Press <ESC>" in comp_log or "Error " in comp_log:
        send("\x1b", 0.3)
        send("Q", 0.3)
        send("EXIT\r", 0.3)
        proc.terminate()
        os.close(master)
        print(comp_log)
        sys.exit("build_cpm: Turbo Pascal 3.01A compilation FAILED!")

    log += send("Q", 0.5, ("A0>",))
    log += send("EXIT\r", 0.5)
    try:
        proc.wait(timeout=3)
    except subprocess.TimeoutExpired:
        proc.kill()
        proc.wait()
    os.close(master)

    com_src = os.path.join(a0, "KALYRIA.COM")
    if not os.path.isfile(com_src):
        print(log)
        sys.exit("build_cpm: KALYRIA.COM was not produced!")

    # Clean old overlay files in OUT (preserve KALYRIA.STR!) and copy freshly compiled binaries
    for fn in os.listdir(OUT):
        if fn == "KALYRIA.COM" or re.match(r"^KALYRIA\.\d{3}$", fn):
            os.remove(os.path.join(OUT, fn))

    built = []
    for fn in sorted(os.listdir(a0)):
        if fn == "KALYRIA.COM" or re.match(r"^KALYRIA\.\d{3}$", fn):
            dst = os.path.join(OUT, fn)
            shutil.copy(os.path.join(a0, fn), dst)
            built.append((fn, os.path.getsize(dst)))
    str_dst = os.path.join(OUT, "KALYRIA.STR")
    if os.path.isfile(str_dst):
        built.append(("KALYRIA.STR", os.path.getsize(str_dst)))

    # Print clean compiler summary
    for line in comp_log.splitlines():
        s = line.strip()
        if any(k in s for k in ("Compiling", "lines", "Code:", "Free:", "Data:", "Overlay")):
            print(" ", s)

    total = sum(sz for _, sz in built)
    print(f"Built CP/M-80 Z80 binaries (End addr ${END_ADDR}, {len(built)} files, {total} bytes total):")
    for fn, sz in built:
        print(f"  {os.path.join(OUT, fn)}  ({sz} bytes)")


if __name__ == "__main__":
    main()
