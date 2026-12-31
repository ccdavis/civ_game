#!/usr/bin/env python3
"""mkfixed.py - lower type-checked Fixed C++ sources in-place to native scalar `long` Q21.10.

Uses `clang++ -Xclang -ast-dump=json -DKALYRIA_FIXED_AST` (where `real` is `struct Fixed`)
to find exact byte spans of:
  - Fixed * Fixed  -> fxMul(lhs, rhs)
  - Fixed / Fixed  -> fxDiv(lhs, rhs)
  - Fixed *= Fixed -> fxMulEq(lhs, rhs)
  - Fixed /= Fixed -> fxDivEq(lhs, rhs)
  - Fixed(int/long/uint/ulong) conversions -> fxI(arg) (or 0L for literal 0)

All other ops (+, -, -x, +=, -=, ==, !=, <, <=, >, >=, =, Fixed*int, fxRaw, FixedRaw)
then compile directly as native 32-bit `long` arithmetic in DX:AX on 16-bit 8086 compilers
(Open Watcom, Borland C++ 3.1, Turbo C++ 3.0) with zero struct-wrapper code bloat.

Usage:
    uv run --no-project python retro/tools/mkfixed.py <src_include_dir> <gen_dir>
"""
import concurrent.futures
import json
import os
import subprocess
import sys
from pathlib import Path

SKIP_LOWER = {
    "core.cpp",
    "gomath.cpp",
    "rng.cpp",
    "strpool.cpp",
    "strlit.cpp",
    "support.cpp",
    "savebin.cpp",
    "dump.cpp",
    "jsonin.cpp",
}


def get_span(node):
    r = node.get("range", {})
    b = r.get("begin", {})
    e = r.get("end", {})
    if "expansionLoc" in b:
        b = b["expansionLoc"]
    if "expansionLoc" in e:
        e = e["expansionLoc"]
    bo = b.get("offset")
    eo = e.get("offset")
    tl = e.get("tokLen", 0)
    if bo is None or eo is None:
        return None
    return (bo, eo + tl)


def collect_rewrites(node, rewrites, parent_kind=""):
    """Collect rewrite records: (start, end, kind, arg_spans)."""
    if not isinstance(node, dict):
        return
    k = node.get("kind", "")

    if k == "CXXOperatorCallExpr":
        inners = node.get("inner", [])
        if len(inners) == 3:
            op = inners[0]
            ref = op.get("inner", [{}])[0] if op.get("kind") == "ImplicitCastExpr" else op
            rdecl = ref.get("referencedDecl", {})
            name = rdecl.get("name", "")
            rty = rdecl.get("type", {}).get("qualType", "")
            if name in ("operator*", "operator/") and rty == "Fixed (Fixed, Fixed)":
                sp = get_span(node)
                lhs = get_span(inners[1])
                rhs = get_span(inners[2])
                if sp and lhs and rhs:
                    fn = "fxMul" if name == "operator*" else "fxDiv"
                    rewrites.append((sp[0], sp[1], fn, [lhs, rhs]))
            elif name in ("operator*=", "operator/=") and "Fixed" in rty:
                sp = get_span(node)
                lhs = get_span(inners[1])
                rhs = get_span(inners[2])
                if sp and lhs and rhs:
                    fn = "fxMulEq" if name == "operator*=" else "fxDivEq"
                    rewrites.append((sp[0], sp[1], fn, [lhs, rhs]))
    elif k == "CXXConstructExpr":
        ty = node.get("type", {}).get("qualType", "")
        if ty in ("Fixed", "real", "const Fixed", "const real"):
            inners = node.get("inner", [])
            if len(inners) == 1:
                ity = inners[0].get("type", {}).get("qualType", "")
                if "Fixed" not in ity and "real" not in ity:
                    sp = get_span(node)
                    arg = get_span(inners[0])
                    if sp and arg:
                        if parent_kind == "CXXCtorInitializer":
                            rewrites.append((arg[0], arg[1], "fxI", [arg]))
                        else:
                            rewrites.append((sp[0], sp[1], "fxI", [arg]))

    for c in node.get("inner", []):
        collect_rewrites(c, rewrites, k)


