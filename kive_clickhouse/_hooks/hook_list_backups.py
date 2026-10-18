#!/usr/bin/env python3
"""Print ClickHouse backup directories on every worker.

    kive hooks hook_list_backups kive_clickhouse
"""

from __future__ import annotations

import shlex
import subprocess
import sys
from datetime import datetime, timezone

import kive


def utc_stamp(epoch: int) -> str:
    return datetime.fromtimestamp(epoch, timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")


def backups_enabled(name: str) -> bool:
    try:
        raw = (kive.get_kv_value(f"vars/bucket/job/{name}", "backup") or "").strip().lower()
    except Exception:  # noqa: BLE001
        raw = ""
    if raw in ("", "true"):
        return True
    if raw == "false":
        return False
    raise RuntimeError(f"backup must be true or false, not {raw!r}")


def workers(name: str) -> list[str]:
    raw = kive.get_kv_value(f"kive/job/{name}", "workers") or ""
    return [ip.strip() for ip in raw.split(",") if ip.strip()]


def list_remote(host: str, root: str) -> tuple[int, str, str]:
    script = f"""set -euo pipefail
root={shlex.quote(root)}
[ -d "$root" ] || exit 0
for dir in "$root"/kive-*; do
  [ -d "$dir" ] || continue
  stat -c '%Y %n' "$dir"
done
"""
    result = kive.run_ssh(host, f"bash -lc {shlex.quote(script)}", check=False, timeout=30)
    return result.returncode, result.stdout or "", result.stderr or ""


def backup_lines(stdout: str) -> list[str]:
    found: list[tuple[int, str]] = []
    for raw in stdout.splitlines():
        line = raw.strip()
        if not line:
            continue
        epoch_text, path = line.split(None, 1)
        epoch = int(epoch_text)
        name = path.rstrip("/").rsplit("/", 1)[-1]
        found.append((epoch, f"{name}  mtime={utc_stamp(epoch)}"))
    found.sort(key=lambda item: item[0], reverse=True)
    return [line for _epoch, line in found]


def print_catalog(source: str, lines: list[str]) -> None:
    print(f"source: {source} (local)", flush=True)
    if not lines:
        print("backups: none", flush=True)
        return
    print("backups:", flush=True)
    for line in lines:
        print(f"  {line}", flush=True)


def main() -> int:
    if not kive.is_one_shot():
        return 0

    name = kive.job_name()
    try:
        enabled = backups_enabled(name)
    except RuntimeError as exc:
        sys.stderr.write(f"{name} list backups failed: {exc}\n")
        return 1
    if not enabled:
        print("backups: off", flush=True)
        return 0

    try:
        hosts = workers(name)
        bucket_id = (kive.get_kv_value("kive/bucket", "bucket_id") or "").strip()
    except Exception as exc:  # noqa: BLE001
        sys.stderr.write(f"{name} list backups failed: {exc}\n")
        return 1
    if not hosts:
        sys.stderr.write(f"no workers in kive/job/{name}\n")
        return 1
    if not bucket_id:
        sys.stderr.write("kive/bucket bucket_id is empty\n")
        return 1

    root = f"/opt/kive/{bucket_id}/jobs/{name}/data/clickhouse/backups"
    failed = False
    for host in hosts:
        try:
            code, stdout, stderr = list_remote(host, root)
        except (OSError, subprocess.TimeoutExpired) as exc:
            sys.stderr.write(f"{name} list backups failed on {host}: {exc}\n")
            failed = True
            continue
        if code != 0:
            err = " ".join(f"{stdout}\n{stderr}".split())[:300]
            sys.stderr.write(f"{name} list backups failed on {host}: exit {code}: {err}\n")
            failed = True
            continue
        try:
            lines = backup_lines(stdout)
        except ValueError as exc:
            sys.stderr.write(f"{name} list backups failed on {host}: {exc}\n")
            failed = True
            continue
        print_catalog(host, lines)

    return 1 if failed else 0


if __name__ == "__main__":
    raise SystemExit(main())
