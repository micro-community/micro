#!/usr/bin/env python3
"""Sync a pinned, import-rewritten subset of go-micro v6 into this repository.

The script copies a deterministic package closure from a go-micro.dev/v6
module zip, rewrites go-micro.dev/v6 imports to the target module path, keeps
the upstream Apache-2.0 LICENSE and writes a PROVENANCE.md manifest.

Usage:
  scripts/sync_gmicro_v6.py --zip /tmp/v6.zip --dest spike/v6-slice/upstream \
      --module-path github.com/micro-community/micro/v6/spike/v6-slice

Use --check to compare generated output against an existing directory.
"""
import argparse
import hashlib
import os
import re
import shutil
import sys
import tempfile
import zipfile

VERSION = "v6.18.0"
RELEASE_DATE = "2026-11-23"
UPSTREAM_REPO = "https://github.com/micro/go-micro"
UPSTREAM_MODULE = "go-micro.dev/v6"
ZIP_SHA256 = "c0db02c271db2dc45db6c5358a0321f2c93fbbfafb234f3b8b1185b5a3895a45"

# Seed packages whose transitive closure defines the copied subset. These
# cover the core RPC layer plus the gateway/api, gateway/mcp, gateway/a2a,
# web and agent capability slices validated in spike/v6-slice.
SEEDS = [
    "client",
    "server",
    "registry",
    "transport",
    "selector",
    "codec",
    "errors",
    "metadata",
    "logger",
    "broker",
    "debug/log",
    "debug/trace",
    "gateway/api",
    "gateway/mcp",
    "gateway/a2a",
    "web",
]

IMPORT_RE = re.compile(r'"go-micro\.dev/v6(/[^"]*)?"')


