package beangraph

import (
	"bytes"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/hamstah/beans/pkg/bean"
	"github.com/hamstah/beans/pkg/beancore"
	"github.com/hamstah/beans/pkg/beangraph/model"
	"github.com/hamstah/beans/pkg/config"
)

func TestCreateBeanRejectsInvalidInput(t *testing.T) {
	unknown, empty, prefix := "unknown", "", "a--b"
	tooLarge := strings.Repeat("é", 1<<19) + "x"
	for _, tc := range []struct {
		name  string
		input model.CreateBeanInput
		field string
	}{
		{"missing title", model.CreateBeanInput{}, "title"},
		{"blank title", model.CreateBeanInput{Title: " \t\u2003"}, "title"},
		{"long title", model.CreateBeanInput{Title: strings.Repeat("é", 1001)}, "title"},
		{"unknown status", model.CreateBeanInput{Title: "Create", Status: &unknown}, "status"},
		{"empty status", model.CreateBeanInput{Title: "Create", Status: &empty}, "status"},
		{"unknown type", model.CreateBeanInput{Title: "Create", Type: &unknown}, "type"},
		{"empty type", model.CreateBeanInput{Title: "Create", Type: &empty}, "type"},
		{"unknown priority", model.CreateBeanInput{Title: "Create", Priority: &unknown}, "priority"},
		{"invalid prefix", model.CreateBeanInput{Title: "Create", Prefix: &prefix}, "prefix"},
		{"invalid tag", model.CreateBeanInput{Title: "Create", Tags: []string{"valid", "bad--tag"}}, "tag"},
		{"large body", model.CreateBeanInput{Title: "Create", Body: &tooLarge}, "body"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := CoreResolver{Core: beancore.New(t.TempDir(), config.Default())}
			_, err := r.CreateBean(t.Context(), tc.input)
			if err == nil || !strings.Contains(err.Error(), tc.field) {
				t.Errorf("CreateBean error = %v, want %s error", err, tc.field)
			}
			entries, err := os.ReadDir(r.Core.Root())
			if err != nil {
				t.Fatal(err)
			}
			if len(entries) != 0 || len(r.Core.All()) != 0 {
				t.Error("rejected creation left a bean on disk or in memory")
			}
		})
	}
}

func TestNonWordTitlePreservesPrefixedID(t *testing.T) {
	r := CoreResolver{Core: beancore.New(t.TempDir(), config.DefaultWithPrefix("test-"))}
	b, err := r.CreateBean(t.Context(), model.CreateBeanInput{Title: "???"})
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Core.Load(); err != nil {
		t.Fatal(err)
	}
	if loaded, err := r.Core.Get(b.ID); err != nil || loaded.Title != b.Title {
		t.Fatalf("reloaded %s: %+v, %v", b.ID, loaded, err)
	}
}

func TestCreateBeanPrefix(t *testing.T) {
	for _, prefix := range []string{"", "beans-", "SYNC-TASK-", "Team-2", "abc"} {
		t.Run("accept "+prefix, func(t *testing.T) {
			r := CoreResolver{Core: beancore.New(t.TempDir(), config.DefaultWithPrefix("default-"))}
			got, err := r.CreateBean(t.Context(), model.CreateBeanInput{Title: "Example", Prefix: &prefix})
			if err != nil {
				t.Fatal(err)
			}
			want := prefix
			if want == "" {
				want = "default-"
			}
			if !strings.HasPrefix(got.ID, want) {
				t.Errorf("ID = %q, want prefix %q", got.ID, want)
			}
		})
	}
	for _, prefix := range []string{"-", "-abc", "abc--", "../", `a\b`, "a.b", "a b", "a\n"} {
		t.Run("reject "+prefix, func(t *testing.T) {
			err := validateCreate(model.CreateBeanInput{Title: "Example", Prefix: &prefix})
			if err == nil || !strings.Contains(err.Error(), "prefix") {
				t.Errorf("prefix %q: got %v, want prefix error", prefix, err)
			}
		})
	}
}

