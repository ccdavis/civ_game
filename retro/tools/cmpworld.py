"""cmpworld.py - compare two world histories written by "ref sim" and by the port's sim test.

    uv run --no-project python retro/tools/cmpworld.py <go-output> <port-output> [--max N]

Each file is a series of "== year N" lines, each followed by one line of JSON. Worlds are
compared value by value. A field missing on one side matches an empty value on the other
(the Go game leaves empty fields out of its JSON). Numbers must be equal exactly.
Exits 0 when the histories match, 1 when they differ.
"""

import json
import sys


def load(path):
    years = []
    with open(path, encoding="utf-8", errors="replace") as f:
        lines = f.read().splitlines()
    i = 0
    while i < len(lines):
        if lines[i].startswith("== year "):
            # "== year N" or, in a stage-by-stage trace, "== year N stage <name>".
            years.append((lines[i][8:], json.loads(lines[i + 1])))
            i += 2
        else:
            i += 1
    return years


def empty(v):
    return v is None or v == 0 or v == "" or v is False or v == [] or v == {}


def diff(a, b, path, out):
    if isinstance(a, dict) and isinstance(b, dict):
        for k in sorted(set(a) | set(b)):
            if k not in a:
                if not deep_empty(b[k]):
                    out.append((f"{path}.{k}", "(absent)", b[k]))
            elif k not in b:
                if not deep_empty(a[k]):
                    out.append((f"{path}.{k}", a[k], "(absent)"))
            else:
                diff(a[k], b[k], f"{path}.{k}", out)
        return
    if isinstance(a, list) and isinstance(b, list):
        if len(a) != len(b):
            out.append((f"{path} (length)", len(a), len(b)))
        for i in range(min(len(a), len(b))):
            diff(a[i], b[i], f"{path}[{i}]", out)
        return
    if empty(a) and empty(b):
        return
    if isinstance(a, bool) or isinstance(b, bool):
        if a is not b:
            out.append((path, a, b))
        return
    if isinstance(a, (int, float)) and isinstance(b, (int, float)):
        if float(a) != float(b):
            out.append((path, a, b))
        return
    if a != b:
        out.append((path, a, b))


def deep_empty(v):
    if isinstance(v, dict):
        return all(deep_empty(x) for x in v.values())
    if isinstance(v, list):
        return len(v) == 0
    return empty(v)


def short(v):
    s = json.dumps(v, ensure_ascii=False) if not isinstance(v, str) or v != "(absent)" else v
    return s if len(s) <= 110 else s[:107] + "..."


def main():
    args = [a for a in sys.argv[1:] if not a.startswith("--")]
    limit = 12
    if "--max" in sys.argv:
        limit = int(sys.argv[sys.argv.index("--max") + 1])
        args = [a for a in args if a != str(limit)]
    if len(args) != 2:
        sys.exit(__doc__)
    go, port = load(args[0]), load(args[1])
    for i in range(min(len(go), len(port))):
        (gy, gw), (py, pw) = go[i], port[i]
        out = []
        if gy != py:
            out.append(("year", gy, py))
        diff(gw, pw, "world", out)
        if out:
            print(f"first difference in dump {i} (year {gy}): {len(out)} fields differ")
            for path, a, b in out[:limit]:
                print(f"  {path}\n      go:   {short(a)}\n      port: {short(b)}")
            if len(out) > limit:
                print(f"  ... and {len(out) - limit} more")
            sys.exit(1)
    if len(go) != len(port):
        print(f"histories have different lengths: go {len(go)} dumps, port {len(port)} dumps")
        sys.exit(1)
    print(f"match: {len(go)} dumps")


if __name__ == "__main__":
    main()
