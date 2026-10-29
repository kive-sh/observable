// This is free and unencumbered software released into the public domain.
// Anyone is free to copy, modify, publish, use, and distribute this software.
// See the LICENSE file (The Unlicense).

package main

import (
	"encoding/base64"
	"fmt"
	"os"

	"kivewasm"
)

// health.go checks Prometheus /-/healthy with the admin password.

func healthy(username, password, host string, port int) bool {
	url := fmt.Sprintf("https://%s:%d/-/healthy", host, port)
	auth := base64.StdEncoding.EncodeToString([]byte(username + ":" + password))
	out, err := kivewasm.NewClient().HTTPRequest("GET", url, map[string]string{
		"Authorization": "Basic " + auth,
	}, "", 10, &kivewasm.HTTPProxyTLS{CA: "bucket"})
	if err != nil || out == nil {
		return false
	}
	return out.StatusCode == 200
}

func health() int {
	password, err := secret("admin_password")
	if err != nil || password == "" {
		fmt.Fprintf(os.Stderr, "admin_password missing in secrets/job/%s\n", job())
		return 1
	}
	port, err := httpsPort()
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s health check failed: %v\n", job(), err)
		return 1
	}
	host := kivewasm.AllocationIP()
	url := fmt.Sprintf("https://%s:%d/-/healthy", host, port)
	auth := base64.StdEncoding.EncodeToString([]byte(adminUser() + ":" + password))
	out, err := kivewasm.NewClient().HTTPRequest("GET", url, map[string]string{
		"Authorization": "Basic " + auth,
	}, "", 10, &kivewasm.HTTPProxyTLS{CA: "bucket"})
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s health check failed on %s: %v\n", job(), url, err)
		return 1
	}
	if out.StatusCode != 200 {
		msg := out.Error
		if msg == "" {
			msg = fmt.Sprintf("status %d want 200", out.StatusCode)
		}
		fmt.Fprintf(os.Stderr, "%s health check failed on %s: %s\n", job(), url, msg)
		return 1
	}
	return 0
}
