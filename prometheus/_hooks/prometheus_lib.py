#!/usr/bin/env python3
"""Shared Prometheus helpers for kive job hooks."""

from __future__ import annotations

import os
import ssl

import kive


def job() -> str:
    return kive.job_name()


def log(message: str) -> None:
    print(f"[{job()}] {message}", flush=True)


def primary_ip() -> str:
    return kive.get_kv_value(f"kive/job/{job()}", "worker_0").strip()


def get_job_secret(key: str) -> str | None:
    response = kive.get_store_value(f"secrets/job/{job()}", key)
    if response.status_code == 404:
        return None
    response.raise_for_status()
    return response.json()["value"]


def put_job_secret(key: str, value: str) -> None:
    kive.put_job_secret(key, value).raise_for_status()


def admin_username() -> str:
    return get_job_secret("admin_username") or "prometheus"


def admin_password() -> str | None:
    return get_job_secret("admin_password")


def cert_paths() -> tuple[str, str, str]:
    """Return paths under kive's hook-working-directory ./certs folder."""
    cert_dir = os.path.abspath("certs")
    return (
        os.path.join(cert_dir, "server.crt"),
        os.path.join(cert_dir, "server.key"),
        os.path.join(cert_dir, "ca-trust.crt"),
    )


def ssl_context() -> ssl.SSLContext:
    """Verify the kive CA while allowing the job-name certificate on an IP URL."""
    _, _, ca = cert_paths()
    context = ssl.SSLContext(ssl.PROTOCOL_TLS_CLIENT)
    if hasattr(ssl, "TLSVersion"):
        context.minimum_version = ssl.TLSVersion.TLSv1_2
    context.check_hostname = False
    context.verify_mode = ssl.CERT_REQUIRED
    context.load_verify_locations(ca)
    return context


def https_port() -> int:
    # Keep kive's established key for catalog compatibility; the listener is HTTPS.
    return int(kive.get_kv_value("kive/bucket", f"{job()}_port_http"))
