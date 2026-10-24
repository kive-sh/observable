// This is free and unencumbered software released into the public domain.
// Anyone is free to copy, modify, publish, use, and distribute this software.
// See the LICENSE file (The Unlicense).

package main

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"kivewasm"
)

func main() {
	code := 0
	switch kivewasm.HookName() {
	case "hook_ensure_secrets":
		code = ensureSecrets()
	case "hook_list_backups":
		code = listBackups()
	default:
		fmt.Fprintf(os.Stderr, "unknown hook %s\n", kivewasm.HookName())
		code = 1
	}
	os.Exit(code)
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
	password, err := tokenURLSafe(24)
	if err != nil {
		fmt.Fprintf(os.Stderr, "secret setup failed (%v)\n", err)
		return 1
	}
	if err := client.PutJobSecret("clickhouse_password", password); err != nil {
		fmt.Fprintf(os.Stderr, "secret setup failed (%v)\n", err)
		return 1
	}
	fmt.Printf("generated secrets: clickhouse_password\n")
	return 0
}

func listBackups() int {
	if !kivewasm.IsOneShot() {
		return 0
	}
	name := kivewasm.JobName()
	enabled, err := backupsEnabled(name)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s list backups failed: %v\n", name, err)
		return 1
	}
	if !enabled {
		fmt.Printf("backups: off\n")
		return 0
	}
	client := kivewasm.NewClient()
	raw, err := client.GetStoreValue("kive/job/"+name, "workers")
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s list backups failed: %v\n", name, err)
		return 1
	}
	var hosts []string
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part != "" {
			hosts = append(hosts, part)
		}
	}
	bucketID, err := client.GetStoreValue("kive/bucket", "bucket_id")
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s list backups failed: %v\n", name, err)
		return 1
	}
	bucketID = strings.TrimSpace(bucketID)
	if len(hosts) == 0 {
		fmt.Fprintf(os.Stderr, "no workers in kive/job/%s\n", name)
		return 1
	}
	if bucketID == "" {
		fmt.Fprintf(os.Stderr, "kive/bucket bucket_id is empty\n")
		return 1
	}
	root := fmt.Sprintf("/opt/kive/%s/jobs/%s/data/clickhouse/backups", bucketID, name)
	failed := false
	for _, host := range hosts {
		script := fmt.Sprintf("set -euo pipefail\nroot=%s\n[ -d \"$root\" ] || exit 0\nfor dir in \"$root\"/kive-*; do\n  [ -d \"$dir\" ] || continue\n  stat -c '%%Y %%n' \"$dir\"\ndone\n", posixQuote(root))
		result, err := client.RunSSH(host, "bash -lc "+posixQuote(script), "", 30)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s list backups failed on %s: %v\n", name, host, err)
			failed = true
			continue
		}
		if result.ExitCode != 0 {
			errText := strings.Join(strings.Fields(result.Stdout+"\n"+result.Stderr), " ")
			if len(errText) > 300 {
				errText = errText[:300]
			}
			fmt.Fprintf(os.Stderr, "%s list backups failed on %s: exit %d: %s\n", name, host, result.ExitCode, errText)
			failed = true
			continue
		}
		lines, err := backupLines(result.Stdout)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s list backups failed on %s: %v\n", name, host, err)
			failed = true
			continue
		}
		fmt.Printf("source: %s (local)\n", host)
		if len(lines) == 0 {
			fmt.Printf("backups: none\n")
			continue
		}
		fmt.Printf("backups:\n")
		for _, line := range lines {
			fmt.Printf("  %s\n", line)
		}
	}
	if failed {
		return 1
	}
	return 0
}

func backupsEnabled(name string) (bool, error) {
	raw, err := kivewasm.NewClient().LookupStoreValue("vars/bucket/job/"+name, "backup")
	if err != nil {
		return false, err
	}
	raw = strings.ToLower(strings.TrimSpace(raw))
	switch raw {
	case "", "true":
		return true, nil
	case "false":
		return false, nil
	default:
		return false, fmt.Errorf("backup must be true or false, not %q", raw)
	}
}

func backupLines(stdout string) ([]string, error) {
	type item struct {
		epoch int64
		line  string
	}
	var found []item
	for _, raw := range strings.Split(stdout, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		epochText, path, ok := strings.Cut(line, " ")
		if !ok {
			return nil, fmt.Errorf("bad stat line %q", line)
		}
		epoch, err := strconv.ParseInt(epochText, 10, 64)
		if err != nil {
			return nil, err
		}
		path = strings.TrimRight(path, "/")
		name := path
		if i := strings.LastIndex(path, "/"); i >= 0 {
			name = path[i+1:]
		}
		stamp := time.Unix(epoch, 0).UTC().Format("2006-01-02T15:04:05Z")
		found = append(found, item{epoch: epoch, line: fmt.Sprintf("%s  mtime=%s", name, stamp)})
	}
	sort.Slice(found, func(i, j int) bool { return found[i].epoch > found[j].epoch })
	out := make([]string, len(found))
	for i, item := range found {
		out[i] = item.line
	}
	return out, nil
}

func tokenURLSafe(n int) (string, error) {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func posixQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'"'"'`) + "'"
}
