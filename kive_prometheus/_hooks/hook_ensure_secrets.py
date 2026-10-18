#!/usr/bin/env python3
"""post_build fills Prometheus credentials. pre_deploy stages a rotation.

post_build ignores rotate_password. pre_deploy generates the admin password
once when the flag is requested, refreshes bcrypt, and sets the flag to staged.
A retry while staged does not generate again. post_deploy clears the flag
after the new password is accepted by /-/healthy.
"""

from __future__ import annotations

import base64
import secrets
import shutil
import subprocess

import kive
import prometheus_lib as prom


def bcrypt_hash(username: str, password: str) -> str:
    htpasswd = shutil.which("htpasswd")
    if not htpasswd:
        raise RuntimeError("htpasswd not found (required to hash prometheus web password)")

    result = subprocess.run(
        [htpasswd, "-nbBC", "12", username, password],
        capture_output=True,
        text=True,
        check=False,
    )
    if result.returncode != 0:
        err = (result.stderr or result.stdout or "").strip()
        raise RuntimeError(f"htpasswd failed: {err}")

    line = result.stdout.strip()
    if ":" not in line:
        raise RuntimeError(f"unexpected htpasswd output: {line!r}")
    return line.split(":", 1)[1]


def _leader_only() -> bool:
    me = (kive.allocation_ip() or "").strip()
    return not me or me == prom.primary_ip()


def _remember_hash(password: str, created: list[str]) -> None:
    digest = prom.password_sha256(password)
    if prom.get_job_secret("admin_password_sha256") != digest:
        prom.put_job_secret("admin_password_sha256", digest)
        created.append("admin_password_sha256")
    if prom.rotate_flag() not in {"requested", "staged"} and not prom.get_job_secret(
        "admin_password_applied"
    ):
        prom.put_job_secret("admin_password_applied", digest)
        created.append("admin_password_applied")


def _fill_missing() -> list[str]:
    created: list[str] = []
    username = prom.get_job_secret("admin_username")
    if not username:
        username = "prometheus"
        prom.put_job_secret("admin_username", username)
        created.append("admin_username")

    password = prom.get_job_secret("admin_password")
    password_created = False
    if not password:
        password = secrets.token_urlsafe(24)
        prom.put_job_secret("admin_password", password)
        created.append("admin_password")
        password_created = True

    if password_created or not prom.get_job_secret("admin_password_bcrypt"):
        prom.put_job_secret("admin_password_bcrypt", bcrypt_hash(username, password))
        created.append("admin_password_bcrypt")

    _remember_hash(password, created)
    return created


def _stage_rotation() -> None:
    flag = prom.rotate_flag()
    if flag not in {"requested", "staged"}:
        return
    username = prom.get_job_secret("admin_username") or "prometheus"
    if flag == "staged":
        password = prom.get_job_secret("admin_password") or ""
        if not password:
            raise RuntimeError(f"missing secrets/job/{prom.job()}/admin_password")
        digest = prom.password_sha256(password)
        if prom.get_job_secret("admin_password_sha256") != digest:
            prom.put_job_secret("admin_password_sha256", digest)
        prom.log("password rotation already staged")
        return

    current = prom.get_job_secret("admin_password") or ""
    if current:
        prom.put_job_secret("admin_password_previous", current)
    password = secrets.token_urlsafe(24)
    prom.put_job_secret("admin_password", password)
    prom.put_job_secret("admin_password_sha256", prom.password_sha256(password))
    prom.put_job_secret("admin_password_bcrypt", bcrypt_hash(username, password))
    prom.put_job_secret("rotate_password", "staged")
    prom.log("staged new admin password")


def _password_accepted() -> bool:
    username = prom.admin_username()
    password = prom.admin_password() or ""
    if not password:
        return False
    host = (kive.allocation_ip() or prom.primary_ip()).strip()
    url = f"https://{host}:{prom.https_port()}/-/healthy"
    auth = base64.b64encode(f"{username}:{password}".encode()).decode()
    try:
        out = kive.http_request(
            "GET",
            url,
            headers={"Authorization": f"Basic {auth}"},
            timeout_seconds=10,
            tls={"ca": "bucket"},
        )
    except Exception:  # noqa: BLE001
        return False
    return out.get("status_code") == 200


def _finish_rotation() -> None:
    if prom.rotate_flag() != "staged" or prom.deploy_dry_run():
        return
    if not _password_accepted():
        raise RuntimeError("new admin password was not accepted by /-/healthy")
    password = prom.admin_password() or ""
    prom.put_job_secret("admin_password_applied", prom.password_sha256(password))
    prom.delete_job_secret("admin_password_previous")
    prom.delete_job_secret("rotate_password")
    prom.log("password rotation applied")


def ensure() -> None:
    if not _leader_only():
        return

    event = kive.hook_event()
    if event == "pre_deploy":
        _stage_rotation()
        return
    if event == "post_deploy":
        _finish_rotation()
        return

    created = _fill_missing()
    if created:
        prom.log(f"generated secrets: {', '.join(created)}")
    else:
        prom.log(f"secrets already present in secrets/job/{prom.job()}")


def main() -> int:
    try:
        ensure()
    except Exception as exc:  # noqa: BLE001
        prom.log(f"secret setup failed ({exc})")
        return 1
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
