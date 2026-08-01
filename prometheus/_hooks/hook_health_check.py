#!/usr/bin/env python3
"""health_check: verify Prometheus HTTPS /-/healthy with basic auth."""

from __future__ import annotations

import base64
import ssl
import sys
import urllib.error
import urllib.request

import kive
import prometheus_lib as prom


def check_https(
    url: str,
    username: str,
    password: str,
    context: ssl.SSLContext,
    timeout: float = 10,
) -> tuple[int, str]:
    auth = base64.b64encode(f"{username}:{password}".encode()).decode()
    request = urllib.request.Request(
        url,
        headers={"Authorization": f"Basic {auth}"},
    )
    try:
        with urllib.request.urlopen(request, timeout=timeout, context=context) as response:
            if response.status != 200:
                return response.status, f"status {response.status} want 200"
            return 0, ""
    except urllib.error.HTTPError as exc:
        return exc.code, f"status {exc.code} want 200"
    except urllib.error.URLError as exc:
        return 1, str(exc.reason)
    except ssl.SSLError as exc:
        return 1, str(exc)


def main() -> int:
    username = prom.admin_username()
    password = prom.admin_password()
    if not password:
        sys.stderr.write(f"admin_password missing in secrets/job/{prom.job()}\n")
        return 1

    host = kive.allocation_ip()
    port = prom.https_port()
    url = f"https://{host}:{port}/-/healthy"

    try:
        context = prom.ssl_context()
    except (OSError, ssl.SSLError) as exc:
        sys.stderr.write(f"{prom.job()} TLS setup failed: {exc}\n")
        return 1

    code, err = check_https(url, username, password, context)
    if code != 0:
        sys.stderr.write(f"{prom.job()} health check failed on {url}: {err}\n")
        return 1

    return 0


if __name__ == "__main__":
    raise SystemExit(main())
