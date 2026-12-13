package tui

import (
	"fmt"
	"os"
	"reflect"

	"github.com/hamstah/beans/pkg/bean"
)

// A command can touch several beans (including a whole run of order keys).
// Keep only the previous values and the versions written by this command.
type undoRecord struct {
	selection string
	changes   map[string]undoChange
}

type undoChange struct {
	before *bean.Bean // nil for a newly created bean
	path   string
	etag   string
}

func (a *App) beginUndo(ids []string) *undoRecord {
	r := &undoRecord{selection: a.list.currentID(), changes: make(map[string]undoChange, len(ids))}
	for _, id := range ids {
		r.capture(a, id)
	}
	return r
}

func (r *undoRecord) capture(a *App, id string) {
	if _, ok := r.changes[id]; ok {
		return
	}
	b, err := a.core.Get(id)
	if err != nil {
		return
	}
	// UpdateBean replaces fields and relationship slices, but Archive changes
	// Path on the live bean. Copy the struct; the body and slices can be shared.
	before := *b
	r.changes[id] = undoChange{before: &before}
}

func (r *undoRecord) skip(id string) { delete(r.changes, id) }

func (a *App) createdUndo(id string) {
	r := a.beginUndo(nil)
	r.changes[id] = undoChange{}
	a.finishUndo(r)
}

func (a *App) finishUndo(r *undoRecord) {
	for id, change := range r.changes {
		b, err := a.core.Get(id)
		if err == nil {
			if change.before != nil {
				after := *b
				after.UpdatedAt = change.before.UpdatedAt
				if reflect.DeepEqual(change.before, &after) {
					r.skip(id)
					continue
				}
			}
			change.path = b.Path
			change.etag, err = a.core.StoredETag(id)
		}
		if err != nil {
			a.undo = nil
			a.report(fmt.Errorf("cannot record undo for %s: %w", id, err))
			return
		}
		r.changes[id] = change
	}
	if len(r.changes) != 0 {
		a.undo = r
	}
}

func (a *App) checkUndo(id string, change undoChange) error {
	b, err := a.core.Get(id)
	if err != nil || b.ID != id || b.Path != change.path {
		return fmt.Errorf("bean moved or removed")
	}
	version, err := a.core.StoredETag(id)
	if err != nil {
		return err
	}
	if version != change.etag {
		return fmt.Errorf("bean changed since the last action")
	}
	if change.before == nil {
		if links := a.core.FindIncomingLinks(id); len(links) != 0 {
			return fmt.Errorf("now referenced by %s", links[0].FromBean.ID)
		}
	} else if change.before.Path != change.path {
		if _, err := os.Lstat(a.core.FullPath(change.before)); err == nil {
			return fmt.Errorf("%s already exists", change.before.Path)
		} else if !os.IsNotExist(err) {
			return err
		}
	}
	return nil
}

func (a *App) undoLast() {
	r := a.undo
	if r == nil {
		a.notify("Nothing to undo")
		return
	}
	// Check the entire batch before writing, even when require_if_match is off.
	for id, change := range r.changes {
		if err := a.checkUndo(id, change); err != nil {
			a.report(fmt.Errorf("cannot undo %s: %w", id, err))
			return
		}
	}
	for id, change := range r.changes {
		var err error
		switch {
		case change.before == nil:
			err = a.core.Delete(id)
		case change.before.Path != change.path:
			err = a.core.RestoreArchive(id, change.before.Path, change.etag)
		default:
			err = a.core.Update(change.before, &change.etag)
		}
		if err != nil {
			a.refresh(r.selection)
			a.report(fmt.Errorf("cannot undo %s: %w", id, err))
			return
		}
		// If a later write fails, a retry only applies the remaining changes.
		r.skip(id)
	}
	a.undo = nil
	a.notify("Undid last action")
	a.refresh(r.selection)
}
