// Copyright 2025 Kiruba Sankar Swaminathan. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

/**
 * Coroot node_agent PromQL + series colors for dashboard plugins.
 * Shared lib module (kind: lib) — not listed on the Monitoring hub.
 */

export const meta = { title: "Coroot metrics", kind: "lib" };

export function escInstance(instance) {
  return String(instance).replace(/\\/g, "\\\\").replace(/"/g, '\\"');
}

export const COROOT_JOB = "coroot_node_agent";
export const CPU_RATE_WINDOW = "1m";
export const NET_RATE_WINDOW = "2m";

export const CPU_STACK_KEYS = ["user", "nice", "system", "iowait", "irq", "softirq", "steal"];

export function jobSel(job = COROOT_JOB) {
  return `kive_job="${String(job).replace(/\\/g, "\\\\").replace(/"/g, '\\"')}"`;
}

export function nodeInfoExpr(job = COROOT_JOB) {
  return `node_info{${jobSel(job)}}`;
}

export function upExpr(job = COROOT_JOB) {
  return `up{${jobSel(job)}}`;
}

export function uptimeExpr(job = COROOT_JOB) {
  return `node_uptime_seconds{${jobSel(job)}}`;
}

export function memoryAllExpr(job = COROOT_JOB) {
  const j = jobSel(job);
  return `(1 - node_resources_memory_available_bytes{${j}} / node_resources_memory_total_bytes{${j}}) * 100`;
}

export function netRxAllExpr(job = COROOT_JOB) {
  return `sum by (instance) (rate(node_net_received_bytes_total{${jobSel(job)}}[${NET_RATE_WINDOW}]))`;
}

export function netTxAllExpr(job = COROOT_JOB) {
  return `sum by (instance) (rate(node_net_transmitted_bytes_total{${jobSel(job)}}[${NET_RATE_WINDOW}]))`;
}

export function cpuAllInstancesTotalExpr(job = COROOT_JOB) {
  const w = CPU_RATE_WINDOW;
  const j = jobSel(job);
  return `(1 - sum by (instance) (rate(node_resources_cpu_usage_seconds_total{${j},mode="idle"}[${w}])) / sum by (instance) (rate(node_resources_cpu_usage_seconds_total{${j}}[${w}]))) * 100`;
}

export function cpuInstanceExpr(instance, job = COROOT_JOB) {
  const inst = escInstance(instance);
  const w = CPU_RATE_WINDOW;
  const j = jobSel(job);
  return `100 * sum by (mode) (rate(node_resources_cpu_usage_seconds_total{instance="${inst}",${j}}[${w}])) / ignoring(mode) group_left sum(rate(node_resources_cpu_usage_seconds_total{instance="${inst}",${j}}[${w}]))`;
}

export function cpuTotalExpr(instance) {
  const inst = escInstance(instance);
  const w = CPU_RATE_WINDOW;
  return `(1 - sum(rate(node_resources_cpu_usage_seconds_total{instance="${inst}",mode="idle"}[${w}])) / sum(rate(node_resources_cpu_usage_seconds_total{instance="${inst}"}[${w}]))) * 100`;
}

export function memoryInstanceExpr(instance) {
  const inst = escInstance(instance);
  return `(1 - node_resources_memory_available_bytes{instance="${inst}"} / node_resources_memory_total_bytes{instance="${inst}"}) * 100`;
}

export function memoryTotalGBExpr(instance) {
  const inst = escInstance(instance);
  return `node_resources_memory_total_bytes{instance="${inst}"} / 1024 / 1024 / 1024`;
}

export function memoryStackExpr(instance, job = COROOT_JOB) {
  const inst = escInstance(instance);
  const sel = `instance="${inst}",${jobSel(job)}`;
  const gb = " / 1024 / 1024 / 1024";
  return `(
    label_replace((node_resources_memory_total_bytes{${sel}} - node_resources_memory_available_bytes{${sel}})${gb}, "kind", "used", "", "") or
    label_replace(node_resources_memory_cached_bytes{${sel}}${gb}, "kind", "cached", "", "")
  )`;
}

export function netRxInstanceExpr(instance) {
  const inst = escInstance(instance);
  return `sum(rate(node_net_received_bytes_total{instance="${inst}"}[${NET_RATE_WINDOW}]))`;
}

export function netTxInstanceExpr(instance) {
  const inst = escInstance(instance);
  return `sum(rate(node_net_transmitted_bytes_total{instance="${inst}"}[${NET_RATE_WINDOW}]))`;
}

export function diskIoUtilStackExpr(instance, job = COROOT_JOB) {
  const inst = escInstance(instance);
  const w = NET_RATE_WINDOW;
  const j = jobSel(job);
  return `100 * sum by (device) (rate(node_resources_disk_io_time_seconds_total{instance="${inst}",${j}}[${w}]))`;
}

export function diskIoLatencyStackExpr(instance, job = COROOT_JOB) {
  const inst = escInstance(instance);
  const w = NET_RATE_WINDOW;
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

export function diskDeviceIopsExpr(instance, job = COROOT_JOB) {
  const inst = escInstance(instance);
  const w = NET_RATE_WINDOW;
  const j = jobSel(job);
  const sel = `instance="${inst}",${j}`;
  return `sum by (device) (
    rate(node_resources_disk_reads_total{${sel}}[${w}])
    + rate(node_resources_disk_writes_total{${sel}}[${w}])
  )`;
}

export function diskDeviceThroughputExpr(instance, job = COROOT_JOB) {
  const inst = escInstance(instance);
  const w = NET_RATE_WINDOW;
  const j = jobSel(job);
  const sel = `instance="${inst}",${j}`;
  return `sum by (device) (
    rate(node_resources_disk_read_bytes_total{${sel}}[${w}])
    + rate(node_resources_disk_written_bytes_total{${sel}}[${w}])
  )`;
}

export function containerCpuPercentExpr(instance, job = COROOT_JOB) {
  const inst = escInstance(instance);
  const w = CPU_RATE_WINDOW;
  const j = jobSel(job);
  const sel = `instance="${inst}",${j}`;
  return `100 * sum by (container_id) (rate(container_resources_cpu_usage_seconds_total{${sel}}[${w}])) / scalar(max(node_resources_cpu_logical_cores{${sel}}))`;
}

export function containerMemoryRssGBExpr(instance, job = COROOT_JOB) {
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

/**
 * Series colors from the former Coroot console dashboards (worker_detail.html.bt
 * + ui.lib KiveColors). Keep SPA charts aligned with that palette.
 */
export const COROOT_COLORS = {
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

/** Same as ui.lib KiveColors.pick(map). */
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
