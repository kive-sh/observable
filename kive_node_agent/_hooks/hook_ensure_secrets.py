#!/usr/bin/env python3
"""post_build: copy ClickHouse password from the upstream kive_clickhouse job."""

from __future__ import annotations

import sys

import kive


def clickhouse_job() -> str:
    job = kive.job_name()
    try:
        name = (kive.get_kv_value(f"vars/bucket/job/{job}", "clickhouse_job") or "").strip()
    except Exception:  # noqa: BLE001
        name = ""
    return name or "kive_clickhouse"


def get_job_secret(key: str) -> str | None:
    response = kive.get_store_value(f"secrets/job/{kive.job_name()}", key)
    if response.status_code == 404:
        return None
    response.raise_for_status()
    return response.json()["value"]


def get_upstream_secret(ch_job: str, key: str) -> str | None:
    response = kive.get_store_value(f"secrets/job/{ch_job}", key)
    if response.status_code == 404:
        return None
    response.raise_for_status()
    return response.json()["value"]


def main() -> int:
    if not kive.is_one_shot():
        return 0

    if get_job_secret("clickhouse_password"):
        print(
            f"clickhouse_password already present in secrets/job/{kive.job_name()}",
            flush=True,
        )
        return 0

    ch_job = clickhouse_job()
    password = get_upstream_secret(ch_job, "clickhouse_password")
    if not password:
        sys.stderr.write(
            f"missing secrets/job/{ch_job}/clickhouse_password — "
            f"run kive build (or hooks) for {ch_job} first\n"
        )
        return 1

    kive.put_job_secret("clickhouse_password", password).raise_for_status()
    print(f"copied clickhouse_password from secrets/job/{ch_job}", flush=True)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
