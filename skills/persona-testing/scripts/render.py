#!/usr/bin/env python3
"""Turn converse.py transcripts into plain-text conversations for the validators.

  render.py <transcripts-dir> <out-dir> [run-prefix ...]

Writes <out-dir>/<run>.txt for every <run>.jsonl (or only runs starting with the given
prefixes) and prints one summary line per run. Standard library only.
"""
import json
import os
import sys


def render(path):
    lines, turns, secs, errors, ended = [], 0, [], 0, "not ended"
    for raw in open(path, encoding="utf-8"):
        e = json.loads(raw)
        if e["role"] == "caller":
            turns += 1
            lines.append("CALLER: " + e["text"])
        elif e["role"] == "bot":
            lines += ["BOT: " + line for line in e.get("lines", [])]
            if e.get("error"):
                errors += 1
                lines.append(f"[error: {e['error']}]")
            lines += [f"[{note}]" for note in e.get("notes", [])]
            if e.get("ended"):
                ended = e["ended"]
                lines.append(f"[{e['ended']}]")
            secs.append(e.get("secs", 0))
        elif e.get("event") == "end":
            lines.append("[conversation ended by the caller's side]")
            if ended == "not ended":
                ended = "caller ended"
    return lines, turns, secs, errors, ended


def main():
    if len(sys.argv) < 3:
        sys.exit(__doc__)
    src, out, prefixes = sys.argv[1], sys.argv[2], tuple(sys.argv[3:])
    os.makedirs(out, exist_ok=True)
    names = sorted(f[:-6] for f in os.listdir(src) if f.endswith(".jsonl"))
    names = [n for n in names if not prefixes or n.startswith(prefixes)]
    if not names:
        sys.exit(f"no transcripts in {src}")
    print(f"{'run':<16} {'turns':>5} {'errors':>6} {'avg s':>6} {'max s':>6}  ended")
    for name in names:
        lines, turns, secs, errors, ended = render(os.path.join(src, name + ".jsonl"))
        with open(os.path.join(out, name + ".txt"), "w", encoding="utf-8") as f:
            f.write("\n".join(lines) + "\n")
        avg = sum(secs) / len(secs) if secs else 0
        print(f"{name:<16} {turns:>5} {errors:>6} {avg:>6.1f} {max(secs, default=0):>6.1f}  {ended}")


if __name__ == "__main__":
    main()
