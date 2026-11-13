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

func metricPresent(body, name string) bool {
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) > 0 && metricName(fields[0]) == name {
			return true
		}
	}
	return false
}

func getExposition(rawURL string, headers map[string]string, tls *kivewasm.HTTPProxyTLS) (string, error) {
	res, err := kivewasm.NewClient().HTTPRequest("GET", rawURL, headers, "", 10, tls)
	if err != nil {
		return "", fmt.Errorf("%s: %w", rawURL, err)
	}
	if res == nil {
		return "", fmt.Errorf("%s: empty response", rawURL)
	}
	if res.StatusCode != 200 {
		msg := strings.TrimSpace(res.Error)
		if msg == "" {
			msg = fmt.Sprintf("status %d", res.StatusCode)
		}
		return "", fmt.Errorf("%s: %s", rawURL, msg)
	}
	return res.Body, nil
}

func requireExposition(rawURL string, headers map[string]string, tls *kivewasm.HTTPProxyTLS) error {
	body, err := getExposition(rawURL, headers, tls)
	if err != nil {
		return err
	}
	if !expositionHasSample(body) {
		return fmt.Errorf("%s: no exposition sample", rawURL)
	}
	return nil
}

func requireMetric(rawURL, name string, headers map[string]string, tls *kivewasm.HTTPProxyTLS) error {
	return requireAnyMetric(rawURL, []string{name}, headers, tls)
}

// uptimeMetricNames are the server-uptime series. ClickHouse 26.8 exports it
// from system.asynchronous_metrics. Older servers exported system.metrics.
var uptimeMetricNames = []string{"ClickHouseAsyncMetrics_Uptime", "ClickHouseMetrics_Uptime"}

func requireAnyMetric(rawURL string, names []string, headers map[string]string, tls *kivewasm.HTTPProxyTLS) error {
	body, err := getExposition(rawURL, headers, tls)
	if err != nil {
		return err
	}
	for _, name := range names {
		if metricPresent(body, name) {
			return nil
		}
	}
	return fmt.Errorf("%s: %s is missing", rawURL, strings.Join(names, " or "))
}

func metricsJob() string { return kivewasm.JobName() }

func metricsLogf(format string, args ...any) {
	fmt.Printf("[%s] %s\n", metricsJob(), fmt.Sprintf(format, args...))
}

func metricsWorkers() ([]string, error) {
	raw, err := kivewasm.NewClient().GetStoreValue("kive/job/"+metricsJob(), "workers", 0)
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

func metricsListenPort(kind string) (int, error) {
	raw, err := kivewasm.NewClient().GetStoreValue("kive/bucket", metricsJob()+"_port_"+kind, 0)
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(strings.TrimSpace(raw))
}

func checkMetricsListen(list []string, kind string) error {
	port, err := metricsListenPort(kind)
	if err != nil {
		return err
	}
	for _, host := range list {
		rawURL := fmt.Sprintf("http://%s:%d/metrics", host, port)
		var err error
		if kind == "backup" {
			err = requireExposition(rawURL, nil, nil)
		} else {
			err = requireAnyMetric(rawURL, uptimeMetricNames, nil, nil)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func runMetricsCheck() int {
	list, err := metricsWorkers()
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s metrics: %v\n", metricsJob(), err)
		return 1
	}
	if len(list) == 0 {
		fmt.Fprintf(os.Stderr, "%s metrics: no workers\n", metricsJob())
		return 1
	}
	for _, kind := range []string{"metrics", "backup"} {
		if err := checkMetricsListen(list, kind); err != nil {
			fmt.Fprintf(os.Stderr, "%s metrics: %v\n", metricsJob(), err)
			return 1
		}
	}
	metricsLogf("metrics ok")
	return 0
}
