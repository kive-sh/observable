#!/usr/bin/env python3
"""Upload, list, fetch, and delete backup runs with AWS SigV4.

The host has Python and no aws CLI. A run is every object under
<prefix>/<run-id>/. Files are streamed, so a run is not limited by memory or by
one object size. Commands:

  put-dir <directory> <run-id>
  get-dir <run-id> <directory>
  runs
  newest
  prune <keep> [<current-run-id>]
  delete-run <run-id>

A run is complete when <run-id>/<BACKUP_S3_MARKER> exists (default RUN, which
put-dir writes last). newest counts complete runs. prune keeps the newest
<keep> complete runs and drops partial runs other than the current one.

Environment: BACKUP_S3_BUCKET, BACKUP_S3_REGION, BACKUP_S3_PREFIX,
BACKUP_S3_ACCESS_KEY, BACKUP_S3_SECRET_KEY, and optional BACKUP_S3_ENDPOINT
and BACKUP_S3_MARKER.
"""

import datetime
import hashlib
import hmac
import os
import shutil
import sys
import tempfile
import urllib.error
import urllib.parse
import urllib.request
import xml.etree.ElementTree as ET

EMPTY = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
CHUNK = 1 << 20


def sign(key, msg):
    return hmac.new(key, msg.encode("utf-8"), hashlib.sha256).digest()


def signing_key(secret, date, region):
    key = sign(("AWS4" + secret).encode("utf-8"), date)
    key = sign(key, region)
    key = sign(key, "s3")
    return sign(key, "aws4_request")


def file_sha256(path):
    digest = hashlib.sha256()
    with open(path, "rb") as handle:
        for block in iter(lambda: handle.read(CHUNK), b""):
            digest.update(block)
    return digest.hexdigest()


def request(method, key, query, upload=None, download=None):
    """upload is a file path to stream as the body. download is a path for the response body."""
    bucket = os.environ["BACKUP_S3_BUCKET"]
    region = os.environ.get("BACKUP_S3_REGION") or "us-east-1"
    endpoint = (os.environ.get("BACKUP_S3_ENDPOINT") or "").strip().rstrip("/")
    access = os.environ["BACKUP_S3_ACCESS_KEY"]
    secret = os.environ["BACKUP_S3_SECRET_KEY"]
    payload_hash = file_sha256(upload) if upload else EMPTY
    now = datetime.datetime.now(datetime.timezone.utc)
    amz_date = now.strftime("%Y%m%dT%H%M%SZ")
    date = now.strftime("%Y%m%d")
    quoted = "/" + "/".join(urllib.parse.quote(part, safe="") for part in key.split("/")) if key else "/"
    if endpoint:
        parsed = urllib.parse.urlparse(endpoint if "://" in endpoint else "https://" + endpoint)
        host = parsed.netloc
        canonical_uri = "/" + bucket + quoted if key else "/" + bucket
        url = f"{parsed.scheme}://{host}{canonical_uri}"
    else:
        host = f"{bucket}.s3.{region}.amazonaws.com"
        canonical_uri = quoted
        url = f"https://{host}{canonical_uri}"
    if query:
        url += "?" + query
    headers = {
        "host": host,
        "x-amz-content-sha256": payload_hash,
        "x-amz-date": amz_date,
    }
    signed = sorted(headers)
    canonical_headers = "".join(f"{name}:{headers[name]}\n" for name in signed)
    signed_headers = ";".join(signed)
    canonical = "\n".join([method, canonical_uri, query, canonical_headers, signed_headers, payload_hash])
    scope = f"{date}/{region}/s3/aws4_request"
    string_to_sign = "\n".join([
        "AWS4-HMAC-SHA256", amz_date, scope, hashlib.sha256(canonical.encode("utf-8")).hexdigest(),
    ])
    signature = hmac.new(signing_key(secret, date, region), string_to_sign.encode("utf-8"), hashlib.sha256).hexdigest()
    headers["Authorization"] = (
        f"AWS4-HMAC-SHA256 Credential={access}/{scope}, SignedHeaders={signed_headers}, Signature={signature}"
    )
    body = None
    if upload:
        headers["Content-Length"] = str(os.path.getsize(upload))
        body = open(upload, "rb")
    req = urllib.request.Request(url, data=body, headers=headers, method=method)
    try:
        with urllib.request.urlopen(req, timeout=300) as resp:
            if download:
                with open(download, "wb") as out:
                    shutil.copyfileobj(resp, out, CHUNK)
                return b""
            return resp.read()
    except urllib.error.HTTPError as exc:
        detail = exc.read().decode("utf-8", "replace")
        raise SystemExit(f"s3 {method} {key or '/'} failed: {exc.code} {detail[:400]}") from exc
    finally:
        if body:
            body.close()


