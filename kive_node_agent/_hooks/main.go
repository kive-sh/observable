// This is free and unencumbered software released into the public domain.
// Anyone is free to copy, modify, publish, use, and distribute this software.
// See the LICENSE file (The Unlicense).

package main

import (
	"fmt"
	"os"
	"strings"

	"kivewasm"
)

func main() {
	code := 0
	switch kivewasm.HookName() {
	case "hook_plan_order":
		code = planOrder()
	case "hook_ensure_secrets":
		code = ensureSecrets()
	default:
		fmt.Fprintf(os.Stderr, "unknown hook %s\n", kivewasm.HookName())
		code = 1
	}
	os.Exit(code)
}

func clickhouseJob() string {
	job := kivewasm.JobName()
	name, err := kivewasm.NewClient().LookupStoreValue("vars/bucket/job/"+job, "clickhouse_job")
	if err != nil || strings.TrimSpace(name) == "" {
		return "kive_clickhouse"
	}
	return strings.TrimSpace(name)
}

func planOrder() int {
	ch := clickhouseJob()
	workers, err := kivewasm.NewClient().GetStoreValue("kive/job/"+ch, "workers")
	if err != nil {
		fmt.Fprintf(os.Stderr, "kive_node_agent plan_order: cannot read %s workers: %v\n", ch, err)
		return 1
	}
	workers = strings.TrimSpace(workers)
	if workers == "" {
		fmt.Fprintf(os.Stderr, "kive_node_agent plan_order: no workers in kive/job/%s\n", ch)
		return 1
	}
	fmt.Printf("kive_node_agent plan_order: %s workers ok (%s)\n", ch, workers)
	return 0
}

func ensureSecrets() int {
	if !kivewasm.IsOneShot() {
		return 0
	}
	client := kivewasm.NewClient()
	job := kivewasm.JobName()
	existing, err := client.LookupStoreValue("secrets/job/"+job, "clickhouse_password")
	if err != nil {
		fmt.Fprintf(os.Stderr, "secret setup failed (%v)\n", err)
		return 1
	}
	if existing != "" {
		fmt.Printf("clickhouse_password already present in secrets/job/%s\n", job)
		return 0
	}
	ch := clickhouseJob()
	password, err := client.LookupStoreValue("secrets/job/"+ch, "clickhouse_password")
	if err != nil {
		fmt.Fprintf(os.Stderr, "secret setup failed (%v)\n", err)
		return 1
	}
	if password == "" {
		fmt.Fprintf(os.Stderr, "missing secrets/job/%s/clickhouse_password — run kive build (or hooks) for %s first\n", ch, ch)
		return 1
	}
	if err := client.PutJobSecret("clickhouse_password", password); err != nil {
		fmt.Fprintf(os.Stderr, "secret setup failed (%v)\n", err)
		return 1
	}
	fmt.Printf("copied clickhouse_password from secrets/job/%s\n", ch)
	return 0
}
