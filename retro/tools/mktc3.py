#!/usr/bin/env python3
"""Prepare and build Kalyria with Borland Turbo C++ 3.00 (8086 Medium model) in DOSBox."""
import os
import re
import shutil
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
SRC = ROOT / "src"
APP = ROOT / "app"

HDR_MAP = {
    "chronicle.h": "CHRONICL.H",
    "chronicle_types.h": "CHR_TYPE.H",
}

SRC_MAP = {
    "chronicle.cpp": "CHRONICL.CPP",
    "cli_menus1.cpp": "CLIMEN1.CPP",
    "cli_menus2.cpp": "CLIMEN2.CPP",
    "espionage.cpp": "ESPIONAG.CPP",
    "logistics.cpp": "LOGISTIC.CPP",
    "military1.cpp": "MILITRY1.CPP",
    "military2.cpp": "MILITRY2.CPP",
    "military3.cpp": "MILITRY3.CPP",
    "provinces.cpp": "PROVINCE.CPP",
    "simulation.cpp": "SIMULAT1.CPP",
    "simulation2.cpp": "SIMULAT2.CPP",
    "world_data.cpp": "WORLDDAT.CPP",
}


def fix_arm_for_scope(text: str) -> str:
    """Turbo C++ 3.00 uses ARM for-init scope (loop vars stay declared in enclosing block).
    Strip repeated `int`/`Int`/`unsigned` declarations in `for (TYPE VAR = ...)` within the same block."""
    for_re = re.compile(r"^(\s*for\s*\(\s*)(int|Int|unsigned)\s+([A-Za-z_]\w*)(\s*=)")
    scopes = [set()]
    out_lines = []
    for line in text.splitlines():
        m = for_re.match(line)
        if m:
            var = m.group(3)
            if var in scopes[-1]:
                line = m.group(1) + var + m.group(4) + line[m.end():]
            else:
                scopes[-1].add(var)
        # Track brace depth (ignoring strings and // comments)
        in_str = False
        esc = False
        i = 0
        n = len(line)
        while i < n:
            ch = line[i]
            if in_str:
                if esc:
                    esc = False
                elif ch == "\\":
                    esc = True
                elif ch == '"':
                    in_str = False
            else:
                if ch == "/" and i + 1 < n and line[i + 1] == "/":
                    break
                elif ch == '"':
                    in_str = True
                elif ch == "{":
                    scopes.append(set())
                elif ch == "}":
                    if len(scopes) > 1:
                        scopes.pop()
            i += 1
        out_lines.append(line)
    return "\n".join(out_lines) + "\n"


def rewrite_includes(text: str) -> str:
    text = text.replace('#include "../src/', '#include "')
    for old, new in HDR_MAP.items():
        text = text.replace(f'#include "{old}"', f'#include "{new.lower()}"')
    return fix_arm_for_scope(text)


def dos_name(name: str, mapping: dict) -> str:
    if name in mapping:
        return mapping[name]
    stem, ext = os.path.splitext(name)
    assert len(stem) <= 8, f"Filename too long for 8.3 DOS: {name}"
    return (stem + ext).upper()


RESIDENT_DOS = {
    "MAIN.CPP",
    "CLI_CORE.CPP",
    "CONSTS.CPP",
    "CORE.CPP",
    "GOMATH.CPP",
    "RNG.CPP",
    "STRLIT.CPP",
    "STRPOOL.CPP",
    "SUPPORT.CPP",
}


