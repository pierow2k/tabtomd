"""Manage tabtomd's file-based Go fuzz seeds from the module root."""

import argparse
from pathlib import Path
import subprocess


TARGETS = {
    "mdalign": ("FuzzAlign",),
    "tabto": ("FuzzRenderers", "FuzzMarkdownAlignment"),
}


def cache_root():
    cache = subprocess.check_output(["go", "env", "GOCACHE"], text=True).strip()
    module = subprocess.check_output(["go", "list", "-m"], text=True).strip()
    return Path(cache) / "fuzz" / module / "internal"


def seed_dir(package, target):
    return Path("internal") / package / "testdata" / "fuzz" / target


def entries(folder):
    if folder.is_dir():
        for path in sorted(folder.iterdir()):
            if path.is_file() and not path.is_symlink():
                yield path


def stats():
    cache = cache_root()
    totals = [0, 0, 0, 0]
    print(f"{'Target':<24} {'Seeds':>8} {'Bytes':>10} {'Cached':>8} {'Bytes':>10}")
    for package, targets in TARGETS.items():
        for target in targets:
            counts = []
            for folder in (seed_dir(package, target), cache / package / target):
                sizes = [p.stat().st_size for p in entries(folder)]
                counts.extend((len(sizes), sum(sizes)))
            print(f"{target:<24} {counts[0]:8} {counts[1]:10} {counts[2]:8} {counts[3]:10}")
            totals = [a + b for a, b in zip(totals, counts)]
    print(f"{'Total':<24} {totals[0]:8} {totals[1]:10} {totals[2]:8} {totals[3]:10}")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    commands = parser.add_subparsers(dest="command", required=True)
    commands.add_parser("stats", help="count file seeds and cached inputs by target")
    args = parser.parse_args()
    if args.command == "stats":
        stats()


if __name__ == "__main__":
    main()
