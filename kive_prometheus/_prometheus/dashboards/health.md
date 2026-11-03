---
title: Health
kind: list
timeBar: 15m
errorTitle: Could not load health
---

```js
import {
  backupAgeExpr,
  backupPresentExpr,
  backupRunningExpr,
  backupUpExpr,
  byHost,
  reloadOkExpr,
  selfUpExpr,
  seriesPalette,
} from "./metrics.js";

const palette = seriesPalette();
const up = await prom.series(byHost(selfUpExpr(job)), { label: "host", topN: 8, includeZero: true });
const reloadOk = await prom.series(byHost(reloadOkExpr(job)), { label: "host", topN: 8, includeZero: true });
const backupUp = await prom.series(byHost(backupUpExpr(job)), { label: "host", topN: 8, includeZero: true });
const backupPresent = await prom.series(byHost(backupPresentExpr(job)), { label: "host", topN: 8, includeZero: true });
const backupRunning = await prom.series(byHost(backupRunningExpr(job)), { label: "host", topN: 8, includeZero: true });
const backupAge = await prom.series(byHost(backupAgeExpr(job)), { label: "host", topN: 8, includeZero: true });
```

<p class="obs-live-summary"><span class="live-dot" aria-hidden="true"></span>Self-scrape, config reload, and backup · live</p>

## Availability

${twoCol(
  card("Self-scrape up", resize((width) => linePlot(up, { width, label: "up", color: { range: palette } }))),
  card("Config reload successful", resize((width) => linePlot(reloadOk, { width, label: "ok", color: { range: palette } })))
)}

## Backups

${twoCol(
  card("Backup scrape up", resize((width) => linePlot(backupUp, { width, label: "up", color: { range: palette } }))),
  card("Last success age", resize((width) => linePlot(backupAge, { width, label: "hours", color: { range: palette } })))
)}

${twoCol(
  card("Backup present", resize((width) => linePlot(backupPresent, { width, label: "present", color: { range: palette } }))),
  card("Backup running", resize((width) => linePlot(backupRunning, { width, label: "running", color: { range: palette } })))
)}
