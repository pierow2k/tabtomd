"""Manage tabtomd's file-based Go fuzz seeds from the module root."""

import argparse
import hashlib
import json
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile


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


def candidate_files(sources):
    for source in sources:
        for package, targets in TARGETS.items():
            for target in targets:
                for path in entries(source / package / target):
                    if not path.name.startswith("."):
                        yield package, target, path.read_bytes()


def import_seeds(sources, export):
    """Stage candidates, replay them together, then publish only passing files."""
    seeds = inventory(Path("."))
    candidates = {}
    duplicates = 0
    for package, target, data in candidate_files(sources):
        key = (package, target, data)
        if key in seeds:
            duplicates += 1
            continue
        # Use Go's content-based name, never a downloaded filename.
        name = hashlib.sha256(data).hexdigest()[:16]
        dest = seed_dir(package, target) / name
        if dest.exists() or dest in candidates:
            raise ValueError(f"Refusing to replace {dest}")
        seeds[key] = dest
        output = export / package / target / name if export else dest
        candidates[dest] = (output, data)

    # Go reads testdata from the package working directory. Keep untested files
    # out of the checkout, even if a test fails or the import is interrupted.
    with tempfile.TemporaryDirectory() as directory:
        root = Path(directory)
        for filename in ("go.mod", "go.sum"):
            shutil.copy(filename, root)
        shutil.copytree("internal", root / "internal")
        for dest, (_, data) in candidates.items():
            (root / dest).parent.mkdir(parents=True, exist_ok=True)
            (root / dest).write_bytes(data)
        skipped = replay(root, seeds, candidates)

    for path, (dest, data) in candidates.items():
        if path in skipped:
            continue
        dest.parent.mkdir(parents=True, exist_ok=True)
        with dest.open("xb") as output:
            output.write(data)
    print(f"Added {len(candidates) - len(skipped)} files, "
          f"ignored {duplicates} duplicates and {len(skipped)} skipped inputs.")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    commands = parser.add_subparsers(dest="command", required=True)
    commands.add_parser("stats", help="count file seeds and cached inputs by target")
    commands.add_parser("validate", help="reject duplicate, skipped or failing seeds")
    importer = commands.add_parser("import", help="replay and import passing cache inputs")
    importer.add_argument("sources", nargs="*", type=Path, help="candidate directories (default: Go fuzz cache)")
    importer.add_argument("--export", type=Path, help="save new inputs separately for review")
    args = parser.parse_args()
    if args.command == "stats":
        stats()
    elif args.command == "validate":
        replay(Path("."), inventory(Path(".")))
    elif args.command == "import":
        for source in args.sources:
            if not source.is_dir():
                parser.error(f"missing source directory: {source}")
        import_seeds(args.sources or [cache_root()], args.export)


if __name__ == "__main__":
    try:
        main()
    except (ValueError, OSError, subprocess.CalledProcessError) as error:
        sys.exit(str(error))
