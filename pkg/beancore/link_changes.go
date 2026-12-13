package beancore

import (
	"fmt"
	"slices"

	"github.com/hamstah/beans/pkg/bean"
)

// LinkChanges describes a single edit. A nil parent preserves the current one;
// an empty parent clears it. Removals win over additions in the same edit.
type LinkChanges struct {
	Parent                        *string
	AddBlocking, RemoveBlocking   []string
	AddBlockedBy, RemoveBlockedBy []string
}

// WithLinks resolves and validates relationships under the same lock as the write.
func WithLinks(changes LinkChanges) UpdateOption {
	return func(o *updateOptions) { o.links = &changes }
}

func (c *Core) applyLinksLocked(b *bean.Bean, changes *LinkChanges) error {
	old := c.beans[b.ID]
	typeChanged := old != nil && b.Type != old.Type
	if changes.Parent != nil {
		b.Parent = *changes.Parent
	}
	if b.Parent != "" && (changes.Parent != nil || typeChanged) {
		parent, id, err := c.findBeanLocked(b.Parent)
		if err != nil {
			return fmt.Errorf("parent bean not found: %s", b.Parent)
		}
		if err := validateParentType(b, parent); err != nil {
			return err
		}
		if cycle := c.findPathToTarget(id, b.ID, "parent", make(map[string]bool), []string{b.ID, id}); cycle != nil {
			return fmt.Errorf("setting parent would create cycle: %v", cycle)
		}
		b.Parent = id
	}
	if typeChanged {
		for ref := range c.incoming[b.ID] {
			if ref.kind == "parent" {
				if err := validateParentType(c.beans[ref.id], b); err != nil {
					return fmt.Errorf("child %s: %w", ref.id, err)
				}
			}
		}
	}
	for _, target := range changes.AddBlocking {
		_, id, err := c.findBeanLocked(target)
		if err != nil {
			return fmt.Errorf("blocking target bean not found: %s", target)
		}
		if id == b.ID {
			return fmt.Errorf("bean cannot block itself")
		}
		b.AddBlocking(id)
	}
	for _, target := range changes.AddBlockedBy {
		_, id, err := c.findBeanLocked(target)
		if err != nil {
			return fmt.Errorf("blocker bean not found: %s", target)
		}
		if id == b.ID {
			return fmt.Errorf("bean cannot be blocked by itself")
		}
		b.AddBlockedBy(id)
	}
	for _, id := range changes.RemoveBlocking {
		b.RemoveBlocking(c.removalIDLocked(id, b.Blocking))
	}
	for _, id := range changes.RemoveBlockedBy {
		b.RemoveBlockedBy(c.removalIDLocked(id, b.BlockedBy))
	}
	if len(changes.AddBlocking)+len(changes.AddBlockedBy) > 0 && c.blockingCycleLocked(b) {
		return fmt.Errorf("blocking relationships would create a cycle through %s", b.ID)
	}
	return nil
}

// Even a dangling edge can be removed. Prefer the literal spelling in the file.
func (c *Core) removalIDLocked(id string, links []string) string {
	if slices.Contains(links, id) {
		return id
	}
	if _, full, err := c.findBeanLocked(id); err == nil {
		return full
	}
	return c.normalizeID(id)
}

// Both A.blocking=B and B.blocked_by=A encode A -> B. Only cycles through the
// edited bean can be new. Traverse the final graph, not the pre-edit reverse
// entries from b (which might have been removed in this very mutation).
func (c *Core) blockingCycleLocked(b *bean.Bean) bool {
	seen := make(map[string]bool)
	var visit func(string) bool
	visit = func(id string) bool {
		if id == b.ID || slices.Contains(b.BlockedBy, id) {
			return true
		}
		if seen[id] {
			return false
		}
		seen[id] = true
		other := c.beans[id]
		if other == nil {
			return false
		}
		for _, next := range other.Blocking {
			if visit(next) {
				return true
			}
		}
		for ref := range c.incoming[id] {
			if ref.kind == "blocked_by" && ref.id != b.ID && visit(ref.id) {
				return true
			}
		}
		return false
	}
	for _, id := range b.Blocking {
		if visit(id) {
			return true
		}
	}
	for ref := range c.incoming[b.ID] {
		if ref.kind == "blocked_by" && visit(ref.id) {
			return true
		}
	}
	return false
}
