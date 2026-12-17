# Variable overrides

```text
job kive_prometheus {
  memory("4 gb");
  cpu("4800 mhz");
  # backup_repo_type("s3");
  # backup_max_count("7");
}
```

After edits: `kive build && kive deploy --jobs kive_prometheus`.

Redeploy Prometheus after editing any job’s `_prometheus/alerts` or `scrape` blocks so rule and scrape files regenerate.

## Keys

| Key | Default | Effect |
|-----|---------|--------|
| `memory` / `cpu` | — | GOMEMLIMIT and cgroup from `$M` |
| `backup` | off until repo | `backup("false")` disables timer |
| `backup_repo_type` | `none` | `none`, `nfs`, `s3`; `nfs`/`s3` also enable Prometheus `--web.enable-admin-api` for TSDB snapshots |
| `backup_nfs_path` | — | NFS snapshot path |
| `backup_s3_bucket` | — | S3 prefix for TSDB snapshots |
| `backup_max_count` | `7` | Retained snapshot runs |

S3 credentials from environment at build.

## Bucket-wide

`image_registry`, `metrics_acl_extra_ips`, host profile from `kive worker setup`.