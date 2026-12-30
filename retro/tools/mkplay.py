"""mkplay.py - write a script of keystrokes for playing Kalyria's text game unattended.

    uv run --no-project python retro/tools/mkplay.py <kind> <seed> <years>

kind "tour" visits the read-only screens each year and then ends the year; kind "random"
answers every prompt with a plausible random entry (menu digits, amounts, yes and no), which
drives the game through menus, orders, wars and battles in whatever way the dice of the script
fall. The same script is fed to the Go game and to the port, whose output must then match.
"""

import random
import sys


def main():
    kind, seed, years = sys.argv[1], int(sys.argv[2]), int(sys.argv[3])
    rnd = random.Random(seed)
    # Begin a new chronicle, pick a realm, and take its own doctrine or another.
    lines = ["1", str(rnd.randint(1, 7)), rnd.choice(["", "", str(rnd.randint(1, 7))])]
    if kind == "tour":
        for _ in range(years):
            lines += ["6", "9", "b", "c", "5", "0"]
    else:
        digits = [str(d) for d in range(0, 10)]
        amounts = ["100", "250", "500", "1000", "2000", "5000", "20", "3", "12", "40"]
        for _ in range(years * 60):
            r = rnd.random()
            if r < 0.50:
                lines.append(rnd.choice(digits))
            elif r < 0.62:
                lines.append("0")
            elif r < 0.74:
                lines.append(rnd.choice(amounts))
            elif r < 0.84:
                lines.append(rnd.choice(["y", "n", "y"]))
            elif r < 0.92:
                lines.append("")
            elif r < 0.97:
                lines.append(rnd.choice(["b", "c", "a", "s", "r", "m", "x"]))
            else:
                lines.append(rnd.choice(["abc", "-5", "1.5", "99999999", "kalyria"]))
    sys.stdout.write("\n".join(lines) + "\n")


if __name__ == "__main__":
    main()
