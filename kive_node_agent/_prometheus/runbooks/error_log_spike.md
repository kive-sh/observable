# Error Log Spike

## Alert

- `error log spike` — a kive job is logging at more than ~6 error lines per minute (sustained for 5 minutes) on a worker

The counter is `kive_log_errors_total{source_bucket, source_job}` on each `kive_node_agent` scrape. Severity comes from the agent's line classifier (`ERROR` / `FATAL`, panics, tracebacks, and similar).

## Impact

Elevated error logging usually means user-visible failures, failed background work, or repeated crash loops. The alert is a **catch-all** threshold; chatty jobs may need a tighter per-job rule (see below).

## Diagnosis

### Observe → Logs (recommended)

In the kive server UI, open **Observe → Logs** for the bucket:

1. Set the **errors** preset (filters `SeverityText = error`).
2. Filter **Job** to the `source_job` label from the alert.
3. Narrow **Allocation** or time range to the worker shown as `instance` in the alert.

Read the newest error lines for the failure pattern.

### Recent deploy or restart

Check whether the spike started after a deploy or container restart (**Alerts → History**, deploy history, or `docker ps` on the worker).

### Prometheus

```promql
sum by (source_job, instance) (rate(kive_log_errors_total{source_job="<job>"}[5m]))
```

## Remediation

1. Fix the application error shown in Logs (config, dependency, bug).
2. If the job is crash-looping, see the **container restarting** runbook.
3. If the threshold is too noisy for a healthy-but-chatty service, add a stricter alert on that job only, for example under `workspace/jobs/<job>/_prometheus/alerts/logs.yaml`:

```yaml
groups:
  - name: <job>_logs
    rules:
      - alert: <job> error logs
        expr: sum by (instance) (increase(kive_log_errors_total{source_job="<job>"}[5m])) > 50
        for: 5m
        labels:
          kive_job: <job>
          severity: warning
        annotations:
          summary: "[<job>] elevated errors on {{ $labels.instance }}"
          runbook: error_logs
```

Alert names must be unique across the bucket at `kive build` time.

## Escalation

Escalate with a Logs export (time range + job filter) and any deploy or run id if errors persist after a fix.