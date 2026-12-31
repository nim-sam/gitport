// Package serverlock keeps a single GitPort server running per repository.
//
// Two servers on one repository share its database, and each deletes SQLite's
// journal file under the other, which crashes one of them. `gitport start`
// therefore takes an exclusive lock before touching anything. The operating
// system holds the lock and releases it when the process exits, so a crashed
// server never leaves a stale lock behind.
package serverlock

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gitport-dev/gitport/internal/config"
)

// LockedError is returned by Acquire while another server holds the lock.
type LockedError struct {
	// PID of the running server, or zero when unknown
	PID int
}

func (e *LockedError) Error() string {
	if e.PID > 0 {
		return fmt.Sprintf("GitPort is already running for this repository (PID %d); stop it before starting another server", e.PID)
	}
	return "GitPort is already running for this repository; stop it before starting another server"
}

// Acquire takes the server lock for the repository at root. It returns a
// function releasing it, or a *LockedError when another server holds it.
//
// The PID of the holder is recorded in .gitport/server.pid so a refused start
// can name it. The record is informational only: the lock itself is what
// keeps a second server out.
func Acquire(root string) (release func(), err error) {
	lock, err := lock(root)
	if err != nil {
		return nil, err
	}

	pidPath := pidFile(root)
	os.WriteFile(pidPath, []byte(strconv.Itoa(os.Getpid())+"\n"), 0o600)

	return func() {
		os.Remove(pidPath)
		lock.Close()
	}, nil
}

// pidFile is where the lock holder records its PID.
func pidFile(root string) string {
	return filepath.Join(config.Dir(root), "server.pid")
}

// holderPID returns the PID recorded by the lock holder, or zero.
func holderPID(root string) int {
	data, err := os.ReadFile(pidFile(root))
	if err != nil {
		return 0
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		return 0
	}
	return pid
}
