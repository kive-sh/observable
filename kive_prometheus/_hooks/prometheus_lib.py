#!/usr/bin/env python3
"""Shared Prometheus helpers for kive job hooks."""

from __future__ import annotations

import hashlib
import os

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


def delete_job_secret(key: str) -> None:
    response = kive.delete_job_secret(key)
    if response.status_code in (200, 204, 404):
        return
    response.raise_for_status()


def password_sha256(value: str) -> str:
    return hashlib.sha256(value.encode()).hexdigest()


def rotate_flag() -> str:
    return (get_job_secret("rotate_password") or "").strip()


def deploy_dry_run() -> bool:
    return os.environ.get("KIVE_DEPLOY_DRY_RUN") == "1"


def admin_username() -> str:
    return get_job_secret("admin_username") or "prometheus"


def admin_password() -> str | None:
    return get_job_secret("admin_password")


def https_port() -> int:
    # Keep kive's established key for catalog compatibility; the listener is HTTPS.
    return int(kive.get_kv_value("kive/bucket", f"{job()}_port_http"))
