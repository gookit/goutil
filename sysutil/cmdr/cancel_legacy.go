//go:build !go1.20

package cmdr

import "os/exec"

// bindCancel does nothing, exec.Cmd has no Cancel func before go1.20.
func bindCancel(_ *exec.Cmd) {}
