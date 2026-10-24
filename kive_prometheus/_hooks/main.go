// This is free and unencumbered software released into the public domain.
// Anyone is free to copy, modify, publish, use, and distribute this software.
// See the LICENSE file (The Unlicense).

package main

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"os"
	"strconv"
	"strings"

	"golang.org/x/crypto/bcrypt"
	"kivewasm"
)

func main() {
	var code int
	switch kivewasm.HookName() {
	case "hook_ensure_secrets":
		code = ensureSecrets()
	case "hook_rotate_password":
		code = rotatePassword()
	case "hook_health_check":
		code = health()
	default:
		fmt.Fprintf(os.Stderr, "unknown hook %s\n", kivewasm.HookName())
		code = 1
	}
	os.Exit(code)
}

func job() string { return kivewasm.JobName() }

func logf(format string, args ...any) {
	fmt.Printf("["+job()+"] "+format+"\n", args...)
}

func secret(key string) (string, error) {
	return kivewasm.NewClient().LookupStoreValue("secrets/job/"+job(), key)
}

func putSecret(key, value string) error {
	return kivewasm.NewClient().PutJobSecret(key, value)
}

func deleteSecret(key string) error {
	err := kivewasm.NewClient().DeleteJobSecret(key)
	if err == nil || strings.Contains(err.Error(), "KV get operation failed") {
		return nil
	}
	return err
}

func primaryIP() (string, error) {
	raw, err := kivewasm.NewClient().GetStoreValue("kive/job/"+job(), "worker_0")
	return strings.TrimSpace(raw), err
}

func leaderOnly() (bool, error) {
	me := strings.TrimSpace(kivewasm.AllocationIP())
	primary, err := primaryIP()
	if err != nil {
		return false, err
	}
	return me == "" || me == primary, nil
}

func sha(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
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
	raw, err := kivewasm.NewClient().GetStoreValue("kive/bucket", job()+"_port_http")
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(strings.TrimSpace(raw))
}

func bcryptHash(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	if err != nil {
		return "", err
	}
	return strings.Replace(string(hash), "$2a$", "$2y$", 1), nil
}

