---
title: Pipeline charts
kind: list
timeBar: 15m
errorTitle: Could not load pipeline charts
---

```js
import {
  byHost,
  pipelineBatchRateExpr,
  pipelineClickhouseUpExpr,
  pipelineDockerUpExpr,
  pipelineLogLineExpr,
  pipelineQueueBlockedExpr,
  pipelineQueueLengthExpr,
  pipelineStalledExpr,
  pipelineWalBytesExpr,
  pipelineWalCapacityExpr,
  pipelineWalFullExpr,
} from "./metrics.js";

const palette = ["#4F46E5", "#F59E0B", "#E11D48", "#059669", "#7C3AED", "#0EA5E9"];
const walFull = await prom.series(byHost(pipelineWalFullExpr(job)), { label: "host", topN: 8, includeZero: true });
const walBytes = await prom.series(byHost(pipelineWalBytesExpr(job)), { label: "host", topN: 8, includeZero: true });
const walCap = await prom.series(byHost(pipelineWalCapacityExpr(job)), { label: "host", topN: 8, includeZero: true });
const blocked = await prom.series(byHost(pipelineQueueBlockedExpr(job)), { label: "host", topN: 8, includeZero: true });
const queue = await prom.series(byHost(pipelineQueueLengthExpr(job)), { label: "host", topN: 8, includeZero: true });
const stalled = await prom.series(byHost(pipelineStalledExpr(job)), { label: "host", topN: 8, includeZero: true });
const lines = await prom.series(pipelineLogLineExpr(job), { label: "kind", includeZero: true });
const batches = await prom.series(byHost(pipelineBatchRateExpr(job)), { label: "host", topN: 8, includeZero: true });
const docker = await prom.series(byHost(pipelineDockerUpExpr(job)), { label: "host", topN: 8, includeZero: true });
const clickhouse = await prom.series(byHost(pipelineClickhouseUpExpr(job)), { label: "host", topN: 8, includeZero: true });
```

<p class="obs-live-summary"><span class="live-dot" aria-hidden="true"></span>WAL, write queue, log lines, and dependencies · live</p>

${link("pipeline", "Pipeline")}

## WAL

${twoCol(
  card("WAL full", resize((width) => linePlot(walFull, { width, label: "full", color: { range: palette } }))),
  card("WAL bytes", resize((width) => linePlot(walBytes, { width, label: "bytes", color: { range: palette } })))
)}

${card("WAL capacity", resize((width) => linePlot(walCap, { width, label: "bytes", color: { range: palette } })))}

## Write path

${twoCol(
  card("Write queue blocked", resize((width) => linePlot(blocked, { width, label: "blocked", color: { range: palette } }))),
  card("Write queue length", resize((width) => linePlot(queue, { width, label: "queued", color: { range: palette } })))
)}

${twoCol(
  card("Write stalled", resize((width) => linePlot(stalled, { width, label: "s", color: { range: palette } }))),
  card("Write batches /s", resize((width) => linePlot(batches, { width, label: "/s", color: { range: palette } })))
)}

## Logs and dependencies

${card("Log lines /s", resize((width) => linePlot(lines, { width, label: "/s", color: { domain: ["read", "written", "dropped"], range: palette } })))}

${twoCol(
  card("Docker up", resize((width) => linePlot(docker, { width, label: "up", color: { range: palette } }))),
  card("ClickHouse up", resize((width) => linePlot(clickhouse, { width, label: "up", color: { range: palette } })))
)}
