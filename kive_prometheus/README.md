# kive_prometheus

Central metrics server for the bucket. Scrapes jobs that define `_prometheus/`, evaluates alert rules, and accepts remote write over an authenticated HTTPS endpoint. It does not demand ZooKeeper, Postgres, or HAProxy. `deployment_priority(1)` ranks this job, ClickHouse, and the node agent before every default-priority job (`0`); ClickHouse still deploys before the node agent because the agent demands it.

**Version:** 1.5.6

Image: `<image_registry>/prometheus@sha256:6c58e71f9a393715986e64b9b02f806ff7017be6c323e5e99a2323dff0481337` (golden `2.55.1-golden2`; user kive uid 1000; `auto_update` is off). Re-pin after `_build` push with `scripts/pin-image.sh kive_prometheus prometheus 2.55.1-golden2`.

Separate **`kive_observe`** basic-auth user (`observe_username` / `observe_password`) is for the kive server auto-`observe.conf` URL; operators and backup keep **`prometheus`** / `admin_password`.

`--web.enable-admin-api` is rendered only when `backup_repo_type` is `nfs` or `s3` (TSDB snapshot backups). Default deploys have no admin API.

```bash
podman pull ghcr.io/kive-sh/prometheus@sha256:6c58e71f9a393715986e64b9b02f806ff7017be6c323e5e99a2323dff0481337
```

## Use as a template

```bash
kive job create kive_prometheus --job-template=kive_prometheus
```

The job folder must be `kive_prometheus`. The manifest sets `name("kive_prometheus")`, so another folder name fails `kive job create --job-template` and `kive build`.

Kive treats any job that ships `prometheus.yml` (plain / `.bt` / `.tpl` / `.tpl.bt`) as the Prometheus **server**. Label workers with the job folder name (default selector).

## Optimizations

When changing an optimization, update **this section** and the linked tables in
the same change.

| Area | What | Source / formula |
|------|------|------------------|
| **Memory budget** | Cgroup hard/soft from RAM available to Prometheus `$M` | `job kive_prometheus { memory(...) }` in `bucket.jobs.conf` → KV `memory` (MB). OS/coroot are already excluded |
| **CPU** | Priority from reservation; uncapped | `cpu_shares = clamp(2, 262144, mhz)`. No `cpu_quota` / `cpu_period`; no `GOMAXPROCS` |
| **mem_limit** | Hard cgroup ceil | `$M` (= KV `memory`) |
| **memswap_limit** | Equal to `mem_limit` (no swap) | same `$M` — forces GC instead of swapping past GOMEMLIMIT |
| **mem_reservation** | Soft reserve | `min_memory_mb` |
| **GOMEMLIMIT** | Go soft heap **90%** of `$M` | `max(512, ⌊$M×90/100⌋)` MiB — heap-dominated TSDB; ~10% left for mmap/page cache |
| **OOM priority** | `oom_score_adj=200` | Reclaim Prometheus before co-located data services under host OOM |
| **Query caps** | Concurrency, samples, timeout | `16` concurrent (queues, does not abort); `max(2e6, $M×5000)` samples; `1m` timeout |
| **Rule evals** | Share the query engine | `--rules.max-concurrent-evals=2` so rules cannot fill every slot |
| **Remote read** | Sample + concurrency caps | same sample cap; 2 concurrent reads |
| **Scrape caps** | Global `sample_limit` / `body_size_limit` | 50000 samples, 20MB body — fail the target, not the server |
| **TSDB retention** | Time + size | `15d` and `max(2048, $M×4)` MB |
| **Shutdown snapshot** | `memory-snapshot-on-shutdown` | Avoid WAL-replay heap spike on restart; 60s grace so the snapshot can finish |
| **ulimits** | Avoid FD / process exhaustion under scrape fanout | nofile/nproc 65536 |
| **web connections** | Cap inbound UI/API/remote-write | `--web.max-connections=128` |
| **Agent logs** | journal via the systemd unit | Prevent container logs filling worker disks |
| **restart / grace** | Survive host restarts; clean stop | systemd `Restart=always`, `init`, 60s stop grace; `make stop` uses `systemctl disable --now` |
| **Health** | SSH unit liveness + authenticated HTTPS `/-/healthy` | `systemctl is-active`; HTTP probe with bucket CA and basic auth |
| **Self-monitor** | Alerts | `_prometheus/alerts` |
| **Backups** | Daily TSDB snapshot, off by default | `backup_repo_type` `nfs` or `s3`, newest `backup_max_count` (7) kept. Alert when the newest run is gone or older than 30 hours |
| **Image** | Golden registry image | `<image_registry>/prometheus:2.55.1-golden2` |
| **Host requirements** | kive host profile v1 | **`kive worker setup`**; deploy checks `profile(1)` only |

