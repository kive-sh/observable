// This is free and unencumbered software released into the public domain.
// Anyone is free to copy, modify, publish, use, and distribute this software.
// See the LICENSE file (The Unlicense).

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
