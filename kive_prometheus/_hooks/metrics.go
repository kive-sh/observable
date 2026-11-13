//go:build !public

// This is free and unencumbered software released into the public domain.
// Anyone is free to copy, modify, publish, use, and distribute this software.
// See the LICENSE file (The Unlicense).

package main

import (
	"encoding/base64"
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

func requireGauge(rawURL, name string, want float64, headers map[string]string, tls *kivewasm.HTTPProxyTLS) error {
	body, err := getExposition(rawURL, headers, tls)
	if err != nil {
		return err
	}
	if !gaugeMatch(body, name, func(v float64) bool { return v == want }) {
		return fmt.Errorf("%s: %s is not %g", rawURL, name, want)
	}
	return nil
}

func promWorkers() ([]string, error) {
	raw, err := kivewasm.NewClient().GetStoreValue("kive/job/"+job(), "workers", 0)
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

func backupListenPort() (int, error) {
	raw, err := kivewasm.NewClient().GetStoreValue("kive/bucket", job()+"_port_backup", 0)
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(strings.TrimSpace(raw))
}

func runMetricsCheck() int {
	list, err := promWorkers()
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s metrics: %v\n", job(), err)
		return 1
	}
	if len(list) == 0 {
		fmt.Fprintf(os.Stderr, "%s metrics: no workers\n", job())
		return 1
	}
	password, err := secret("admin_password")
	if err != nil || password == "" {
		fmt.Fprintf(os.Stderr, "%s metrics: admin_password missing\n", job())
		return 1
	}
	https, err := httpsPort()
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s metrics: %v\n", job(), err)
		return 1
	}
	backup, err := backupListenPort()
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s metrics: %v\n", job(), err)
		return 1
	}
	auth := base64.StdEncoding.EncodeToString([]byte(adminUser() + ":" + password))
	headers := map[string]string{"Authorization": "Basic " + auth}
	tls := &kivewasm.HTTPProxyTLS{CA: "bucket"}
	for _, host := range list {
		rawURL := fmt.Sprintf("https://%s:%d/metrics", host, https)
		if err := requireGauge(rawURL, "prometheus_ready", 1, headers, tls); err != nil {
			fmt.Fprintf(os.Stderr, "%s metrics: %v\n", job(), err)
			return 1
		}
		rawURL = fmt.Sprintf("http://%s:%d/metrics", host, backup)
		if err := requireExposition(rawURL, nil, nil); err != nil {
			fmt.Fprintf(os.Stderr, "%s metrics: %v\n", job(), err)
			return 1
		}
	}
	logf("metrics ok")
	return 0
}
