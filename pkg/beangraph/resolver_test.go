package beangraph

import (
	"errors"
	"slices"
	"sync"
	"testing"

	"github.com/hamstah/beans/pkg/bean"
	"github.com/hamstah/beans/pkg/beancore"
	"github.com/hamstah/beans/pkg/beangraph/model"
	"github.com/hamstah/beans/pkg/config"
)

func newConditionalUpdateResolver(t *testing.T, id string) *CoreResolver {
	t.Helper()
	cfg := config.Default()
	cfg.Beans.RequireIfMatch = true
	core := beancore.New(t.TempDir(), cfg)
	if err := core.Create(&bean.Bean{ID: id, Title: "Original", Type: "task", Status: "todo"}); err != nil {
		t.Fatal(err)
	}
	return &CoreResolver{Core: core}
}

func TestCoreResolverUpdateBeanETagErrors(t *testing.T) {
	r := newConditionalUpdateResolver(t, "item")
	empty, stale := "", "stale"
	var required *beancore.ETagRequiredError
	var mismatch *beancore.ETagMismatchError
	for _, tc := range []struct {
		name    string
		ifMatch *string
		want    any
	}{
		{"omitted", nil, &required},
		{"empty", &empty, &required},
		{"stale", &stale, &mismatch},
	} {
		t.Run(tc.name, func(t *testing.T) {
			title := "Rejected"
			_, err := r.UpdateBean(t.Context(), "item", model.UpdateBeanInput{Title: &title, IfMatch: tc.ifMatch})
			if !errors.As(err, tc.want) {
				t.Fatalf("UpdateBean error = %T (%v), want assignable to %T", err, err, tc.want)
			}
		})
	}
}

func TestCoreResolverConcurrentConditionalUpdates(t *testing.T) {
	r := newConditionalUpdateResolver(t, "item")
	etag, err := r.Core.StoredETag("item")
	if err != nil {
		t.Fatal(err)
	}

	// Each edit changes the original content even if the timestamps coincide.
	edits := [...]struct {
		title string
		err   error
	}{{title: "red"}, {title: "blue"}}
	start := make(chan struct{})
	var ready, done sync.WaitGroup
	ready.Add(len(edits))
	for i := range edits {
		edit := &edits[i]
		done.Go(func() {
			input := model.UpdateBeanInput{IfMatch: &etag, Title: &edit.title, AddTags: []string{edit.title}}
			ready.Done()
			<-start
			_, edit.err = r.UpdateBean(t.Context(), "item", input)
		})
	}
	ready.Wait()
	close(start)
	done.Wait()

	winner, loser := edits[0], edits[1]
	if winner.err != nil {
		winner, loser = loser, winner
	}
	var mismatch *beancore.ETagMismatchError
	if winner.err != nil || !errors.As(loser.err, &mismatch) {
		t.Fatalf("want one success and one stale ETag, got %+v", edits)
	}
	current, err := r.Core.StoredETag("item")
	if err != nil {
		t.Fatal(err)
	}
	if current == etag || mismatch.Provided != etag || mismatch.Current != current {
		t.Fatalf("conflict = %v, want provided %q, current %q", mismatch, etag, current)
	}

	checkWinner := func(source string) {
		t.Helper()
		got, err := r.Core.Get("item")
		if err != nil {
			t.Fatal(err)
		}
		if got.Title != winner.title || !slices.Equal(got.Tags, []string{winner.title}) {
			t.Errorf("%s title = %q, tags = %v, want only %q", source, got.Title, got.Tags, winner.title)
		}
	}
	checkWinner("live")
	if err := r.Core.Load(); err != nil {
		t.Fatal(err)
	}
	checkWinner("disk")
}

