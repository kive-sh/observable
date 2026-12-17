# kive_node_agent

Per-worker agent that tails allowlisted Docker containers, inserts logs into
ClickHouse (`kive.logs`), records which process is in which container and which
process connects to which process (`kive.processes`, `kive.connections`), and
exposes Coroot-compatible host/container metrics on `/metrics`. It demands
ClickHouse only — not ZooKeeper, Postgres, or HAProxy.

**Version:** 1.1.6

Image: `<image_registry>/kive_node_agent@sha256:81d9d7772687b8470718ae3a97fc361e3dc0e6d3ca440bd33c0435753f49b07c`
(digest pin in `kube.yml`; `auto_update` is off). Set `image_registry` in
`workspace/bucket.conf` (defaults to `ghcr.io/kive-sh`).

```bash
podman pull ghcr.io/kive-sh/kive_node_agent@sha256:81d9d7772687b8470718ae3a97fc361e3dc0e6d3ca440bd33c0435753f49b07c
```

## Role in the stack

```
Podman containers --API--> kive_node_agent --HTTPS--> kive_clickhouse (kive.logs)
        |                         |
        +--- cgroup/procfs --------+---- Prometheus (/metrics, /healthz)
```

Deploy **`kive_clickhouse` first**, then this job. The agent copies the
`clickhouse_agent_password` from the upstream ClickHouse job at build time.

## Use as a template

```bash
kive job create kive_clickhouse --job-template=kive_clickhouse
kive job create kive_node_agent --job-template=kive_node_agent
```

Each job folder must match its manifest `name(...)` (`kive_clickhouse`, `kive_node_agent`).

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
systemd, Podman with the API socket running, `hostNetwork`, `hostPID`, a
read-only cgroup bind mount (`/sys/fs/cgroup` → `/host/sys/fs/cgroup`), and
SELinux `spc_t` on the container. The socket is mounted at
`/var/run/docker.sock` inside the container so the agent’s Docker API client
reaches Podman. Host and container metrics need the host PID namespace (or a
read-only `/proc` bind mount with `--proc-root`) so `/proc/<pid>/cgroup`
resolves to paths under the cgroup bind mount.

### Rootful workers (`ssh.use_sudo(true)`)

System Podman at `/run/podman/podman.sock`. Quadlet installs
`/etc/containers/systemd/<bucket_id>-kive_node_agent.kube` and restarts
`<bucket_id>-kive_node_agent.service`. The container runs as uid 0 (for
taskstats CPU/block delay) but is not privileged. A read-only
`/sys/kernel/btf` mount enables the CO-RE process and connection map. The
kernel needs BTF and fentry (5.8+). Capabilities add `BPF`, `PERFMON`,
`NET_ADMIN`, and `SYS_RESOURCE` on top of `cap_drop: ALL` because
`container_runtime_t` cannot call `bpf()`. If the program cannot load, or the
cgroup limit is under 192 MB, the agent logs that, sets `topology_up` to 0,
and keeps shipping logs.

### Rootless workers (`ssh.use_sudo(false)`)

User Podman at `/run/user/1000/podman/podman.sock` (`systemctl --user start
podman.socket`). Quadlet installs under `~/.config/containers/systemd` and
runs as uid 1000 with `UserNS=keep-id` (linger required). No extra
capabilities; `TOPOLOGY=false` disables eBPF collection. BTF is not mounted.

**Unavailable on rootless:** `kive.processes` / `kive.connections` data
(`topology_up` 0), `container_resources_*_delay_seconds_total` (taskstats),
and often `container_resources_disk_{size,used}_bytes` (needs
`/proc/<pid>/root` across user namespaces).

**Still available:** log shipping, host `node_resources_*` and `node_net_*`,
and cgroup-backed `container_resources_*` for this bucket’s containers.

A row with `PID` 0 in `kive.processes` means that worker had no allowlisted
processes at that sample (rootful only when topology is on).

## Resource policy

The observer must degrade before the workload it watches:

| Control | Value | Why |
|---------|-------|-----|
| CPU | `cpu_shares` from reservation | No CFS quota — lower weight than data services |
| Memory | hard `mem_limit`; `GOMEMLIMIT` 80% | `$M` is RAM available to the agent |
| OOM priority | `oom_score_adj=500` | Reclaim the observer before Postgres/ZooKeeper |
| WAL spool | `max(128, min(512, $M×2))` MB | Bounds disk during ClickHouse outages |
| Container scope | `--container-allowlist=^/docker/<bucket_id>-` | Only this bucket's containers |
| Security (rootful) | `read_only`, `cap_drop: ALL`, add `BPF` `PERFMON` `NET_ADMIN` `SYS_RESOURCE`, SELinux `spc_t` | Load CO-RE eBPF; not privileged |
| Security (rootless) | `read_only`, `cap_drop: ALL`, run as uid 1000, SELinux `spc_t` | No eBPF; logs + cgroup metrics |
| BTF | host `/sys/kernel/btf` mounted read-only (rootful only) | CO-RE relocates against `vmlinux` |
| Topology | off on rootless; `--topology=false` or env `TOPOLOGY=false` | Tables are created either way; collection also off below 192 MB on rootful; logs continue if BPF fails |

