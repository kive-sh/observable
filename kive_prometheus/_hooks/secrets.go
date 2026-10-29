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

// secrets.go creates the admin password and finishes a staged rotation.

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
