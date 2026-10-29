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
	"strconv"
	"strings"

	"golang.org/x/crypto/bcrypt"
	"kivewasm"
)

// store.go reads job secrets, the primary allocation, and the HTTPS port.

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
