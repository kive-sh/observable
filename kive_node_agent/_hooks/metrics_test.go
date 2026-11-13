//go:build !public

// This is free and unencumbered software released into the public domain.
// Anyone is free to copy, modify, publish, use, and distribute this software.
// See the LICENSE file (The Unlicense).

package main

import "testing"

func TestExpositionHasSample(t *testing.T) {
	if !expositionHasSample("# HELP node_cpu_seconds_total\nnode_cpu_seconds_total 1\n") {
		t.Fatal("expected a sample line")
	}
	if expositionHasSample("# HELP only\n\n# TYPE x counter\n") {
		t.Fatal("comments are not samples")
	}
	if expositionHasSample("   \n") {
		t.Fatal("blank body")
	}
}

func TestAgentReached(t *testing.T) {
	up := func(v float64) bool { return v == 1 }
	body := "kive_node_agent_docker_up 1\nkive_node_agent_clickhouse_up{job=\"kive_clickhouse\"} 1\n"
	if !gaugeMatch(body, "kive_node_agent_docker_up", up) || !gaugeMatch(body, "kive_node_agent_clickhouse_up", up) {
		t.Fatal("expected docker and clickhouse up")
	}
	if gaugeMatch("kive_node_agent_docker_up 0\n", "kive_node_agent_docker_up", up) {
		t.Fatal("docker 0 is not reaching the runtime")
	}
	if gaugeMatch("kive_node_agent_clickhouse_up 0\n", "kive_node_agent_clickhouse_up", up) {
		t.Fatal("clickhouse 0 is not reaching clickhouse")
	}
}
