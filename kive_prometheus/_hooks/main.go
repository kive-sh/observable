// Copyright 2026 Kiruba Sankar Swaminathan
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"os"

	"kivewasm"
)

func main() {
	var code int
	switch kivewasm.HookName() {
	case "hook_rotate_password":
		code = rotatePassword()
	case "hook_health_check":
		code = health()
	default:
		extra, ok := dispatchExtra(kivewasm.HookName())
		if !ok {
			fmt.Fprintf(os.Stderr, "unknown hook %s\n", kivewasm.HookName())
			code = 1
			break
		}
		code = extra
	}
	os.Exit(code)
}
