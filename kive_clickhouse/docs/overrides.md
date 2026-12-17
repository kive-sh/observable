# Variable overrides

```text
job kive_clickhouse {
  memory("2 gb");
  cpu("2400 mhz");
  clickhouse_database("kive");
  clickhouse_ttl("");
  # backup_repo_type("s3");
  # backup_s3_bucket("…");
}
```

After edits: `kive build && kive deploy --jobs kive_clickhouse`.

## Keys

| Key | Default | Constraint | Effect |
|-----|---------|------------|--------|
| `memory` / `cpu` | — | manifest bounds | Cgroup and `max_server_memory_usage` |
| `clickhouse_database` | `kive` | — | Database for `kive.logs` |
| `clickhouse_ttl` | `""` | duration e.g. `168h`, `30d` | Agent applies at table **creation** only |
| `backup` | off until repo | — | `backup("false")` skips timer even with repo |
| `backup_repo_type` | `none` | `none`, `nfs`, `s3` | TSDB-style backup destination |
| `backup_nfs_path` | — | path when nfs | NFS backup path |
| `backup_s3_bucket` | — | when s3 | S3 bucket |
| `backup_max_count` | from manifest | min 1 | Retained runs |

S3: env keys at `kive build` per `job.conf.bt` secrets block.

## Bucket-wide

`image_registry`, `metrics_acl_extra_ips`.