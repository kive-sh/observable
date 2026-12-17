// Copyright 2026 Kiruba Sankar Swaminathan
// SPDX-License-Identifier: Apache-2.0

/**
 * kive_node_agent pipeline health — tails, WAL, dependencies, write errors.
 */

import {
  pipelineDepsUpExpr,
  pipelineLogErrorsExpr,
  pipelineTailsExpr,
  pipelineWalBytesExpr,
  pipelineWriteErrorsExpr,
  upExpr,
} from "./metrics.js";

export const meta = { title: "Pipeline", kind: "list" };

function rowsFromInstant(results, valueKey = "value") {
  return (results || []).map((row) => ({
    instance: row.metric?.instance || "unknown",
    value: row.value?.[1] ?? "—",
  }));
}

export default async function render(ctx) {
  const { job, root, prom, kit, href } = ctx;
  const { esc, setLiveText } = kit;

  if (
    !(await ctx.requirePrometheus({
      retry: () => render(ctx),
      errorTitle: "Could not load pipeline",
    }))
  ) {
    return;
  }

  ctx.page({
    title: "Pipeline",
    lead: `Log shipping pipeline for <span class="mono">${esc(job)}</span>. Time series are on Pipeline charts.`,
    headClass: "obs-pipeline-head",
    crumbs: [{ label: "Dashboards", href: href.monitoring }, { label: "Pipeline" }],
    body: `
    <p class="obs-live-summary" id="pipelineSummary" aria-live="polite"><span class="live-dot" aria-hidden="true"></span>Loading…</p>
    <div class="obs-stats-row" id="pipelineStats">
      <div class="obs-stat"><span class="obs-stat-label">Targets up</span><span class="obs-stat-value" id="pipeUp">—</span></div>
      <div class="obs-stat"><span class="obs-stat-label">Deps healthy</span><span class="obs-stat-value" id="pipeDeps">—</span></div>
      <div class="obs-stat"><span class="obs-stat-label">Total tails</span><span class="obs-stat-value" id="pipeTails">—</span></div>
      <div class="obs-stat"><span class="obs-stat-label">WAL bytes (max)</span><span class="obs-stat-value" id="pipeWal">—</span></div>
    </div>
    <h2 class="obs-section-title">Write errors /s</h2>
    <pre class="obs-mono-block" id="pipeWriteErrors">—</pre>
    <h2 class="obs-section-title">Error logs /s by job</h2>
    <pre class="obs-mono-block" id="pipeLogErrors">—</pre>`,
  });

  const summary = root.querySelector("#pipelineSummary");

  const refresh = async () => {
    const [upData, deps, tails, wal, writeErr, logErr] = await Promise.all([
      prom.fetchInstant(upExpr(job)),
      prom.fetchInstant(pipelineDepsUpExpr(job)),
      prom.fetchInstant(pipelineTailsExpr(job)),
      prom.fetchInstant(pipelineWalBytesExpr(job)),
      prom.fetchInstant(pipelineWriteErrorsExpr(job)),
      prom.fetchInstant(pipelineLogErrorsExpr(job)),
    ]);

    const upCount = (upData || []).filter((r) => parseFloat(r.value[1]) === 1).length;
    const depsOk = (deps || []).filter((r) => parseFloat(r.value[1]) === 1).length;
    const tailSum = (tails || []).reduce((s, r) => s + parseFloat(r.value[1] || 0), 0);
    const walMax = (wal || []).reduce((m, r) => Math.max(m, parseFloat(r.value[1] || 0)), 0);

    root.querySelector("#pipeUp").textContent = String(upCount);
    root.querySelector("#pipeDeps").textContent = String(depsOk);
    root.querySelector("#pipeTails").textContent = tailSum.toFixed(0);
    root.querySelector("#pipeWal").textContent = walMax > 0 ? `${(walMax / 1048576).toFixed(1)} MiB` : "0";

    const writeLines = rowsFromInstant(writeErr)
      .map((r) => `${r.instance}\t${parseFloat(r.value).toFixed(3)}`)
      .join("\n");
    root.querySelector("#pipeWriteErrors").textContent = writeLines || "none";

    const logLines = (logErr || [])
      .map((r) => `${r.metric?.source_job || "?"}\t${parseFloat(r.value[1]).toFixed(3)}`)
      .join("\n");
    root.querySelector("#pipeLogErrors").textContent = logLines || "none";

    setLiveText(summary, `${upCount} targets · live`);
  };

  ctx.live(refresh, { summary: "#pipelineSummary" });
}
