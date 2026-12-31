"""mkstrings.py - extract long string literals from retro/src/*.cpp into KALYRIA.STR
and emit transformed C++ sources in an output directory so prose, art descriptions,
menus, and templates stay on disk instead of resident RAM.

Usage:
    uv run --no-project python retro/tools/mkstrings.py <out_src_dir> <out_str_file> <min_len> <src1.cpp> ...
"""

import os
import struct
import sys
import zlib
from pathlib import Path

# Files whose long strings are NOT extracted (low-level runtime / I/O / save).
SKIP_FILES = {
    "core.cpp",
    "strpool.cpp",
    "support.cpp",
    "gomath.cpp",
    "rng.cpp",
    "consts.cpp",
    "save.cpp",
    "savebin.cpp",
    "dump.cpp",
    "jsonin.cpp",
}

# Static process-lifetime table initializers: their strings stay live across keepReset(),
# so leave literals in place (only ~12 KB total across these tables).
SKIP_FUNCTIONS = {
    "doctrineTable",
    "geographyData",
    "KalyriaProvinces",
    "fillReligions",
    "tacticsFill",
    "covertOpsFill",
    "prisonerExchangeModeRow",
    "prisonerExchangeModeIndex",
    "climatePhases",
    "coastRaidRoute",
}

# Functions that consume string arguments immediately and never store/return the pointer:
# safe to load into the tiny circular ring buffer (extTmp) instead of g_tmp.
IMMEDIATE_FIRST_ARG = {
    "sfmt", "outf", "outln", "Ask", "pause", "describe", "addf",
}
IMMEDIATE_ANY_ARG = {
    "containsAny", "scontains", "shasPrefix", "shasSuffix", "sindex", "slastIndex", "sreplaceAll",
}
# Per-world functions whose string literals are stored into WorldState/Nation structs
# (freed on keepReset() between games) and therefore need extKeep().
KEEP_FUNCTIONS = {
    "initialNations",
    "generatePriesthoodRequest",
    "createReligiousRequest",
    "AddReligionRequest",
}


def decode_c_string(lit: str) -> bytes:
    """Decode a C++ string literal (including surrounding quotes) into raw UTF-8 bytes."""
    assert lit[0] == '"' and lit[-1] == '"'
    raw = lit[1:-1]
    out = bytearray()
    i = 0
    n = len(raw)
    while i < n:
        c = raw[i]
        if c != "\\":
            out.extend(c.encode("utf-8"))
            i += 1
            continue
        i += 1
        if i >= n:
            break
        esc = raw[i]
        i += 1
        if esc == "n":
            out.append(0x0A)
        elif esc == "r":
            out.append(0x0D)
        elif esc == "t":
            out.append(0x09)
        elif esc == "\\":
            out.append(0x5C)
        elif esc == '"':
            out.append(0x22)
        elif esc == "'":
            out.append(0x27)
        elif esc == "0" or ("0" <= esc <= "7"):
            oct_digits = esc
            while len(oct_digits) < 3 and i < n and "0" <= raw[i] <= "7":
                oct_digits += raw[i]
                i += 1
            out.append(int(oct_digits, 8) & 0xFF)
        elif esc == "x":
            hex_digits = ""
            while i < n and raw[i] in "0123456789abcdefABCDEF":
                hex_digits += raw[i]
                i += 1
            out.append(int(hex_digits, 16) & 0xFF)
        else:
            out.extend(esc.encode("utf-8"))
    return bytes(out)