```text
job kive_node_agent {
  cpu("600 mhz");
  memory("256 mb");
  clickhouse_job("kive_clickhouse");
}
```

## Documentation

- [docs/hooks.md](docs/hooks.md)
- [docs/overrides.md](docs/overrides.md)

## ClickHouse wiring

| Setting | Source |
|---------|--------|
| `--clickhouse-addr` | First worker of `clickhouse_job` + `_port_https` |
| `--clickhouse-database` | `clickhouse_database` on `clickhouse_job` (default `kive`) |
| `--clickhouse-ttl` | `clickhouse_ttl` on `clickhouse_job` (optional) |
| Password file | Copied from `secrets/job/<clickhouse_job>` by the `secrets` block |
| TLS CA | `./certs/ca-trust.crt` (bucket trust bundle) |
| TLS client | `./certs/clickhouse_client.{crt,key}` (`certs { clickhouse_client }`) |

`hook_plan_order` uses `job_setting("clickhouse_job", "kive_clickhouse")`. That demand lets templates read `kive/job/<clickhouse_job>`, `vars/job/<clickhouse_job>`, and `vars/bucket/job/<clickhouse_job>`. The `secrets` block copies `clickhouse_agent_password` from that job, defaulting to `kive_clickhouse`.

Hooks:

| Hook | When | Description |
|------|------|-------------|
| `hook_plan_order` | pre_deploy, cli | Fail if ClickHouse job has no workers |
| `hook_test_metrics_check` | cli | GET `/metrics` on every worker. The agent must report `kive_node_agent_docker_up 1` and `kive_node_agent_clickhouse_up 1`. The log line is `metrics ok` |

```bash
kive hooks hook_plan_order kive_node_agent
```

## Key files

| File | Purpose |
|------|---------|
| `job.conf.bt` | Ports, health check, upstream demands |
| `kube.yml.tpl.bt` | Kubernetes Pod spec (`podman kube play`) |
| `kube` block | Quadlet unit that plays `kube.yml` |
| `clickhouse_agent_password` | Mode `0600` password file from the copied secret (not env) |
| `scrape` block | `/metrics` scrape |
| `_prometheus/alerts/alerts.yaml.bt` | Pipeline + host/container alerts |
| `_prometheus/dashboards/*.md` | Node detail and pipeline chart pages |
| `_prometheus/dashboards/*.js` | Nodes table, pipeline stats, and PromQL lib |

Redeploy Prometheus after changing `_prometheus/alerts` or scrape templates.

## Deploy

`deployment_priority(1)` ranks this job, ClickHouse, and Prometheus ahead of
kits that leave the field at the default `0`. This job demands ClickHouse, so
ClickHouse still deploys first.

Workers start this job with systemd via a Quadlet `.kube` file (`make start`
installs the unit and restarts it). Rootful: `/etc/containers/systemd` and
`/run/podman/podman.sock`. Rootless: `~/.config/containers/systemd` and
`/run/user/1000/podman/podman.sock`.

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
`bond*`, `br*`, …). After changing the agent image digest in `kube.yml`, rebuild and redeploy.
`auto_update` is off. The Podman socket is mounted read-only; the API is not —
a compromised agent is equivalent to host runtime access.

Query recent logs in ClickHouse:

```bash
PASS=$(kive cat kv get --reveal secrets/job/kive_clickhouse clickhouse_password | awk '/^value:/{print $2}')
CH_HTTPS=$(kive cat kv get kive/bucket kive_clickhouse_port_https | awk '/^value:/{print $2}')
CH_IP=$(kive cat kv get kive/job/kive_clickhouse workers | awk -F, '{print $1}')
curl -s --cacert ./certs/ca-trust.crt --cert ./certs/clickhouse_client.crt --key ./certs/clickhouse_client.key \
  "https://default:${PASS}@${CH_IP}:${CH_HTTPS}/" \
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
  `coroot_node_agent` layout (CPU, memory, disk, containers, network), plus container
  disk, restarts, OOM kills, and CPU throttle. **Pipeline** is the instant log-shipping
  view. **Pipeline charts** is the time series for WAL, the write queue, log lines, and
  Docker/ClickHouse. `node_info` and `node_net_*` come
  from the agent `/metrics` endpoint; **`node_uptime_seconds`** is not emitted yet
  (uptime column in the Nodes table stays blank until a future agent release).

## Related jobs

- **`kive_clickhouse`** — dedicated log store (required)
- **`kive_prometheus`** — scrapes metrics and loads alerts/dashboards
