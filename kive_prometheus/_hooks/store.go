// This is free and unencumbered software released into the public domain.
// Anyone is free to copy, modify, publish, use, and distribute this software.
// See the LICENSE file (The Unlicense).

package main

import (
	"fmt"
	"strconv"
	"strings"

	"kivewasm"
)

// store.go reads job secrets, the primary allocation, and the HTTPS port.

func job() string { return kivewasm.JobName() }

func logf(format string, args ...any) {
	fmt.Printf("["+job()+"] "+format+"\n", args...)
}

func secret(key string) (string, error) {
	return kivewasm.NewClient().LookupStoreValue("secrets/job/"+job(), key, 0)
}

func putSecret(key, value string) error {
	return kivewasm.NewClient().PutJobSecret(key, value)
}

func primaryIP() (string, error) {
	raw, err := kivewasm.NewClient().GetStoreValue("kive/job/"+job(), "worker_0", 0)
	return strings.TrimSpace(raw), err
}

func rotateFlag() string {
	flag, _ := secret("rotate_password")
	return strings.TrimSpace(flag)
}

func adminUser() string {
	name, _ := secret("admin_username")
	if name == "" {
		return "prometheus"
	}
	return name
}

func httpsPort() (int, error) {
	raw, err := kivewasm.NewClient().GetStoreValue("kive/bucket", job()+"_port_http", 0)
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(strings.TrimSpace(raw))
}
