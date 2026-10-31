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

// secrets.go requests a staged rotation. Deploy finishes it after readiness
// (engine FinishSecretRotations) once /-/healthy accepts the new password.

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