def run_prefix():
    prefix = (os.environ.get("BACKUP_S3_PREFIX") or "").strip("/")
    return (prefix + "/") if prefix else ""


def sorted_query(pairs):
    # SigV4 canonical query strings are sorted by encoded key.
    encoded = urllib.parse.urlencode(pairs, safe="-_.~", quote_via=urllib.parse.quote)
    return "&".join(sorted(encoded.split("&")))


def list_pages(pairs):
    token = ""
    while True:
        query = list(pairs) + [("list-type", "2")]
        if token:
            query.append(("continuation-token", token))
        root = ET.fromstring(request("GET", "", sorted_query(query)))
        yield root
        token = ""
        truncated = False
        for element in root:
            if element.tag.endswith("NextContinuationToken") and element.text:
                token = element.text
            if element.tag.endswith("IsTruncated") and element.text == "true":
                truncated = True
        if not truncated or not token:
            return


def list_runs():
    prefix = run_prefix()
    runs = set()
    for root in list_pages([("delimiter", "/"), ("prefix", prefix)]):
        for element in root.iter():
            if element.tag.endswith("Prefix") and element.text and element.text != prefix:
                name = element.text[len(prefix):].strip("/")
                if name and "/" not in name:
                    runs.add(name)
    return sorted(runs)


def object_keys(prefix):
    keys = []
    for root in list_pages([("prefix", prefix)]):
        for element in root.iter():
            if element.tag.endswith("Key") and element.text and element.text.startswith(prefix):
                keys.append(element.text)
    return keys


def exists(key):
    try:
        request("HEAD", key, "")
    except SystemExit as exc:
        if " failed: 404 " in str(exc) or str(exc).endswith(" failed: 404"):
            return False
        raise
    return True


def complete_runs():
    marker = os.environ.get("BACKUP_S3_MARKER") or "RUN"
    return [run for run in list_runs() if exists(run_key(run) + marker)]


def run_key(run):
    run = run.strip("/")
    if not run or "/" in run or run.startswith("."):
        raise SystemExit(f"bad run id {run!r}")
    return run_prefix() + run + "/"


def main(argv):
    cmd = argv[1] if len(argv) > 1 else ""
    if cmd == "put-dir":
        src, base = argv[2], run_key(argv[3])
        for root, _, files in os.walk(src):
            for name in sorted(files):
                path = os.path.join(root, name)
                rel = os.path.relpath(path, src).replace(os.sep, "/")
                request("PUT", base + rel, "", upload=path)
        # The marker goes last. A run without it is partial.
        with tempfile.NamedTemporaryFile("w", delete=False) as handle:
            handle.write(datetime.datetime.now(datetime.timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ\n"))
        try:
            request("PUT", base + "RUN", "", upload=handle.name)
        finally:
            os.unlink(handle.name)
        return
    if cmd == "prune":
        keep, current = int(argv[2]), (argv[3] if len(argv) > 3 else "")
        complete = complete_runs()
        drop = [run for run in list_runs() if run not in complete and run != current]
        drop += complete[:-keep] if len(complete) > keep else []
        for run in drop:
            print(f"drop {run}")
            for key in object_keys(run_key(run)):
                request("DELETE", key, "")
        return
    if cmd == "get-dir":
        base, dest = run_key(argv[2]), argv[3]
        keys = object_keys(base)
        if not keys:
            raise SystemExit(f"run {argv[2]} has no objects")
        for key in keys:
            rel = key[len(base):]
            if not rel or rel.startswith("/") or ".." in rel.split("/"):
                continue
            path = os.path.join(dest, *rel.split("/"))
            os.makedirs(os.path.dirname(path), exist_ok=True)
            request("GET", key, "", download=path)
        return
    if cmd == "runs":
        for run in list_runs():
            print(run)
        return
    if cmd == "newest":
        best = 0
        for run in complete_runs():
            try:
                stamp = datetime.datetime.strptime(run[:16], "%Y%m%dT%H%M%SZ").replace(tzinfo=datetime.timezone.utc)
            except ValueError:
                continue
            best = max(best, int(stamp.timestamp()))
        print(best)
        return
    if cmd == "delete-run":
        for key in object_keys(run_key(argv[2])):
            request("DELETE", key, "")
        return
    raise SystemExit("usage: backup-s3.py put-dir|get-dir|runs|newest|prune|delete-run")


if __name__ == "__main__":
    main(sys.argv)
