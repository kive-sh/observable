# kive_node_agent

Per-worker agent that tails allowlisted Docker containers, inserts logs into
ClickHouse (`kive.logs`), and exposes Coroot-compatible host/container metrics
on `/metrics`. It demands ClickHouse only — not ZooKeeper, Postgres, or HAProxy.

**Version:** 1.1.0

Image: `<image_registry>/kive_node_agent:latest` (tag `1.1.0` is not
published). Set `image_registry` in `workspace/bucket.conf` (defaults to
`ghcr.io/kive-sh`).

```bash
podman pull ghcr.io/kive-sh/kive_node_agent:latest
```

## Role in the stack

```
Podman containers --API--> kive_node_agent --HTTPS--> kive_clickhouse (kive.logs)
        |                         |
        +--- cgroup/procfs --------+---- Prometheus (/metrics, /healthz)
```

Deploy **`kive_clickhouse` first**, then this job. The agent copies the
ClickHouse password from the upstream job at build time.

## Use as a template

```bash
kive job create kive_clickhouse --job-template=kive_clickhouse
kive job create kive_node_agent --job-template=kive_node_agent
```

## Placement

| Setting | Value |
|---------|-------|
| Selectors | `worker` (all workers) |
| `max_concurrent_starts` | 0 (all new allocations at once) |
| `max_concurrent_restarts` | 3 |
| Memory | `256 mb` (fixed) |
| Recommended reservation | `256 mb`, `600 mhz` |
| Port | `<job>_port_metrics` |

Every target host must have the `worker` label. The agent requires Linux,
systemd, rootful Podman already running with `/run/podman/podman.sock`,
`pid: host`, and a read-only cgroup bind mount (`/sys/fs/cgroup` →
`/host/sys/fs/cgroup`). `make start` installs a Podman Quadlet `.kube` unit.
The socket is mounted at `/var/run/docker.sock` inside the container so
the agent’s Docker API client reaches Podman. Host and container metrics need
the host PID and cgroup namespaces so `/proc/<pid>/cgroup` resolves to paths
under the bind mount. It runs as root (for taskstats) but is not privileged.

## Resource policy

The observer must degrade before the workload it watches:

| Control | Value | Why |
|---------|-------|-----|
| CPU | `cpu_shares` from reservation | No CFS quota — lower weight than data services |
| Memory | hard `mem_limit`; `GOMEMLIMIT` 80% | `$M` is RAM available to the agent |
| OOM priority | `oom_score_adj=500` | Reclaim the observer before Postgres/ZooKeeper |
| WAL spool | `max(128, min(512, $M×2))` MB | Bounds disk during ClickHouse outages |
| Container scope | `--container-allowlist=^/docker/<bucket_id>-` | Only this bucket's containers |
| Security | `read_only`, `cap_drop: ALL`, `no-new-privileges` | Hardened observer |

```text
job kive_node_agent {
  cpu("600 mhz");
  memory("256 mb");
  clickhouse_job("kive_clickhouse");
  clickhouse_database("kive");   # keep in sync with job kive_clickhouse
  clickhouse_ttl("");            # keep in sync with job kive_clickhouse
}
```

## ClickHouse wiring

| Setting | Source |
|---------|--------|
| `--clickhouse-addr` | First worker of `clickhouse_job` + `_port_https` |
| `--clickhouse-database` | `clickhouse_database` in **this** job's vars (default `kive`) |
| `--clickhouse-ttl` | `clickhouse_ttl` in **this** job's vars (optional) |
| Password file | Copied from `secrets/job/<clickhouse_job>` at post_build |
| TLS CA | `./certs/ca-trust.crt` (bucket trust bundle) |

Templates can read `kive/job/<clickhouse_job>` (workers) via hook `demands`, but
not `vars/bucket/job/<clickhouse_job>` — duplicate database/TTL here when they
differ from defaults.

Hooks:

| Hook | When | Description |
|------|------|-------------|
| `hook_ensure_secrets` | post_build | Copy `clickhouse_password` from upstream |
| `hook_plan_order` | pre_deploy, cli | Fail if ClickHouse job has no workers |

```bash
kive hooks hook_plan_order kive_node_agent
```

## Key files