def render_region(src_bytes: bytes, start: int, end: int, by_span: dict, children_map: dict, active_id=None) -> str:
    """Recursively render src_bytes[start:end] applying all nested rewrites inside it."""
    # Find direct child rewrites inside (start, end)
    kids = children_map.get(active_id, [])
    out = []
    pos = start
    for cid in kids:
        cs, ce, fn, arg_spans = by_span[cid]
        if cs < pos:
            continue
        out.append(src_bytes[pos:cs].decode("utf-8"))
        # Render each argument recursively with its own children
        if fn == "fxI":
            a_s, a_e = arg_spans[0]
            arg_txt = render_region(src_bytes, a_s, a_e, by_span, children_map, cid)
            stripped = arg_txt.strip()
            if stripped in ("0", "0L", "0l", "0U", "0u", "0UL", "0ul"):
                out.append("0L")
            else:
                out.append(f"fxI({arg_txt})")
        else:
            # fxMul / fxDiv / fxMulEq / fxDivEq with 2 args
            a0_s, a0_e = arg_spans[0]
            a1_s, a1_e = arg_spans[1]
            # Partition cid's children between arg0 and arg1
            sub_kids = children_map.get(cid, [])
            arg0_kids = [k for k in sub_kids if by_span[k][0] >= a0_s and by_span[k][1] <= a0_e]
            arg1_kids = [k for k in sub_kids if by_span[k][0] >= a1_s and by_span[k][1] <= a1_e]
            children_map[f"{cid}:0"] = arg0_kids
            children_map[f"{cid}:1"] = arg1_kids
            t0 = render_region(src_bytes, a0_s, a0_e, by_span, children_map, f"{cid}:0")
            t1 = render_region(src_bytes, a1_s, a1_e, by_span, children_map, f"{cid}:1")
            out.append(f"{fn}({t0}, {t1})")
        pos = ce
    out.append(src_bytes[pos:end].decode("utf-8"))
    return "".join(out)


def lower_file(cpp_path: Path, src_inc: Path, gen_dir: Path) -> tuple:
    bn = cpp_path.name
    if bn in SKIP_LOWER:
        return (bn, 0, None)
    cmd = [
        "clang++",
        "-std=c++98",
        "-fsyntax-only",
        "-Xclang",
        "-ast-dump=json",
        "-Wno-non-pod-varargs",
        "-Wno-everything",
        "-DKALYRIA_COMPACT",
        "-DKALYRIA_FIXED",
        "-DKALYRIA_FIXED_AST",
        "-DKALYRIA_EXTSTR",
        "-DKALYRIA_BINSAVE",
        "-DKALYRIA_NO_JSON",
        f"-I{src_inc}",
        f"-I{gen_dir}",
        str(cpp_path),
    ]
    r = subprocess.run(cmd, capture_output=True, text=True)
    if r.returncode != 0:
        return (bn, -1, r.stderr[:600])

    ast = json.loads(r.stdout)
    rewrites = []
    in_target = False
    for decl in ast.get("inner", []):
        f = decl.get("loc", {}).get("file") or decl.get("range", {}).get("begin", {}).get("file")
        if f is not None:
            in_target = Path(f).name == bn
        if in_target:
            collect_rewrites(decl, rewrites, "")

    if not rewrites:
        return (bn, 0, None)

    # Deduplicate identical spans (prefer operator over inner construct if same span)
    prio = {"fxMul": 3, "fxDiv": 3, "fxMulEq": 3, "fxDivEq": 3, "fxI": 1}
    dedup = {}
    for item in rewrites:
        key = (item[0], item[1])
        if key not in dedup or prio[item[2]] > prio[dedup[key][2]]:
            dedup[key] = item

    # Sort outer-first: ascending start, descending end
    items = sorted(dedup.values(), key=lambda x: (x[0], -x[1]))
    by_span = {i: item for i, item in enumerate(items)}
    children_map = {None: []}
    stack = []  # stack of (id, start, end)
    for i, (s, e, fn, args) in enumerate(items):
        while stack and stack[-1][2] <= s:
            stack.pop()
        if stack:
            parent_id = stack[-1][0]
            # Verify strictly contained
            if e <= stack[-1][2]:
                children_map.setdefault(parent_id, []).append(i)
            else:
                continue
        else:
            children_map[None].append(i)
        stack.append((i, s, e))

    src_bytes = cpp_path.read_bytes()
    lowered = render_region(src_bytes, 0, len(src_bytes), by_span, children_map, None)
    cpp_path.write_text(lowered)
    return (bn, len(items), None)


def main():
    if len(sys.argv) < 3:
        sys.exit("usage: mkfixed.py <src_include_dir> <gen_dir>")
    src_inc = Path(sys.argv[1]).resolve()
    gen_dir = Path(sys.argv[2]).resolve()
    files = sorted(gen_dir.glob("*.cpp"))
    total_rewrites = 0
    errors = []
    with concurrent.futures.ThreadPoolExecutor(max_workers=min(8, os.cpu_count() or 4)) as ex:
        futs = [ex.submit(lower_file, p, src_inc, gen_dir) for p in files]
        for fut in concurrent.futures.as_completed(futs):
            bn, cnt, err = fut.result()
            if err is not None:
                errors.append((bn, err))
            else:
                total_rewrites += cnt
    if errors:
        for bn, err in sorted(errors):
            print(f"mkfixed ERROR in {bn}:\n{err}", file=sys.stderr)
        sys.exit(1)
    print(f"mkfixed: lowered {total_rewrites} Fixed ops/conversions to native long across {len(files)} files")


if __name__ == "__main__":
    main()
