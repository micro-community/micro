#!/usr/bin/env python3
"""Inventory or enforce the root module's go-micro v6 import migration."""

import argparse
import collections
import subprocess
import sys
from pathlib import Path, PurePosixPath

LEGACY_MODULE = "github.com/micro-community/micro/v3"
TARGET_MODULE = "github.com/micro-community/micro/v6"
SELF = "scripts/check_v6_module_migration.py"
HISTORY_PREFIX = "docs/strategy/"
COMPAT_PREFIX = "compat/v3/"


def git(root, *args):
    return subprocess.check_output(["git", *args], cwd=root, text=True).splitlines()


def tracked_root_files(root):
    files = [name for name in git(root, "ls-files") if name]
    nested = [
        str(PurePosixPath(name).parent)
        for name in files
        if PurePosixPath(name).name == "go.mod" and name != "go.mod"
    ]

    def in_nested_module(name):
        return any(name == directory or name.startswith(directory + "/") for directory in nested)

    return [
        name
        for name in files
        if not in_nested_module(name)
        and name != SELF
        and not name.startswith(HISTORY_PREFIX)
        and not name.startswith(COMPAT_PREFIX)
        and not name.endswith("go.sum")
    ]


def scan(root, files, needle):
    occurrences = []
    for name in files:
        path = root / name
        try:
            content = path.read_text()
        except (UnicodeDecodeError, OSError):
            continue
        count = content.count(needle)
        if count:
            occurrences.append((name, count))
    return occurrences


def print_inventory(occurrences):
    by_suffix = collections.Counter()
    for name, count in occurrences:
        suffix = PurePosixPath(name).suffix or PurePosixPath(name).name
        by_suffix[suffix] += 1
    total = sum(count for _, count in occurrences)
    print(f"root-module files with legacy imports: {len(occurrences)}; occurrences: {total}")
    for suffix, count in sorted(by_suffix.items(), key=lambda item: (-item[1], item[0])):
        print(f"  {suffix}: {count} files")
    for name, count in sorted(occurrences, key=lambda item: (-item[1], item[0]))[:20]:
        print(f"  {count:4d} {name}")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root", default=None, help="repository root (default: git root)")
    parser.add_argument("--legacy-module", default=LEGACY_MODULE)
    parser.add_argument("--target-module", default=TARGET_MODULE)
    parser.add_argument(
        "--enforce-v6",
        action="store_true",
        help="fail if the root go.mod or scanned root-module files still use the legacy module",
    )
    args = parser.parse_args()
    root = Path(args.root).resolve() if args.root else Path(
        subprocess.check_output(["git", "rev-parse", "--show-toplevel"], text=True).strip()
    ).resolve()
    files = tracked_root_files(root)
    occurrences = scan(root, files, args.legacy_module)
    print_inventory(occurrences)
    if not args.enforce_v6:
        return 0

    errors = []
    snapshot = root / "internal/upstream/gmicro"
    if snapshot.exists():
        errors.append("internal/upstream/gmicro must not exist")
    expected = "module " + args.target_module
    try:
        module_lines = (root / "go.mod").read_text().splitlines()
    except OSError as err:
        errors.append(str(err))
    else:
        if not any(line.strip() == expected for line in module_lines):
            errors.append(f"root go.mod must contain {expected!r}")
        if not any(line.strip() == "go-micro.dev/v6 v6.18.0" for line in module_lines):
            errors.append("root go.mod must require go-micro.dev/v6 v6.18.0 directly")
        if any(line.strip().startswith("replace") and "go-micro.dev/v6" in line for line in module_lines):
            errors.append("go-micro.dev/v6 replace is not allowed")
    if occurrences:
        errors.append(f"legacy module remains in {len(occurrences)} root-module files")
    for error in errors:
        print("ERROR:", error, file=sys.stderr)
    return 1 if errors else 0


if __name__ == "__main__":
    raise SystemExit(main())
