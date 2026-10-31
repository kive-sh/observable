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

// plan.go refuses to deploy until the demanded ClickHouse job has workers.

func clickhouseJob() string {
	job := kivewasm.JobName()
	name, err := kivewasm.NewClient().LookupStoreValue("vars/bucket/job/"+job, "clickhouse_job", 0)
	if err != nil || strings.TrimSpace(name) == "" {
		return "kive_clickhouse"
	}
	return strings.TrimSpace(name)
}

func planOrder() int {
	ch := clickhouseJob()
	workers, err := kivewasm.NewClient().GetStoreValue("kive/job/"+ch, "workers", 0)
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