def sha256_file(path):
    h = hashlib.sha256()
    with open(path, "rb") as f:
        for chunk in iter(lambda: f.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


def extract_zip(zip_path, workdir):
    with zipfile.ZipFile(zip_path) as zf:
        names = zf.namelist()
        prefix = f"{UPSTREAM_MODULE}@{VERSION}/"
        if not any(n.startswith(prefix) for n in names):
            sys.exit(f"zip does not contain {prefix}: {zip_path}")
        zf.extractall(workdir)
    return os.path.join(workdir, f"{UPSTREAM_MODULE}@{VERSION}")


def package_dir(src_root, pkg):
    return src_root if pkg == "." else os.path.join(src_root, pkg)


def go_files(directory, root_pkg=False):
    for fn in sorted(os.listdir(directory)):
        if not fn.endswith(".go") or fn.endswith("_test.go"):
            continue
        if root_pkg and fn.startswith("_"):
            continue
        yield fn


def direct_imports(path):
    text = open(path, encoding="utf-8", errors="ignore").read()
    return IMPORT_RE.findall(text)


def compute_closure(src_root, seeds):
    def norm(m):
        return m.strip("/") or "."

    def imports_of(pkg):
        d = package_dir(src_root, pkg)
        res = set()
        if not os.path.isdir(d):
            return res
        for fn in go_files(d, root_pkg=(pkg == ".")):
            for m in direct_imports(os.path.join(d, fn)):
                sub = norm(m)
                if sub == "." or os.path.isdir(os.path.join(src_root, sub)):
                    res.add(sub)
        return res

    seen = set()
    stack = list(seeds)
    while stack:
        pkg = stack.pop()
        if pkg in seen:
            continue
        seen.add(pkg)
        stack.extend(sorted(imports_of(pkg) - seen))
    return sorted(seen)


def rewrite_imports(text, module_path, root_module=None, use_public_codec=False):
    out = text.replace('"go-micro.dev/v6/', '"' + module_path + '/').replace(
        '"go-micro.dev/v6"', '"' + module_path + '"'
    )
    if use_public_codec:
        for sub in ("bytes", "grpc", "json", "jsonrpc", "proto"):
            out = out.replace('"' + module_path + '/codec/' + sub + '"', '"' + root_module + '/codec/' + sub + '"')
    return out


def provenance_text(packages, files, lines, root_module=None, reuse_root_errors=False, reuse_root_protorpc=False, use_public_codec=False):
    pkg_lines = []
    current = "Packages: "
    for p in packages:
        piece = p if current == "Packages: " else ", " + p
        if len(current) + len(piece) > 88:
            pkg_lines.append(current)
            current = "  " + p
        else:
            current += piece
    pkg_lines.append(current)
    patch = ""
    if use_public_codec:
        patch += """6. With `--use-public-codec`, bytes/grpc/json/jsonrpc/proto codec imports
   point at the repository's public codec implementations.

"""
    if reuse_root_protorpc:
        patch += f"""5. With `--reuse-root-protorpc`, `codec/protorpc/envelope.pb.go` is replaced
   by `codec/protorpc/alias.go`, aliasing the root `{root_module}/codec/protorpc`
   model to avoid duplicate proto message registration.

"""
    if reuse_root_errors:
        patch = f"""4. With `--reuse-root-errors`, `errors/errors.pb.go` and
   `errors/errors.pb.micro.go` are replaced by `errors/alias.go`, aliasing the
   root `{root_module}/proto/errors` model; methods are implemented in the root
   package to avoid duplicate global proto registration.

"""
    return f"""# Upstream provenance

This directory contains a functionally unmodified subset of **Go Micro v6**
copied for this repository's v6 refactor work.

- Upstream repository: {UPSTREAM_REPO}
- Upstream module: `{UPSTREAM_MODULE}`
- Pinned version: `{VERSION}` (release date: {RELEASE_DATE})
- Source artifact: Go module zip `{UPSTREAM_MODULE}@{VERSION}`
  - SHA-256: `{ZIP_SHA256}`
- Upstream license: Apache License 2.0 (copy included at `LICENSE`); upstream
  repository has no `NOTICE` file.
- Copyright: Go Micro authors and contributors.
- Generated by: `scripts/sync_gmicro_v6.py`

## Copied packages ({len(packages)} packages, {files} non-test Go files, {lines} lines)

{chr(10).join(pkg_lines)}

## Modifications

1. Import paths were rewritten mechanically from `{UPSTREAM_MODULE}/...` (and
   the module root `{UPSTREAM_MODULE}`) to the target module prefix supplied
   to the sync script.
2. Upstream `*_test.go` files were not copied.
3. No functional code changes are included in the generated tree; any future
   functional patch must be recorded here and kept to a minimum.
{patch}Project license terms, including the `Required Notice` line in the repository
root `LICENSE`, continue to apply to this repository.
"""


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--zip", required=True, help="path to go-micro.dev/v6@VERSION.zip")
    ap.add_argument("--dest", required=True, help="target directory for copied packages")
    ap.add_argument("--module-path", required=True, help="target Go import prefix, e.g. github.com/micro-community/micro/v6/internal/upstream/gmicro")
    ap.add_argument("--check", action="store_true", help="compare generated files with existing --dest instead of writing")
    ap.add_argument("--allow-unknown-sha", action="store_true", help="skip pinned zip SHA-256 check")
    ap.add_argument("--reuse-root-errors", action="store_true", help="replace upstream generated errors with aliases to root proto/errors")
    ap.add_argument("--root-module", default="github.com/micro-community/micro/v6", help="root module path used by compatibility aliases")
    ap.add_argument("--reuse-root-protorpc", action="store_true", help="replace upstream generated protorpc envelope with aliases to the public protorpc model")
    ap.add_argument("--use-public-codec", action="store_true", help="route bytes/grpc/json/jsonrpc/proto codec imports through public packages")
    args = ap.parse_args()

    actual_sha = sha256_file(args.zip)
    if not args.allow_unknown_sha and actual_sha != ZIP_SHA256:
        sys.exit(f"zip SHA-256 mismatch: got {actual_sha}, want {ZIP_SHA256}")
    module_path = args.module_path.rstrip("/")

    with tempfile.TemporaryDirectory() as tmp:
        src_root = extract_zip(args.zip, tmp)
        packages = compute_closure(src_root, SEEDS)
        generated = {}
        files = lines = 0
        for pkg in packages:
            sd = package_dir(src_root, pkg)
            if not os.path.isdir(sd):
                continue
            for fn in go_files(sd, root_pkg=(pkg == ".")):
                rel = os.path.join("" if pkg == "." else pkg, fn)
                text = rewrite_imports(open(os.path.join(sd, fn), encoding="utf-8", errors="ignore").read(), module_path, args.root_module, args.use_public_codec)
                generated[rel] = text.encode()
                files += 1
                lines += text.count("\n") + 1
        if args.reuse_root_errors:
            for rel in ("errors/errors.pb.go", "errors/errors.pb.micro.go"):
                generated.pop(rel, None)
            if "errors/errors.go" not in generated:
                sys.exit("--reuse-root-errors requires the errors package in the copied closure")
            body = generated["errors/errors.go"].decode()
            for block in (
                '''func (e *Error) Error() string {
	b, _ := json.Marshal(e)
	return string(b)
}
''',
                '''func (e *MultiError) Append(err ...*Error) {
	e.Errors = append(e.Errors, err...)
}

func (e *MultiError) HasErrors() bool {
	return len(e.Errors) > 0
}

func (e *MultiError) Error() string {
	b, _ := json.Marshal(e)
	return string(b)
}
''',
                '''func (e *Error) Is(target error) bool {
	other, ok := target.(*Error)
	return ok && e != nil && other != nil && e.Code != 0 && e.Code == other.Code &&
		(other.Reason == "" || e.Reason == other.Reason) && (other.Domain == "" || e.Domain == other.Domain)
}
''',
            ):
                body = body.replace(block, "", 1)
            generated["errors/errors.go"] = body.encode()
            alias = "package errors\n\nimport pb \"" + args.root_module + "/proto/errors\"\n\n// Error and MultiError reuse the repository-owned proto model to avoid\n// registering a duplicate errors.proto descriptor from the upstream copy.\ntype Error = pb.Error\ntype MultiError = pb.MultiError\n"
            generated["errors/alias.go"] = alias.encode()
            files = sum(1 for k in generated if k.endswith(".go"))
            lines = sum(v.decode().count("\n") + 1 for k, v in generated.items() if k.endswith(".go"))
        if args.reuse_root_protorpc:
            generated.pop("codec/protorpc/envelope.pb.go", None)
            alias = "package protorpc\n\nimport public \"" + args.root_module + "/codec/protorpc\"\n\n// Request and Response reuse the public protorpc model to avoid\n// registering the same proto messages twice during the v6 migration.\ntype Request = public.Request\ntype Response = public.Response\n"
            generated["codec/protorpc/alias.go"] = alias.encode()
            files = sum(1 for k in generated if k.endswith(".go"))
            lines = sum(v.decode().count("\n") + 1 for k, v in generated.items() if k.endswith(".go"))
        license_path = os.path.join(src_root, "LICENSE")
        generated["LICENSE"] = open(license_path, "rb").read()
        generated["PROVENANCE.md"] = provenance_text(packages, files, lines, args.root_module, args.reuse_root_errors, args.reuse_root_protorpc, args.use_public_codec).encode()

        if args.check:
            problems = []
            dest = args.dest
            for rel, data in generated.items():
                target = os.path.join(dest, rel)
                if not os.path.exists(target):
                    problems.append(f"missing: {rel}")
                elif open(target, "rb").read() != data:
                    problems.append(f"different: {rel}")
            for dp, _, fns in os.walk(dest):
                for fn in fns:
                    rel = os.path.relpath(os.path.join(dp, fn), dest)
                    if rel not in generated:
                        problems.append(f"extra: {rel}")
            if problems:
                print("\n".join(problems))
                sys.exit(1)
            print(f"OK: {len(generated)} files match ({len(packages)} packages)")
            return

        if os.path.exists(args.dest):
            shutil.rmtree(args.dest)
        os.makedirs(args.dest, exist_ok=True)
        for rel, data in generated.items():
            target = os.path.join(args.dest, rel)
            os.makedirs(os.path.dirname(target), exist_ok=True)
            with open(target, "wb") as f:
                f.write(data)
        print(f"synced {len(packages)} packages, {files} go files ({lines} lines), {len(generated)} files total -> {args.dest}")


if __name__ == "__main__":
    main()