| File | Purpose |
|------|---------|
| `job.conf.bt` | Ports, health check, upstream demands |
| `kube.yml.tpl.bt` | Kubernetes Pod spec (`podman kube play`) |
| `kive_node_agent.kube.tpl.bt` | Quadlet unit that plays `kube.yml` |
| `clickhouse_password.tpl` | Rendered password file (not env) |
| `_prometheus/scrape.yaml.tpl` | `/metrics` scrape |
| `_prometheus/alerts/alerts.yaml.bt` | Pipeline + host/container alerts |
| `_prometheus/dashboards/*.md` | Node detail chart page |
| `_prometheus/dashboards/*.js` | Nodes table, pipeline, and PromQL lib |

Redeploy Prometheus after changing `_prometheus/alerts` or scrape templates.

## Deploy

`deployment_priority(1)` ranks this job, ClickHouse, and Prometheus ahead of
kits that leave the field at the default `0`. This job demands ClickHouse, so
ClickHouse still deploys first.

Workers start this job with systemd via a Quadlet `.kube` file (`make start`
installs `/etc/containers/systemd/<bucket_id>-kive_node_agent.kube` and
restarts `<bucket_id>-kive_node_agent.service`). Podman and
`/run/podman/podman.sock` must already be running on the worker.

```bash
kive build
kive deploy --jobs kive_clickhouse,kive_node_agent
kive health_check --jobs kive_node_agent --wait --verbose
```

Verify on a worker:

```bash
PORT=$(kive cat kv get kive/bucket kive_node_agent_port_metrics | awk '/^value:/{print $2}')
curl -s "http://127.0.0.1:${PORT}/healthz"
curl -s "http://127.0.0.1:${PORT}/metrics" | grep kive_node_agent_
curl -s "http://127.0.0.1:${PORT}/metrics" | grep -E 'kive_node_agent_container_metrics_up|container_resources_cpu_usage|container_resources_memory_rss'
curl -s "http://127.0.0.1:${PORT}/metrics" | grep -E 'node_net_received_bytes_total|node_net_transmitted_bytes_total'
```

Expect `kive_node_agent_container_metrics_up 1` and `container_resources_*` for
each allowlisted job container when cgroup discovery is working. Network panels
need `node_net_*` counters on filtered host interfaces (`eth*`, `ens*`, `enp*`,
`bond*`, `br*`, …). After changing the agent image, redeploy; `kube.yml` sets
`imagePullPolicy: IfNotPresent` with tag `1.1.0` (rebuild/push that tag to
roll a new agent). The Podman socket is mounted read-only; the API is not —
a compromised agent is equivalent to host runtime access.

Query recent logs in ClickHouse:

```bash
PASS=$(kive cat kv get --reveal secrets/job/kive_clickhouse clickhouse_password | awk '/^value:/{print $2}')
CH_HTTPS=$(kive cat kv get kive/bucket kive_clickhouse_port_https | awk '/^value:/{print $2}')
CH_IP=$(kive cat kv get kive/job/kive_clickhouse workers | awk -F, '{print $1}')
curl -sk --cacert ./certs/ca-trust.crt "https://default:${PASS}@${CH_IP}:${CH_HTTPS}/" \
  --data-binary 'SELECT Timestamp, Job, Body FROM kive.logs ORDER BY Timestamp DESC LIMIT 10'
```

## Coexistence with coroot_node_agent

Running **`kive_node_agent` alongside `coroot_node_agent`** double-scrapes
`node_resources_*` and `container_resources_*` on every worker. Pick one
observer for host/container metrics, or accept duplicate series with different
`kive_job` labels. Log shipping via this agent replaces the OTLP → otel_collector
path for application stdout.

## Observe

- **Logs:** guided query on `kive.logs` (`Job`, `SourceIP`, `Body`, …)
- **Dashboards:** **Nodes** (table) and **Node detail** (Markdown charts, default 15m) match
  `coroot_node_agent` layout (CPU, memory, disk, containers, network). **Pipeline**
  is an extra dashboard for log-shipping health. `node_info` and `node_net_*` come
  from the agent `/metrics` endpoint; **`node_uptime_seconds`** is not emitted yet
  (uptime column in the Nodes table stays blank until a future agent release).

## Related jobs

- **`kive_clickhouse`** — dedicated log store (required)
- **`kive_prometheus`** — scrapes metrics and loads alerts/dashboards