**Recommended reservation** — `job kive_prometheus { memory(...) }` is the RAM **available to
Prometheus**, not whole VM RAM (OS/coroot are already excluded). Both
**memory** and **cpu** come from kive (`bucket.jobs.conf` → build →
`kive/job/kive_prometheus/{memory,cpu}`). `cpu` sets unit `--cpu-shares =
clamp(2, 262144, mhz)` and kive placement. It is **not** a Podman CFS
quota or `GOMAXPROCS`. Do not hardcode
memory limits in the unit outside that KV value. This job does **not**
subtract a host slice from `$M`.

```text
job kive_prometheus {
  memory("2048 mb");    # available to Prometheus, not whole VM
  cpu("2400 mhz");
}
```

`memory` must sit within manifest bounds (`1024 mb`–`2048 mb`). The floor is
**1024 mb**: a 15d TSDB plus head series cannot run in 512 mb. A workspace
still pinned to `512 mb` fails validation at `kive build` — raise it in the
same change. Raising memory requires
`kive build && kive deploy --jobs kive_prometheus` so templates re-render.

`$M=2048` yields `mem_limit` 2048m, `GOMEMLIMIT` 1843MiB, query
max-concurrency 16, query max-samples 10.24M, and TSDB size 8192MB.
At the `1024 mb` floor: `GOMEMLIMIT` 921MiB and the same 16 query slots.
If the container is OOM-killed, confirm `$M` covers the TSDB head plus
`GOMEMLIMIT` stays below `mem_limit`, then raise the reservation (up to
2048 MB) and redeploy. Do not raise `--query.max-samples` to paper over
cardinality — drop unused labels or scrape less instead.

`--storage.tsdb.retention.size` is derived from **memory** (`$M×4`) as a
proxy for a sane block footprint. It bounds TSDB blocks, not the filesystem:
confirm the host actually has that much free under `./data/prometheus`.

## Placement

| Setting | Value |
|---------|-------|
| Selectors | `[[job_name]]` |
| Memory | min `1024 mb`, max `2048 mb` |
| CPU | min `1200 mhz`, max `4800 mhz` |
| Port | `<job>_port_http` (legacy key; HTTPS protocol) |
| `max_concurrent_restarts` | **1** |

```text
worker {
  host("10.0.0.5");
  labels("kive_prometheus");
  memory("16 gb");
  cpu("12 ghz");
}
```

### Container

The kube spec (`kube.yml.tpl.bt`) pins resources to `$M`:

| Setting | Value |
|---------|-------|
| `--memory` / `--memory-swap` | `$M` |
| `--memory-reservation` | `min_memory_mb` |
| `GOMEMLIMIT` | 90% of `$M` |
| `oom_score_adj` | `200` |
| `--cpu-shares` | `clamp(2, 262144, mhz)` (no CFS quota) |
| `GOMAXPROCS` | unset (host CPUs) |
| `ulimits` | nofile/nproc 65536 |
| systemd | `Restart=always` |
| `init` | `true` |
| stop grace | 60s; `make stop` uses `systemctl disable --now` |

`make start` / `make restart` validate certificate files and always
restart the systemd unit so a deploy rsync that replaces `./data` or `./certs`
cannot leave mounts on deleted inodes.

