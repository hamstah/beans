package beangraph

import (
	"slices"
	"strings"
	"testing"

	"github.com/hamstah/beans/pkg/bean"
	"github.com/hamstah/beans/pkg/beancore"
	"github.com/hamstah/beans/pkg/beangraph/model"
	"github.com/hamstah/beans/pkg/config"
)

func relationshipResolver(t *testing.T) *CoreResolver {
	t.Helper()
	cfg := config.Default()
	cfg.Beans.Prefix = "beans-"
	c := beancore.New(t.TempDir(), cfg)
	t.Cleanup(func() { c.Close() })
	for _, id := range []string{"a", "b", "c"} {
		if err := c.Create(&bean.Bean{ID: "beans-" + id, Slug: id, Title: id, Type: "feature", Status: "todo"}); err != nil {
			t.Fatal(err)
		}
	}
	return &CoreResolver{Core: c}
}

func TestConcurrentRelationshipEdits(t *testing.T) {
	for _, scenario := range []string{"opposing edges", "parent type change", "independent additions"} {
		t.Run(scenario, func(t *testing.T) {
			r := relationshipResolver(t)
			ctx := t.Context()
			start := make(chan struct{})
			results := make(chan error, 2)
			run := func(id string, input model.UpdateBeanInput) {
				<-start
				_, err := r.UpdateBean(ctx, id, input)
				results <- err
			}
			switch scenario {
			case "opposing edges":
				go run("a", model.UpdateBeanInput{AddBlocking: []string{"b"}})
				go run("b", model.UpdateBeanInput{AddBlocking: []string{"a"}})
			case "parent type change":
				// Each edit alone is allowed. Together they would make two tasks parent and child.
				parent, task := "b", "task"
				go run("a", model.UpdateBeanInput{Type: &task, Parent: &parent})
				go run("b", model.UpdateBeanInput{Type: &task})
			case "independent additions":
				go run("a", model.UpdateBeanInput{AddBlocking: []string{"b"}})
				go run("a", model.UpdateBeanInput{AddBlocking: []string{"c"}})
			}
			close(start)
			first, second := <-results, <-results
			if scenario == "independent additions" {
				if first != nil || second != nil {
					t.Fatalf("unexpected errors: %v, %v", first, second)
				}
			} else if (first == nil) == (second == nil) {
				t.Fatalf("want one rejection, got %v, %v", first, second)
			}
			for _, phase := range []string{"live", "reloaded"} {
				if phase == "reloaded" {
					if err := r.Core.Load(); err != nil {
						t.Fatal(err)
					}
				}
				a, err := r.Core.Get("a")
				if err != nil {
					t.Fatal(err)
				}
				b, err := r.Core.Get("b")
				if err != nil {
					t.Fatal(err)
				}
				switch scenario {
				case "opposing edges":
					if a.IsBlocking(b.ID) == b.IsBlocking(a.ID) {
						t.Fatalf("%s: inconsistent edges %v %v", phase, a.Blocking, b.Blocking)
					}
				case "parent type change":
					if !((a.Parent == b.ID && a.Type == "task" && b.Type == "feature") || (a.Parent == "" && a.Type == "feature" && b.Type == "task")) {
						t.Fatalf("%s: inconsistent hierarchy %+v %+v", phase, a, b)
					}
				case "independent additions":
					if !a.IsBlocking(b.ID) || !a.IsBlocking("beans-c") {
						t.Fatalf("%s: lost additions %v", phase, a.Blocking)
					}
				}
			}
		})
	}
}

func TestCanonicalRelationshipIDs(t *testing.T) {
	r := relationshipResolver(t)
	ctx := t.Context()
	b, err := r.UpdateBean(ctx, "a", model.UpdateBeanInput{AddBlocking: []string{"b", "beans-b"}, AddBlockedBy: []string{"c"}})
	if err != nil || !slices.Equal(b.Blocking, []string{"beans-b"}) || !slices.Equal(b.BlockedBy, []string{"beans-c"}) {
		t.Fatalf("edit: %+v %v", b, err)
	}
	if _, err := r.AddBlocking(ctx, "a", "missing", nil); err == nil {
		t.Fatal("accepted missing target")
	}
	if err := r.Core.Delete("b"); err != nil {
		t.Fatal(err)
	}
	b, err = r.RemoveBlocking(ctx, "a", "b", nil)
	if err != nil || len(b.Blocking) != 0 {
		t.Fatalf("dangling short ID: %+v, %v", b, err)
	}
	if _, err := r.DeleteBean(ctx, "c"); err != nil {
		t.Fatal(err)
	}
	b, err = r.Core.Get("a")
	if err != nil || len(b.BlockedBy) != 0 {
		t.Fatalf("dangling link after short-ID delete: %+v, %v", b, err)
	}
}

func TestMixedBlockingCycleAndReversal(t *testing.T) {
	r := relationshipResolver(t)
	ctx := t.Context()
	if _, err := r.AddBlocking(ctx, "a", "b", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := r.AddBlockedBy(ctx, "c", "b", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := r.AddBlocking(ctx, "c", "a", nil); err == nil || !strings.Contains(err.Error(), "cycle") {
		t.Fatalf("mixed cycle: %v", err)
	}
	if _, err := r.CreateBean(ctx, model.CreateBeanInput{Title: "Bridge", Blocking: []string{"a"}, BlockedBy: []string{"c"}}); err == nil || !strings.Contains(err.Error(), "cycle") {
		t.Fatalf("bridge cycle: %v", err)
	}
	b, err := r.UpdateBean(ctx, "c", model.UpdateBeanInput{RemoveBlockedBy: []string{"b"}, AddBlocking: []string{"b"}})
	if err != nil || len(b.BlockedBy) != 0 || !b.IsBlocking("beans-b") || b.IsBlocking("beans-a") {
		t.Fatalf("reverse edge: %+v, %v", b, err)
	}
}
