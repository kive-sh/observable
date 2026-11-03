---
title: Performance
kind: list
timeBar: 15m
errorTitle: Could not load performance
---

```js
import {
  byHost,
  headSeriesExpr,
  scrapeDurationExpr,
  seriesPalette,
} from "./metrics.js";

const palette = seriesPalette();
const head = await prom.series(byHost(headSeriesExpr(job)), { label: "host", topN: 8, includeZero: true });
const scrape = await prom.series(scrapeDurationExpr(job), { label: "instance", topN: 8, includeZero: true });
```

<p class="obs-live-summary"><span class="live-dot" aria-hidden="true"></span>TSDB head series and scrape duration · live</p>

${twoCol(
  card("TSDB head series", resize((width) => linePlot(head, { width, label: "series", color: { range: palette } }))),
  card("Scrape duration", resize((width) => linePlot(scrape, { width, label: "s", color: { range: palette } })))
)}
