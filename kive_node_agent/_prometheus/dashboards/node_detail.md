---
title: Node detail
kind: detail
list: nodes
listLabel: Nodes
errorTitle: Could not load node
timeBar: 15m
---

```js
import {
  CHART_COLORS,
  CPU_STACK_KEYS,
  containerCpuPercentExpr,
  containerMemoryRssGBExpr,
  cpuInstanceExpr,
  cpuTotalExpr,
  diskDeviceIopsExpr,
  diskDeviceThroughputExpr,
  diskIoLatencyStackExpr,
  diskIoUtilStackExpr,
  formatAxisDiskThroughput,
  formatAxisGB,
  formatAxisIops,
  formatAxisLatencyMs,
  formatAxisMbps,
  formatAxisPercent,
  formatContainerLabel,
  memoryInstanceExpr,
  memoryStackExpr,
  memoryTotalGBExpr,
  netRxInstanceExpr,
  netTxInstanceExpr,
  pickThemeColors,
} from "./metrics.js";

const cpuModes = pickThemeColors(CHART_COLORS.cpuModes);
const memKinds = pickThemeColors(CHART_COLORS.memKinds);
const memLine = pickThemeColors(CHART_COLORS.memLine);
const diskOps = pickThemeColors(CHART_COLORS.diskOps);
const netColors = pickThemeColors(CHART_COLORS.net);
const containerPool = pickThemeColors(CHART_COLORS.containerPool);
const containerMemPool = pickThemeColors(CHART_COLORS.containerMemPool);

const cpu = (await prom.series(cpuInstanceExpr(instance, job), { label: "mode" })).filter((row) =>
  CPU_STACK_KEYS.includes(row.series)
);
const containerCpu = (await prom.series(containerCpuPercentExpr(instance, job), {
  label: "container_id",
  topN: 5,
})).map((row) => ({ ...row, series: formatContainerLabel(row.series) }));
const mem = await prom.series(memoryStackExpr(instance, job), { label: "kind" });
const memTotal = (await prom.series(memoryTotalGBExpr(instance, job), { label: "__name__" })).map((row) => ({
  ...row,
  series: "capacity",
}));
const containerMem = (await prom.series(containerMemoryRssGBExpr(instance, job), {
  label: "container_id",
  topN: 5,
})).map((row) => ({ ...row, series: formatContainerLabel(row.series) }));
const diskIops = await prom.series(diskDeviceIopsExpr(instance, job), { label: "device", topN: 5 });
const diskUtil = await prom.series(diskIoUtilStackExpr(instance, job), { label: "device", topN: 5 });
const diskThru = await prom.series(diskDeviceThroughputExpr(instance, job), { label: "device", topN: 5 });
const diskLat = await prom.series(diskIoLatencyStackExpr(instance, job), { label: "op" });
const netRx = (await prom.series(netRxInstanceExpr(instance, job), { label: "__name__" })).map((row) => ({
  ...row,
  series: "download",
}));
const netTx = (await prom.series(netTxInstanceExpr(instance, job), { label: "__name__" })).map((row) => ({
  ...row,
  series: "upload",
}));

const [cpuNow, memNow, rxNow, txNow] = await Promise.all([
  prom.instant(cpuTotalExpr(instance, job)),
  prom.instant(memoryInstanceExpr(instance, job)),
  prom.instant(netRxInstanceExpr(instance, job)),
  prom.instant(netTxInstanceExpr(instance, job)),
]);
const cpuLabel = formatPercent(cpuNow);
const memLabel = formatPercent(memNow);
const rxLabel = formatNetSpeed(rxNow || 0);
const txLabel = formatNetSpeed(txNow || 0);
const summary = `${instance} · live`;

const cpuColor = { domain: CPU_STACK_KEYS, range: CPU_STACK_KEYS.map((k) => cpuModes[k] || "#888") };
const containerCpuColor = { legend: true, range: containerPool };
const containerMemColor = { legend: true, range: containerMemPool };
const percentY = { tickFormat: formatAxisPercent };
const gbY = { tickFormat: formatAxisGB };
const iopsY = { tickFormat: formatAxisIops };
const diskY = { tickFormat: formatAxisDiskThroughput };
const msY = { tickFormat: formatAxisLatencyMs };
const mbpsY = { tickFormat: formatAxisMbps };
```

<p class="obs-live-summary"><span class="live-dot" aria-hidden="true"></span>${summary}</p>

${columns(4,
  stat("CPU", cpuLabel),
  stat("Memory", memLabel),
  stat("Network ↓", rxLabel),
  stat("Network ↑", txLabel)
)}

## CPU

${twoCol(
  card({ title: "CPU usage", id: "cpuUsageGraph" }, resize((width) => areaPlot(cpu, { width, label: "%", percent: true, y: percentY, color: cpuColor }))),
  card({ title: "Top CPU applications", id: "containerCpuGraph" }, resize((width) => linePlot(containerCpu, { width, label: "%", percent: true, y: percentY, color: containerCpuColor })))
)}

## Memory

${twoCol(
  card({ title: "Memory usage", id: "memoryUsageGraph" }, resize((width) => {
    if (!mem.length) return emptyChart();
    return Plot.plot({
      width,
      height: 240,
      y: { grid: true, label: "GB", tickFormat: formatAxisGB },
      color: { legend: true, range: [memKinds.used, memKinds.cached] },
      marks: [
        Plot.areaY(mem, { x: "date", y: "value", fill: "series", tip: { maxRadius: Infinity } }),
        memTotal.length
          ? Plot.lineY(memTotal, { x: "date", y: "value", stroke: memLine, strokeDasharray: "4,3", tip: { maxRadius: Infinity } })
          : null,
        Plot.crosshairX(mem, { x: "date", y: "value", maxRadius: Infinity }),
        Plot.ruleY([0]),
      ].filter(Boolean),
    });
  })),
  card({ title: "Top memory applications", id: "containerMemoryGraph" }, resize((width) => linePlot(containerMem, { width, label: "GB", y: gbY, color: containerMemColor })))
)}

## Disk

${twoCol(
  card({ title: "Disk IOPS", id: "diskIopsGraph" }, resize((width) => linePlot(diskIops, { width, label: "IOPS", y: iopsY, color: { range: containerPool } }))),
  card({ title: "Disk IO utilization", id: "diskIoUtilGraph" }, resize((width) => linePlot(diskUtil, { width, label: "%", percent: true, y: percentY, color: { range: containerPool } }))),
  card({ title: "Disk throughput", id: "diskDeviceThroughputGraph" }, resize((width) => linePlot(diskThru, { width, label: "B/s", y: diskY, color: { range: containerMemPool } }))),
  card({ title: "Disk IO latency", id: "diskIoLatencyGraph" }, resize((width) => linePlot(diskLat, { width, label: "ms", y: msY, color: { range: [diskOps.read, diskOps.write] } })))
)}

## Network

${twoCol(
  card({ title: "↓ Download", id: "netRxGraph" }, resize((width) => linePlot(netRx, { width, label: "Mbps", y: mbpsY, color: { range: [netColors.download] } }))),
  card({ title: "↑ Upload", id: "netTxGraph" }, resize((width) => linePlot(netTx, { width, label: "Mbps", y: mbpsY, color: { range: [netColors.upload] } })))
)}
