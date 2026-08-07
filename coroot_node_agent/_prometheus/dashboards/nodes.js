// Copyright 2025 Kiruba Sankar Swaminathan. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

/**
 * Coroot nodes list dashboard plugin.
 * Queries Prometheus via ctx.prom and renders with ctx.kit / host helpers.
 */

import {
  COROOT_JOB,
  NODES_OVERVIEW_STATS,
  NODES_TABLE_COLUMNS,
  cpuAllInstancesTotalExpr,
  memoryAllExpr,
  netRxAllExpr,
  netTxAllExpr,
  nodeInfoExpr,
  upExpr,
  uptimeExpr,
} from "./metrics.js";

export const meta = { title: "Nodes", kind: "list" };

function instanceLabel(row) {
  return row.hostname || row.instance || "node";
}

function hostRowsFromNodeInfo(results, detailHref) {
  const byInstance = new Map();
  (results || []).forEach((row) => {
    const instance = row.metric?.instance;
    if (!instance || byInstance.has(instance)) return;
    byInstance.set(instance, {
      instance,
      hostname: row.metric?.hostname || "",
      ip: (instance.split(":")[0] || instance).trim(),
      os: row.metric?.kernel_version || "",
      href: detailHref(instance),
      search: `${row.metric?.hostname || ""} ${instance} ${row.metric?.kernel_version || ""}`.toLowerCase(),
    });
  });
  return Array.from(byInstance.values()).sort((a, b) =>
    instanceLabel(a).localeCompare(instanceLabel(b))
  );
}

export default async function render(ctx) {
  const { job = COROOT_JOB, root, prom, kit, navigate, href } = ctx;
  const {
    esc,
    formatPercent,
    formatNetSpeed,
    setLiveText,
    statsRowHtml,
    updateStats,
    metricTableHtml,
    bindMetricTable,
  } = kit;

  if (
    !(await ctx.requirePrometheus({
      retry: () => render(ctx),
      errorTitle: "Could not load nodes",
    }))
  ) {
    return;
  }

  let nodeInfo;
  try {
    nodeInfo = await prom.fetchInstant(nodeInfoExpr(job));
  } catch (e) {
    ctx.fail("Could not load nodes", e, { retry: () => render(ctx) });
    return;
  }

  const detailHref = (instance) => href.plugin(job, "node_detail", instance);
  const hosts = hostRowsFromNodeInfo(nodeInfo, detailHref);

  ctx.page({
    title: "Nodes",
    lead: `Coroot node agent hosts (<span class="mono">${esc(job)}</span>).`,
    headClass: "obs-nodes-head",
    crumbs: [{ label: "Monitoring", href: href.monitoring }, { label: "Nodes" }],
    body: `
    <p class="obs-live-summary" id="workersSummary" aria-live="polite"><span class="live-dot" aria-hidden="true"></span>Loading metrics…</p>
    ${statsRowHtml(NODES_OVERVIEW_STATS)}
    <div class="obs-toolbar">
      <input type="search" class="obs-search" data-obs-search placeholder="Filter by name, IP, OS…" aria-label="Filter nodes" />
      <span class="muted" data-obs-shown-count></span>
    </div>
    ${metricTableHtml({
      columns: NODES_TABLE_COLUMNS,
      rows: hosts,
      emptyLabel: "No node_agent targets found",
    })}`,
  });

  const table = bindMetricTable(root, {
    onNavigate: (link) => navigate(link),
  });

  const summary = root.querySelector("#workersSummary");

  if (!hosts.length) {
    setLiveText(summary, "No workers");
    return;
  }

  const refresh = async () => {
    const [upData, cpuData, memData, rxData, txData, uptimeData] = await Promise.all([
      prom.fetchInstant(upExpr(job)),
      prom.fetchInstant(cpuAllInstancesTotalExpr(job)),
      prom.fetchInstant(memoryAllExpr(job)),
      prom.fetchInstant(netRxAllExpr(job)),
      prom.fetchInstant(netTxAllExpr(job)),
      prom.fetchInstant(uptimeExpr(job)),
    ]);

    const stats = table.updateRows({
      up: prom.byInstance(upData),
      cpu: prom.byInstance(cpuData),
      mem: prom.byInstance(memData),
      rx: prom.byInstance(rxData),
      tx: prom.byInstance(txData),
      uptime: prom.byInstance(uptimeData),
    });

    if (summary) {
      summary.innerHTML = `<span class="live-dot" aria-hidden="true"></span>${stats.upCount} of ${stats.total} nodes up · live`;
    }
    updateStats(root, {
      ovUp: String(stats.upCount),
      ovCpu: stats.avgCpu != null ? formatPercent(stats.avgCpu) : "—",
      ovMem: stats.avgMem != null ? formatPercent(stats.avgMem) : "—",
      ovNet: `${formatNetSpeed(stats.rxSum)} / ${formatNetSpeed(stats.txSum)}`,
    });
    const upTotal = root.querySelector("#ovUpTotal");
    if (upTotal) upTotal.textContent = ` / ${stats.total}`;
  };

  ctx.live(refresh, { summary: "#workersSummary" });
}
