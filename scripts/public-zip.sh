#!/bin/sh
# Build the public Observe zip. The stack version comes from VERSION.
# Output is dist/observe-<version>.zip and dist/index.json.
# The archive roots are kive_prometheus/, kive_clickhouse/, and kive_node_agent/.
set -eu
script_dir=$(CDPATH= cd "$(dirname "$0")" && pwd)
cd "$script_dir/.."
root=$(pwd)
KIVE_GO="${KIVE_GO:-$(cd "$root/../../kive-go" 2>/dev/null && pwd)}"
if [ -x "$script_dir/public-kit-export.sh" ]; then
	EXPORT="$script_dir/public-kit-export.sh"
elif [ -n "${KIVE_GO:-}" ] && [ -x "$KIVE_GO/scripts/public-kit-export.sh" ]; then
	EXPORT="$KIVE_GO/scripts/public-kit-export.sh"
else
	echo "public-zip: missing scripts/public-kit-export.sh (kit or KIVE_GO)" >&2
	exit 1
fi

stage="$root/dist/public"
out="$root/dist"
if [ -d "$stage" ]; then
	chmod -R u+w "$stage"
	rm -rf "$stage"
fi
mkdir -p "$stage"
rm -f "$out"/*.zip "$out"/index.json

export KIVE_GO
"$EXPORT" stage-jobs "$root" "$stage"

python3 - "$root" "$stage" "$out" <<'PY'
import hashlib, json, os, pathlib, re, sys, zipfile

root = pathlib.Path(sys.argv[1])
stage = pathlib.Path(sys.argv[2])
out = pathlib.Path(sys.argv[3])
order = ("kive_prometheus", "kive_clickhouse", "kive_node_agent")
version_re = re.compile(r"\d+(?:\.\d+)*")
min_kive_re = re.compile(r'^min_kive_version\("([^"]*)"\)', re.M)

def manifest_of(job_dir: pathlib.Path) -> pathlib.Path:
    manifest = job_dir / "job.conf.bt"
    if manifest.is_file():
        return manifest
    manifest = job_dir / "job.conf"
    if manifest.is_file():
        return manifest
    raise SystemExit(f"public-zip: missing manifest in {job_dir}")

def read_bundle_version() -> str:
    path = root / "VERSION"
    if not path.is_file():
        raise SystemExit(f"public-zip: missing {path}")
    version = path.read_text().strip()
    if not version_re.fullmatch(version):
        raise SystemExit(f"public-zip: invalid version in {path}")
    return version

def read_min_kive_version(text: str):
    match = min_kive_re.search(text)
    if not match:
        return None
    value = match.group(1).strip()
    return value or None

def highest_min_kive(paths):
    found = []
    for job_dir in paths:
        value = read_min_kive_version(manifest_of(job_dir).read_text())
        if not value:
            continue
        parts = []
        for part in value.split("."):
            digits = ""
            for ch in part:
                if ch.isdigit():
                    digits += ch
                else:
                    break
            parts.append(int(digits or 0))
        found.append((parts, value))
    if not found:
        return None
    return max(found)[1]

def add_tree(archive: zipfile.ZipFile, job_dir: pathlib.Path, root_name: str) -> None:
    for dirpath, dirnames, filenames in os.walk(job_dir, followlinks=False):
        dirnames[:] = [name for name in sorted(dirnames) if name != ".rebuild-public-wasm"]
        filenames.sort()
        base = pathlib.Path(dirpath)
        for filename in filenames:
            if filename == ".rebuild-public-wasm":
                continue
            path = base / filename
            arc = (pathlib.Path(root_name) / path.relative_to(job_dir)).as_posix()
            if path.is_symlink():
                info = zipfile.ZipInfo(arc)
                info.create_system = 3
                info.external_attr = (0o120777 << 16)
                archive.writestr(info, os.readlink(path))
                continue
            archive.write(path, arc)

staged = {path.name: path for path in stage.iterdir() if path.is_dir()}
missing = [name for name in order if name not in staged]
extra = sorted(set(staged) - set(order))
if missing or extra:
    raise SystemExit(
        "public-zip: expected "
        + ", ".join(order)
        + f"; missing {missing or 'none'}; extra {extra or 'none'}"
    )
for name in order:
    manifest_of(staged[name])

version = read_bundle_version()
zip_name = f"observe-{version}.zip"
zip_path = out / zip_name
with zipfile.ZipFile(zip_path, "w", compression=zipfile.ZIP_DEFLATED) as archive:
    for name in order:
        add_tree(archive, staged[name], name)
entry = {
    "job": "observe",
    "version": version,
    "zip": zip_name,
    "bytes": zip_path.stat().st_size,
    "sha256": hashlib.sha256(zip_path.read_bytes()).hexdigest(),
}
min_kive = highest_min_kive([staged[name] for name in order])
if min_kive:
    entry["min_kive_version"] = min_kive
(out / "index.json").write_text(json.dumps({"jobs": [entry]}, indent=2) + "\n")
print(f"public-zip: observe {version} in {out}")
PY
