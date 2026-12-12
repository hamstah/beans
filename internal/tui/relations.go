package tui

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/hmans/beans/pkg/bean"
)

var typeIcons = map[string]string{"milestone": "⚑", "epic": "◆", "feature": "✦", "bug": "✕", "task": "□"}

type relations struct {
	rank             int
	blockers, blocks []string
	blocked          bool
	implicit         string
	progress         string
}

func resolved(b *bean.Bean) bool { return b.Status == "completed" || b.Status == "scrapped" }

// Build both directions once per snapshot, including links specified at either end.
func (m *listModel) indexRelations() {
	m.links = make(map[string]*relations, len(m.all))
	for i, b := range m.all {
		m.links[b.ID] = &relations{rank: i}
	}
	add := func(from, to string) {
		source, target := m.links[from], m.links[to]
		if source == nil || target == nil || slices.Contains(target.blockers, from) {
			return
		}
		source.blocks = append(source.blocks, to)
		target.blockers = append(target.blockers, from)
		if !resolved(m.byID[from]) {
			target.blocked = true
		}
	}
	for _, b := range m.all {
		for _, to := range b.Blocking {
			add(b.ID, to)
		}
		for _, from := range b.BlockedBy {
			add(from, b.ID)
		}
	}
	for _, b := range m.all {
		r := m.links[b.ID]
		cmp := func(a, b string) int { return m.links[a].rank - m.links[b].rank }
		slices.SortFunc(r.blockers, cmp)
		slices.SortFunc(r.blocks, cmp)
		if children := m.children[b.ID]; len(children) > 0 && (b.Type == "epic" || b.Type == "feature") {
			done := 0
			for _, child := range children {
				if child.Status == "completed" {
					done++
				}
			}
			r.progress = fmt.Sprintf("%d/%d", done, len(children))
		}
		for p, n := m.byID[b.Parent], 0; p != nil && n < len(m.all); p, n = m.byID[p.Parent], n+1 {
			if r.implicit == "" && resolved(p) {
				r.implicit = p.Status
			}
			if m.links[p.ID].blocked {
				r.blocked = true
			}
		}
	}
}

func (m *listModel) targetsByID(ids []string) []*bean.Bean {
	if len(ids) == 0 {
		return nil
	}
	out := make([]*bean.Bean, len(ids))
	for i, id := range ids {
		out[i] = m.byID[id]
	}
	return out
}

func (r *relations) badges() string {
	if r == nil {
		return ""
	}
	var badges []string
	if r.progress != "" {
		badges = append(badges, r.progress)
	}
	if r.blocked {
		badges = append(badges, "← blocked")
	}
	if len(r.blocks) > 0 {
		badges = append(badges, fmt.Sprintf("→ %d", len(r.blocks)))
	}
	return strings.Join(badges, " · ")
}

func relativeAge(t time.Time, now time.Time) string {
	age := now.Sub(t)
	switch {
	case age < time.Minute:
		return "just now"
	case age < time.Hour:
		return fmt.Sprintf("%dm ago", age/time.Minute)
	case age < 24*time.Hour:
		return fmt.Sprintf("%dh ago", age/time.Hour)
	default:
		return fmt.Sprintf("%dd ago", age/(24*time.Hour))
	}
}
