---
title: Debugging
kind: list
timeBar: 15m
errorTitle: Could not load debugging
---

```js
import {
  byHost,
  compactionFailExpr,
  ruleFailExpr,
  seriesPalette,
  tsdbReloadFailExpr,
  walCorruptExpr,
} from "./metrics.js";

const palette = seriesPalette();
const reloads = await prom.series(byHost(tsdbReloadFailExpr(job)), { label: "host", topN: 8, includeZero: true });
const rules = await prom.series(byHost(ruleFailExpr(job)), { label: "host", topN: 8, includeZero: true });
const wal = await prom.series(byHost(walCorruptExpr(job)), { label: "host", topN: 8, includeZero: true });
const compactions = await prom.series(byHost(compactionFailExpr(job)), { label: "host", topN: 8, includeZero: true });
```

<p class="obs-live-summary"><span class="live-dot" aria-hidden="true"></span>TSDB reloads, rule evaluation, WAL, and compaction failures · live</p>

${twoCol(
  card("TSDB reload failures (15m)", resize((width) => linePlot(reloads, { width, label: "failures", color: { range: palette } }))),
  card("Rule evaluation failures (15m)", resize((width) => linePlot(rules, { width, label: "failures", color: { range: palette } })))
)}

${twoCol(
  card("WAL corruptions (15m)", resize((width) => linePlot(wal, { width, label: "corruptions", color: { range: palette } }))),
  card("Compaction failures (15m)", resize((width) => linePlot(compactions, { width, label: "failures", color: { range: palette } })))
)}
