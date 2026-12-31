//go:build windows

package serverlock

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"syscall"

	"github.com/gitport-dev/gitport/internal/config"
)

// errSharingViolation is returned when another process has the file open
// without sharing.
const errSharingViolation syscall.Errno = 32

// lock opens .gitport/server.lock without sharing, so no other process can
// open it until this one closes it or exits. Windows has no flock, and
// locking the repository directory would block other programs from using it.
func lock(root string) (io.Closer, error) {
	path := filepath.Join(config.Dir(root), "server.lock")
	name, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}

	handle, err := syscall.CreateFile(name,
		syscall.GENERIC_READ|syscall.GENERIC_WRITE,
		0, // no sharing
		nil,
		syscall.OPEN_ALWAYS,
		syscall.FILE_ATTRIBUTE_NORMAL,
		0)
	if err != nil {
		if errors.Is(err, errSharingViolation) {
			return nil, &LockedError{PID: holderPID(root)}
		}
		return nil, err
	}

	return os.NewFile(uintptr(handle), path), nil
}
