#!/usr/bin/env python3
"""health_check: verify Prometheus HTTPS /-/healthy with basic auth."""

from __future__ import annotations

import base64
import sys

import kive
import prometheus_lib as prom


def main() -> int:
    username = prom.admin_username()
    password = prom.admin_password()
    if not password:
        sys.stderr.write(f"admin_password missing in secrets/job/{prom.job()}\n")
        return 1

    host = kive.allocation_ip()
    port = prom.https_port()
    url = f"https://{host}:{port}/-/healthy"
    auth = base64.b64encode(f"{username}:{password}".encode()).decode()

    try:
        # Job leaf certs use IP SANs (CN is not used for name verify). Leave
        # server_name unset so Go matches the dialed allocation IP.
        out = kive.http_request(
            "GET",
            url,
            headers={"Authorization": f"Basic {auth}"},
            timeout_seconds=10,
            tls={"ca": "bucket"},
        )
    except Exception as exc:  # noqa: BLE001 — surface dial/policy failures to operators
        sys.stderr.write(f"{prom.job()} health check failed on {url}: {exc}\n")
        return 1

    status = out.get("status_code")
    if status != 200:
        err = out.get("error") or f"status {status} want 200"
        sys.stderr.write(f"{prom.job()} health check failed on {url}: {err}\n")
        return 1

    return 0


if __name__ == "__main__":
    raise SystemExit(main())
