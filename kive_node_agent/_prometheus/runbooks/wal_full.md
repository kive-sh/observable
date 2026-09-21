# WAL full

## Alert

- `kive_node_agent wal full` — `kive_node_agent_wal_full == 1` for 2m

The on-disk WAL has reached `--wal-max-mb`. Further ClickHouse outages cannot
spool additional batches; tails block on the in-memory write queue and Docker's
own log retention becomes the backstop.

## Diagnosis

```bash
curl -s "http://127.0.0.1:$(kive cat kv get kive/bucket kive_node_agent_port_metrics | awk '/^value:/{print $2}')/metrics" \
  | grep -E 'kive_node_agent_wal_|write_queue|clickhouse_up|write_errors'
```

Check ClickHouse health and agent logs:

```bash
kive health_check --jobs kive_clickhouse --wait --verbose
sudo docker logs "$(sudo docker ps -q --filter name=kive_node_agent)" --tail 100
du -sh ./data/wal
```

## Common causes

- Sustained ClickHouse outage or insert failures
- WAL cap too small for outage duration (`--wal-max-mb` scales with reservation)
- ClickHouse readonly / disk full preventing acks

## Remediation

1. Restore ClickHouse inserts — fix `kive_clickhouse` and verify `/ping`.
2. After ClickHouse accepts writes, the agent replays WAL automatically; watch
   `kive_node_agent_wal_records` and `wal_bytes` decrease.
3. The job reservation is fixed at 256 mb (`--wal-max-mb` scales from that). Restore ClickHouse promptly; do not expect a larger spool without changing the job template.
4. Do not delete `./data/wal` while the agent is running unless instructed —
   unacked batches may be lost.