## TLS and access

The manifest requests a kive-provided, per-worker `server` certificate. Kive
stages `server.crt`, `server.key`, and `ca-trust.crt` in job-local `./certs`;
the unit bind-mounts that directory read-only at `/etc/prometheus/certs`.

Prometheus serves its UI, API, health endpoints, and remote-write receiver over
HTTPS only. Basic authentication remains enabled. Clients must trust the kive
CA and use a hostname covered by the server certificate.

The allocated key remains `<job>_port_http` for kive catalog compatibility,
but the endpoint accepts HTTPS only. Update UI bookmarks, API clients, and
remote-write senders from `http://` to `https://` when deploying version 1.2.0.

```bash
PORT=$(kive cat kv get kive/bucket kive_prometheus_port_http)
curl --cacert ./certs/ca-trust.crt \
  --resolve "kive_prometheus:${PORT}:127.0.0.1" \
  -u "$USER:$PASS" "https://kive_prometheus:${PORT}/-/healthy"
```

## Host requirements

Run **`kive worker setup`** on workers after bucket init. The shared TCP baseline and THP `never` (`kive-thp.service`) come from the host profile, not `make start`:

| Setting | Value |
|---------|-------|
| `fs.file-max` | `2097152` |
| `net.core.somaxconn` / `tcp_max_syn_backlog` | 4096 |
| `net.ipv4.tcp_retries2` | 5 |
| `net.ipv4.tcp_tw_reuse` | 1 |
| `tcp_keepalive_time` / `intvl` / `probes` | 60 / 10 / 6 |
| `nofile` / `nproc` | soft/hard `65536` |
| Transparent Huge Pages | `never` (`kive-thp.service` from worker setup) |

## Documentation

- [docs/hooks.md](docs/hooks.md)
- [docs/overrides.md](docs/overrides.md)

## Hooks

| Hook | When | Description |
|------|------|-------------|
| `hook_rotate_password` | cli | Set `rotate_password=requested` for the next deploy (`kive secrets rotate` does the same) |
| `hook_test_metrics_check` | cli | GET `https` `/metrics` with the admin password, and backup `/metrics`, on every worker. Prometheus must report `prometheus_ready 1`. Backup stays one exposition sample. The log line is `metrics ok` |

Manifest liveness is `unit()`, which checks that `<bucket_id>-<job>.service` is active.
`[[bucket_id]]` is filled from the catalog when the probe runs.
Readiness is an `https` probe of `/-/healthy` with `basic_auth` (`admin_password`, username from `admin_username` or `prometheus`). The bucket CA is trusted. After a staged rotation, deploy finishes applied digests once that probe passes.

## Key files

| File | Purpose |
|------|---------|
| `job.conf.bt` | Ports, hooks, selectors, concurrency |
| `kube.yml.tpl.bt` | Kubernetes Pod spec: `<image_registry>/prometheus:2.55.1-golden2` + resource pins, GOMEMLIMIT, query/TSDB caps |
| `kube` block | Quadlet unit that plays `kube.yml`; `thp(true)` sets THP `never` |
| `prometheus.yml.tpl.bt` | Self-scrape (`kive_job` label) + global scrape caps + `{{ scrapeConfigs }}` / `{{ ruleFiles }}` |
| `web.config.yml.tpl` | TLS server certificate and basic auth users |
| `host {}` in `job.conf` | Requires host profile v1 (applied by **`kive worker setup`**) |
| `_prometheus/` | Self-alerts (availability, TSDB pressure, WAL/compaction, missing backup), Observe `health.js` plugin, runbooks |

After changing any job’s `_prometheus/alerts` or `scrape` block, rebuild and
redeploy **this** Prometheus job so `{{ scrapeConfigs }}` / `{{ ruleFiles }}`
regenerate.

## Backups

Backups are off until `backup_repo_type` is `nfs` or `s3`. `none` and an empty value both mean off and write `kive_backup_expected 0`. `backup("false")` in the bucket job block skips the backup even when a repository is set. A copy on the job's own disk is not a backup, so there is no local mode. Earlier versions kept three copies in `./data/backups`; this version no longer writes there, and the directory can be deleted.

