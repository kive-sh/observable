# kive_clickhouse

Dedicated ClickHouse for **`kive_node_agent`** log storage. Receives HTTPS
inserts into `kive.logs` (Observe contract) from agents on every worker.

**Version:** 1.3.9 (ClickHouse `<image_registry>/clickhouse@sha256:{NEW_C}`, tag `26.8-golden2`; `auto_update` is off)

## Role in the stack

```
kive_node_agent (every worker)  --HTTPS INSERT-->  kive_clickhouse  --kive.logs-->
                                                         ^
Observe Logs / guided query -----------------------------|
Prometheus scrapes /metrics
```

Deploy **`kive_clickhouse` before `kive_node_agent`**. The agent job demands
this job and copies its ClickHouse password at build time. ClickHouse and
Prometheus do **not** demand ZooKeeper, Postgres, or HAProxy — the observe
stack can deploy on its own.

## Documentation

- [docs/hooks.md](docs/hooks.md)
- [docs/overrides.md](docs/overrides.md)

## Use as a template

```bash
kive job create kive_clickhouse --job-template=kive_clickhouse
```

The job folder must be `kive_clickhouse` (`name("kive_clickhouse")` in the manifest).

## Placement

| Setting | Value |
|---------|-------|
| Selector | `kive_clickhouse` (label **one** worker) |
| Memory | min `2048 mb`, max `8192 mb` |
| Recommended reservation | `2048 mb`, `1200 mhz` |
| Ports | `<job>_port_https`, `<job>_port_metrics`, `<job>_port_backup` |

The whole reservation is ClickHouse — no collector split. CPU uses shares
only (no CFS quota).

```text
job kive_clickhouse {
  cpu("1200 mhz");
  memory("2048 mb");    # available to ClickHouse (OS already excluded)
}
```

At `2048 mb`: cgroup limit 2048m, `max_server_memory_usage` ~1638m (80%),
alert at 85% of cgroup.

## Configuration

```toml
job kive_clickhouse {
  clickhouse_database("kive")
  clickhouse_ttl("")            # e.g. "168h"; agent applies at table creation
}
```

Passwords: `secrets/job/kive_clickhouse/clickhouse_password` (`default`, backups,
control DSN) and `clickhouse_agent_password` (`kive_agent`, node agents). Both
are generated once in the `secrets` block. `./clickhouse_password` is mode
`0600` for backup scripts; `users.xml` is mode `0640`.

TLS: kive-issued `./certs/server.crt`, `server.key`, `ca-trust.crt` (manifest
`certs { server }`). HTTPS requires a bucket-CA client certificate
(`verificationMode=strict`). Agents mount `ca-trust.crt` plus
`clickhouse_client.{crt,key}` and verify the server cert by IP SAN. The same
`server` leaf is reused for local backup, restore, reload, and liveness. A
deploy that changes only files under `certs/` runs
`make reload`, which waits for HTTPS `/ping`, runs `SYSTEM RELOAD CONFIG`
so ClickHouse re-opens the certificate, key, and CA, and retries for up to
30s. If HTTPS is still down, reload restarts the unit instead of failing
deploy. `make start` / `make restart` still restart the unit when anything
else changes.

## Key files

| File | Purpose |
|------|---------|
| `job.conf.bt` | Ports, certs, health check, secrets and list-backups hooks |
| `kube.yml.tpl.bt` | Kubernetes Pod spec: ClickHouse on host network as kive uid 1000 |
| `kube` block | Quadlet unit that plays `kube.yml` |
| `clickhouse-*.xml.tpl.bt` | HTTPS-only listeners, memory caps, kive_agent ACL |
| `scrape` block | `/metrics` on `_port_metrics` and the backup port |
| `_prometheus/alerts/alerts.yaml.bt` | Availability, capacity, missing backup |
| `secrets` block | Generate `clickhouse_password` and `clickhouse_agent_password` |
| `hook_list_backups` in `_hooks/hook.wasm` | List backup runs on the NFS path or under the S3 prefix |
| `hook_test_metrics_check` in `_hooks/hook.wasm` | GET server and backup `/metrics`. The server must include `ClickHouseAsyncMetrics_Uptime` (or the older `ClickHouseMetrics_Uptime`). The log line is `metrics ok` |

## Hooks

| Hook | When | Description |
|------|------|-------------|
| `hook_list_backups` | cli | List backup runs, newest first, on the NFS path or under the S3 prefix. Prints `backups: off` when `backup_repo_type` is `none` or unset |
| `hook_test_metrics_check` | cli | GET server and backup `/metrics` on every worker. The server must include `ClickHouseAsyncMetrics_Uptime` (or the older `ClickHouseMetrics_Uptime`). Backup stays one exposition sample. The log line is `metrics ok` |

```bash
kive hooks hook_list_backups kive_clickhouse
```

## Deploy

`deployment_priority(1)` ranks this job, Prometheus, and the node agent ahead
of kits that leave the field at the default `0`. The node agent demands this
job, so ClickHouse still deploys before the agent.

