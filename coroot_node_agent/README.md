# coroot_node_agent

Coroot node agent — eBPF host/container telemetry with optional OTLP export to
`otel_collector`. It runs on every kive worker via the `worker` selector,
including dedicated Postgres, ZooKeeper, and Vault hosts.

**Version:** 1.1.0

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
| `max_concurrent_restarts` | 1 (avoid simultaneous visibility gaps / startup bursts) |
| Memory | min `256 mb`, max `1024 mb` |
| Recommended reservation | `384 mb`, `600 mhz` (0.25 reference core) |
| Port | `<job>_port_metrics` |

Every target host must have the `worker` label. The agent requires Linux kernel
5.1+, privileged mode, host PID namespace, and access to tracing/debugfs,
cgroups, and the Docker socket.

## Resource and host-safety policy

The agent shares hosts with production data services, so the observer must not
compete with the workload it observes:

| Control | Value | Why |
|---------|-------|-----|
| CPU | CFS quota from reservation | `600 mhz` becomes 25,000/100,000 = **0.25 CPU**, not one rounded-up core |
| Memory | hard `mem_limit=$M` | Plain Compose ignores Swarm-only `deploy.resources` |
| OOM priority | `oom_score_adj=500` | Reclaim the observer before Postgres/ZooKeeper/Vault under host OOM |
| WAL spool | `256MB` per node | Bounds agent disk use during collector outages |
| Collection interval | `15s` | Coroot default; explicit and predictable |
| Log ingestion | 10/s, burst 100 | Bounds parsing/export pressure from noisy containers |
| Container scope | `--container-allowlist=^/docker/<bucket_id>-` | Only this bucket’s prefixed containers; host `/var/log` skipped |
| Agent logs | local driver, 10MB × 3 | Prevent container logs filling worker disks |
| Restart | `always`; 20s grace | Recover after host reboot and flush cleanly |
| Upgrade concurrency | 1 | Preserve cluster-wide visibility during rollout |

Configure the reservation in `workspace/bucket.jobs.conf`:

```toml
[coroot_node_agent]
cpu = "600 mhz"
memory = "384 mb"
```

The CPU reference is 2400 MHz. The template uses `cpu_period=100000` and
`cpu_quota=cpu_mhz×100000/2400`, preserving fractional CPU reservations.
At very high event rates, throttling can drop some telemetry; it does not block
the observed workload's kernel operations.

Do **not** add host sysctl tuning to this job: it runs everywhere, while
Postgres/ZooKeeper/Vault own their service-specific host tuning.

## Key files

| File | Purpose |
|------|---------|
| `job.conf.bt` | Ports, health check |
| `docker-compose.yml.tpl.bt` | Coroot node agent image, host network |
| `_prometheus/scrape.yaml.tpl` | `kive:job` + `{{ .Job }}_port_metrics` |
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
(`--container-allowlist=^/docker/<bucket_id>-`) and caps export with
`--log-per-second` / `--log-burst`. Host `/var/log`, journald, and containers
from other buckets are skipped. `otel_collector` stores whatever OTLP it
receives. Container names are `<bucket_id>-<job>` (plus service suffixes such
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
  --format 'memory={{.HostConfig.Memory}} quota={{.HostConfig.CpuQuota}} period={{.HostConfig.CpuPeriod}} oom={{.HostConfig.OomScoreAdj}}'
```

For the recommended reservation, expect memory `402653184`, quota `25000`,
period `100000`, and OOM score adjustment `500`.