def prepare(out_dir: Path, extra_flags: list, use_overlay: bool = False, bc31: bool = False):
    raw_dir = out_dir / "rawgen"
    gen_dir = out_dir / "gen"
    inc_dir = out_dir / "inc"
    obj_dir = out_dir / "obj"
    for d in (raw_dir, gen_dir, inc_dir, obj_dir):
        d.mkdir(parents=True, exist_ok=True)

    # 1. Run mkstrings.py --fixed --intern on all game sources (excluding JSON dump/jsonin)
    game_srcs = sorted(
        p for p in SRC.glob("*.cpp") if p.name not in ("dump.cpp", "jsonin.cpp")
    )
    str_pool = out_dir / "KALYRIA.STR"
    cmd = [
        sys.executable,
        str(ROOT / "tools" / "mkstrings.py"),
        "--fixed",
        "--intern",
        str(raw_dir),
        str(str_pool),
        "8",
    ] + [str(p) for p in game_srcs]
    subprocess.run(cmd, check=True)
    # 1b. Lower Fixed ops/conversions to native scalar `long` Q21.10 via clang AST
    subprocess.run(
        [sys.executable, str(ROOT / "tools" / "mkfixed.py"), str(SRC), str(raw_dir)],
        check=True,
    )

    # 2. Copy headers with 8.3 names and rewritten includes
    for h in sorted(SRC.glob("*.h")):
        dst = inc_dir / dos_name(h.name, HDR_MAP)
        dst.write_text(rewrite_includes(h.read_text()))
    for h in sorted(raw_dir.glob("*.h")):
        dst = inc_dir / dos_name(h.name, HDR_MAP)
        dst.write_text(rewrite_includes(h.read_text()))

    # 3. Copy preprocessed sources + app/main.cpp with 8.3 names
    dos_srcs = []
    for p in sorted(raw_dir.glob("*.cpp")):
        dname = dos_name(p.name, SRC_MAP)
        (gen_dir / dname).write_text(rewrite_includes(p.read_text()))
        dos_srcs.append(dname)
    main_text = rewrite_includes((APP / "main.cpp").read_text())
    (gen_dir / "MAIN.CPP").write_text(main_text)
    dos_srcs.insert(0, "MAIN.CPP")

    # 4. Write TCC.CFG (and TCCOVR.CFG when building with VROOMM overlays)
    tc_root = r"C:" if bc31 else r"C:\TC"
    cc_exe = "BCC" if bc31 else "TCC"
    # Note: -p (Pascal calls) triggers a BC++ 3.1 codegen bug dropping `++i` in function args
    # (e.g. `parseI64(argv[++i], &ok)`). Keep cdecl with -O1 -k- -vi- for compact code;
    # Fixed operators live once in resident GOMATH.OBJ instead of duplicating per translation unit.
    opt_flags = ["-O1", "-k-", "-vi-"] if bc31 else ["-O", "-Z"]
    cfg_lines = (
        ["-mm"]
        + opt_flags
        + [
            "-d",
            "-f-",
            "-N",
            "-c",
            "-g0",
            "-w-inl",
            "-w-par",
            "-w-aus",
            "-w-pia",
            "-w-sig",
            "-w-rch",
            "-DKALYRIA_COMPACT",
            "-DKALYRIA_FIXED",
            "-DKALYRIA_EXTSTR",
            "-DKALYRIA_BINSAVE",
            "-DKALYRIA_NO_JSON",
            f"-I{tc_root}\\INCLUDE;D:\\INC;D:\\GEN",
            r"-nD:\OBJ",
        ]
        + extra_flags
    )
    if use_overlay:
        cfg_lines.append("-DKALYRIA_TC_OVR")
        cfg_lines.append("-Y")
    (out_dir / "TCC.CFG").write_text("\r\n".join(cfg_lines) + "\r\n")
    if use_overlay:
        ovr_lines = [x for x in cfg_lines if x != "-Y"] + ["-Yo"]
        (out_dir / "TCCOVR.CFG").write_text("\r\n".join(ovr_lines) + "\r\n")

    # 5. Write TLINK response file (LINK.RSP)
    res_srcs = [s for s in dos_srcs if (not use_overlay) or (s in RESIDENT_DOS)]
    ovr_srcs = [s for s in dos_srcs if use_overlay and (s not in RESIDENT_DOS)]
    res_objs = [r"D:\OBJ\\" + os.path.splitext(s)[0] + ".OBJ" for s in res_srcs]
    ovr_objs = [r"D:\OBJ\\" + os.path.splitext(s)[0] + ".OBJ" for s in ovr_srcs]

    lib_dir = f"{tc_root}\\LIB"
    if use_overlay:
        link_lines = [f"/m /s /c /v- {lib_dir}\\C0M.OBJ +"]
        for o in res_objs:
            link_lines.append(f"{o} +")
        link_lines.append("/o " + ovr_objs[0] + " +")
        for i, o in enumerate(ovr_objs[1:]):
            sep = " +" if i + 1 < len(ovr_objs[1:]) else " /o-"
            link_lines.append(f"{o}{sep}")
        link_lines.append(r"D:\KALYRIA.EXE")
        link_lines.append(r"D:\KALYRIA.MAP")
        link_lines.append(f"{lib_dir}\\OVERLAY.LIB {lib_dir}\\CM.LIB")
    else:
        link_lines = [f"/m /s /c /v- {lib_dir}\\C0M.OBJ +"]
        for i, o in enumerate(res_objs):
            sep = " +" if i + 1 < len(res_objs) else ""
            link_lines.append(f"{o}{sep}")
        link_lines.append(r"D:\KALYRIA.EXE")
        link_lines.append(r"D:\KALYRIA.MAP")
        link_lines.append(f"{lib_dir}\\CM.LIB")
    (out_dir / "LINK.RSP").write_text("\r\n".join(link_lines) + "\r\n")

    # 6. Write BUILD.BAT (batching 5 files per compiler invocation to keep DOS command lines short)
    bat = [
        "@echo off",
        f"set PATH={tc_root}\\BIN;Z:\\",
        "d:",
        r"if exist D:\BUILD.LOG del D:\BUILD.LOG",
        r"if exist D:\KALYRIA.EXE del D:\KALYRIA.EXE",
        r"if exist D:\OBJ\*.OBJ del D:\OBJ\*.OBJ",
    ]
    batch_size = 5
    for i in range(0, len(res_srcs), batch_size):
        chunk = " ".join(r"D:\GEN\\" + s for s in res_srcs[i : i + batch_size])
        bat.append(f"{cc_exe} +D:\\TCC.CFG {chunk} >> D:\\BUILD.LOG")
    for i in range(0, len(ovr_srcs), batch_size):
        chunk = " ".join(r"D:\GEN\\" + s for s in ovr_srcs[i : i + batch_size])
        bat.append(f"{cc_exe} +D:\\TCCOVR.CFG {chunk} >> D:\\BUILD.LOG")
    bat.append(r"TLINK @D:\LINK.RSP >> D:\BUILD.LOG")
    bat.append(r"if exist D:\KALYRIA.EXE echo BUILD_OK >> D:\BUILD.LOG")
    (out_dir / "BUILD.BAT").write_text("\r\n".join(bat) + "\r\n")
    tag = "BC++ 3.1" if bc31 else "TC++ 3.0"
    mode = f"VROOMM overlay ({len(res_srcs)} res, {len(ovr_srcs)} ovr)" if use_overlay else "flat"
    print(f"mktc3: prepared {len(dos_srcs)} sources ({tag} {mode}) in {out_dir}")


def main():
    args = sys.argv[1:]
    use_overlay = False
    bc31 = False
    if "--overlay" in args:
        use_overlay = True
        args.remove("--overlay")
    if "--bc31" in args:
        bc31 = True
        args.remove("--bc31")
    out_dir = Path(args[0]) if args else ROOT / "build" / "tc3game"
    extra = args[1:]
    prepare(out_dir, extra, use_overlay=use_overlay, bc31=bc31)


if __name__ == "__main__":
    main()
