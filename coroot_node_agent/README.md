# coroot_node_agent

Coroot node agent — eBPF host/container telemetry with optional OTLP export to
`otel_collector`. It runs on every kive worker via the `worker` selector,
including dedicated Postgres, ZooKeeper, and Vault hosts.

**Version:** 1.1.3

Image: `<image_registry>/coroot_node_agent:1.34.2-golden2`. `latest` is
published as a convenience alias but is not used for deployment. Images are
published by the zi3a7k image_factory bucket and also to GHCR on pushes to
`main` / `v*` tags. Set `image_registry` in `workspace/bucket.conf` (this
workspace uses `192.168.1.195:40000/kive`).

```bash
docker pull ghcr.io/kive-sh/coroot_node_agent:1.34.2-golden2
```

## Use as a template

```bash
kive job create coroot_node_agent --job-template=coroot_node_agent
# or rename — ports/alerts/dashboards follow [[job_name]]:
kive job create node_agent --job-template=coroot_node_agent
```

## Placement

| Setting | Value |
|---------|-------|
| Selectors | `worker` (all workers) |
| `max_concurrent_restarts` | 3 (bounded visibility gaps while still rolling quickly across every worker) |
| Memory | min `1024 mb`, max `2024 mb` |
| Recommended reservation | `1024 mb`, `1200 mhz` (0.5 reference core) |
| Port | `<job>_port_metrics` |

Every target host must have the `worker` label. The agent requires Linux kernel
5.1+, privileged mode, host PID namespace, and access to tracing/debugfs,
cgroups, and the Docker socket.

## Resource and host-safety policy

The agent shares hosts with production data services, so the observer must not
compete with the workload it observes:

| Control | Value | Why |
|---------|-------|-----|
| CPU | `cpu_shares` from reservation | `clamp(2, 262144, mhz)` — `1200 mhz` is a lower weight than data services, not a 0.5-CPU cap. No CFS quota |
| Memory | hard `mem_limit=$M`; `memswap_limit=$M`; `GOMEMLIMIT` **70%** of `$M` | `$M` is RAM available to the agent (OS already excluded). Plain Compose ignores Swarm-only `deploy.resources`; no swap; eBPF maps and the WAL sit outside the Go heap, so 70% (not Prometheus' 90%) leaves non-heap headroom |
| OOM priority | `oom_score_adj=500` | Reclaim the observer before Postgres/ZooKeeper/Vault under host OOM |
| WAL spool | `max(128, min(256, $M/2))` MB per node | Bounds agent disk use during collector outages; scales with the reservation |
| Collection interval | `15s` | Coroot default; explicit and predictable |
| Agent stderr logging | `max(20, $M/16)`/s, burst `max(500, $M×4)`; 64 patterns/container | Rate-limits the agent's own klog output (not log export); burst must exceed host PID count or startup diagnostics are silently dropped |
| Label length | `--max-label-length=512` | Bound metric label heap from long container/path strings |
| Container scope | `--container-allowlist=^/docker/<bucket_id>-` | Only this bucket’s prefixed containers; host `/var/log` skipped |
| Agent logs | local driver, 10MB × 3 | Prevent container logs filling worker disks |
| Restart | `unless-stopped`; 30s grace; `make stop` uses `compose down -t 30` | Recover after host reboot and flush WAL cleanly |
| Scrape caps | `sample_limit: 50000`, `body_size_limit: 20MB` | Bound a runaway target without clipping typical per-container cardinality |
| Upgrade concurrency | 1 | Preserve cluster-wide visibility during rollout |

`[coroot_node_agent] memory` is the RAM **available to the agent**, not whole
VM RAM. OS is already excluded; this reservation **is** the coroot slice that
Postgres/ZooKeeper/HAProxy leave out. Do not subtract a host slice from `$M`.

```toml
[coroot_node_agent]
cpu = "1200 mhz"
memory = "1024 mb"    # available to the agent (OS already excluded)
```

`$M=1024` yields `mem_limit`/`memswap_limit` 1024m, `GOMEMLIMIT` 716MiB, a
256MB WAL spool, and stderr logging at 64/s with burst 4096. 512 MB is below
the manifest min (`1024 mb`) and is not enough for eBPF maps, log monitoring,
and the head scrape together — the cgroup OOM-kills the agent. If the
container is OOM-killed, confirm `$M` covers userspace plus `GOMEMLIMIT`
stays below `mem_limit`, then raise the reservation (up to 2024 MB) and
redeploy.

The 70% heap ratio is deliberately lower than Prometheus' 90%: this agent's
eBPF maps, kernel ring buffers, and WAL are allocated outside the Go heap, so
`GOMEMLIMIT` alone cannot account for them.

The CPU reference is 2400 MHz for kive placement. Compose sets
`cpu_shares = clamp(2, 262144, cpu_mhz)` and does **not** apply a CFS quota,
so the agent may use idle host CPU but loses under contention to larger
reservations (Postgres, ZooKeeper). At very high event rates the agent can
still drop some telemetry; it does not block the observed workload's kernel
operations.

Do **not** add host sysctl tuning to this job: it runs everywhere, while
Postgres/ZooKeeper/Vault own their service-specific host tuning.

## Key files

| File | Purpose |
|------|---------|
| `job.conf.bt` | Ports, health check |
| `docker-compose.yml.tpl.bt` | Coroot node agent image, host network |
| `_prometheus/scrape.yaml.tpl` | `kive:job` + `{{ .Job }}_port_metrics`; scrape payload caps |
| `_prometheus/alerts/alerts.yaml.bt` | Availability / CPU / memory / disk (usage, IO, latency) / net (tx+rx) / containers |
| `_prometheus/dashboards/*.js` | Observe Monitoring plugins (`nodes`, `node_detail`) |

Redeploy Prometheus after changing `_prometheus/alerts` or scrape templates so
`{{ ruleFiles }}` / `{{ scrapeConfigs }}` regenerate.

## OTLP

When `otel_collector` appears in `kive/bucket` `active_jobs`, Compose adds
`--logs-endpoint` / `--traces-endpoint` pointing at the first
`otel_collector` worker. Without an active collector, the agent still scrapes
metrics; OTLP flags are omitted.

The agent is the only log filter before ClickHouse: it monitors containers
whose Docker name matches this bucket
(`--container-allowlist=^/docker/<bucket_id>-`). Host `/var/log`, journald, and
containers from other buckets are skipped. `otel_collector` stores whatever OTLP
it receives. Container names are `<bucket_id>-<job>` (plus service suffixes such
as `-server` / `-clickhouse`).

The local WAL under `./data` buffers export interruptions up to 256MB. Metrics
remain available directly from `/metrics`.

## Deploy

```bash
kive build
kive deploy --jobs coroot_node_agent
```

After deploy, verify coverage and limits:

```bash
kive health_check --jobs coroot_node_agent --wait --verbose
sudo docker inspect "$(sudo docker ps -q --filter name=coroot_node_agent)" \
  --format 'memory={{.HostConfig.Memory}} swap={{.HostConfig.MemorySwap}} shares={{.HostConfig.CpuShares}} quota={{.HostConfig.CpuQuota}} oom={{.HostConfig.OomScoreAdj}}'
```

For the recommended reservation, expect memory `1073741824`, swap equal to
memory, shares `1200`, quota `0` (no CFS cap), and OOM score adjustment `500`. If
`swap` comes back `-1`, the host kernel lacks swap accounting and Docker
ignored `memswap_limit`; the memory limit still applies.
