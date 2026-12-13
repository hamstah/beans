package tui

import (
	"context"
	"testing"

	"github.com/hamstah/beans/pkg/bean"
	"github.com/hamstah/beans/pkg/beancore"
	"github.com/hamstah/beans/pkg/beangraph"
	"github.com/hamstah/beans/pkg/config"
)

func orderResolver(t *testing.T, items ...*bean.Bean) *beangraph.CoreResolver {
	t.Helper()
	cfg := config.Default()
	cfg.Beans.RequireIfMatch = true
	core := beancore.New(t.TempDir(), cfg)
	if err := core.Load(); err != nil {
		t.Fatal(err)
	}
	for _, item := range items {
		item.Title = item.ID
		item.Type = "task"
		if item.Status == "" {
			item.Status = "todo"
		}
		if err := core.Create(item); err != nil {
			t.Fatal(err)
		}
	}
	return &beangraph.CoreResolver{Core: core}
}

func persistedOrder(t *testing.T, r *beangraph.CoreResolver) []*bean.Bean {
	t.Helper()
	fresh := &beangraph.CoreResolver{Core: beancore.New(r.Core.Root(), r.Core.Config())}
	if err := fresh.Core.Load(); err != nil {
		t.Fatal(err)
	}
	items, err := fresh.Beans(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	return items
}

func TestMoveBean(t *testing.T) {
	for _, tt := range []struct {
		name    string
		keys    [5]string
		from    int
		delta   int
		want    string
		changes int
	}{
		{"first up", [5]string{}, 0, -1, "abcde", 0},
		{"last down", [5]string{"A", "B"}, 4, 1, "abcde", 0},
		{"ranked down", [5]string{"A", "B", "C", "D", "E"}, 1, 1, "acbde", 1},
		{"ranked up", [5]string{"A", "B", "C", "D", "E"}, 3, -1, "abdce", 1},
		{"unranked down", [5]string{}, 2, 1, "abdce", 3},
		{"mixed up", [5]string{"A"}, 3, -1, "abdce", 2},
		{"cross into ranked", [5]string{"A", "B"}, 2, -1, "acbde", 1},
		{"cross into unranked", [5]string{"A", "B"}, 1, 1, "acbde", 1},
		{"duplicate ranks", [5]string{"B", "B", "B", "B", "B"}, 2, 1, "abdce", 2},
		{"minimum rank", [5]string{"0"}, 1, -1, "bacde", 2},
		{"no midpoint", [5]string{"A", "A0", "C", "D"}, 2, -1, "acbde", 1},
		{"saturated suffix", [5]string{"Az", "B", "C", "C"}, 2, -1, "acbde", 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var items [5]*bean.Bean
			for i, key := range tt.keys {
				items[i] = &bean.Bean{ID: string(rune('a' + i)), Order: key}
			}
			r := orderResolver(t, items[:]...)
			if err := New(r.Core, r.Core.Config()).moveBean(items[tt.from], tt.delta, false); err != nil {
				t.Fatal(err)
			}
			var got string
			changes := 0
			for _, item := range persistedOrder(t, r) {
				got += item.ID
				if item.Order != tt.keys[item.ID[0]-'a'] {
					changes++
				}
			}
			if got != tt.want || changes != tt.changes {
				t.Fatalf("got %s with %d rank changes, want %s with %d", got, changes, tt.want, tt.changes)
			}
		})
	}
}

func TestMoveBeanGroup(t *testing.T) {
	for _, tt := range []struct {
		name  string
		board bool
		want  string
	}{
		{"siblings only", false, "acdb"},
		{"flat board", true, "acbd"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			b := &bean.Bean{ID: "b", Parent: "p", Order: "B"}
			r := orderResolver(t,
				&bean.Bean{ID: "p", Status: "draft"},
				&bean.Bean{ID: "a", Parent: "p", Order: "A"}, b,
				&bean.Bean{ID: "old", Parent: "p", Order: "BV"},
				&bean.Bean{ID: "c", Order: "C"},
				&bean.Bean{ID: "d", Parent: "p", Order: "D"},
			)
			if err := r.Core.Archive("old"); err != nil {
				t.Fatal(err)
			}
			if err := New(r.Core, r.Core.Config()).moveBean(b, 1, tt.board); err != nil {
				t.Fatal(err)
			}
			var got string
			for _, item := range persistedOrder(t, r) {
				switch item.ID {
				case "old":
					if item.Order != "BV" {
						t.Fatal("archived bean was reordered")
					}
				case "p":
					if item.Order != "" {
						t.Fatal("bean in another status was reordered")
					}
				default:
					got += item.ID
				}
			}
			if got != tt.want {
				t.Fatalf("got %s, want %s", got, tt.want)
			}
		})
	}
}
