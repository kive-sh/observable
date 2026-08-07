// Copyright 2025 Kiruba Sankar Swaminathan. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

/**
 * Coroot node detail dashboard plugin.
 * Route instance: #/buckets/:id/logs/monitoring/:job/node_detail/:instance
 */

import {
  COROOT_COLORS,
  COROOT_JOB,
  CPU_STACK_KEYS,
  containerCpuPercentExpr,
  containerMemoryRssGBExpr,
  cpuInstanceExpr,
  cpuTotalExpr,
  diskDeviceIopsExpr,
  diskDeviceThroughputExpr,
  diskIoLatencyStackExpr,
  diskIoUtilStackExpr,
  formatContainerLabel,
  memoryInstanceExpr,
  memoryStackExpr,
  memoryTotalGBExpr,
  netRxInstanceExpr,
  netTxInstanceExpr,
  pickThemeColors,
} from "./metrics.js";

export const meta = { title: "Node detail", kind: "detail" };

export default async function render(ctx) {
  const { job = COROOT_JOB, instance, prom, kit, href } = ctx;
  const { buildDashboard, formatPercent, formatNetSpeed } = kit;

  const listHref = href.plugin(job, "nodes");

  if (!instance) {
    ctx.fail("Missing instance", "Open a node from the Nodes list.", {
      backHref: listHref,
      backLabel: "Nodes",
    });
    return;
  }

  if (
    !(await ctx.requirePrometheus({
      retry: () => render(ctx),
      backHref: listHref,
      backLabel: "Nodes",
      errorTitle: "Could not load node",
    }))
  ) {
    return;
  }

  await buildDashboard(ctx, {
    page: {
      title: instance,
      titleClass: "mono",
      titleId: "obsNodeTitle",
      titleAside: true,
      rootClass: "obs-detail",
      headClass: "obs-detail-head",
      crumbs: [
        { label: "Monitoring", href: href.monitoring },
        { label: "Nodes", href: listHref },
      ],
    },
    stats: [
      { id: "statCpu", label: "CPU" },
      { id: "statMem", label: "Memory" },
      { id: "statNetRx", label: "Network ↓" },
      { id: "statNetTx", label: "Network ↑" },
    ],
    timeBar: { initial: "1h" },
    sections: [
      {
        id: "cpu",
        title: "CPU",
        cols: 2,
        charts: [
          {
            id: "cpuUsageGraph",
            title: "CPU usage",
            stacked: true,
            expr: () => cpuInstanceExpr(instance, job),
            labelKey: "mode",
            keys: CPU_STACK_KEYS,
            colors: () => pickThemeColors(COROOT_COLORS.cpuModes),
            format: "percent",
          },
          {
            id: "containerCpuGraph",
            title: "Top CPU applications",
            expr: () => containerCpuPercentExpr(instance, job),
            labelKey: "container_id",
            topN: 5,
            labelFormat: formatContainerLabel,
            colorPool: () => pickThemeColors(COROOT_COLORS.containerPool),
            format: "percent",
          },
        ],
      },
      {
        id: "mem",
        title: "Memory",
        cols: 2,
        charts: [
          {
            id: "memoryUsageGraph",
            title: "Memory usage",
            expr: () => memoryStackExpr(instance, job),
            labelKey: "kind",
            lineExpr: () => memoryTotalGBExpr(instance),
            keys: ["used", "cached"],
            colors: () => pickThemeColors(COROOT_COLORS.memKinds),
            format: "gb",
            lineOverlay: {
              key: "total",
              label: "capacity",
              stroke: () => pickThemeColors(COROOT_COLORS.memLine),
            },
          },
          {
            id: "containerMemoryGraph",
            title: "Top memory applications",
            expr: () => containerMemoryRssGBExpr(instance, job),
            labelKey: "container_id",
            topN: 5,
            labelFormat: formatContainerLabel,
            colorPool: () => pickThemeColors(COROOT_COLORS.containerMemPool),
            format: "gb",
          },
        ],
      },
      {
        id: "disk",
        title: "Disk",
        cols: 2,
        charts: [
          {
            id: "diskIopsGraph",
            title: "Disk IOPS",
            expr: () => diskDeviceIopsExpr(instance, job),
            labelKey: "device",
            topN: 5,
            colorPool: () => pickThemeColors(COROOT_COLORS.containerPool),
            format: "iops",
          },
          {
            id: "diskIoUtilGraph",
            title: "Disk IO utilization",
            expr: () => diskIoUtilStackExpr(instance, job),
            labelKey: "device",
            topN: 5,
            colorPool: () => pickThemeColors(COROOT_COLORS.containerPool),
            format: "percent",
          },
          {
            id: "diskDeviceThroughputGraph",
            title: "Disk throughput",
            expr: () => diskDeviceThroughputExpr(instance, job),
            labelKey: "device",
            topN: 5,
            colorPool: () => pickThemeColors(COROOT_COLORS.containerMemPool),
            format: "disk",
          },
          {
            id: "diskIoLatencyGraph",
            title: "Disk IO latency",
            expr: () => diskIoLatencyStackExpr(instance, job),
            labelKey: "op",
            plotType: "line",
            keys: ["read", "write"],
            colors: () => pickThemeColors(COROOT_COLORS.diskOps),
            format: "latency",
          },
        ],
      },
      {
        id: "net",
        title: "Network",
        cols: 2,
        charts: [
          {
            id: "netRxGraph",
            title: "↓ Download",
            expr: () => netRxInstanceExpr(instance),
            seriesKey: "download",
            colors: () => pickThemeColors(COROOT_COLORS.net),
            format: "net",
          },
          {
            id: "netTxGraph",
            title: "↑ Upload",
            expr: () => netTxInstanceExpr(instance),
            seriesKey: "upload",
            colors: () => pickThemeColors(COROOT_COLORS.net),
            format: "net",
          },
        ],
      },
    ],
    live: {
      async refresh({ updateStats }) {
        const [cpu, mem, rx, tx] = await Promise.all([
          prom.fetchInstant(cpuTotalExpr(instance)),
          prom.fetchInstant(memoryInstanceExpr(instance)),
          prom.fetchInstant(netRxInstanceExpr(instance)),
          prom.fetchInstant(netTxInstanceExpr(instance)),
        ]);
        const cpuV = cpu[0] ? parseFloat(cpu[0].value[1]) : NaN;
        const memV = mem[0] ? parseFloat(mem[0].value[1]) : NaN;
        const rxV = rx[0] ? parseFloat(rx[0].value[1]) : 0;
        const txV = tx[0] ? parseFloat(tx[0].value[1]) : 0;
        updateStats({
          statCpu: formatPercent(cpuV),
          statMem: formatPercent(memV),
          statNetRx: formatNetSpeed(rxV),
          statNetTx: formatNetSpeed(txV),
        });
      },
    },
  });
}
