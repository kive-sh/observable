# prometheus

Central metrics server for the bucket. Scrapes jobs that define `_prometheus/`, evaluates alert rules, and accepts remote write over an authenticated HTTPS endpoint.

**Version:** 1.2.0

Image: `<image_registry>/prometheus:2.55.1-golden1` (compose overrides to
`user: root` for bind-mount writes). `latest` is published as a convenience
alias but is not used for deployment. Images are published by the zi3a7k
image_factory bucket and also to GHCR on pushes to `main` / `v*` tags. Set
`image_registry` in `workspace/bucket.conf` (this workspace uses
`192.168.1.195:40000/kive`).

```bash
docker pull ghcr.io/kive-sh/prometheus:2.55.1-golden1
```

## Use as a template

```bash
kive job create prometheus --job-template=prometheus
# other folder name — ports/selectors follow [[job_name]]:
kive job create metrics --job-template=prometheus
```

Kive treats any job that ships `prometheus.yml` (plain / `.bt` / `.tpl` / `.tpl.bt`) as the Prometheus **server**. Label workers with the job folder name (default selector).

## Optimizations

When changing an optimization, update **this section** and the linked tables in
the same change.

| Area | What | Source / formula |
|------|------|------------------|
| **Memory budget** | Cgroup hard/soft from kive reservation `$M` | `[prometheus] memory` in `bucket.jobs.conf` → KV `memory` (MB) |
| **CPU budget** | Compose `cpus` + `GOMAXPROCS` | `[prometheus] cpu` → KV `cpu` (MHz) → `max(1, ⌊mhz/2400⌋)` |
| **mem_limit** | Hard cgroup ceil | `$M` (= KV `memory`) |
| **mem_reservation** | Soft reserve | `min_memory_mb` |
| **cpus** | Compose CPU pin | `max(1, ⌊cpu_mhz/2400⌋)` |
| **GOMAXPROCS** | Match Go runtime to pinned cores | same cores formula |
| **ulimits** | Avoid FD / process exhaustion under scrape fanout | nofile/nproc 65536 |
| **restart / grace** | Survive host restarts; clean stop | `restart: always`, `stop_grace_period: 30s` |
| **Health** | Authenticated HTTPS `/-/healthy` | `hook_health_check` via `kive.http_request` (bucket CA + basic auth) |
| **Self-monitor** | Alerts + health dashboard | `_prometheus/` |
| **Image** | Golden registry image | `<image_registry>/prometheus:2.55.1-golden1` |
| **Host OS** | Prometheus-only FD ceilings + THP off | `tune-host.sh` on `make start`/`restart` |

**Recommended reservation** — both **memory** and **cpu** come from kive
(`bucket.jobs.conf` → build → `kive/job/prometheus/{memory,cpu}`).
Do not hardcode limits in compose outside those KV values.

```toml
[prometheus]
memory = "2048 mb"
cpu = "2400 mhz"
```

`memory` must sit within manifesto bounds (`512 mb`–`2048 mb`). Raising either
value requires `kive build && kive deploy --jobs prometheus` so templates
re-render.

## Placement

| Setting | Value |
|---------|-------|
| Selectors | `[[job_name]]` |
| Memory | min `512 mb`, max `2048 mb` |
| CPU | min `1200 mhz`, max `4800 mhz` |
| Port | `<job>_port_http` (legacy key; HTTPS protocol) |
| `max_concurrent_restarts` | **1** |

```json
{ "host": "10.0.0.5", "labels": ["prometheus"], "memory": "16 gb", "cpu": "12 ghz" }
```

### Container

Compose (`docker-compose.yml.tpl.bt`) pins resources to `$M` (plain Compose
ignores Swarm-only `deploy.resources`):

| Setting | Value |
|---------|-------|
| `mem_limit` / deploy limits | `$M` |
| `mem_reservation` | `min_memory_mb` |
| `cpus` | `max(1, ⌊cpu_mhz/2400⌋)` |
| `GOMAXPROCS` | same cores formula |
| `ulimits` | nofile/nproc 65536 |
| `restart` | `always` |
| `stop_grace_period` | 30s |

`make start` / `make restart` validate certificate files and always
`--force-recreate` so a deploy rsync that replaces `./data` or `./certs` cannot
leave mounts on deleted inodes.

## TLS and access

The manifest requests a kive-provided, per-worker `server` certificate. Kive
stages `server.crt`, `server.key`, and `ca-trust.crt` in job-local `./certs`;
compose mounts that directory read-only at `/etc/prometheus/certs`.

Prometheus serves its UI, API, health endpoints, and remote-write receiver over
HTTPS only. Basic authentication remains enabled. Clients must trust the kive
CA and use a hostname covered by the server certificate.

The allocated key remains `<job>_port_http` for kive catalog compatibility,
but the endpoint accepts HTTPS only. Update UI bookmarks, API clients, and
remote-write senders from `http://` to `https://` when deploying version 1.2.0.

```bash
PORT=$(kive cat kv get kive/bucket prometheus_port_http)
curl --cacert ./certs/ca-trust.crt \
  --resolve "prometheus:${PORT}:127.0.0.1" \
  -u "$USER:$PASS" "https://prometheus:${PORT}/-/healthy"
```

## Host OS tuning

`make start` / `make restart` run `tune-host.sh` as root before compose up.
Tuning is **Prometheus-scoped only** (not the postgres/zookeeper VM profile):

| Setting | Value |
|---------|-------|
| `fs.file-max` | `2097152` |
| `nofile` / `nproc` | soft/hard `65536` |
| Transparent Huge Pages | `never` (oneshot `kive-prometheus-thp`) |

No `vm.overcommit_*` / dirty-ratio changes — those belong to database jobs.

## Hooks

| Hook | When | Description |
|------|------|-------------|
| `hook_ensure_secrets` | post_build | admin username/password + bcrypt hash |
| `hook_health_check` | health_check | HTTPS `/-/healthy` via `kive.http_request` (bucket CA + basic auth) |

Manifest `health_check.checks` stays empty because `/-/healthy` requires basic
auth; the hook is the authoritative gate.

## Key files

| File | Purpose |
|------|---------|
| `job.conf.bt` | Ports, hooks, selectors, concurrency |
| `docker-compose.yml.tpl.bt` | `<image_registry>/prometheus:2.55.1-golden1` + hard resource pins |
| `prometheus.yml.tpl.bt` | Self-scrape (`kive_job` label) + `{{ scrapeConfigs }}` / `{{ ruleFiles }}` |
| `web.config.yml.tpl` | TLS server certificate and basic auth users |
| `tune-host.sh` | Prometheus-only host FD / THP tuning |
| `_prometheus/` | Self-alerts (availability, TSDB pressure, WAL/compaction), Observe `health.js` plugin, runbooks |

After changing any job’s `_prometheus/alerts` or `scrape.yaml.tpl`, rebuild and
redeploy **this** Prometheus job so `{{ scrapeConfigs }}` / `{{ ruleFiles }}`
regenerate.

## Deploy

```bash
kive build
kive deploy --jobs prometheus
```
