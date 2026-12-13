package beancore

import (
	"context"
	"errors"
	"fmt"

	"github.com/hamstah/beans/pkg/bean"
)

var ErrNotReady = errors.New("bean is not ready to claim")

// IsReady reports whether a bean can be claimed, including inherited blockers.
func (c *Core) IsReady(id string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	b, _, err := c.findBeanLocked(id)
	return err == nil && c.readyLocked(b)
}

func (c *Core) readyLocked(b *bean.Bean) bool {
	if b.Status != "todo" || c.isArchivedPath(b.Path) {
		return false
	}
	ready := true
	c.walkParentChain(b.ID, func(ancestor *bean.Bean) {
		if ready && (isResolvedStatus(ancestor.Status) || len(c.findActiveBlockersLocked(ancestor.ID, nil)) != 0) {
			ready = false
		}
	})
	return ready
}

// NextReady returns the highest-priority ready bean, breaking ties by ID.
func (c *Core) NextReady() *bean.Bean {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.nextReadyLocked()
}

func (c *Core) nextReadyLocked() *bean.Bean {
	compare := bean.PriorityComparator(c.config.PriorityNames())
	var next *bean.Bean
	for _, b := range c.beans {
		if (next == nil || compare(b, next) < 0) && c.readyLocked(b) {
			next = b
		}
	}
	return next
}

// Claim selects from disk under the same cross-process lock used by conditional
// updates. A watcher may not have seen another process's claim or blocker yet.
// A nil ID selects the next ready bean and returns nil when the queue is empty.
func (c *Core) Claim(ctx context.Context, id, ifMatch *string) (*bean.Bean, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if id == nil && ifMatch != nil {
		return nil, errors.New("ifMatch requires a bean ID")
	}
	if id != nil && c.config != nil && c.config.Beans.RequireIfMatch && (ifMatch == nil || *ifMatch == "") {
		return nil, &ETagRequiredError{}
	}
	if len(c.dirty) != 0 || len(c.worktreeLinks) != 0 {
		return nil, errors.New("claim requires a disk-backed checkout without runtime overrides")
	}
	lock, err := lockProject(c.root)
	if err != nil {
		return nil, fmt.Errorf("locking beans directory: %w", err)
	}
	defer lock.Close()
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	// Stage the reload separately: a malformed file must not erase the live store.
	fresh := New(c.root, c.config)
	if err := fresh.loadFromDisk(); err != nil {
		return nil, err
	}
	// A losing MCP client must also see the winner on its next read, even if
	// the watcher is still debouncing. Rebuild any text index lazily.
	c.beans, c.mainPaths = fresh.beans, fresh.mainPaths
	c.incoming, c.outgoing = fresh.incoming, fresh.outgoing
	if c.searchIndex != nil {
		c.searchIndex.Close()
		c.searchIndex = nil
	}
	var b *bean.Bean
	if id == nil {
		b = c.nextReadyLocked()
		if b == nil {
			return nil, nil
		}
	} else {
		b, _, err = c.findBeanLocked(*id)
		if err != nil {
			return nil, err
		}
		if ifMatch != nil && *ifMatch != b.ETag() {
			return nil, &ETagMismatchError{Provided: *ifMatch, Current: b.ETag()}
		}
		if !c.readyLocked(b) {
			return nil, fmt.Errorf("%w: %s (%s)", ErrNotReady, b.ID, b.Status)
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	draft := *b
	draft.Status = "in-progress"
	version := b.ETag()
	if err := c.commitUpdateLocked(&draft, b, &version, defaultUpdateOptions()); err != nil {
		return nil, err
	}
	return &draft, nil
}
