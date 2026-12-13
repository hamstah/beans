package tui

import (
	"context"

	"github.com/hamstah/beans/pkg/bean"
	"github.com/hamstah/beans/pkg/beangraph/model"
)

// moveBean swaps adjacent siblings, or adjacent cards in a flat board column.
func (a *App) moveBean(b *bean.Bean, delta int, board bool) error {
	r := a.resolver
	ctx := context.Background()
	all, err := r.Beans(ctx, &model.BeanFilter{Status: []string{b.Status}})
	if err != nil {
		return err
	}

	// Beans already returns the display order. Compact its private result slice.
	group := all[:0]
	from := -1
	for _, item := range all {
		if isArchived(item) || (!board && item.Parent != b.Parent) {
			continue
		}
		if item.ID == b.ID {
			from = len(group)
		}
		group = append(group, item)
	}
	to := from + delta
	if from < 0 || to < 0 || to >= len(group) {
		return nil
	}
	group[from], group[to] = group[to], group[from]
	upper, lower := min(from, to), max(from, to)

	start, keys := moveOrderKeys(group, upper, lower, delta)
	record := a.beginUndo(nil)
	defer a.finishUndo(record)
	for i, order := range keys {
		item := group[start+i]
		if item.Order == order {
			continue
		}
		input := model.UpdateBeanInput{Order: &order}
		if r.Core.Config().Beans.RequireIfMatch {
			etag, err := r.Core.StoredETag(item.ID)
			if err != nil {
				return err
			}
			input.IfMatch = &etag
		}
		record.capture(a, item.ID)
		if _, err := r.UpdateBean(ctx, item.ID, input); err != nil {
			record.skip(item.ID)
			return err
		}
	}
	return nil
}

func moveOrderKeys(group []*bean.Bean, upper, lower, delta int) (int, []string) {
	// Ranked beans precede all unranked beans. Promote only the unranked
	// prefix through the first swapped item; leave the rest in default order.
	if group[lower].Order == "" {
		start := upper
		for start > 0 && group[start-1].Order == "" {
			start--
		}
		return start, orderRun(group, start, lower)
	}

	// Prefer changing only the selected bean. Equal or exhausted keys may
	// force us to move its neighbor instead, or widen the affected run.
	for size := 1; ; size++ {
		left, right := upper-size+1, lower
		if group[upper].Order == "" {
			// An unranked card crossing into the ranked prefix needs a key too.
			right = upper
		}
		if delta > 0 {
			left, right = right, left
		}
		for _, start := range []int{left, right} {
			end := start + size
			if start < 0 || end > len(group) {
				continue
			}
			if keys := orderRun(group, start, end); keys != nil {
				return start, keys
			}
		}
	}
}

// orderRun plans keys for [start, end) before any writes. Even distinct
// bounds such as "A" and "A0" need not admit a lexicographic midpoint.
func orderRun(group []*bean.Bean, start, end int) []string {
	prev, next := "", ""
	if start > 0 {
		prev = group[start-1].Order
	}
	if end < len(group) {
		next = group[end].Order
	}
	if next != "" && prev >= next {
		return nil
	}
	keys := make([]string, end-start)
	for i := range keys {
		key := bean.OrderBetween(prev, next)
		if key <= prev {
			// A saturated suffix (e.g. Az before B) can round back to prev.
			key = prev + bean.OrderBetween("", "")
		}
		if next != "" && key >= next {
			return nil
		}
		keys[i] = key
		prev = key
	}
	return keys
}
