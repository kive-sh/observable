// Copyright 2025 Kiruba Sankar Swaminathan. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

/**
 * ClickHouse PromQL helpers for Observe dashboard plugins.
 * Shared lib module (kind: lib) — not listed on the Dashboards hub.
 */

export const meta = { title: "ClickHouse metrics", kind: "lib" };

export function esc(v) {
  return String(v).replace(/\\/g, "\\\\").replace(/"/g, '\\"');
}

export function jobSel(job = "kive_clickhouse") {
  return `kive_job="${esc(job)}"`;
}

export function byHost(expr) {
  return `label_replace(${expr}, "host", "$1", "instance", "([^:]+):.*")`;
}

export function upExpr(job) {
  return `up{${jobSel(job)}}`;
}

export function diskFreePctExpr(job) {
  const j = jobSel(job);
  return `(
    ClickHouseAsyncMetrics_FilesystemMainPathAvailableBytes{${j}}
    / ClickHouseAsyncMetrics_FilesystemMainPathTotalBytes{${j}}
  ) * 100 and ClickHouseAsyncMetrics_FilesystemMainPathTotalBytes{${j}} > 0`;
}

export function memoryPctExpr(job) {
  return `(
    ClickHouseMetrics_MemoryTracking{${jobSel(job)}}
    / ClickHouseAsyncMetrics_CGroupMemoryTotal{${jobSel(job)}}
  ) * 100`;
}

export function partsExpr(job) {
  return `ClickHouseAsyncMetrics_MaxPartCountForPartition{${jobSel(job)}}`;
}

export function queryErrorRateExpr(job) {
  return `rate(ClickHouseProfileEvents_FailedQuery{${jobSel(job)}}[5m])`;
}

export function readonlyExpr(job) {
  return `ClickHouseMetrics_ReadonlyReplica{${jobSel(job)}}`;
}

export function backupSel(job) {
  return `${jobSel(job)},kive_component="backup"`;
}

export function backupUpExpr(job) {
  return `up{${backupSel(job)}}`;
}

export function backupPresentExpr(job) {
  return `kive_backup_present{${backupSel(job)}}`;
}

export function backupRunningExpr(job) {
  return `kive_backup_running{${backupSel(job)}}`;
}

export function backupAgeExpr(job) {
  const s = backupSel(job);
  return `(time() - kive_backup_last_success_timestamp_seconds{${s}}) / 3600 and kive_backup_last_success_timestamp_seconds{${s}} > 0`;
}

export function seriesPalette() {
  return ["#3b82f6", "#22c55e", "#f59e0b", "#ef4444", "#8b5cf6", "#06b6d4"];
}

export function stripPort(instance) {
  const s = String(instance || "");
  const i = s.lastIndexOf(":");
  return i > 0 ? s.slice(0, i) : s;
}
