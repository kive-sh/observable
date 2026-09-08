# Coroot node agent down

## Alert

- `coroot_node_agent job down` — Prometheus cannot scrape `/metrics` from the
  node agent for more than 5 minutes.

This agent runs on every worker. Losing one target creates a host/container
telemetry blind spot for that node, but it should not affect Postgres,
ZooKeeper, Vault, Prometheus, or application traffic directly.

## Diagnosis

Identify the affected instance from the alert, then check the worker:

```bash
kive cat allocations --jobs coroot_node_agent
kive health_check --jobs coroot_node_agent --wait --verbose
```

On the affected host:

```bash
sudo docker ps --filter name=coroot_node_agent
sudo docker logs "$(sudo docker ps -q --filter name=coroot_node_agent)" --tail 100
sudo docker inspect "$(sudo docker ps -q --filter name=coroot_node_agent)" \
  --format 'state={{.State.Status}} oom={{.State.OOMKilled}} exit={{.State.ExitCode}} memory={{.HostConfig.Memory}} shares={{.HostConfig.CpuShares}} quota={{.HostConfig.CpuQuota}}'
```

Check that required host facilities are available:

```bash
test -d /sys/kernel/tracing && test -d /sys/kernel/debug && test -S /var/run/docker.sock
mount | grep -E 'debugfs|tracefs|cgroup'
```

## Common causes

- Docker daemon unavailable or restarting
- Missing `debugfs` / `tracefs` / cgroup mounts on the host
- `/var/run/docker.sock` not present
- Agent hit its memory limit or the host OOM killer reclaimed it
- Port conflict on `<job>_port_metrics`
- Host kernel too old for Coroot eBPF collection (requires Linux 5.1+)

## Remediation

1. Restart only the agent on the affected node:

   ```bash
   kive deploy --jobs coroot_node_agent
   ```

2. If Docker reports missing host paths, restore the host mount or daemon first.
3. If OOMKilled is true, inspect current memory usage. `$M` is RAM available
   to the agent (OS already excluded). The kit floor is **1024 mb**; 512 mb
   cannot run. Raise `[coroot_node_agent] memory` (up to 2024 mb) if the agent
   is consistently hitting its own cgroup limit; it is
   intentionally deprioritized with `oom_score_adj=500`. `GOMEMLIMIT` is 70%
   of `$M` so Go GC should run before the cgroup killer — the remaining 30%
   covers eBPF maps and the WAL, which are not Go heap. A kill while the Go
   heap is well under `GOMEMLIMIT` points at eBPF map growth or spool
   pressure, not at the heap.
4. If the metrics port is occupied, confirm the rendered
   `<job>_port_metrics` value and free the conflicting process.
5. Re-run health check and confirm the target is back in Prometheus.
