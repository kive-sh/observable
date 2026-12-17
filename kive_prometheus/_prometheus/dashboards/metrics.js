// Copyright 2025 Kiruba Sankar Swaminathan. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

/**
 * Prometheus PromQL helpers for Observe dashboard plugins.
 * Shared lib module (kind: lib) — not listed on the Dashboards hub.
 */

export const meta = { title: "Prometheus metrics", kind: "lib" };

export function esc(v) {
  return String(v).replace(/\\/g, "\\\\").replace(/"/g, '\\"');
}

export function jobSel(job) {
  if (!job) throw new Error("dashboard job is required");
  return `kive_job="${esc(job)}"`;
}

export function byHost(expr) {
  return `label_replace(${expr}, "host", "$1", "instance", "([^:]+):.*")`;
}

export function selfUpExpr(job) {
  const j = jobSel(job);
  return `up{${j}} unless up{${j},kive_component="backup"}`;
}

export function reloadOkExpr(job) {
  return `prometheus_config_last_reload_successful{${jobSel(job)}}`;
}

export function headSeriesExpr(job) {
  return `prometheus_tsdb_head_series{${jobSel(job)}}`;
}

export function scrapeDurationExpr(job) {
  return `scrape_duration_seconds{${jobSel(job)}}`;
}

export function tsdbReloadFailExpr(job) {
  return `increase(prometheus_tsdb_reloads_failures_total{${jobSel(job)}}[15m])`;
}

export function ruleFailExpr(job) {
  return `increase(prometheus_rule_evaluation_failures_total{${jobSel(job)}}[15m])`;
}

export function walCorruptExpr(job) {
  return `increase(prometheus_tsdb_wal_corruptions_total{${jobSel(job)}}[15m])`;
}

export function compactionFailExpr(job) {
  return `increase(prometheus_tsdb_compactions_failed_total{${jobSel(job)}}[15m])`;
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
