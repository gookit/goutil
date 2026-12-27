//go:build go1.20

package cmdr

import "os/exec"

// bindCancel makes the Cancel func of a copied command kill its own process.
//
// The func set by exec.CommandContext uses the command it was created for.
func bindCancel(ec *exec.Cmd) {
	if ec.Cancel != nil {
		ec.Cancel = func() error { return ec.Process.Kill() }
	}
}
