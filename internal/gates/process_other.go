//go:build !unix

package gates

import "os/exec"

// CommandContext cancels the direct child on these platforms.
func isolate(*exec.Cmd) {}