def tokenize_cpp(text: str):
    """Yield (kind, value) tokens preserving exact source text."""
    i = 0
    n = len(text)
    while i < n:
        c = text[i]
        # Preprocessor directive at start of line
        if c == "#" and (i == 0 or text[i - 1] == "\n"):
            j = i
            while j < n:
                if text[j] == "\n" and (j == 0 or text[j - 1] != "\\"):
                    break
                j += 1
            yield ("PP", text[i:j])
            i = j
            continue
        # Line comment
        if c == "/" and i + 1 < n and text[i + 1] == "/":
            j = text.find("\n", i)
            if j < 0:
                j = n
            yield ("COMMENT", text[i:j])
            i = j
            continue
        # Block comment
        if c == "/" and i + 1 < n and text[i + 1] == "*":
            j = text.find("*/", i + 2)
            j = n if j < 0 else j + 2
            yield ("COMMENT", text[i:j])
            i = j
            continue
        # String literal
        if c == '"':
            j = i + 1
            while j < n:
                if text[j] == "\\":
                    j += 2
                    continue
                if text[j] == '"':
                    j += 1
                    break
                j += 1
            yield ("STR", text[i:j])
            i = j
            continue
        # Char literal
        if c == "'":
            j = i + 1
            while j < n:
                if text[j] == "\\":
                    j += 2
                    continue
                if text[j] == "'":
                    j += 1
                    break
                j += 1
            yield ("CHAR", text[i:j])
            i = j
            continue
        # Whitespace
        if c in " \t\r\n":
            j = i + 1
            while j < n and text[j] in " \t\r\n":
                j += 1
            yield ("WS", text[i:j])
            i = j
            continue
        # Identifier
        if c.isalpha() or c == "_":
            j = i + 1
            while j < n and (text[j].isalnum() or text[j] == "_"):
                j += 1
            yield ("ID", text[i:j])
            i = j
            continue
        # Number literal (for optional --float32 suffixing)
        if c.isdigit() or (c == "." and i + 1 < n and text[i + 1].isdigit()):
            j = i
            if c == "0" and j + 1 < n and text[j + 1] in "xX":
                j += 2
                while j < n and (text[j].isalnum() or text[j] == "_"):
                    j += 1
                yield ("NUM", text[i:j])
                i = j
                continue
            while j < n and text[j].isdigit():
                j += 1
            is_fp = False
            if j < n and text[j] == ".":
                is_fp = True
                j += 1
                while j < n and text[j].isdigit():
                    j += 1
            if j < n and text[j] in "eE":
                is_fp = True
                j += 1
                if j < n and text[j] in "+-":
                    j += 1
                while j < n and text[j].isdigit():
                    j += 1
            while j < n and text[j] in "uUlLfF":
                j += 1
            yield ("FP" if is_fp else "NUM", text[i:j])
            i = j
            continue
        # Punctuation / other
        yield ("PUNCT", c)
        i += 1


