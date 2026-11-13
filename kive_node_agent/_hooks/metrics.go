//go:build !public

// This is free and unencumbered software released into the public domain.
// Anyone is free to copy, modify, publish, use, and distribute this software.
// See the LICENSE file (The Unlicense).

package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"kivewasm"
)

func expositionHasSample(body string) bool {
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		return true
	}
	return false
}

func metricName(line string) string {
	if i := strings.IndexAny(line, " {"); i >= 0 {
		return line[:i]
	}
	return line
}

func gaugeMatch(body, name string, accept func(float64) bool) bool {
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) == 0 || metricName(fields[0]) != name {
			continue
		}
		value, err := strconv.ParseFloat(fields[len(fields)-1], 64)
		if err != nil {
			continue
		}
		if accept(value) {
			return true
		}
	}
	return false
}

func getExposition(rawURL string, headers map[string]string, tls *kivewasm.HTTPProxyTLS) (string, error) {
	// The agent serves one scrape at a time and answers the rest with 503.
	// This check runs on every allocation, so the extra callers have to wait.
	var last error
	for attempt := 0; attempt < 15; attempt++ {
		if attempt > 0 {
			time.Sleep(time.Second)
		}
		body, status, err := getExpositionOnce(rawURL, headers, tls)
		if err != nil {
			return "", err
		}
		if status == 200 {
			return body, nil
		}
		last = fmt.Errorf("%s: status %d", rawURL, status)
		if status != 503 {
			return "", last
		}
	}
	return "", last
}

func getExpositionOnce(rawURL string, headers map[string]string, tls *kivewasm.HTTPProxyTLS) (string, int, error) {
	res, err := kivewasm.NewClient().HTTPRequest("GET", rawURL, headers, "", 10, tls)
	if err != nil {
		return "", 0, fmt.Errorf("%s: %w", rawURL, err)
	}
	if res == nil {
		return "", 0, fmt.Errorf("%s: empty response", rawURL)
	}
	if res.StatusCode != 200 {
		msg := strings.TrimSpace(res.Error)
		if msg != "" {
			return "", res.StatusCode, fmt.Errorf("%s: %s", rawURL, msg)
		}
		return "", res.StatusCode, nil
	}
	return res.Body, res.StatusCode, nil
}

func requireAgent(rawURL string) error {
	body, err := getExposition(rawURL, nil, nil)
	if err != nil {
		return err
	}
	for _, name := range []string{"kive_node_agent_docker_up", "kive_node_agent_clickhouse_up"} {
		if !gaugeMatch(body, name, func(v float64) bool { return v == 1 }) {
			return fmt.Errorf("%s: %s is not 1", rawURL, name)
		}
	}
	return nil
}

func agentJob() string { return kivewasm.JobName() }

func agentWorkers() ([]string, error) {
	raw, err := kivewasm.NewClient().GetStoreValue("kive/job/"+agentJob(), "workers", 0)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return out, nil
}

func agentMetricsPort() (int, error) {
	raw, err := kivewasm.NewClient().GetStoreValue("kive/bucket", agentJob()+"_port_metrics", 0)
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(strings.TrimSpace(raw))
}

func runMetricsCheck() int {
	list, err := agentWorkers()
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s metrics: %v\n", agentJob(), err)
		return 1
	}
	if len(list) == 0 {
		fmt.Fprintf(os.Stderr, "%s metrics: no workers\n", agentJob())
		return 1
	}
	port, err := agentMetricsPort()
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s metrics: %v\n", agentJob(), err)
		return 1
	}
	for _, host := range list {
		rawURL := fmt.Sprintf("http://%s:%d/metrics", host, port)
		if err := requireAgent(rawURL); err != nil {
			fmt.Fprintf(os.Stderr, "%s metrics: %v\n", agentJob(), err)
			return 1
		}
	}
	fmt.Printf("[%s] metrics ok\n", agentJob())
	return 0
}
