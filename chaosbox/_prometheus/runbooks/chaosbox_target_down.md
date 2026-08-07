# Chaosbox target down

## Alert

- `chaosbox target down` — scrape (`up{kive_job=...}`) failing for 5 minutes

## Diagnosis

```bash
docker ps --filter name=chaosbox
docker logs "$(docker ps -q --filter name=chaosbox)" --tail 80
PORT=$(kive cat kv get kive/bucket chaosbox_port_http)
curl -sS "http://127.0.0.1:${PORT}/"
curl -sS "http://127.0.0.1:${PORT}/metrics" | head
```

Confirm the job is allocated on the expected worker and that `*_port_http` matches the listen port in `config.json`.

## Remediation

1. Restart the job: `make -C jobs/chaosbox restart`
2. Confirm `./data` and `./logs` exist and are writable by the container user (`100:101`)
3. Verify scrape config after deploy: redeploy prometheus so job scrapes regenerate
4. Check Observe → Monitoring → Chaosbox → Health for which instances are down
