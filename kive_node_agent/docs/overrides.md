# Variable overrides

```text
job kive_node_agent {
  memory("256 mb");
  cpu("600 mhz");
  clickhouse_job("kive_clickhouse");
}
```

After edits: `kive build && kive deploy --jobs kive_node_agent`.

## Keys

| Key | Default | Effect |
|-----|---------|--------|
| `memory` / `cpu` | — | Agent cgroup (lightweight per worker) |
| `clickhouse_job` | `kive_clickhouse` | Upstream HTTPS, database, TTL, password copy |

`clickhouse_database` and `clickhouse_ttl` are read from the **ClickHouse** job vars, not set here.

## Wiring (from templates)

| Agent flag | Source |
|------------|--------|
| `--clickhouse-addr` | First worker of `clickhouse_job` + `_port_https` |
| `--clickhouse-database` | `clickhouse_database` on ClickHouse job |
| `--clickhouse-ttl` | `clickhouse_ttl` on ClickHouse job |
| Password | `secrets` block `copy_setting` from ClickHouse job |

## Bucket-wide

`image_registry`, `metrics_acl_extra_ips`.