def transform_file(src_path: Path, min_len: int, pool: dict, pool_list: list, float32: bool = False, fixed: bool = False, intern_map=None, intern_blob=None) -> str:
    text = src_path.read_text()
    bn = src_path.name
    if bn in SKIP_FILES:
        if bn == "consts.cpp" and (fixed or float32):
            out_c = []
            for kind, val in tokenize_cpp(text):
                if kind == "FP" and fixed:
                    q = int(round(float(val.rstrip("fFlL")) * 1024.0))
                    out_c.append(f"fxRaw({q}L)")
                elif kind == "FP" and float32 and val[-1] not in "fFlL":
                    out_c.append(val + "f")
                else:
                    out_c.append(val)
            return "".join(out_c)
        return text

    tokens = list(tokenize_cpp(text))
    # First merge adjacent STR tokens separated only by WS/COMMENT (C++ string literal concatenation)
    merged = []
    i = 0
    while i < len(tokens):
        if tokens[i][0] == "STR":
            parts = [tokens[i][1]]
            raw_parts = [tokens[i][1]]
            j = i + 1
            while j < len(tokens):
                k = j
                between = []
                while k < len(tokens) and tokens[k][0] in ("WS", "COMMENT"):
                    between.append(tokens[k][1])
                    k += 1
                if k < len(tokens) and tokens[k][0] == "STR":
                    parts.append(tokens[k][1])
                    raw_parts.extend(between)
                    raw_parts.append(tokens[k][1])
                    j = k + 1
                else:
                    break
            merged.append(("STR_GROUP", (parts, "".join(raw_parts))))
            i = j
        else:
            merged.append(tokens[i])
            i += 1

    # Walk tokens tracking brace depth, current function name, and whether inside static/const initializer
    hdr_inc = '#include "strpool.h"\n'
    if intern_map is not None:
        hdr_inc += '#include "strlit.h"\n'
    out = [hdr_inc]
    brace_depth = 0
    current_func = ""
    in_brace_init = False
    brace_init_depth = 0
    prev_sig = []  # last few significant tokens (kind, val)
    skip_rest_art = False

    for idx, (kind, val) in enumerate(merged):
        # In compact builds, art.cpp's #else branch is 700 lines of dead procedural art prose:
        # pass it through verbatim without bloating KALYRIA.STR or g_strBlob.
        if (fixed or float32) and bn == "art.cpp" and kind == "PP" and val.strip() == "#else" and brace_depth == 0:
            skip_rest_art = True
        if skip_rest_art:
            out.append(val[1] if kind == "STR_GROUP" else val)
            continue
        if kind == "PUNCT":
            if val == "{":
                # Check if this '{' starts a function body (depth 0, preceded by ')' or 'const')
                # or an array/struct initializer (preceded by '=')
                if prev_sig and prev_sig[-1] == ("PUNCT", "="):
                    in_brace_init = True
                    brace_init_depth = brace_depth + 1
                elif brace_depth == 0:
                    # Try to recover function name before '('
                    # Find matching '(' backwards in prev_sig
                    paren = 0
                    fname = ""
                    for pk, pv in reversed(prev_sig):
                        if pv == ")":
                            paren += 1
                        elif pv == "(":
                            paren -= 1
                            if paren == 0:
                                continue
                        elif paren == 0 and pk == "ID" and pv != "const":
                            fname = pv
                            break
                    current_func = fname
                brace_depth += 1
            elif val == "}":
                if in_brace_init and brace_depth == brace_init_depth:
                    in_brace_init = False
                brace_depth = max(0, brace_depth - 1)
                if brace_depth == 0:
                    current_func = ""
            out.append(val)
            prev_sig.append((kind, val))
            if len(prev_sig) > 32:
                prev_sig.pop(0)
            continue

        if kind == "STR_GROUP":
            parts, raw_src = val
            decoded = b"".join(decode_c_string(p) for p in parts)
            # Determine whether safe to extract:
            # Require at least one space so internal identifier keys (snake_case policy/doctrine/
            # objective/nation/religion IDs) stay as static literals in RAM.
            can_extract = (
                len(decoded) >= min_len
                and b" " in decoded
                and brace_depth > 0
                and not in_brace_init
                and current_func not in SKIP_FUNCTIONS
            )
            # Skip sizeof("..."), extern "C", char x[] = "..."
            if can_extract and prev_sig:
                last_k, last_v = prev_sig[-1]
                if last_v in ("sizeof", "extern"):
                    can_extract = False
                elif len(prev_sig) >= 2 and prev_sig[-1] == ("PUNCT", "=") and prev_sig[-2] == ("PUNCT", "]"):
                    can_extract = False

            if can_extract:
                # Decide between extKeep (persistent tables/world) and extStr (temporary)
                use_keep = current_func in KEEP_FUNCTIONS
                # Also if this is a direct assignment to a Nation/World/Campaign/Temple field in religion/world_data/provinces/etc.
                if not use_keep and bn in ("world_data.cpp", "provinces.cpp", "religion.cpp", "military1.cpp", "espionage.cpp"):
                    if prev_sig and prev_sig[-1] == ("PUNCT", "="):
                        if len(prev_sig) >= 3 and prev_sig[-3] in (("PUNCT", ">"), ("PUNCT", ".")):
                            use_keep = True

                if decoded not in pool:
                    pool[decoded] = len(pool_list)
                    pool_list.append(decoded)
                sid = pool[decoded]
                # Check if this literal is an immediately-consumed call argument (extTmp).
                use_tmp = False
                if not use_keep and len(prev_sig) >= 2:
                    if prev_sig[-1] == ("PUNCT", "(") and prev_sig[-2][0] == "ID" and prev_sig[-2][1] in (IMMEDIATE_FIRST_ARG | IMMEDIATE_ANY_ARG):
                        use_tmp = True
                    else:
                        # Check enclosing call for IMMEDIATE_ANY_ARG (e.g. containsAny(note, "...", "..."))
                        pdep = 0
                        for pi in range(len(prev_sig) - 1, 0, -1):
                            pk, pv = prev_sig[pi]
                            if pv == ")":
                                pdep += 1
                            elif pv == "(":
                                if pdep == 0:
                                    if prev_sig[pi - 1][0] == "ID" and prev_sig[pi - 1][1] in IMMEDIATE_ANY_ARG:
                                        use_tmp = True
                                    break
                                pdep -= 1
                fn = "extKeep" if use_keep else ("extTmp" if use_tmp else "extStr")
                out.append(f"{fn}({sid}u)")
            elif intern_map is not None:
                # Intern remaining in-RAM string literal into shared g_strBlob so Open Watcom
                # never duplicates identical literals across or within translation units.
                can_intern = True
                if prev_sig:
                    last_k, last_v = prev_sig[-1]
                    if last_v in ("sizeof", "extern"):
                        can_intern = False
                    elif len(prev_sig) >= 2 and prev_sig[-1] == ("PUNCT", "=") and prev_sig[-2] == ("PUNCT", "]"):
                        can_intern = False
                if can_intern:
                    # For prose strings (>= 12 bytes with a space) inside SKIP_FUNCTIONS or
                    # brace initializers, store a 3-byte SOH tag in g_strBlob and put the actual
                    # text in KALYRIA.STR so it consumes 4 bytes instead of ~200 bytes in DGROUP!
                    if len(decoded) >= 12 and b" " in decoded:
                        if decoded not in pool:
                            pool[decoded] = len(pool_list)
                            pool_list.append(decoded)
                        sid = pool[decoded]
                        assert sid < 4096, f"too many external strings for 2-byte tag: {sid}"
                        tag_bytes = bytes([1, 0x20 + (sid & 0x3F), 0x20 + ((sid >> 6) & 0x3F)])
                        if tag_bytes not in intern_map:
                            intern_map[tag_bytes] = len(intern_blob)
                            intern_blob.extend(tag_bytes)
                            intern_blob.append(0)
                        off = intern_map[tag_bytes]
                        out.append(f"(g_strBlob+{off})")
                    else:
                        if decoded not in intern_map:
                            intern_map[decoded] = len(intern_blob)
                            intern_blob.extend(decoded)
                            intern_blob.append(0)
                        off = intern_map[decoded]
                        out.append(f"(g_strBlob+{off})")
                else:
                    out.append(raw_src)
            else:
                out.append(raw_src)
            prev_sig.append((kind, ""))
            if len(prev_sig) > 32:
                prev_sig.pop(0)
            continue

        if kind == "FP" and fixed:
            clean = val.rstrip("fFlL")
            q = int(round(float(clean) * 1024.0))
            if in_brace_init:
                out.append(f"{q}L")
            else:
                out.append(f"fxRaw({q}L)")
            prev_sig.append((kind, val))
            if len(prev_sig) > 32:
                prev_sig.pop(0)
            continue

        if kind == "FP" and float32:
            if val[-1] not in "fFlL":
                out.append(val + "f")
            else:
                out.append(val)
            prev_sig.append((kind, val))
            if len(prev_sig) > 32:
                prev_sig.pop(0)
            continue

        out.append(val)
        if kind not in ("WS", "COMMENT", "PP"):
            prev_sig.append((kind, val))
            if len(prev_sig) > 32:
                prev_sig.pop(0)

    return "".join(out)


