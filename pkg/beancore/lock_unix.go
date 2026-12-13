//go:build unix

package beancore

import (
	"errors"
	"os"

	"golang.org/x/sys/unix"
)

// Lock the directory, not a bean inode: writes replace files, and selection may
// depend on blockers anywhere in the directory. Closing releases the lock.
func lockProject(root string) (*os.File, error) {
	dir, err := os.Open(root)
	if err != nil {
		return nil, err
	}
	for {
		err = unix.Flock(int(dir.Fd()), unix.LOCK_EX)
		if !errors.Is(err, unix.EINTR) {
			break
		}
	}
	if err != nil {
		dir.Close()
		return nil, err
	}
	return dir, nil
}