Workers start this job with systemd via a Quadlet `.kube` file (`make start`
installs `/etc/containers/systemd/<bucket_id>-kive_clickhouse.kube` and
restarts `<bucket_id>-kive_clickhouse.service`). Podman must already be
running on the worker.

```bash
kive build
kive deploy --jobs kive_clickhouse
kive health_check --jobs kive_clickhouse --wait --verbose
```

Kive readiness probes HTTP `/metrics`. Query and insert stay on HTTPS. An `https` health probe trusts the bucket CA.

Inside the ClickHouse container, run `connect` for an interactive `clickhouse-client` session on this node's HTTPS listener (`default` user, password from `users.xml`, client cert from `./certs`). Extra arguments are passed through to `clickhouse-client`.

```bash
PASS=$(kive cat kv get --reveal secrets/job/kive_clickhouse clickhouse_password | awk '/^value:/{print $2}')
CH_HTTPS=$(kive cat kv get kive/bucket kive_clickhouse_port_https | awk '/^value:/{print $2}')
CH_METRICS=$(kive cat kv get kive/bucket kive_clickhouse_port_metrics | awk '/^value:/{print $2}')
IP=<kive_clickhouse-worker-ip>
curl -s --cacert ./certs/ca-trust.crt --cert ./certs/server.crt --key ./certs/server.key \
  "https://default:${PASS}@${IP}:${CH_HTTPS}/ping"
curl -s "http://${IP}:${CH_METRICS}/metrics" | head
```

Redeploy Prometheus after changing `_prometheus/alerts` or scrape templates.

## Backups

Backups are off until `backup_repo_type` is `nfs` or `s3`. `none` and an empty value both mean off and write `kive_backup_expected 0`. `backup("false")` in the bucket job block skips the backup even when a repository is set. A copy on the job's own disk is not a backup, so there is no local mode.

A daily timer runs `BACKUP DATABASE kive`. Each run id is a UTC timestamp such as `20261101T044500Z`. Keep the newest `backup_max_count` runs (default 7).

NFS. `backup_nfs_path` is a host path where the operator mounts an NFS export, with `hard` mount options. ClickHouse writes the backup to `./data/clickhouse/backups/<run>`, the script copies it to `<path>/<run>.part`, renames it, and removes the local copy. The data disk needs room for one backup. A missing path fails the run instead of writing to local disk.

```text
job kive_clickhouse {
  backup_repo_type("nfs");
  backup_nfs_path("/mnt/backups/kive_clickhouse");
}
```

S3. ClickHouse writes straight to `<prefix>/<run>/` with `BACKUP ... TO S3(...)`, so nothing is staged on local disk. ClickHouse writes `.backup` last. A run without it is partial: it does not count as a backup and the next run deletes it. Set `BACKUP_S3_ACCESS_KEY` and `BACKUP_S3_SECRET_KEY` at build time. The keys must not contain `'` or `\`. An empty `backup_s3_endpoint` uses AWS virtual-host URLs. Any other endpoint is path-style: `<endpoint>/<bucket>/<prefix>/<run>/`. An empty `backup_s3_prefix` uses the job name.

```text
job kive_clickhouse {
  backup_repo_type("s3");
  backup_s3_bucket("kive-backups");
  backup_s3_region("us-east-1");
  backup_s3_endpoint("");
  backup_max_count("7");
}
```

`RESTORE_RUN=<run> make restore` restores that run into database `kive_restore` and leaves `kive` alone. `RESTORE_AS=<name>` picks another database name. Move the tables you need with `EXCHANGE TABLES` or `INSERT ... SELECT`.

A 15-minute timer writes `./logs/backup.prom`. Prometheus scrapes
`<job>_port_backup` and warns when the newest run is gone or older than
30 hours. `make backup` takes one now. `make stop` removes the timer, the
status timer, and the metrics socket.

## Security

| Control | Policy |
|---------|--------|
| Protocols | HTTPS query/insert on `0.0.0.0`; metrics on `0.0.0.0` (nft allow-list of kive workers) |
| User ACL | `default` on loopback plus bucket var `metrics_acl_extra_ips` (the kive server host; its auto `observe.conf` DSN logs in as `default`); `kive_agent` on kive worker IPs with grants on the logs database only |
| Credentials on disk | `clickhouse_password` `0600`; `users.xml` `0640`; backup scripts read the password file |
| Disabled ports | HTTP, TCP, MySQL, PostgreSQL, gRPC, interserver, keeper |
| TLS | TLS 1.2+ (`verificationMode=strict`; bucket-CA client cert required) |
| Access management | users.xml only (`CLICKHOUSE_SKIP_USER_SETUP=1`) |
| Container | `no-new-privileges`; `init`; systemd `Restart=always`; 60s stop grace |

## Related jobs

- **`kive_node_agent`** — tails container logs and inserts into this ClickHouse
- **`kive_prometheus`** — scrapes `_port_metrics` and loads alerts/runbooks

This job does **not** replace **`otel_collector`** (OTLP traces/logs). Buckets
may run both stacks if needed; they use different tables and pipelines.
