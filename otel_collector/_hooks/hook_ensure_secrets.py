#!/usr/bin/env python3
"""post_build: generate ClickHouse sidecar password in secrets/job/<job>."""

from __future__ import annotations

import secrets
import sys

import kive


def get_job_secret(key: str) -> str | None:
    response = kive.get_store_value(f"secrets/job/{kive.job_name()}", key)
    if response.status_code == 404:
        return None
    response.raise_for_status()
    return response.json()["value"]


def main() -> int:
    if not kive.is_one_shot():
        return 0

    if get_job_secret("clickhouse_password"):
        print(f"clickhouse_password already present in secrets/job/{kive.job_name()}", flush=True)
        return 0

    password = secrets.token_urlsafe(24)
    kive.put_job_secret("clickhouse_password", password).raise_for_status()
    print("generated secrets: clickhouse_password", flush=True)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
