// Copyright 2026 Kiruba Sankar Swaminathan
// SPDX-License-Identifier: Apache-2.0

/**
 * kive_node_agent PromQL helpers for Observe Dashboards plugins.
 * Shared lib module (kind: lib).
 */

export const meta = { title: "Kive node agent metrics", kind: "lib" };

export function escInstance(instance) {
  return String(instance).replace(/\\/g, "\\\\").replace(/"/g, '\\"');
}

export const CPU_RATE_WINDOW = "1m";
export const DISK_RATE_WINDOW = "2m";
export const NET_RATE_WINDOW = "2m";
export const CPU_STACK_KEYS = ["user", "nice", "system", "iowait", "irq", "softirq", "steal"];

export function jobSel(job) {
  return `kive_job="${String(job).replace(/\\/g, "\\\\").replace(/"/g, '\\"')}"`;
}

export function nodeInfoExpr(job) {
  return `node_info{${jobSel(job)}}`;
}

export function upExpr(job) {
  return `up{${jobSel(job)}}`;
}

export function uptimeExpr(job) {
  return `node_uptime_seconds{${jobSel(job)}}`;
}

export function netRxAllExpr(job) {
  return `sum by (instance) (rate(node_net_received_bytes_total{${jobSel(job)}}[${NET_RATE_WINDOW}]))`;
}

export function netTxAllExpr(job) {
  return `sum by (instance) (rate(node_net_transmitted_bytes_total{${jobSel(job)}}[${NET_RATE_WINDOW}]))`;
}

export function memoryAllExpr(job) {
  const j = jobSel(job);
  return `(1 - node_resources_memory_available_bytes{${j}} / node_resources_memory_total_bytes{${j}}) * 100`;
}

export function cpuAllInstancesTotalExpr(job) {
  const w = CPU_RATE_WINDOW;
  const j = jobSel(job);
  return `(1 - sum by (instance) (rate(node_resources_cpu_usage_seconds_total{${j},mode="idle"}[${w}])) / sum by (instance) (rate(node_resources_cpu_usage_seconds_total{${j}}[${w}]))) * 100`;
}

export function cpuInstanceExpr(instance, job) {
  const inst = escInstance(instance);
  const w = CPU_RATE_WINDOW;
  const j = jobSel(job);
  return `100 * sum by (mode) (rate(node_resources_cpu_usage_seconds_total{instance="${inst}",${j}}[${w}])) / ignoring(mode) group_left sum(rate(node_resources_cpu_usage_seconds_total{instance="${inst}",${j}}[${w}]))`;
}

export function cpuTotalExpr(instance, job) {
  const inst = escInstance(instance);
  const w = CPU_RATE_WINDOW;
  const j = jobSel(job);
  return `(1 - sum(rate(node_resources_cpu_usage_seconds_total{instance="${inst}",${j},mode="idle"}[${w}])) / sum(rate(node_resources_cpu_usage_seconds_total{instance="${inst}",${j}}[${w}]))) * 100`;
}

export function memoryInstanceExpr(instance, job) {
  const inst = escInstance(instance);
  const j = jobSel(job);
  return `(1 - node_resources_memory_available_bytes{instance="${inst}",${j}} / node_resources_memory_total_bytes{instance="${inst}",${j}}) * 100`;
}

export function memoryTotalGBExpr(instance, job) {
  const inst = escInstance(instance);
  const j = jobSel(job);
  return `node_resources_memory_total_bytes{instance="${inst}",${j}} / 1024 / 1024 / 1024`;
}

export function memoryStackExpr(instance, job) {
  const inst = escInstance(instance);
  const sel = `instance="${inst}",${jobSel(job)}`;
  const gb = " / 1024 / 1024 / 1024";
  return `(
    label_replace((node_resources_memory_total_bytes{${sel}} - node_resources_memory_available_bytes{${sel}})${gb}, "kind", "used", "", "") or
    label_replace(node_resources_memory_cached_bytes{${sel}}${gb}, "kind", "cached", "", "")
  )`;
}

export function netRxInstanceExpr(instance, job) {
  const inst = escInstance(instance);
  const j = jobSel(job);
  return `sum(rate(node_net_received_bytes_total{instance="${inst}",${j}}[${NET_RATE_WINDOW}]))`;
}

export function netTxInstanceExpr(instance, job) {
  const inst = escInstance(instance);
  const j = jobSel(job);
  return `sum(rate(node_net_transmitted_bytes_total{instance="${inst}",${j}}[${NET_RATE_WINDOW}]))`;
}

export function diskIoUtilStackExpr(instance, job) {
  const inst = escInstance(instance);
  const w = DISK_RATE_WINDOW;
  const j = jobSel(job);
  return `100 * sum by (device) (rate(node_resources_disk_io_time_seconds_total{instance="${inst}",${j}}[${w}]))`;
}

export function diskIoLatencyStackExpr(instance, job) {
  const inst = escInstance(instance);
  const w = DISK_RATE_WINDOW;
  const j = jobSel(job);
  const sel = `instance="${inst}",${j}`;
  return `(
    label_replace(
      1000 * sum(rate(node_resources_disk_read_time_seconds_total{${sel}}[${w}]))
      / sum(rate(node_resources_disk_reads_total{${sel}}[${w}])),
      "op", "read", "", ""
    ) or
    label_replace(
      1000 * sum(rate(node_resources_disk_write_time_seconds_total{${sel}}[${w}]))
      / sum(rate(node_resources_disk_writes_total{${sel}}[${w}])),
      "op", "write", "", ""
    )
  )`;
}

export function diskDeviceIopsExpr(instance, job) {
  const inst = escInstance(instance);
  const w = DISK_RATE_WINDOW;
  const j = jobSel(job);
  const sel = `instance="${inst}",${j}`;
  return `sum by (device) (
    rate(node_resources_disk_reads_total{${sel}}[${w}])
    + rate(node_resources_disk_writes_total{${sel}}[${w}])
  )`;
}

export function diskDeviceThroughputExpr(instance, job) {
  const inst = escInstance(instance);
  const w = DISK_RATE_WINDOW;
  const j = jobSel(job);
  const sel = `instance="${inst}",${j}`;
  return `sum by (device) (
    rate(node_resources_disk_read_bytes_total{${sel}}[${w}])
    + rate(node_resources_disk_written_bytes_total{${sel}}[${w}])
  )`;
}

export function containerCpuPercentExpr(instance, job) {
  const inst = escInstance(instance);
  const w = CPU_RATE_WINDOW;
  const j = jobSel(job);
  const sel = `instance="${inst}",${j}`;
  return `100 * sum by (container_id) (rate(container_resources_cpu_usage_seconds_total{${sel}}[${w}])) / scalar(max(node_resources_cpu_logical_cores{${sel}}))`;
}

export function containerMemoryRssGBExpr(instance, job) {
  const inst = escInstance(instance);
  const j = jobSel(job);
  return `sum by (container_id) (container_resources_memory_rss_bytes{instance="${inst}",${j}}) / 1024 / 1024 / 1024`;
}

export function formatContainerLabel(containerId) {
  if (!containerId) return "unknown";
  const id = String(containerId);
  if (id.startsWith("k8s/")) {
    const parts = id.split("/");
    return parts.length >= 3 ? parts[parts.length - 1] : id;
  }
  if (id.startsWith("/docker/")) return id.slice(8);
  const parts = id.split("/").filter(Boolean);
  return parts.length ? parts[parts.length - 1] : id;
}

export function formatAxisPercent(v) {
  return isFinite(v) ? `${Math.round(v)}%` : "";
}

export function formatAxisGB(v) {
  return isFinite(v) ? `${v >= 10 ? v.toFixed(0) : v.toFixed(1)}G` : "";
}

export function formatAxisIops(v) {
  if (!isFinite(v) || v <= 0) return "0";
  if (v >= 1000) return `${(v / 1000).toFixed(v >= 10000 ? 0 : 1)}k`;
  return Math.round(v).toString();
}

export function formatAxisDiskThroughput(bytesPerSec) {
  if (!isFinite(bytesPerSec) || bytesPerSec <= 0) return "0";
  const mbps = bytesPerSec / 1e6;
  if (mbps >= 1000) return `${(mbps / 1000).toFixed(0)}G`;
  if (mbps >= 100) return `${Math.round(mbps)}M`;
  if (mbps >= 10) return `${mbps.toFixed(0)}M`;
  return `${mbps.toFixed(1)}M`;
}

export function formatAxisLatencyMs(v) {
  if (!isFinite(v) || v <= 0) return "0";
  if (v >= 1000) return `${(v / 1000).toFixed(1)}s`;
  if (v >= 100) return `${Math.round(v)}`;
  if (v >= 10) return `${v.toFixed(0)}`;
  return `${v.toFixed(1)}`;
}

export function pipelineTailsExpr(job) {
  return `kive_node_agent_tails{${jobSel(job)}}`;
}

export function pipelineWalBytesExpr(job) {
  return `kive_node_agent_wal_bytes{${jobSel(job)}}`;
}

export function pipelineWriteErrorsExpr(job) {
  return `sum by (instance) (rate(kive_node_agent_write_errors_total{${jobSel(job)}}[5m]))`;
}

export function pipelineLogErrorsExpr(job) {
  return `sum by (source_job) (rate(kive_log_errors_total{${jobSel(job)}}[5m]))`;
}

export function byHost(expr) {
  return `label_replace(${expr}, "host", "$1", "instance", "([^:]+):.*")`;
}

export function pipelineWalFullExpr(job) {
  return `kive_node_agent_wal_full{${jobSel(job)}}`;
}

export function pipelineWalCapacityExpr(job) {
  return `kive_node_agent_wal_capacity_bytes{${jobSel(job)}}`;
}

export function pipelineQueueBlockedExpr(job) {
  return `kive_node_agent_write_queue_blocked{${jobSel(job)}}`;
}

export function pipelineQueueLengthExpr(job) {
  return `kive_node_agent_write_queue_length{${jobSel(job)}}`;
}

export function pipelineStalledExpr(job) {
  return `kive_node_agent_write_stalled_seconds{${jobSel(job)}}`;
}

export function pipelineLogLineExpr(job) {
  const j = jobSel(job);
  return `(
    label_replace(sum(rate(kive_node_agent_log_lines_read_total{${j}}[5m])), "kind", "read", "", "")
    or label_replace(sum(rate(kive_node_agent_log_lines_written_total{${j}}[5m])), "kind", "written", "", "")
    or label_replace(sum(rate(kive_node_agent_log_lines_dropped_total{${j}}[5m])), "kind", "dropped", "", "")
  )`;
}

export function pipelineBatchRateExpr(job) {
  return `sum by (instance) (rate(kive_node_agent_write_batches_total{${jobSel(job)}}[5m]))`;
}

export function pipelineDockerUpExpr(job) {
  return `kive_node_agent_docker_up{${jobSel(job)}}`;
}

export function pipelineClickhouseUpExpr(job) {
  return `kive_node_agent_clickhouse_up{${jobSel(job)}}`;
}

export function containerDiskPctExpr(instance, job) {
  const inst = escInstance(instance);
  const j = jobSel(job);
  const sel = `instance="${inst}",${j}`;
  return `100 * container_resources_disk_used_bytes{${sel}} / container_resources_disk_size_bytes{${sel}} and container_resources_disk_size_bytes{${sel}} > 0`;
}

export function containerRestartRateExpr(instance, job) {
  const inst = escInstance(instance);
  return `sum by (container_id) (rate(container_restarts_total{instance="${inst}",${jobSel(job)}}[5m]))`;
}

export function containerOomRateExpr(instance, job) {
  const inst = escInstance(instance);
  return `sum by (container_id) (rate(container_oom_kills_total{instance="${inst}",${jobSel(job)}}[5m]))`;
}

export function containerThrottleRateExpr(instance, job) {
  const inst = escInstance(instance);
  return `sum by (container_id) (rate(container_resources_cpu_throttled_seconds_total{instance="${inst}",${jobSel(job)}}[5m]))`;
}

export function pipelineDepsUpExpr(job) {
  const j = jobSel(job);
  return `min by (instance) (kive_node_agent_docker_up{${j}} * kive_node_agent_clickhouse_up{${j}})`;
}

export const CHART_COLORS = {
  cpuModes: {
    light: {
      idle: "transparent",
      user: "#4F46E5",
      nice: "#0EA5E9",
      system: "#2563EB",
      iowait: "#F59E0B",
      irq: "#E11D48",
      softirq: "#7C3AED",
      steal: "#059669",
    },
    dark: {
      idle: "transparent",
      user: "#818CF8",
      nice: "#38BDF8",
      system: "#60A5FA",
      iowait: "#FBBF24",
      irq: "#FB7185",
      softirq: "#A78BFA",
      steal: "#34D399",
    },
  },
  memKinds: {
    light: { used: "#4F46E5", cached: "#0EA5E9" },
    dark: { used: "#818CF8", cached: "#38BDF8" },
  },
  diskOps: {
    light: { read: "#059669", write: "#F59E0B" },
    dark: { read: "#34D399", write: "#FBBF24" },
  },
  net: {
    light: { download: "#2563EB", upload: "#7C3AED" },
    dark: { download: "#60A5FA", upload: "#A78BFA" },
  },
  memLine: { light: "#E11D48", dark: "#FB7185" },
  containerPool: {
    light: ["#4F46E5", "#F59E0B", "#E11D48", "#059669", "#7C3AED"],
    dark: ["#818CF8", "#FBBF24", "#FB7185", "#34D399", "#A78BFA"],
  },
  containerMemPool: {
    light: ["#0EA5E9", "#7C3AED", "#F59E0B", "#059669", "#E11D48"],
    dark: ["#38BDF8", "#A78BFA", "#FBBF24", "#34D399", "#FB7185"],
  },
};

export function pickThemeColors(map) {
  const theme = document.documentElement.getAttribute("data-theme") === "dark" ? "dark" : "light";
  return map[theme] || map.light || map;
}

export const NODES_TABLE_COLUMNS = [
  { key: "name", label: "Name", sortable: true },
  { key: "status", label: "Status", sortable: true },
  { key: "ip", label: "IP", sortable: true },
  { key: "cpu", label: "CPU", sortable: true },
  { key: "mem", label: "Memory", sortable: true },
  { key: "net", label: "Network", sortable: true },
  { key: "os", label: "OS", sortable: true },
];

export const NODES_OVERVIEW_STATS = [
  { id: "ovUp", label: "Up", suffixId: "ovUpTotal", suffix: "" },
  { id: "ovCpu", label: "Avg CPU" },
  { id: "ovMem", label: "Avg Memory" },
  { id: "ovNet", label: "Network ↓ / ↑" },
];
