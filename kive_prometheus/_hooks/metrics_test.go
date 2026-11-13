//go:build !public

// This is free and unencumbered software released into the public domain.
// Anyone is free to copy, modify, publish, use, and distribute this software.
// See the LICENSE file (The Unlicense).

package main

import "testing"

func TestExpositionHasSample(t *testing.T) {
	if !expositionHasSample("# HELP prometheus_build_info\nprometheus_build_info 1\n") {
		t.Fatal("expected a sample line")
	}
	if expositionHasSample("# HELP only\n\n# TYPE x counter\n") {
		t.Fatal("comments are not samples")
	}
	if expositionHasSample("   \n") {
		t.Fatal("blank body")
	}
}

func TestPrometheusReady(t *testing.T) {
	up := func(v float64) bool { return v == 1 }
	if !gaugeMatch("prometheus_build_info 1\nprometheus_ready 1\n", "prometheus_ready", up) {
		t.Fatal("expected prometheus_ready 1")
	}
	if gaugeMatch("prometheus_build_info 1\nprometheus_ready 0\n", "prometheus_ready", up) {
		t.Fatal("prometheus_ready 0 is still starting")
	}
	if !gaugeMatch("prometheus_ready{job=\"kive_prometheus\"} 1\n", "prometheus_ready", up) {
		t.Fatal("expected a labeled prometheus_ready 1")
	}
}
