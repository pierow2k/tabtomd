"""Manage tabtomd's file-based Go fuzz seeds from the module root."""

import argparse
import json
from pathlib import Path
import subprocess
import sys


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


def inventory(root):
    """Index the checked-in files by content within each target."""
    seeds = {}
    for package, targets in TARGETS.items():
        parent = root / seed_dir(package, "")
        if parent.is_dir():
            for folder in parent.iterdir():
                if folder.is_symlink() or folder.name not in targets:
                    raise ValueError(f"Unexpected corpus path: {folder}")
        for target in targets:
            folder = parent / target
            for path in entries(folder):
                key = (package, target, path.read_bytes())
                if key in seeds:
                    raise ValueError(f"Duplicate seeds: {path} and {seeds[key]}")
                seeds[key] = path.relative_to(root)
    return seeds


def replay(root, seeds, candidates=()):
    """Require an explicit Go test result for every file, even on cache hits."""
    command = ["go", "test", "-count=1", "-json", "-run", "^Fuzz"]
    command.extend(f"./internal/{package}" for package in TARGETS)
    result = subprocess.run(command, cwd=root, stdout=subprocess.PIPE)
    passed, skipped = set(), set()
    for line in result.stdout.splitlines():
        event = json.loads(line)
        action = event["Action"]
        test = event.get("Test", "")
        if result.returncode and action == "output" and not event["Output"].startswith(("=== RUN", "--- PASS")):
            print(event["Output"], end="", file=sys.stderr)
        if action not in ("pass", "skip") or "/" not in test:
            continue
        target, name = test.split("/", 1)
        package = event["Package"].split("/")[-1]
        path = seed_dir(package, target) / name
        if action == "skip":
            skipped.add(path)
        else:
            passed.add(path)
    result.check_returncode()
    missing = set(seeds.values()) - passed - skipped
    if missing:
        raise ValueError(f"Seed not replayed: {min(missing)}")
    unexpected = skipped.difference(candidates)
    if unexpected:
        raise ValueError(f"Skipped seed: {min(unexpected)} ({len(unexpected)} skipped)")
    print(f"Replayed {len(passed)} passing inputs including inline seeds, {len(skipped)} skipped.")
    return skipped


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    commands = parser.add_subparsers(dest="command", required=True)
    commands.add_parser("stats", help="count file seeds and cached inputs by target")
    commands.add_parser("validate", help="reject duplicate, skipped or failing seeds")
    args = parser.parse_args()
    if args.command == "stats":
        stats()
    elif args.command == "validate":
        replay(Path("."), inventory(Path(".")))


if __name__ == "__main__":
    try:
        main()
    except (ValueError, OSError, subprocess.CalledProcessError) as error:
        sys.exit(str(error))
