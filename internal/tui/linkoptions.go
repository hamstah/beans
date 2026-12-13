package tui

import (
	"cmp"
	"slices"
	"strings"

	"charm.land/huh/v2"
	"github.com/hamstah/beans/pkg/bean"
	"github.com/hamstah/beans/pkg/beancore"
	"github.com/hamstah/beans/pkg/config"
)

type parentSelectedMsg struct {
	beanIDs  []string
	parentID string // Empty to clear the parent.
}

type openBlockingPickerMsg struct {
	beanID          string
	beanTitle       string
	currentBlocking []string
}

type blockingConfirmedMsg struct {
	beanID   string
	toAdd    []string
	toRemove []string
}

// Cache the sort keys without reordering the caller's beans.
type linkTarget struct {
	*bean.Bean
	typeOrder int
	title     string
}

func sortedLinkTargets(all []*bean.Bean, cfg *config.Config, include func(*bean.Bean) bool) []linkTarget {
	types := cfg.TypeNames()
	var targets []linkTarget
	for _, b := range all {
		if include(b) {
			targets = append(targets, linkTarget{b, slices.Index(types, b.Type), strings.ToLower(b.Title)})
		}
	}
	slices.SortFunc(targets, func(a, b linkTarget) int {
		return cmp.Or(cmp.Compare(a.typeOrder, b.typeOrder), strings.Compare(a.title, b.title), strings.Compare(a.ID, b.ID))
	})
	return targets
}

func (t linkTarget) option() huh.Option[string] {
	return huh.NewOption(typeLabel(t.Type, true)+"  "+t.Title+" ("+t.ID+")", t.ID)
}

func parentOptions(all []*bean.Bean, cfg *config.Config, ids, types []string) []huh.Option[string] {
	// A bulk assignment must be valid for every selected type.
	var valid []string
	for i, typ := range types {
		allowed := beancore.ValidParentTypes(typ)
		if i == 0 {
			valid = allowed
		} else {
			valid = slices.DeleteFunc(valid, func(t string) bool { return !slices.Contains(allowed, t) })
		}
		if len(valid) == 0 {
			break
		}
	}
	clearParent := huh.NewOption("(No Parent)", "")
	if len(valid) == 0 {
		return []huh.Option[string]{clearParent}
	}

	// Exclude the selected beans and their entire subtrees to prevent cycles.
	children := make(map[string][]string)
	for _, b := range all {
		if b.Parent != "" {
			children[b.Parent] = append(children[b.Parent], b.ID)
		}
	}
	excluded := make(map[string]bool)
	var exclude func(string)
	exclude = func(id string) {
		if excluded[id] {
			return
		}
		excluded[id] = true
		for _, child := range children[id] {
			exclude(child)
		}
	}
	for _, id := range ids {
		exclude(id)
	}

	targets := sortedLinkTargets(all, cfg, func(b *bean.Bean) bool {
		return !excluded[b.ID] && slices.Contains(valid, b.Type)
	})
	options := make([]huh.Option[string], 1, len(targets)+1)
	options[0] = clearParent
	for _, target := range targets {
		options = append(options, target.option())
	}
	return options
}

func blockingOptions(all []*bean.Bean, cfg *config.Config, id string, current []string) []huh.Option[string] {
	selected := make(map[string]bool, len(current))
	for _, target := range current {
		selected[target] = true
	}
	targets := sortedLinkTargets(all, cfg, func(b *bean.Bean) bool { return b.ID != id })
	options := make([]huh.Option[string], 0, len(targets))
	for _, target := range targets {
		options = append(options, target.option().Selected(selected[target.ID]))
		delete(selected, target.ID)
	}
	// Keep unavailable links selected unless the user explicitly removes them.
	for _, target := range current {
		if selected[target] {
			options = append(options, huh.NewOption("[unavailable] "+target, target).Selected(true))
			delete(selected, target)
		}
	}
	return options
}

func blockingChanges(id string, before, after []string) blockingConfirmedMsg {
	return blockingConfirmedMsg{
		beanID:   id,
		toAdd:    linkDifference(after, before),
		toRemove: linkDifference(before, after),
	}
}

func linkDifference(ids, exclude []string) []string {
	seen := make(map[string]bool, len(exclude))
	for _, id := range exclude {
		seen[id] = true
	}
	var diff []string
	for _, id := range ids {
		if !seen[id] {
			diff = append(diff, id)
			seen[id] = true
		}
	}
	return diff
}
