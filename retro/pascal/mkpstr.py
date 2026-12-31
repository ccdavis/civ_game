#!/usr/bin/env python3
"""mkpstr.py - Extract PS('...'), PWL('...'), PWS('...') strings from Turbo Pascal sources
into an external disk pool KALYPAS.STR and write staged 8.3 DOS .PAS files.

Usage:
    uv run --no-project python retro/pascal/mkpstr.py <src_dir> <out_dir> <str_path>
"""

import os
import re
import struct
import sys

# Normalise any UTF-8 punctuation into clean DOS ASCII
def to_dos_ascii(s: str) -> bytes:
    s = (s.replace("\u2014", "--")
          .replace("\u2013", "-")
          .replace("\u2022", "*")
          .replace("\u2019", "'")
          .replace("\u2018", "'")
          .replace("\u201c", '"')
          .replace("\u201d", '"')
          .replace("\u2212", "-"))
    return s.encode("ascii", errors="replace")


def parse_pascal_string_expr(src: str, pos: int):
    """Parse one or more Pascal string literals/char codes joined by '+' up to ')'.
    Returns (decoded_str, end_pos_after_rparen) or None if not a pure constant string."""
    n = len(src)
    parts = []
    i = pos
    while True:
        while i < n and src[i] in " \t\r\n":
            i += 1
        if i >= n:
            return None
        if src[i] == "'":
            i += 1
            buf = []
            while i < n:
                if src[i] == "'":
                    if i + 1 < n and src[i + 1] == "'":
                        buf.append("'")
                        i += 2
                    else:
                        i += 1
                        break
                else:
                    buf.append(src[i])
                    i += 1
            else:
                return None
            parts.append("".join(buf))
        elif src[i] == "#":
            i += 1
            j = i
            while j < n and src[j].isdigit():
                j += 1
            if j == i:
                return None
            parts.append(chr(int(src[i:j])))
            i = j
        else:
            return None

        while i < n and src[i] in " \t\r\n":
            i += 1
        if i < n and src[i] == "+":
            i += 1
            continue
        if i < n and src[i] in ("'", "#"):
            continue
        if i < n and src[i] == ")":
            return "".join(parts), i + 1
        return None


CALL_RE = re.compile(r"\b(PS|PWL|PWS)\s*\(")


def process_source(text: str, pool_map: dict, pool_list: list, fname: str) -> str:
    out = []
    pos = 0
    n = len(text)
    in_brace = False
    in_paren_star = False
    in_str = False

    while pos < n:
        ch = text[pos]
        if in_brace:
            out.append(ch)
            if ch == "}":
                in_brace = False
            pos += 1
            continue
        if in_paren_star:
            if ch == "*" and pos + 1 < n and text[pos + 1] == ")":
                out.append("*)")
                in_paren_star = False
                pos += 2
            else:
                out.append(ch)
                pos += 1
            continue
        if in_str:
            out.append(ch)
            if ch == "'":
                if pos + 1 < n and text[pos + 1] == "'":
                    out.append("'")
                    pos += 2
                    continue
                in_str = False
            pos += 1
            continue

        if ch == "{":
            in_brace = True
            out.append(ch)
            pos += 1
            continue
        if ch == "(" and pos + 1 < n and text[pos + 1] == "*":
            in_paren_star = True
            out.append("(*")
            pos += 2
            continue
        if ch == "'":
            in_str = True
            out.append(ch)
            pos += 1
            continue

        if ch == "P":
            m = CALL_RE.match(text, pos)
            if m:
                kind = m.group(1)
                parsed = parse_pascal_string_expr(text, m.end())
                if parsed is not None:
                    raw_s, end_pos = parsed
                    raw_bytes = to_dos_ascii(raw_s)
                    if kind == "PS" and len(raw_bytes) > 255:
                        raise ValueError(
                            f"{fname}: PS() string exceeds 255 bytes ({len(raw_bytes)}): {raw_s[:60]!r}"
                        )
                    sid = pool_map.get(raw_bytes)
                    if sid is None:
                        sid = len(pool_list)
                        pool_map[raw_bytes] = sid
                        pool_list.append(raw_bytes)
                    if kind == "PS":
                        out.append(f"PoolS({sid})")
                    elif kind == "PWL":
                        out.append(f"PoolWL({sid})")
                    else:
                        out.append(f"PoolWS({sid})")
                    pos = end_pos
                    continue

        out.append(ch)
        pos += 1

    return "".join(out)


def main():
    if len(sys.argv) != 4:
        sys.stderr.write("Usage: mkpstr.py <src_dir> <out_dir> <str_file>\n")
        sys.exit(2)
    src_dir, out_dir, str_path = sys.argv[1], sys.argv[2], sys.argv[3]
    os.makedirs(out_dir, exist_ok=True)
    os.makedirs(os.path.dirname(os.path.abspath(str_path)), exist_ok=True)

    pool_map = {}
    pool_list = []

    files = sorted(f for f in os.listdir(src_dir) if f.lower().endswith((".pas", ".inc")))
    for fname in files:
        in_path = os.path.join(src_dir, fname)
        out_path = os.path.join(out_dir, fname.upper())
        with open(in_path, "r", encoding="utf-8") as f:
            text = f.read()
        if fname.lower().endswith(".pas") and fname.lower() != "kstrpool.pas":
            text = process_source(text, pool_map, pool_list, fname)
        # Convert to DOS CRLF and ASCII-safe comments/strings
        text_bytes = to_dos_ascii(text.replace("\r\n", "\n")).replace(b"\n", b"\r\n")
        for lno, line in enumerate(text_bytes.split(b"\r\n"), 1):
            if len(line) > 125:
                raise ValueError(f"{fname}:{lno} exceeds TP7 126-char line limit ({len(line)} chars)")
        with open(out_path, "wb") as f:
            f.write(text_bytes)

    # Write KALYPAS.STR:
    #   4B magic 'KSTR'
    #   2B count (uint16 LE)
    #   2B reserved (0)
    #   (count+1)*4B offsets (uint32 LE) from file start
    #   raw string bytes
    count = len(pool_list)
    header_size = 8 + (count + 1) * 4
    offsets = []
    cur = header_size
    for b in pool_list:
        offsets.append(cur)
        cur += len(b)
    offsets.append(cur)

    with open(str_path, "wb") as f:
        f.write(b"KSTR")
        f.write(struct.pack("<HH", count, 0))
        for off in offsets:
            f.write(struct.pack("<I", off))
        for b in pool_list:
            f.write(b)

    total_text = cur - header_size
    print(f"mkpstr: {count} unique strings, {total_text} bytes text -> {str_path} ({cur} bytes total)")


if __name__ == "__main__":
    main()