func TestCoreResolverRelationshipFilters(t *testing.T) {
	r := &CoreResolver{Core: beancore.New(t.TempDir(), config.Default())}
	gate := &bean.Bean{ID: "gate", Type: "task", Status: "in-progress", Blocking: []string{"blocked", "incoming", "archived"}}
	blocked := &bean.Bean{ID: "blocked", Type: "epic", Status: "todo"}
	inherited := &bean.Bean{ID: "inherited", Type: "task", Status: "todo", Parent: "blocked"}
	behind := &bean.Bean{ID: "behind", Type: "task", Status: "todo", Parent: "archived"}
	nearest := &bean.Bean{ID: "nearest", Type: "task", Status: "todo", Parent: "retired"}
	for _, b := range []*bean.Bean{
		gate, blocked, inherited,
		{ID: "both", Type: "task", Status: "todo", Parent: "blocked", BlockedBy: []string{"gate"}},
		{ID: "open", Type: "epic", Status: "todo"},
		{ID: "incoming", Type: "task", Status: "todo", Parent: "open"},
		{ID: "released", Type: "task", Status: "todo", Parent: "open", BlockedBy: []string{"done"}},
		{ID: "done", Type: "milestone", Status: "completed"},
		{ID: "archived", Type: "epic", Status: "todo", Parent: "done"},
		{ID: "retired", Type: "feature", Status: "scrapped", Parent: "archived"},
		behind, nearest,
	} {
		b.Title = b.ID
		if err := r.Core.Create(b, beancore.WithPersist(false)); err != nil {
			t.Fatal(err)
		}
	}

	yes, no := true, false
	open := "open"
	for _, tc := range []struct {
		name   string
		filter model.BeanFilter
		want   []string
	}{
		{
			"own status includes blocked tasks beneath terminal ancestors",
			model.BeanFilter{Type: []string{"task"}, Status: []string{"todo"}, IsBlocked: &yes},
			[]string{"behind", "both", "incoming", "inherited", "nearest"},
		},
		{
			"exclude only blocked tasks with terminal ancestors",
			model.BeanFilter{Type: []string{"task"}, IsBlocked: &yes, ExcludeImplicitTerminal: &yes},
			[]string{"both", "incoming", "inherited"},
		},
		{
			"active direct and inherited blockers overlap",
			model.BeanFilter{IsExplicitlyBlocked: &yes, IsImplicitlyBlocked: &yes},
			[]string{"both"},
		},
		{
			"incoming links count as explicit blockers without a blocked_by entry",
			model.BeanFilter{ParentID: &open, IsExplicitlyBlocked: &yes, NoBlockedBy: &yes},
			[]string{"incoming"},
		},
		{
			"blocked_by ID matches only the stored relationship, not incoming links",
			model.BeanFilter{BlockedByID: &gate.ID, IsBlocked: &yes},
			[]string{"both"},
		},
		{
			"completed blocker is still linked but no longer blocks",
			model.BeanFilter{HasParent: &yes, HasBlockedBy: &yes, IsBlocked: &no},
			[]string{"released"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := r.Beans(t.Context(), &tc.filter)
			if err != nil {
				t.Fatal(err)
			}
			ids := make([]string, len(got))
			for i, b := range got {
				ids[i] = b.ID
			}
			slices.Sort(ids)
			if !slices.Equal(ids, tc.want) {
				t.Errorf("Beans returned %v, want %v", ids, tc.want)
			}
		})
	}

	children, err := r.BeanChildren(t.Context(), blocked, &model.BeanFilter{IsImplicitlyBlocked: &yes, NoBlockedBy: &yes})
	if err != nil || len(children) != 1 || children[0].ID != inherited.ID {
		t.Errorf("filtered children = %v, %v; want only %s", children, err, inherited.ID)
	}
	targets, err := r.BeanBlocking(t.Context(), gate, &model.BeanFilter{Type: []string{"epic"}, ExcludeImplicitTerminal: &yes})
	if err != nil || len(targets) != 1 || targets[0].ID != blocked.ID {
		t.Errorf("filtered blocking = %v, %v; want only %s", targets, err, blocked.ID)
	}

	for _, tc := range []struct {
		bean   *bean.Bean
		status string
		from   string
	}{
		{inherited, "", ""},
		{behind, "completed", "done"},
		{nearest, "scrapped", "retired"},
	} {
		t.Run("implicit status of "+tc.bean.ID, func(t *testing.T) {
			status, err := r.BeanImplicitStatus(t.Context(), tc.bean)
			if err != nil {
				t.Fatal(err)
			}
			from, err := r.BeanImplicitStatusFrom(t.Context(), tc.bean)
			if err != nil {
				t.Fatal(err)
			}
			if tc.status == "" {
				if status != nil || from != nil {
					t.Error("blocked ancestor without a terminal status should not supply an implicit status or source")
				}
				return
			}
			if status == nil || *status != tc.status || from == nil || *from != tc.from {
				t.Errorf("want implicit status %q from %q", tc.status, tc.from)
			}
		})
	}
}
