//go:build !windows

package serverlock

import (
	"errors"
	"io"
	"os"
	"syscall"
)

// lock takes an exclusive flock on the repository directory itself. Locking
// the directory rather than a file inside .gitport means deleting and
// re-initializing .gitport cannot sidestep a server that is still running.
func lock(root string) (io.Closer, error) {
	dir, err := os.Open(root)
	if err != nil {
		return nil, err
	}

	if err := syscall.Flock(int(dir.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		dir.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return nil, &LockedError{PID: holderPID(root)}
		}
		return nil, err
	}

	return dir, nil
}
