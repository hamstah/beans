package beancore

import (
	"fmt"
	"os"
	"path/filepath"
)

// RestoreArchive reverses Archive to the bean's original relative path, which
// can be in a subdirectory. Unlike Unarchive, it must not replace another file.
func (c *Core) RestoreArchive(id, originalPath, ifMatch string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	b, ok := c.beans[id]
	if !ok {
		return ErrNotFound
	}
	if !filepath.IsLocal(originalPath) || c.isArchivedPath(originalPath) || b.Path != filepath.Join(ArchiveDir, filepath.Base(originalPath)) {
		return fmt.Errorf("cannot restore %s to %q", id, originalPath)
	}
	version, err := c.storedETagLocked(b)
	if err != nil {
		return err
	}
	if version != ifMatch {
		return &ETagMismatchError{Provided: ifMatch, Current: version}
	}
	dest := filepath.Join(c.root, originalPath)
	if _, err := os.Lstat(dest); err == nil {
		return fmt.Errorf("%s already exists", originalPath)
	} else if !os.IsNotExist(err) {
		return err
	}
	if err := os.Rename(c.FullPath(b), dest); err != nil {
		return err
	}
	restored := *b
	restored.Path = originalPath
	c.beans[id] = &restored
	c.mainPaths[id] = originalPath
	return nil
}