A daily timer takes a TSDB admin snapshot, publishes it, and removes the
snapshot from `./data/prometheus/snapshots` so it does not pin old blocks.
Each run id is a UTC timestamp such as `20261101T044500Z`. Keep the newest
`backup_max_count` runs (default 7).

NFS. `backup_nfs_path` is a host path where the operator mounts an NFS export, with `hard` mount options. The snapshot is copied to `<path>/<run>.part` and renamed when complete. A missing path fails the run instead of writing to local disk.

```text
job kive_prometheus {
  backup_repo_type("nfs");
  backup_nfs_path("/mnt/backups/kive_prometheus");
}
```

S3. Each snapshot file is streamed to `<prefix>/<run>/`, and a `RUN` object is written last. Runs without `RUN` are partial: they do not count as a backup and the next run deletes them. Set `BACKUP_S3_ACCESS_KEY` and `BACKUP_S3_SECRET_KEY` at build time. An empty `backup_s3_endpoint` uses AWS virtual-host URLs; any other endpoint is path-style. An empty `backup_s3_prefix` uses the job name.

```text
job kive_prometheus {
  backup_repo_type("s3");
  backup_s3_bucket("kive-backups");
  backup_s3_region("us-east-1");
}
```

Restore replaces the TSDB: `make stop`, then `RESTORE_RUN=<run> make restore`, then `make start`. The old TSDB stays at `./data/prometheus.before-<run>` until you delete it. Samples after the snapshot are lost.

The admin API password is `memory(true)`. Deploy encrypts it
under `credstore/` on the worker. The Quadlet unit copies it to `/run/kive-<bucket>-<job>/admin_password`,
mounted read-only at `/etc/prometheus/admin_password`. A reboot keeps the
encrypted blob. The backup timer reads `$CREDENTIALS_DIRECTORY`. `make backup`
decrypts the blob with `systemd-creds`. A 15-minute timer writes `./logs/backup.prom`. This job scrapes
its own `<job>_port_backup` and warns when the newest copy is gone or older
than 30 hours. The port is plain HTTP behind nft `kive_metrics_<job>`. The
HTTPS UI is not on that table. `make backup` takes one now. `make stop`
removes the timer, the status timer, and the metrics socket.

## Deploy

`deployment_priority(1)` ranks this job ahead of kits that leave the field at
the default `0`. ClickHouse and the node agent use the same priority; the
agent’s demand on ClickHouse still places ClickHouse first.

Workers start this job with systemd via a Quadlet `.kube` file (`make start`
installs `/etc/containers/systemd/<bucket_id>-kive_prometheus.kube` and restarts
`<bucket_id>-kive_prometheus.service`). Podman must already be running on the
worker.

```bash
kive build
kive deploy --jobs kive_prometheus
```

After deploy, verify limits:

```bash
sudo systemctl status <bucket_id>-kive_prometheus.service --no-pager
sudo podman inspect "$(sudo podman ps -q --filter name=kive_prometheus)" \
  --format 'memory={{.HostConfig.Memory}} swap={{.HostConfig.MemorySwap}} shares={{.HostConfig.CpuShares}} quota={{.HostConfig.CpuQuota}} oom={{.HostConfig.OomScoreAdj}}'
sudo podman inspect "$(sudo podman ps -q --filter name=kive_prometheus)" \
  --format '{{range .Config.Env}}{{println .}}{{end}}' | grep -E 'GOMEMLIMIT|GOMAXPROCS'
```

For the recommended reservation, expect memory `2147483648`, swap equal to
memory, shares `2400`, quota `0` (no CFS cap), OOM score adjustment `200`, and
`GOMEMLIMIT=1843MiB`. `GOMAXPROCS` is not set. If `swap` comes back `-1`, the
host kernel lacks swap accounting and Podman ignored `--memory-swap`; the
memory limit still applies.
