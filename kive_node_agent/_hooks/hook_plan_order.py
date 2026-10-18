#!/usr/bin/env python3
"""pre_deploy and cli: refuse agent deploy if the ClickHouse job has no workers.

The ClickHouse job name is configurable via [kive_node_agent] clickhouse_job
in bucket.jobs.conf (default kive_clickhouse); keep it in sync with job.conf
demands.
"""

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


def main() -> int:
    ch_job = clickhouse_job()
    try:
        workers = (kive.get_kv_value(f"kive/job/{ch_job}", "workers") or "").strip()
    except Exception as exc:  # noqa: BLE001
        sys.stderr.write(f"kive_node_agent plan_order: cannot read {ch_job} workers: {exc}\n")
        return 1
    if not workers:
        sys.stderr.write(f"kive_node_agent plan_order: no workers in kive/job/{ch_job}\n")
        return 1
    sys.stdout.write(f"kive_node_agent plan_order: {ch_job} workers ok ({workers})\n")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
