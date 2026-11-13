//go:build !public

// This is free and unencumbered software released into the public domain.
// Anyone is free to copy, modify, publish, use, and distribute this software.
// See the LICENSE file (The Unlicense).

package main

import "testing"

func TestExpositionHasSample(t *testing.T) {
	if !expositionHasSample("# HELP ClickHouseMetrics_Query\nClickHouseMetrics_Query 1\n") {
		t.Fatal("expected a sample line")
	}
	if expositionHasSample("# HELP only\n\n# TYPE x counter\n") {
		t.Fatal("comments are not samples")
	}
	if expositionHasSample("   \n") {
		t.Fatal("blank body")
	}
}

func TestUptimePresent(t *testing.T) {
	if !metricPresent("ClickHouseAsyncMetrics_Uptime 12\n", "ClickHouseAsyncMetrics_Uptime") {
		t.Fatal("expected async uptime")
	}
	if !metricPresent("ClickHouseMetrics_Uptime 12\n", "ClickHouseMetrics_Uptime") {
		t.Fatal("expected legacy uptime")
	}
	if metricPresent("ClickHouseMetrics_Query 1\n", "ClickHouseAsyncMetrics_Uptime") {
		t.Fatal("query count is not uptime")
	}
	if !metricPresent("ClickHouseAsyncMetrics_Uptime{host=\"a\"} 1\n", "ClickHouseAsyncMetrics_Uptime") {
		t.Fatal("expected a labeled uptime")
	}
	body := "ClickHouseAsyncMetrics_Uptime 12\n"
	found := false
	for _, name := range uptimeMetricNames {
		if metricPresent(body, name) {
			found = true
		}
	}
	if !found {
		t.Fatal("async uptime should satisfy the check")
	}
}
