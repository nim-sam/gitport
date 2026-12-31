package serverlock

import (
	"errors"
	"os"
	"runtime"
	"testing"

	"github.com/gitport-dev/gitport/internal/config"
)

func newRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if err := os.MkdirAll(config.Dir(root), 0o700); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestSecondServerRefused(t *testing.T) {
	root := newRepo(t)

	release, err := Acquire(root)
	if err != nil {
		t.Fatal(err)
	}

	_, err = Acquire(root)
	var locked *LockedError
	if !errors.As(err, &locked) {
		t.Fatalf("second Acquire: got %v, want a LockedError", err)
	}
	if locked.PID != os.Getpid() {
		t.Errorf("reported PID %d, want the holder's %d", locked.PID, os.Getpid())
	}

	// Released, the lock can be taken again and the PID record is gone
	release()
	if _, err := os.Stat(pidFile(root)); !os.IsNotExist(err) {
		t.Error("PID record left behind after release")
	}
	release, err = Acquire(root)
	if err != nil {
		t.Fatalf("Acquire after release: %v", err)
	}
	release()
}

func TestReinitializingDoesNotBypassLock(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the Windows lock lives in .gitport")
	}
	root := newRepo(t)

	release, err := Acquire(root)
	if err != nil {
		t.Fatal(err)
	}
	defer release()

	// .gitport deleted and recreated while the first server still runs
	if err := os.RemoveAll(config.Dir(root)); err != nil {
		t.Fatal(err)
	}
	os.MkdirAll(config.Dir(root), 0o700)

	_, err = Acquire(root)
	var locked *LockedError
	if !errors.As(err, &locked) {
		t.Fatalf("got %v, want a LockedError", err)
	}
	if locked.PID != 0 {
		t.Errorf("PID %d reported although its record was deleted", locked.PID)
	}
	if locked.Error() == "" {
		t.Error("empty message")
	}
}

func TestLockedErrorMessage(t *testing.T) {
	if got := (&LockedError{PID: 42}).Error(); got != "GitPort is already running for this repository (PID 42); stop it before starting another server" {
		t.Errorf("got %q", got)
	}
}