func tokenURLSafe(n int) (string, error) {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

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

func ensureSecrets() int {
	leader, err := leaderOnly()
	if err != nil {
		logf("secret setup failed (%v)", err)
		return 1
	}
	if !leader {
		return 0
	}
	event := kivewasm.HookEvent()
	switch event {
	case "pre_deploy":
		err = stageRotation()
	case "post_deploy":
		err = finishRotation()
	default:
		created, fillErr := fillMissing()
		if fillErr != nil {
			err = fillErr
			break
		}
		if len(created) > 0 {
			logf("generated secrets: %s", strings.Join(created, ", "))
		} else {
			logf("secrets already present in secrets/job/%s", job())
		}
	}
	if err != nil {
		logf("secret setup failed (%v)", err)
		return 1
	}
	return 0
}

func fillMissing() ([]string, error) {
	var created []string
	username, err := secret("admin_username")
	if err != nil {
		return nil, err
	}
	if username == "" {
		username = "prometheus"
		if err := putSecret("admin_username", username); err != nil {
			return nil, err
		}
		created = append(created, "admin_username")
	}
	password, err := secret("admin_password")
	if err != nil {
		return nil, err
	}
	passwordCreated := false
	if password == "" {
		password, err = tokenURLSafe(24)
		if err != nil {
			return nil, err
		}
		if err := putSecret("admin_password", password); err != nil {
			return nil, err
		}
		created = append(created, "admin_password")
		passwordCreated = true
	}
	existingHash, err := secret("admin_password_bcrypt")
	if err != nil {
		return nil, err
	}
	if passwordCreated || existingHash == "" {
		hash, err := bcryptHash(password)
		if err != nil {
			return nil, err
		}
		if err := putSecret("admin_password_bcrypt", hash); err != nil {
			return nil, err
		}
		created = append(created, "admin_password_bcrypt")
	}
	extra, err := rememberHash(password)
	if err != nil {
		return nil, err
	}
	return append(created, extra...), nil
}

func rememberHash(password string) ([]string, error) {
	var created []string
	digest := sha(password)
	current, err := secret("admin_password_sha256")
	if err != nil {
		return nil, err
	}
	if current != digest {
		if err := putSecret("admin_password_sha256", digest); err != nil {
			return nil, err
		}
		created = append(created, "admin_password_sha256")
	}
	flag := rotateFlag()
	applied, err := secret("admin_password_applied")
	if err != nil {
		return nil, err
	}
	if flag != "requested" && flag != "staged" && applied == "" {
		if err := putSecret("admin_password_applied", digest); err != nil {
			return nil, err
		}
		created = append(created, "admin_password_applied")
	}
	return created, nil
}

func stageRotation() error {
	flag := rotateFlag()
	if flag != "requested" && flag != "staged" {
		return nil
	}
	if flag == "staged" {
		password, err := secret("admin_password")
		if err != nil {
			return err
		}
		if password == "" {
			return fmt.Errorf("missing secrets/job/%s/admin_password", job())
		}
		digest := sha(password)
		current, err := secret("admin_password_sha256")
		if err != nil {
			return err
		}
		if current != digest {
			if err := putSecret("admin_password_sha256", digest); err != nil {
				return err
			}
		}
		logf("password rotation already staged")
		return nil
	}
	current, err := secret("admin_password")
	if err != nil {
		return err
	}
	if current != "" {
		if err := putSecret("admin_password_previous", current); err != nil {
			return err
		}
	}
	password, err := tokenURLSafe(24)
	if err != nil {
		return err
	}
	hash, err := bcryptHash(password)
	if err != nil {
		return err
	}
	if err := putSecret("admin_password", password); err != nil {
		return err
	}
	if err := putSecret("admin_password_sha256", sha(password)); err != nil {
		return err
	}
	if err := putSecret("admin_password_bcrypt", hash); err != nil {
		return err
	}
	if err := putSecret("rotate_password", "staged"); err != nil {
		return err
	}
	logf("staged new admin password")
	return nil
}

func finishRotation() error {
	if rotateFlag() != "staged" || os.Getenv("KIVE_DEPLOY_DRY_RUN") == "1" {
		return nil
	}
	password, err := secret("admin_password")
	if err != nil {
		return err
	}
	host := strings.TrimSpace(kivewasm.AllocationIP())
	if host == "" {
		host, err = primaryIP()
		if err != nil {
			return err
		}
	}
	port, err := httpsPort()
	if err != nil {
		return err
	}
	if password == "" || !healthy(adminUser(), password, host, port) {
		return fmt.Errorf("new admin password was not accepted by /-/healthy")
	}
	if err := putSecret("admin_password_applied", sha(password)); err != nil {
		return err
	}
	if err := deleteSecret("admin_password_previous"); err != nil {
		return err
	}
	if err := deleteSecret("rotate_password"); err != nil {
		return err
	}
	logf("password rotation applied")
	return nil
}

func rotatePassword() int {
	me := strings.TrimSpace(kivewasm.AllocationIP())
	primary, err := primaryIP()
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s rotate_password failed: %v\n", job(), err)
		return 1
	}
	if me != "" && me != primary {
		return 0
	}
	flag := rotateFlag()
	switch flag {
	case "requested":
		logf("password rotation already requested")
		return 0
	case "staged":
		logf("password rotation already staged; next deploy will finish it")
		return 0
	}
	if err := putSecret("rotate_password", "requested"); err != nil {
		fmt.Fprintf(os.Stderr, "%s rotate_password failed: %v\n", job(), err)
		return 1
	}
	logf("password rotation requested; next deploy will update passwords")
	return 0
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
