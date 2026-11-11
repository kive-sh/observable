# ClickHouse backup missing

## Alert

- `kive_clickhouse backup missing` — this allocation owes a backup, the backup unit is idle, and the newest run on the NFS path or under the S3 prefix is gone or older than 30 hours
- `kive_clickhouse backup metrics down` — Prometheus cannot scrape `[[job_name]]_port_backup`, so the missing-backup rule stays quiet

`backup_repo_type` `none` or unset, and `backup("false")`, write `kive_backup_expected 0`. A fresh deploy has 30 hours before a backup that was never taken fires. A run that was present and then disappeared fires after about 30 minutes.

## Diagnosis

```bash
systemctl status '*-kive_clickhouse-backup.service' --no-pager
systemctl status '*-kive_clickhouse-backup.timer' --no-pager
journalctl -u '*-kive_clickhouse-backup.service' -n 80 --no-pager
cat ./logs/backup.prom
kive hooks hook_list_backups kive_clickhouse
```

`backups: off` means `backup_repo_type` is `none` or unset, or `backup` is false.

## Remediation

1. Run `make backup` on the ClickHouse worker.
2. For `nfs`, confirm the export is mounted at `backup_nfs_path` and writable. `mount the NFS export first` in the journal means the path is missing. The run stages under `./data/clickhouse/backups` first, so a full data disk also fails it. A leftover `<run>.part` directory is a copy that did not finish.
3. For `s3`, confirm `BACKUP_S3_ACCESS_KEY` and `BACKUP_S3_SECRET_KEY` were set at build time and `backup_s3_bucket` is reachable from the worker. The ClickHouse error in the journal names the failing request.
4. If the metrics socket is down, `systemctl status '*-kive_clickhouse-backup-metrics.socket'`. `make start` installs it again.
