#!/usr/bin/env python3
"""cli: ask the next deploy to rotate the Prometheus admin password.

Sets rotate_password=requested and exits. hook_ensure_secrets stages the new
password on that deploy.
"""

from __future__ import annotations

import sys

import kive
import prometheus_lib as prom


def main() -> int:
    me = (kive.allocation_ip() or "").strip()
    if me and me != prom.primary_ip():
        return 0
    try:
        flag = (prom.get_job_secret("rotate_password") or "").strip()
        if flag == "requested":
            prom.log("password rotation already requested")
            return 0
        if flag == "staged":
            prom.log("password rotation already staged; next deploy will finish it")
            return 0
        prom.put_job_secret("rotate_password", "requested")
        prom.log("password rotation requested; next deploy will update passwords")
    except Exception as exc:  # noqa: BLE001
        sys.stderr.write(f"{prom.job()} rotate_password failed: {exc}\n")
        return 1
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
