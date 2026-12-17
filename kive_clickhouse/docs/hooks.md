# Hooks

WASM hooks on the CLI host. No password-rotation hook on this job; rotation is coordinated from jobs that use the shared password (see Observe deploy order).

## Hooks

### `hook_list_backups` — `cli`

Lists backup runs (newest first) on NFS or S3 prefix. Prints `backups: off` when `backup_repo_type` is unset or `none`.

```bash
kive hooks hook_list_backups kive_clickhouse
```

## Secret rotation (standalone)

`clickhouse_password` and `clickhouse_agent_password` are generated once in the manifest `secrets` block. When Postgres-style rotation is used from the stack, a staged password requires:

1. Delete the agent job’s copy of the secret so the `secrets` block recopies from ClickHouse.
2. `kive deploy --jobs kive_clickhouse` (restart ClickHouse).
3. Redeploy every `kive_node_agent` job.

This job does not define a rotate-password hook.