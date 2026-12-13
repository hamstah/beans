package commands

import (
	"encoding/json"
	"maps"
	"strings"
	"testing"

	"github.com/hamstah/beans/internal/output"
	"github.com/hamstah/beans/pkg/bean"
)

func TestProgressScope(t *testing.T) {
	setupWorkflow(t,
		&bean.Bean{ID: "test-ship", Type: "milestone", Status: "in-progress"},
		&bean.Bean{ID: "test-plan", Type: "epic", Status: "todo", Parent: "test-ship"},
		&bean.Bean{ID: "test-work", Type: "task", Status: "completed", Parent: "test-plan"},
		&bean.Bean{ID: "test-docs", Type: "task", Status: "completed", Parent: "test-ship"},
		&bean.Bean{ID: "test-drop", Type: "task", Status: "scrapped", Parent: "test-ship"},
		&bean.Bean{ID: "test-idea", Type: "feature", Status: "draft"},
	)
	for _, tc := range []struct {
		parent                    string
		total, completed, percent int
	}{
		{"", 6, 2, 33},
		{"ship", 3, 1, 33},
		{"test-plan", 1, 1, 100},
		{"work", 0, 0, 0},
	} {
		args := []string{"progress", "--json"}
		if tc.parent != "" {
			args = append(args, "--parent", tc.parent)
		}
		data, err := runWorkflow(t, args...)
		if err != nil {
			t.Fatal(err)
		}
		var report progressReport
		if err := json.Unmarshal([]byte(data), &report); err != nil {
			t.Fatal(err)
		}
		if report.Total != tc.total || report.Completed != tc.completed || report.Percent != tc.percent {
			t.Errorf("%v: unexpected progress: %s", args, data)
		}
		if tc.parent == "" && !maps.Equal(report.ByStatus, map[string]int{"in-progress": 1, "todo": 1, "draft": 1, "completed": 2, "scrapped": 1}) {
			t.Errorf("unexpected status counts: %s", data)
		}
	}
	text, err := runWorkflow(t, "progress", "--parent", "ship")
	if err != nil || !strings.Contains(text, "33% complete (1/3)") || !strings.Contains(text, "1  scrapped") {
		t.Fatalf("expected scoped status report: %q, err=%v", text, err)
	}
	data, err := runWorkflow(t, "progress", "--parent", "missing", "--json")
	var resp output.Response
	if err == nil || json.Unmarshal([]byte(data), &resp) != nil || resp.Code != output.ErrNotFound {
		t.Fatalf("missing parent should not return project totals: %s, err=%v", data, err)
	}
}

func TestMilestones(t *testing.T) {
	setupWorkflow(t,
		&bean.Bean{ID: "test-past", Type: "milestone", Status: "completed", Priority: "critical"},
		&bean.Bean{ID: "test-stop", Type: "milestone", Status: "scrapped", Priority: "low"},
		&bean.Bean{ID: "test-next", Type: "milestone", Title: "Next release", Status: "todo", Priority: "high"},
		&bean.Bean{ID: "test-back", Type: "milestone", Status: "draft"},
		&bean.Bean{ID: "test-epic", Type: "epic", Status: "todo", Parent: "test-next"},
		&bean.Bean{ID: "test-sub1", Type: "task", Status: "completed", Parent: "test-epic"},
		&bean.Bean{ID: "test-read", Type: "feature", Status: "completed", Parent: "test-next"},
		&bean.Bean{ID: "test-skip", Type: "task", Status: "scrapped", Parent: "test-next"},
	)
	for _, tc := range []struct {
		args []string
		ids  []string
	}{
		{[]string{"milestones", "--json"}, []string{"test-next", "test-back"}},
		{[]string{"milestones", "--all", "--json"}, []string{"test-past", "test-next", "test-back", "test-stop"}},
	} {
		data, err := runWorkflow(t, tc.args...)
		if err != nil {
			t.Fatal(err)
		}
		var rows []milestoneReport
		if err := json.Unmarshal([]byte(data), &rows); err != nil || len(rows) != len(tc.ids) {
			t.Fatalf("%v: %s, err=%v", tc.args, data, err)
		}
		for i, m := range rows {
			if m.ID != tc.ids[i] {
				t.Errorf("expected priority order %v, got %s", tc.ids, data)
			}
			if m.ID == "test-next" && (m.Completed != 1 || m.Total != 3 || m.Percent != 33) {
				t.Errorf("expected direct children only, got %+v", m)
			}
			if m.ID == "test-back" && (m.Total != 0 || m.Percent != 0 || m.Priority != "normal") {
				t.Errorf("unexpected empty milestone: %+v", m)
			}
		}
	}
	text, err := runWorkflow(t, "milestones")
	if err != nil || !strings.Contains(text, "1/3 completed  Next release") || !strings.Contains(text, "0/0 completed") {
		t.Fatalf("missing milestone progress: %q, err=%v", text, err)
	}
}

func TestEmptyReports(t *testing.T) {
	setupWorkflow(t)
	for _, tc := range []struct{ cmd, want string }{
		{"progress", "0% complete (0/0)"},
		{"milestones", "No milestones found"},
	} {
		text, err := runWorkflow(t, tc.cmd)
		if err != nil || !strings.Contains(text, tc.want) {
			t.Errorf("%s: %q, err=%v", tc.cmd, text, err)
		}
	}
	data, err := runWorkflow(t, "milestones", "--json")
	if err != nil || strings.TrimSpace(data) != "[]" {
		t.Errorf("expected empty JSON array, got %s, err=%v", data, err)
	}
}
