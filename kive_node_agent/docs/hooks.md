# Hooks

## Hooks

### `hook_plan_order` — `pre_deploy`, `cli`

Demands `clickhouse_job` (default `kive_clickhouse`) has workers in the catalog.

```bash
kive hooks hook_plan_order kive_node_agent
```

Deploy order: ClickHouse before node agent (`deployment_priority(1)` on both).

No password or replace hooks on this job.