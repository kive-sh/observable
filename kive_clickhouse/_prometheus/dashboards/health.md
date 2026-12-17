---
title: Health
kind: list
timeBar: 15m
errorTitle: Could not load health
---

```js
import {
  byHost,
  diskFreePctExpr,
  jobSel,
  memoryPctExpr,
  partsExpr,
  queryErrorRateExpr,
  readonlyExpr,
  seriesPalette,
  stripPort,
  upExpr,
  backupAgeExpr,
  backupPresentExpr,
  backupRunningExpr,
  backupUpExpr,
} from "./metrics.js";

const j = jobSel(job);
const palette = seriesPalette();
const up = await prom.series(byHost(upExpr(job)), { label: "host", topN: 8, includeZero: true });
const disk = await prom.series(byHost(diskFreePctExpr(job)), { label: "host", topN: 8, includeZero: true });
const mem = await prom.series(byHost(memoryPctExpr(job)), { label: "host", topN: 8, includeZero: true });
const parts = await prom.series(byHost(partsExpr(job)), { label: "host", topN: 8, includeZero: true });
const errors = await prom.series(byHost(queryErrorRateExpr(job)), { label: "host", topN: 8, includeZero: true });
const readonly = await prom.series(byHost(readonlyExpr(job)), { label: "host", topN: 8, includeZero: true });
const backupUp = await prom.series(byHost(backupUpExpr(job)), { label: "host", topN: 8, includeZero: true });
const backupPresent = await prom.series(byHost(backupPresentExpr(job)), { label: "host", topN: 8, includeZero: true });
const backupRunning = await prom.series(byHost(backupRunningExpr(job)), { label: "host", topN: 8, includeZero: true });
const backupAge = await prom.series(byHost(backupAgeExpr(job)), { label: "host", topN: 8, includeZero: true });

const [upN, totalN, diskNow, memNow, partsNow, upRows] = await Promise.all([
  prom.instant(`count(up{${j}} == 1)`),
  prom.instant(`count(up{${j}})`),
  prom.fetchInstant(diskFreePctExpr(job)),
  prom.fetchInstant(memoryPctExpr(job)),
  prom.fetchInstant(partsExpr(job)),
  prom.fetchInstant(upExpr(job)),
]);

function maxInstant(rows) {
  let value = null;
  (rows || []).forEach((row) => {
    const n = parseFloat(row.value[1]);
    if (isFinite(n) && (value == null || n > value)) value = n;
  });
  return value;
}

function minInstant(rows) {
  let value = null;
  (rows || []).forEach((row) => {
    const n = parseFloat(row.value[1]);
    if (isFinite(n) && (value == null || n < value)) value = n;
  });
  return value;
}

const upCount = Math.round(upN || 0);
const totalCount = Math.round(totalN || 0);
const upLabel = `${upCount}/${totalCount}`;
const diskN = minInstant(diskNow);
const memN = maxInstant(memNow);
const partsN = maxInstant(partsNow);
const diskLabel = diskN == null ? "—" : `${diskN.toFixed(1)}%`;
const memLabel = memN == null ? "—" : `${memN.toFixed(1)}%`;
const partsLabel = partsN == null ? "—" : String(Math.round(partsN));
const summary = `${upCount} of ${totalCount} ClickHouse targets up · live`;
const nodes = (upRows || []).map((row) => ({
  id: row.metric?.instance || "",
  label: stripPort(row.metric?.instance),
}));
```

<p class="obs-live-summary"><span class="live-dot" aria-hidden="true"></span>${summary}</p>

Targets up: ${upLabel}. Disk free ${diskLabel}, memory ${memLabel}, max parts ${partsLabel}.

${columns(4,
  stat("Targets up", upLabel),
  stat("Disk free", diskLabel),
  stat("Memory", memLabel),
  stat("Max parts", partsLabel)
)}

## Availability

${card("Target up", resize((width) => linePlot(up, { width, label: "up", color: { range: palette } })))}

## Capacity

${twoCol(
  card("Disk free", resize((width) => linePlot(disk, { width, label: "%", percent: true, color: { range: palette } }))),
  card("Memory vs cgroup", resize((width) => linePlot(mem, { width, label: "%", percent: true, color: { range: palette } })))
)}

${twoCol(
  card("Max parts per partition", resize((width) => linePlot(parts, { width, label: "parts", color: { range: palette } }))),
  card("Failed query rate", resize((width) => linePlot(errors, { width, label: "/s", color: { range: palette } })))
)}

${card("Readonly replica", resize((width) => linePlot(readonly, { width, label: "readonly", color: { range: palette } })))}

## Backups

${twoCol(
  card("Backup scrape up", resize((width) => linePlot(backupUp, { width, label: "up", color: { range: palette } }))),
  card("Last success age", resize((width) => linePlot(backupAge, { width, label: "hours", color: { range: palette } })))
)}

${twoCol(
  card("Backup present", resize((width) => linePlot(backupPresent, { width, label: "present", color: { range: palette } }))),
  card("Backup running", resize((width) => linePlot(backupRunning, { width, label: "running", color: { range: palette } })))
)}
