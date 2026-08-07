// Copyright 2025 Kiruba Sankar Swaminathan. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

/**
 * Prometheus health — self-scrape, config reload, TSDB pressure, scrape duration.
 */

import {
  PROM_JOB,
  byHost,
  formatSeconds,
  formatSecondsAxis,
  jobSel,
  reloadExpr,
  rulesFailuresExpr,
  scrapeExpr,
  seriesExpr,
  seriesPalette,
  tsdbReloadFailuresExpr,
  upExpr,
} from "./metrics.js";

export const meta = { title: "Health", kind: "list" };

function first(rows) {
  if (!rows?.length) return null;
  const n = parseFloat(rows[0].value[1]);
  return isFinite(n) ? n : null;
}

function maxValue(rows) {
  let value = null;
  (rows || []).forEach((row) => {
    const n = parseFloat(row.value[1]);
    if (isFinite(n) && (value == null || n > value)) value = n;
  });
  return value;
}

export default async function render(ctx) {
  const { job = PROM_JOB, prom, kit, href } = ctx;
  const { buildDashboard, formatCount, esc } = kit;
  const j = jobSel(job);
  const palette = () => seriesPalette();

  if (
    !(await ctx.requirePrometheus({
      retry: () => render(ctx),
      errorTitle: "Could not load health",
    }))
  ) {
    return;
  }

  await buildDashboard(ctx, {
    page: {
      title: "Health",
      lead: `Self-scrape, config reload, TSDB pressure, and scrape duration (<span class="mono">${esc(job)}</span>).`,
      crumbs: [{ label: "Monitoring", href: href.monitoring }, { label: "Health" }],
    },
    summary: { id: "healthSummary", loading: "Loading health…" },
    stats: [
      { id: "statUp", label: "Up" },
      { id: "statReload", label: "Config reload OK" },
      { id: "statSeries", label: "Head series" },
      { id: "statScrape", label: "Max scrape" },
      { id: "statRules", label: "Rule failures (15m)" },
      { id: "statTsdb", label: "TSDB reload fails (15m)" },
    ],
    timeBar: { initial: "1h" },
    sections: [
      {
        id: "avail",
        title: "Availability",
        cols: 2,
        charts: [
          {
            id: "upGraph",
            title: "Self-scrape availability",
            expr: () => byHost(upExpr(job)),
            labelKey: "host",
            topN: 8,
            plotType: "line",
            includeZero: true,
            format: "count",
            colorPool: palette,
          },
          {
            id: "reloadGraph",
            title: "Config reload success",
            expr: () => byHost(reloadExpr(job)),
            labelKey: "host",
            topN: 8,
            plotType: "line",
            includeZero: true,
            format: "count",
            colorPool: palette,
          },
        ],
      },
      {
        id: "storage",
        title: "Storage & scrape",
        cols: 2,
        charts: [
          {
            id: "seriesGraph",
            title: "TSDB head series",
            expr: () => byHost(seriesExpr(job)),
            labelKey: "host",
            topN: 8,
            plotType: "line",
            includeZero: true,
            format: "count",
            colorPool: palette,
          },
          {
            id: "scrapeGraph",
            title: "Scrape duration",
            expr: () => byHost(scrapeExpr(job)),
            labelKey: "host",
            topN: 8,
            plotType: "line",
            includeZero: true,
            yFormat: formatSeconds,
            yAxisFormat: formatSecondsAxis,
            marginLeft: 52,
            colorPool: palette,
          },
        ],
      },
      {
        id: "failures",
        title: "Failures",
        cols: 2,
        charts: [
          {
            id: "rulesGraph",
            title: "Rule evaluation failures",
            expr: () => byHost(rulesFailuresExpr(job)),
            labelKey: "host",
            topN: 8,
            plotType: "line",
            includeZero: true,
            format: "count",
            colorPool: palette,
          },
          {
            id: "tsdbGraph",
            title: "TSDB reload failures",
            expr: () => byHost(tsdbReloadFailuresExpr(job)),
            labelKey: "host",
            topN: 8,
            plotType: "line",
            includeZero: true,
            format: "count",
            colorPool: palette,
          },
        ],
      },
    ],
    live: {
      summary: "#healthSummary",
      async refresh({ updateStats, summaryEl }) {
        const [up, total, reload, series, scrape, rules, tsdb] = await Promise.all([
          prom.fetchInstant(`count(up{${j}} == 1)`),
          prom.fetchInstant(`count(up{${j}})`),
          prom.fetchInstant(`min(${reloadExpr(job)})`),
          prom.fetchInstant(`max(${seriesExpr(job)})`),
          prom.fetchInstant(`max(${scrapeExpr(job)})`),
          prom.fetchInstant(`sum(${rulesFailuresExpr(job)})`),
          prom.fetchInstant(`sum(${tsdbReloadFailuresExpr(job)})`),
        ]);
        const upN = first(up) || 0;
        const totalN = first(total) || 0;
        const reloadN = first(reload);
        updateStats({
          statUp: `${Math.round(upN)}/${Math.round(totalN)}`,
          statReload: reloadN == null ? "—" : reloadN >= 1 ? "yes" : "no",
          statSeries: formatCount(first(series)),
          statScrape: formatSeconds(maxValue(scrape)),
          statRules: formatCount(first(rules) || 0),
          statTsdb: formatCount(first(tsdb) || 0),
        });
        if (summaryEl) {
          summaryEl.innerHTML = `<span class="live-dot" aria-hidden="true"></span>${Math.round(upN)} of ${Math.round(totalN)} up · live`;
        }
      },
    },
  });
}
