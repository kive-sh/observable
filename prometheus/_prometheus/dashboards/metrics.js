// Copyright 2025 Kiruba Sankar Swaminathan. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

/**
 * Prometheus self-monitor PromQL + series colors for Observe dashboard plugins.
 * Shared lib module (kind: lib) — not listed on the Monitoring hub.
 */

export const meta = { title: "Prometheus metrics", kind: "lib" };

export const PROM_JOB = "prometheus";
export const WINDOW_15M = "15m";

export function escInstance(instance) {
  return String(instance).replace(/\\/g, "\\\\").replace(/"/g, '\\"');
}

export function jobSel(job = PROM_JOB) {
  return `kive_job="${String(job).replace(/\\/g, "\\\\").replace(/"/g, '\\"')}"`;
}

export function byHost(expr) {
  return `label_replace(${expr}, "host", "$1", "instance", "([^:]+):.*")`;
}

export function formatSeconds(v) {
  if (!isFinite(v)) return "—";
  if (v < 0.001) return "<1 ms";
  if (v < 1) return `${(v * 1000).toFixed(0)} ms`;
  return `${v.toFixed(v >= 10 ? 1 : 2)} s`;
}

export function formatSecondsAxis(v) {
  if (!isFinite(v) || v <= 0) return "0";
  return v < 1 ? `${Math.round(v * 1000)}ms` : `${v.toFixed(1)}s`;
}

export function upExpr(job = PROM_JOB) {
  return `up{${jobSel(job)}}`;
}

export function reloadExpr(job = PROM_JOB) {
  return `prometheus_config_last_reload_successful{${jobSel(job)}}`;
}

export function seriesExpr(job = PROM_JOB) {
  return `prometheus_tsdb_head_series{${jobSel(job)}}`;
}

export function scrapeExpr(job = PROM_JOB) {
  return `scrape_duration_seconds{${jobSel(job)}}`;
}

export function rulesFailuresExpr(job = PROM_JOB) {
  return `increase(prometheus_rule_evaluation_failures_total{${jobSel(job)}}[${WINDOW_15M}])`;
}

export function tsdbReloadFailuresExpr(job = PROM_JOB) {
  return `increase(prometheus_tsdb_reloads_failures_total{${jobSel(job)}}[${WINDOW_15M}])`;
}

export const PROM_COLORS = {
  series: {
    light: { a: "#2563EB", b: "#7C3AED", c: "#059669", d: "#E11D48", e: "#F59E0B" },
    dark: { a: "#60A5FA", b: "#A78BFA", c: "#34D399", d: "#FB7185", e: "#FBBF24" },
  },
};

export function pickThemeColors(map) {
  const theme = document.documentElement.getAttribute("data-theme") === "dark" ? "dark" : "light";
  return map[theme] || map.light || map;
}

export function seriesPalette() {
  return Object.values(pickThemeColors(PROM_COLORS.series));
}
