# Prometheus backup missing

## Alert

- `kive_prometheus backup missing` — this allocation owes a TSDB snapshot, the backup unit is idle, and the newest run on the NFS path or under the S3 prefix is gone or older than 30 hours
- `kive_prometheus backup metrics down` — Prometheus cannot scrape `[[job_name]]_port_backup`, so the missing-backup rule stays quiet

`backup_repo_type` `none` or unset, and `backup("false")`, write `kive_backup_expected 0`. A fresh deploy has 30 hours before a backup that was never taken fires. A run that was present and then disappeared fires after about 30 minutes. The in-memory shutdown snapshot under `./data/prometheus/chunk_snapshot.*` is not this backup.

## Diagnosis

```bash
systemctl status '*-kive_prometheus-backup.service' --no-pager
systemctl status '*-kive_prometheus-backup.timer' --no-pager
journalctl -u '*-kive_prometheus-backup.service' -n 80 --no-pager
cat ./logs/backup.prom
```

## Remediation

1. Run `make backup` on the Prometheus worker.
2. For `nfs`, confirm the export is mounted at `backup_nfs_path` and writable. `mount the NFS export first` in the journal means the path is missing. A leftover `<run>.part` directory is a copy that did not finish.
3. For `s3`, confirm `BACKUP_S3_ACCESS_KEY` and `BACKUP_S3_SECRET_KEY` were set at build time and `backup_s3_bucket` is reachable. A run without its `RUN` object is partial and does not count.
4. If the metrics socket is down, `systemctl status '*-kive_prometheus-backup-metrics.socket'`. `make start` installs it again. The backup port is the only plain HTTP listener on this job; nft `kive_metrics_kive_prometheus` allows the scraper.