func TestUpdateBeanRejectsInvalidInput(t *testing.T) {
	unknown, empty, blank, changed := "unknown", "", " \t", "Changed"
	longTitle := strings.Repeat("é", 1001)
	tooLarge := strings.Repeat("é", 1<<19) + "x"
	// Adding to "old" also inserts two newlines, putting the result one byte over.
	addition := tooLarge[:(1<<20)-4]
	for _, tc := range []struct {
		name  string
		input model.UpdateBeanInput
		field string
	}{
		{"blank title", model.UpdateBeanInput{Title: &blank}, "title"},
		{"long title", model.UpdateBeanInput{Title: &longTitle}, "title"},
		{"unknown status", model.UpdateBeanInput{Status: &unknown}, "status"},
		{"empty status", model.UpdateBeanInput{Status: &empty}, "status"},
		{"unknown type", model.UpdateBeanInput{Type: &unknown}, "type"},
		{"empty type", model.UpdateBeanInput{Type: &empty}, "type"},
		{"unknown priority", model.UpdateBeanInput{Priority: &unknown}, "priority"},
		{"replace tags", model.UpdateBeanInput{Tags: []string{"ok", "Two"}}, "tag"},
		{"add tags", model.UpdateBeanInput{AddTags: []string{"ok", ""}}, "tag"},
		{"remove tags", model.UpdateBeanInput{RemoveTags: []string{"keep", "bad tag"}}, "tag"},
		{"large body", model.UpdateBeanInput{Body: &tooLarge}, "body"},
		{"append separator", model.UpdateBeanInput{BodyMod: &model.BodyModification{Append: &addition}}, "body"},
		{"replacement growth", model.UpdateBeanInput{BodyMod: &model.BodyModification{
			Replace: []*model.ReplaceOperation{{Old: "ol", New: tooLarge[:1<<20]}},
		}}, "body"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := CoreResolver{Core: beancore.New(t.TempDir(), config.Default())}
			original := &bean.Bean{ID: "test", Title: "Original", Body: "old", Tags: []string{"keep"}}
			if err := r.Core.Create(original); err != nil {
				t.Fatal(err)
			}
			path := r.Core.FullPath(original)
			before, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if tc.input.Title == nil {
				tc.input.Title = &changed // A valid edit must not leak on failure.
			}
			_, err = r.UpdateBean(t.Context(), original.ID, tc.input)
			if err == nil || !strings.Contains(err.Error(), tc.field) {
				t.Errorf("UpdateBean error = %v, want %s error", err, tc.field)
			}
			after, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(after, before) {
				t.Error("rejected update changed the file")
			}
			live, err := r.Core.Get(original.ID)
			if err != nil {
				t.Fatal(err)
			}
			content, err := live.Render()
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(content, before) || r.Core.HasDirty() {
				t.Error("rejected update changed the live bean")
			}
		})
	}
}

func TestBeanInputAtLimits(t *testing.T) {
	r := CoreResolver{Core: beancore.New(t.TempDir(), config.Default())}
	title := strings.Repeat("é", 1000)
	body := strings.Repeat("é", 1<<19)
	priority := "critical"
	created, err := r.CreateBean(t.Context(), model.CreateBeanInput{
		Title: title, Body: &body, Priority: &priority, Tags: []string{"release-2"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if created.Title != title || created.Body != body {
		t.Error("creation truncated content at the limit")
	}

	empty, addition := "", "ok"
	updated, err := r.UpdateBean(t.Context(), created.ID, model.UpdateBeanInput{
		Title: &title, Priority: &empty, Tags: []string{},
		BodyMod: &model.BodyModification{
			Replace: []*model.ReplaceOperation{{Old: body, New: body[:len(body)-4]}},
			Append:  &addition,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Title != title || len(updated.Body) != 1<<20 || !strings.HasSuffix(updated.Body, "\n\nok") {
		t.Error("expected the full title and modified body at the limit")
	}
	if updated.Priority != "" || len(updated.Tags) != 0 {
		t.Error("empty priority and tag list should clear both fields")
	}
}

func TestUpdateBeanPreservesUntouchedLegacyFields(t *testing.T) {
	r := CoreResolver{Core: beancore.New(t.TempDir(), config.Default())}
	body := strings.Repeat("x", (1<<20)+1)
	legacy := &bean.Bean{
		ID: "legacy", Title: " ", Status: "old-status", Type: "old-type", Priority: "old-priority",
		Tags: []string{"OLD"}, Body: body,
	}
	if err := r.Core.Create(legacy); err != nil {
		t.Fatal(err)
	}
	updated, err := r.UpdateBean(t.Context(), legacy.ID, model.UpdateBeanInput{AddTags: []string{"new"}})
	if err != nil {
		t.Fatal(err)
	}
	if !updated.HasTag("new") || !slices.Contains(updated.Tags, "OLD") {
		t.Error("expected the new tag alongside the legacy tag")
	}
	if updated.Title != " " || updated.Body != body || updated.Status != "old-status" ||
		updated.Type != "old-type" || updated.Priority != "old-priority" {
		t.Error("tag edit rewrote unrelated legacy fields")
	}
}
