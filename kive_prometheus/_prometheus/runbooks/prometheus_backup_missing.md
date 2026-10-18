# Prometheus backup missing

## Alert

- `kive_prometheus backup missing` — this allocation owes a TSDB snapshot, the backup unit is idle, and the newest `./data/backups/snapshot-*` directory is gone or older than 30 hours
- `kive_prometheus backup metrics down` — Prometheus cannot scrape `[[job_name]]_port_backup`, so the missing-backup rule stays quiet

`backup("false")` writes `kive_backup_expected 0`. A fresh deploy has 30 hours before a backup that was never taken fires. A snapshot directory that was present and then disappeared fires after about 30 minutes. The in-memory shutdown snapshot under `./data/prometheus/snapshots` is not this backup.

## Diagnosis

```bash
systemctl status '*-kive_prometheus-backup.service' --no-pager
systemctl status '*-kive_prometheus-backup.timer' --no-pager
journalctl -u '*-kive_prometheus-backup.service' -n 80 --no-pager
cat ./logs/backup.prom
ls -ld ./data/backups/snapshot-*
```

## Remediation

1. Run `make backup` on the Prometheus worker. The script keeps the newest three copies.
2. If `./data/backups` is empty, the copies were deleted. Check disk space, then take a new snapshot.
3. If the metrics socket is down, `systemctl status '*-kive_prometheus-backup-metrics.socket'`. `make start` installs it again. The backup port is the only plain HTTP listener on this job; nft `kive_metrics_kive_prometheus` allows the scraper.
