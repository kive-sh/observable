# chaosbox

Lightweight Kive feature-test job. Exercises workers/peers, public HTTP,
Prometheus scrape, Observe dashboards, alerts/runbooks, and Docker log labels
(`kive.*` + local logging driver). Image: `ghcr.io/kive-sh/chaosbox:latest`
(override registry via bucket `image_registry`).

## Layout

```
job.conf.bt                 public HTTP port, worker selector
docker-compose.yml.tpl.bt   container + logging + kive.* labels
config.json.tpl.bt          listen + peer_workers
_prometheus/
  scrape.yaml.tpl           /metrics on *_port_http
  alerts/alerts.yaml.bt
  dashboards/               Health, Counter, Load (+ metrics.js lib)
  runbooks/
```

## Deploy

```bash
kive build
kive deploy --jobs chaosbox
# After scrape or alert changes, also redeploy prometheus so scrapes/rules regenerate:
kive deploy --jobs prometheus
```

Local container lifecycle on a worker:

```bash
make -C jobs/chaosbox start    # mkdir data/logs, chown 100:101, compose up
make -C jobs/chaosbox restart
make -C jobs/chaosbox stop
```

## Feature-test flows

| Feature | How to exercise |
|---------|-----------------|
| **Scrape** | Observe → Monitoring → Chaosbox → Health (`up` by instance) |
| **Counter** | `POST /count/incr` or `/ui` → Counter dashboard |
| **Load + alert** | `POST /load/cpu/start` (leave ≥30m) → warning `load running long` |
| **Target down** | stop container → critical `target down` after 5m |
| **Logs** | `docker logs` / coroot — container has `kive.bucket`/`kive.job`/`kive.allocation` |
| **Peers** | set job-worker optional `peer_workers`, hit `/_cat/nodes` |

```bash
PORT=$(kive cat kv get kive/bucket chaosbox_port_http)
curl -sS "http://127.0.0.1:${PORT}/"
curl -sS -X POST "http://127.0.0.1:${PORT}/count/incr"
curl -sS -X POST "http://127.0.0.1:${PORT}/load/cpu/start"
curl -sS "http://127.0.0.1:${PORT}/ui"
```

## Alerts

| Alert | Severity | Runbook |
|-------|----------|---------|
| target down | critical | `chaosbox_target_down` |
| load running long | warning | `chaosbox_load_running` |
