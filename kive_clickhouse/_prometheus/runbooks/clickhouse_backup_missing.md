# ClickHouse backup missing

## Alert

- `kive_clickhouse backup missing` — this allocation owes a backup, the backup unit is idle, and the newest `kive-*` directory under `./data/clickhouse/backups` is gone or older than 30 hours
- `kive_clickhouse backup metrics down` — Prometheus cannot scrape `[[job_name]]_port_backup`, so the missing-backup rule stays quiet

`backup("false")` writes `kive_backup_expected 0`. A fresh deploy has 30 hours before a backup that was never taken fires. A directory that was present and then disappeared fires after about 30 minutes.

## Diagnosis

```bash
systemctl status '*-kive_clickhouse-backup.service' --no-pager
systemctl status '*-kive_clickhouse-backup.timer' --no-pager
journalctl -u '*-kive_clickhouse-backup.service' -n 80 --no-pager
cat ./logs/backup.prom
ls -ld ./data/clickhouse/backups/kive-*
```

## Remediation

1. Run `make backup` on the ClickHouse worker.
2. If the directory is empty, the last backup was deleted. Check disk space, then take a new backup.
3. If the metrics socket is down, `systemctl status '*-kive_clickhouse-backup-metrics.socket'`. `make start` installs it again.
