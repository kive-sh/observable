# Hooks

## Hooks

### `hook_rotate_password` — `cli`

Sets `rotate_password=requested` for the next deploy. Equivalent to `kive secrets rotate` for the admin user.

```bash
kive hooks hook_rotate_password kive_prometheus
kive deploy --jobs kive_prometheus
```

Do not pass the new password on the command line.

### Deploy behavior

On deploy, `web.config.yml` is refreshed with a new bcrypt hash only for the **staged** password. Scrapers and Grafana basic-auth clients must update after rotation.

Backups are configured in [overrides.md](overrides.md); list-backups is not implemented as a hook on this job.