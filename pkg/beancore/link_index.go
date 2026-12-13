package beancore

import "github.com/hamstah/beans/pkg/bean"

// A ref names the opposite endpoint. Keep the previously published outgoing
// edges separately: callers of Update may have edited the original bean in place.
type linkRef struct {
	id, kind string
}

// setBeanLocked publishes a runtime snapshot, not necessarily a main file.
func (c *Core) setBeanLocked(b *bean.Bean) {
	c.beans[b.ID] = b
	old := c.outgoing[b.ID]
	n := len(b.Blocking) + len(b.BlockedBy)
	if b.Parent != "" {
		n++
	}
	if n == 0 && len(old) == 0 {
		return
	}
	c.unindexLinksLocked(b.ID)
	if n == 0 {
		return
	}
	edges := old[:0]
	if cap(edges) < n {
		edges = make([]linkRef, 0, n)
	}
	add := func(target, kind string) {
		edges = append(edges, linkRef{target, kind})
		bucket := c.incoming[target]
		if bucket == nil {
			bucket = make(map[linkRef]int)
			c.incoming[target] = bucket
		}
		// Hand-written files can repeat a link. Preserve scan multiplicity.
		bucket[linkRef{b.ID, kind}]++
	}
	if b.Parent != "" {
		add(b.Parent, "parent")
	}
	for _, id := range b.Blocking {
		add(id, "blocking")
	}
	for _, id := range b.BlockedBy {
		add(id, "blocked_by")
	}
	c.outgoing[b.ID] = edges
}

func (c *Core) unindexLinksLocked(id string) {
	for _, edge := range c.outgoing[id] {
		bucket := c.incoming[edge.id]
		delete(bucket, linkRef{id, edge.kind})
		if len(bucket) == 0 {
			delete(c.incoming, edge.id)
		}
	}
	delete(c.outgoing, id)
}

func (c *Core) removeBeanLocked(id string) {
	c.unindexLinksLocked(id)
	delete(c.beans, id)
}
