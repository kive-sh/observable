#!/usr/bin/env python3
"""pre_deploy: verify remote ClickHouse HTTP ping (internal mode only).

Sidecar mode starts ClickHouse with the job (compose healthcheck + depends_on);
there is nothing to wait for before deploy.
"""

from __future__ import annotations

import ssl
import sys
import urllib.error
import urllib.request

import kive


def main() -> int:
    mode = (kive.get_kv_value("vars/bucket/job/otel_collector", "clickhouse") or "").strip()
    if mode in ("", "off", "external", "sidecar"):
        print(f"clickhouse={mode or 'sidecar'}; skip remote wait", flush=True)
        return 0

    try:
        port_raw = kive.get_kv_value("kive/bucket", "clickhouse_port_https").strip()
    except Exception:  # noqa: BLE001 - missing port means CH not in catalog
        print("clickhouse_port_https not set; skip wait", flush=True)
        return 0

    if not port_raw:
        print("clickhouse_port_https not set; skip wait", flush=True)
        return 0

    try:
        workers_raw = kive.get_kv_value("kive/worker", "clickhouse_workers")
    except Exception:  # noqa: BLE001
        workers_raw = ""

    workers = [ip.strip() for ip in workers_raw.split(",") if ip.strip()]
    if not workers:
        print("no internal clickhouse workers; skip wait", flush=True)
        return 0

    port = int(port_raw)
    for host in workers:
        url = f"https://{host}:{port}/ping"
        try:
            ctx = ssl.create_default_context()
            ctx.check_hostname = False
            ctx.verify_mode = ssl.CERT_NONE
            req = urllib.request.Request(url)
            with urllib.request.urlopen(req, context=ctx, timeout=10) as resp:
                if resp.status != 200:
                    sys.stderr.write(
                        f"clickhouse health check failed: {url} status {resp.status}\n"
                    )
                    return 1
        except (urllib.error.URLError, OSError) as exc:
            sys.stderr.write(f"clickhouse health check failed: {url}: {exc}\n")
            return 1
        print(f"clickhouse {host}:{port} ready", flush=True)

    print(f"clickhouse ready ({len(workers)} nodes)", flush=True)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