def main():
    args = sys.argv[1:]
    float32 = False
    fixed = False
    intern = False
    if "--float32" in args:
        float32 = True
        args.remove("--float32")
    if "--fixed" in args:
        fixed = True
        args.remove("--fixed")
    if "--intern" in args:
        intern = True
        args.remove("--intern")
    if len(args) < 4:
        sys.exit("usage: mkstrings.py [--float32] [--fixed] [--intern] <out_src_dir> <out_str_file> <min_len> <src1.cpp> ...")
    out_dir = Path(args[0])
    str_file = Path(args[1])
    min_len = int(args[2])
    srcs = [Path(p) for p in args[3:]]

    out_dir.mkdir(parents=True, exist_ok=True)
    str_file.parent.mkdir(parents=True, exist_ok=True)

    pool = {}
    pool_list = []
    intern_map = {} if intern else None
    intern_blob = bytearray() if intern else None
    for src in srcs:
        transformed = transform_file(src, min_len, pool, pool_list, float32=float32, fixed=fixed, intern_map=intern_map, intern_blob=intern_blob)
        dst = out_dir / src.name
        if not dst.exists() or dst.read_text() != transformed:
            dst.write_text(transformed)

    if intern:
        (out_dir / "strlit.h").write_text(
            "#ifndef KALYRIA_STRLIT_H\n#define KALYRIA_STRLIT_H\n"
            "extern const char g_strBlob[];\n#endif\n"
        )
        lines = ['#include "strlit.h"', "const char g_strBlob[] = {"]
        for i in range(0, len(intern_blob), 24):
            chunk = intern_blob[i:i + 24]
            lines.append("    " + ",".join(str(b) for b in chunk) + ",")
        lines.append("};")
        (out_dir / "strlit.cpp").write_text("\n".join(lines) + "\n")
        print(f"mkstrings: interned {len(intern_map)} unique in-RAM literals into {len(intern_blob):,} bytes")

    # Write KALYRIA.STR:
    #   4B magic "KSTR", 2B count, 4B crc32, (count+1)*4B offsets, raw string bytes
    data = bytearray()
    offsets = []
    for b in pool_list:
        offsets.append(len(data))
        data.extend(b)
    offsets.append(len(data))
    crc = zlib.crc32(data) & 0xFFFFFFFF

    blob = bytearray()
    blob.extend(b"KSTR")
    blob.extend(struct.pack("<HI", len(pool_list), crc))
    for off in offsets:
        blob.extend(struct.pack("<I", off))
    blob.extend(data)
    str_file.write_bytes(blob)
    print(f"mkstrings: {len(pool_list)} unique strings, {len(data):,} text bytes -> {str_file} ({len(blob):,} bytes)")


if __name__ == "__main__":
    main()
