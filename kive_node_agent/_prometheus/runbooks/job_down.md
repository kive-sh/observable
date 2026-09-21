# Kive node agent down

## Alert

- `kive_node_agent job down` — Prometheus cannot scrape `/metrics` or `/healthz`
  from the agent for more than 5 minutes.

This agent runs on every worker. Losing one target creates a log-shipping and
host/container telemetry blind spot for that node.

## Diagnosis

```bash
kive cat allocations --jobs kive_node_agent
kive health_check --jobs kive_node_agent --wait --verbose
```

On the affected host:

```bash
sudo docker ps --filter name=kive_node_agent
sudo docker logs "$(sudo docker ps -q --filter name=kive_node_agent)" --tail 100
sudo docker inspect "$(sudo docker ps -q --filter name=kive_node_agent)" \
  --format 'state={{.State.Status}} oom={{.State.OOMKilled}} exit={{.State.ExitCode}} memory={{.HostConfig.Memory}} shares={{.HostConfig.CpuShares}}'
test -S /var/run/docker.sock
ls -la ./certs/ca-trust.crt ./clickhouse_password ./data
```

## Common causes

- Docker daemon unavailable or restarting
- `/var/run/docker.sock` not mounted
- Missing `./certs/ca-trust.crt` or `./clickhouse_password` after deploy
- ClickHouse unreachable (check `kive_node_agent_clickhouse_up` and
  `clickhouse_unreachable` alert)
- Agent hit its memory limit or host OOM killer
- Port conflict on `<job>_port_metrics`

## Remediation

1. Restart the agent: `kive deploy --jobs kive_node_agent`
2. If ClickHouse is down, fix `kive_clickhouse` first.
3. If OOMKilled, the job is capped at 256 mb — reduce tail count, lower log volume, or free host memory before redeploying.
4. Confirm `/healthz` returns 200 and Prometheus target is up.
