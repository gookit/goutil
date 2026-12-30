//go:build unix

package syncs_test

import (
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"testing"
	"time"

	"github.com/gookit/goutil/syncs"
)

func TestWaitCloseSignalsStopsNotifications(t *testing.T) {
	// Isolate the signal and any panic in the os/signal delivery goroutine.
	if os.Getenv("GOUTIL_SIGNAL_CHILD") != "1" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestWaitCloseSignalsStopsNotifications$")
		cmd.Env = append(os.Environ(), "GOUTIL_SIGNAL_CHILD=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("second signal after shutdown: %v\n%s", err, out)
		}
		return
	}

	ch := make(chan os.Signal, 1)
	ch <- os.Interrupt
	syncs.WaitCloseSignals(func(os.Signal) {}, ch)

	// A separate subscriber should still receive signals after ch is closed.
	next := make(chan os.Signal, 1)
	signal.Notify(next, syscall.SIGTERM)
	defer signal.Stop(next)
	if err := syscall.Kill(os.Getpid(), syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	select {
	case <-next:
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for SIGTERM")
	}
}
