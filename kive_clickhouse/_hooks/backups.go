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

// backups.go lists backup runs on the nfs path or under the s3 prefix.

func listBackups() int {
	if !kivewasm.IsOneShot() {
		return 0
	}
	name := kivewasm.JobName()
	if err := printBackups(name); err != nil {
		fmt.Fprintf(os.Stderr, "%s list backups failed: %v\n", name, err)
		return 1
	}
	return 0
}

func printBackups(name string) error {
	enabled, err := jobSetting(name, "backup")
	if err != nil {
		return err
	}
	repo, err := jobSetting(name, "backup_repo_type")
	if err != nil {
		return err
	}
	kind, off, err := repoKind(enabled, repo)
	if err != nil {
		return err
	}
	if off {
		fmt.Printf("backups: off\n")
		return nil
	}
	client := kivewasm.NewClient()
	raw, err := client.GetStoreValue("kive/job/"+name, "workers", 0)
	if err != nil {
		return err
	}
	host := ""
	for _, part := range strings.Split(raw, ",") {
		if part = strings.TrimSpace(part); part != "" {
			host = part
			break
		}
	}
	if host == "" {
		return fmt.Errorf("no workers in kive/job/%s", name)
	}
	bucketID, err := client.GetStoreValue("kive/bucket", "bucket_id", 0)
	if err != nil {
		return err
	}
	bucketID = strings.TrimSpace(bucketID)
	if bucketID == "" {
		return fmt.Errorf("kive/bucket bucket_id is empty")
	}
	dir := fmt.Sprintf("/opt/kive/%s/jobs/%s", bucketID, name)
	script, err := listRunsScript(name, kind, dir)
	if err != nil {
		return err
	}
	result, err := client.RunSSH(host, "bash -lc "+posixQuote(script), "", 60)
	if err != nil {
		return err
	}
	if result.ExitCode != 0 {
		errText := strings.Join(strings.Fields(result.Stdout+"\n"+result.Stderr), " ")
		if len(errText) > 300 {
			errText = errText[:300]
		}
		return fmt.Errorf("%s: exit %d: %s", host, result.ExitCode, errText)
	}
	var runs []string
	for _, line := range strings.Split(result.Stdout, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			runs = append(runs, line)
		}
	}
	fmt.Printf("source: %s\n", kind)
	if len(runs) == 0 {
		fmt.Printf("backups: none\n")
		return nil
	}
	fmt.Printf("backups:\n")
	for _, run := range runs {
		fmt.Printf("  %s\n", run)
	}
	return nil
}

func listRunsScript(name, kind, dir string) (string, error) {
	if kind == "nfs" {
		path, err := jobSetting(name, "backup_nfs_path")
		if err != nil {
			return "", err
		}
		if !strings.HasPrefix(path, "/") {
			return "", fmt.Errorf("backup_nfs_path must be absolute")
		}
		return "set -euo pipefail\nfind " + posixQuote(path) + " -mindepth 1 -maxdepth 1 -type d ! -name '*.part' -printf '%f\\n' 2>/dev/null | sort -r\n", nil
	}
	return "set -euo pipefail\ncd " + posixQuote(dir) + "\n. ./backup-env.sh\ns3_env\npython3 ./backup-s3.py runs | sort -r\n", nil
}

// repoKind maps backup and backup_repo_type to nfs or s3. backup false, none,
// and empty are off.
func repoKind(backup, repoType string) (string, bool, error) {
	switch b := strings.ToLower(strings.TrimSpace(backup)); b {
	case "", "true":
	case "false":
		return "", true, nil
	default:
		return "", false, fmt.Errorf("backup must be true or false, not %q", b)
	}
	switch kind := strings.ToLower(strings.TrimSpace(repoType)); kind {
	case "", "none":
		return "", true, nil
	case "nfs", "s3":
		return kind, false, nil
	default:
		return "", false, fmt.Errorf("backup_repo_type must be none, nfs, or s3, not %q", kind)
	}
}

func jobSetting(name, key string) (string, error) {
	value, err := kivewasm.NewClient().LookupStoreValue("vars/bucket/job/"+name, key, 0)
	if err != nil {
		return "", fmt.Errorf("vars/bucket/job/%s %s: %w", name, key, err)
	}
	return strings.TrimSpace(value), nil
}

func posixQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'"'"'`) + "'"
}
