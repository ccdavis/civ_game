"""CLI entry point for Kalyria."""

from __future__ import annotations

import argparse

from kalyria.cli import KalyriaCLI


def main() -> None:
    parser = argparse.ArgumentParser(
        prog="kalyria",
        description="Kalyria: An Ancient Civilization Strategy Game of Growth & Decline.",
    )
    parser.add_argument("--no-color", action="store_true", help="Disable ANSI terminal colors.")
    parser.add_argument("--load", type=str, default=None, help="Load a saved game JSON file directly.")
    parser.add_argument("--seed", type=int, default=None, help="Set a deterministic random seed for a new game.")
    args = parser.parse_args()

    cli = KalyriaCLI(use_color=not args.no_color)
    cli.run(load_path=args.load, seed=args.seed)


if __name__ == "__main__":
    main()
