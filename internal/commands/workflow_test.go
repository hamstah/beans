package commands

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/hamstah/beans/internal/output"
	"github.com/hamstah/beans/pkg/bean"
	"github.com/spf13/cobra"
)

func setupWorkflow(t *testing.T, beans ...*bean.Bean) {
	t.Helper()
	t.Setenv("NO_COLOR", "1")
	c, cleanup := setupQueryTestCore(t)
	t.Cleanup(cleanup)
	oldCfg := cfg
	t.Cleanup(func() { cfg = oldCfg })
	cfg = c.Config()
	cfg.Beans.Prefix = "test-"
	for _, b := range beans {
		if err := c.Create(b); err != nil {
			t.Fatal(err)
		}
	}
}

func runWorkflow(t *testing.T, args ...string) (string, error) {
	t.Helper()
	root := &cobra.Command{Use: "beans", SilenceErrors: true, SilenceUsage: true}
	RegisterNextCmd(root)
	RegisterClaimCmd(root)
	RegisterStartCmd(root)
	RegisterCompleteCmd(root)
	RegisterScrapCmd(root)
	RegisterProgressCmd(root)
	RegisterMilestonesCmd(root)
	root.SetArgs(args)

	// The shared JSON output helpers write directly to stdout.
	out, err := os.CreateTemp(t.TempDir(), "stdout")
	if err != nil {
		t.Fatal(err)
	}
	original := os.Stdout
	defer func() { os.Stdout = original }()
	os.Stdout = out
	runErr := root.Execute()
	if err := out.Close(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(out.Name())
	if err != nil {
		t.Fatal(err)
	}
	return string(data), runErr
}

func TestNextPriorityAndDetails(t *testing.T) {
	b := &bean.Bean{ID: "test-m001", Title: "Zulu", Status: "todo", Priority: "high", Body: "Read the instructions"}
	setupWorkflow(t, b,
		&bean.Bean{ID: "test-a001", Title: "Lower priority", Status: "todo", Priority: "normal"},
		&bean.Bean{ID: "test-z001", Title: "Alpha", Status: "todo", Priority: "high"},
	)
	text, err := runWorkflow(t, "next")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{b.ID, b.Title, b.Priority, b.Body} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %q in next output: %q", want, text)
		}
	}
	if strings.Contains(text, "test-z001") || strings.Contains(text, "test-a001") {
		t.Errorf("expected only the selected bean, got %q", text)
	}
	data, err := runWorkflow(t, "next", "--json")
	if err != nil {
		t.Fatal(err)
	}
	var got bean.Bean
	if err := json.Unmarshal([]byte(data), &got); err != nil {
		t.Fatal(err)
	}
	if got.ID != b.ID || got.Status != "todo" || got.Body != b.Body {
		t.Errorf("expected full unmodified bean, got %s", data)
	}
}

func TestNextNoReadyBeans(t *testing.T) {
	setupWorkflow(t,
		&bean.Bean{ID: "test-busy", Status: "in-progress"},
		&bean.Bean{ID: "test-plan", Status: "draft"},
		&bean.Bean{ID: "test-done", Status: "completed"},
		&bean.Bean{ID: "test-stop", Status: "scrapped"},
		&bean.Bean{ID: "test-wait", Status: "todo", BlockedBy: []string{"test-busy"}},
		&bean.Bean{ID: "test-task", Status: "todo", Parent: "test-wait"},
		&bean.Bean{ID: "test-sub1", Status: "todo", Parent: "test-done"},
		&bean.Bean{ID: "test-sub2", Status: "todo", Parent: "test-stop"},
	)
	text, err := runWorkflow(t, "next")
	if err != nil || !strings.Contains(text, "beans list --is-blocked") {
		t.Fatalf("expected empty-state hint, got %q, err=%v", text, err)
	}
	data, err := runWorkflow(t, "next", "--json")
	if err != nil || strings.TrimSpace(data) != "null" {
		t.Fatalf("expected JSON null, got %q, err=%v", data, err)
	}
}

func TestStartAndComplete(t *testing.T) {
	b := &bean.Bean{ID: "test-work", Title: "Repair pipeline", Status: "todo", Body: "\nInspect the logs"}
	setupWorkflow(t, b)
	text, err := runWorkflow(t, "start", "work")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{b.ID, b.Title, "in-progress", "Inspect the logs"} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %q in start output: %q", want, text)
		}
	}
	text, err = runWorkflow(t, "complete", "work")
	if err != nil || !strings.Contains(text, b.Title) || !strings.Contains(text, "Completed") {
		t.Fatalf("expected titled confirmation, got %q, err=%v", text, err)
	}
	if err := core.Load(); err != nil {
		t.Fatal(err)
	}
	got, err := core.Get(b.ID)
	if err != nil || got.Status != "completed" || got.Body != "\nInspect the logs" {
		t.Fatalf("completion without a summary should preserve the body, got %+v, err=%v", got, err)
	}
}

func TestScrapRequiresReason(t *testing.T) {
	setupWorkflow(t, &bean.Bean{ID: "test-work", Title: "Old plan", Status: "todo", Body: "\nKeep the plan"})
	for _, args := range [][]string{
		{"scrap", "work", "--json"},
		{"scrap", "work", "--json", "--reason", " \t "},
		{"scrap", "work", "--json", "--reason", `\n`},
	} {
		data, err := runWorkflow(t, args...)
		var resp output.Response
		if err == nil || json.Unmarshal([]byte(data), &resp) != nil || resp.Code != output.ErrValidation || !strings.Contains(resp.Error, "--reason") {
			t.Fatalf("expected a reason error: %s, err=%v", data, err)
		}
	}
	if err := core.Load(); err != nil {
		t.Fatal(err)
	}
	stored, err := core.Get("test-work")
	if err != nil || stored.Status != "todo" || stored.Body != "\nKeep the plan" {
		t.Fatalf("invalid reason changed the bean: %+v, err=%v", stored, err)
	}
	text, err := runWorkflow(t, "scrap", "work", "--reason", `Superseded\nSee test-next`, "--if-match", stored.ETag())
	if err != nil || !strings.Contains(text, "Scrapped test-work: Old plan") {
		t.Fatalf("expected confirmation: %q, err=%v", text, err)
	}
	if err := core.Load(); err != nil {
		t.Fatal(err)
	}
	stored, err = core.Get("test-work")
	if err != nil || stored.Status != "scrapped" || stored.Body != "\nKeep the plan\n\n## Reasons for Scrapping\n\nSuperseded\nSee test-next" {
		t.Fatalf("expected preserved body and reason: %+v, err=%v", stored, err)
	}
}

func TestScrapFromStdin(t *testing.T) {
	setupWorkflow(t, &bean.Bean{ID: "test-work", Title: "Old plan", Status: "todo", Body: "\nOriginal"})
	stdin, err := os.CreateTemp(t.TempDir(), "reason")
	if err != nil {
		t.Fatal(err)
	}
	defer stdin.Close()
	if _, err := stdin.WriteString("First line\nSecond line\n"); err != nil {
		t.Fatal(err)
	}
	if _, err := stdin.Seek(0, 0); err != nil {
		t.Fatal(err)
	}
	old := os.Stdin
	defer func() { os.Stdin = old }()
	os.Stdin = stdin
	data, err := runWorkflow(t, "scrap", "work", "--reason", "-", "--json")
	var resp output.Response
	if err != nil || json.Unmarshal([]byte(data), &resp) != nil || !resp.Success || resp.Bean == nil ||
		resp.Bean.Status != "scrapped" || resp.Bean.Body != "\nOriginal\n\n## Reasons for Scrapping\n\nFirst line\nSecond line" {
		t.Fatalf("unexpected scrap response: %s, err=%v", data, err)
	}
}

func TestWorkflowIfMatchAndSummary(t *testing.T) {
	b := &bean.Bean{ID: "test-work", Title: "Fix build", Status: "todo", Body: "\nOriginal text"}
	setupWorkflow(t, b)
	cfg.Beans.RequireIfMatch = true
	check := func(wantCode, wantStatus, wantBody string, args ...string) string {
		t.Helper()
		data, err := runWorkflow(t, append(args, "--json")...)
		var resp output.Response
		if decodeErr := json.Unmarshal([]byte(data), &resp); decodeErr != nil {
			t.Fatalf("%v: %v", args, decodeErr)
		}
		if (err != nil) != (wantCode != "") || resp.Code != wantCode || resp.Success != (err == nil) {
			t.Fatalf("%v: unexpected response %s, err=%v", args, data, err)
		}
		if resp.Success && (resp.Bean == nil || resp.Bean.ID != b.ID || resp.Bean.Status != wantStatus || resp.Bean.Body != wantBody) {
			t.Fatalf("%v: unexpected updated bean: %s", args, data)
		}
		if err := core.Load(); err != nil {
			t.Fatal(err)
		}
		stored, err := core.Get(b.ID)
		if err != nil || stored.Status != wantStatus || stored.Body != wantBody {
			t.Fatalf("%v: unexpected stored bean: %+v, err=%v", args, stored, err)
		}
		return stored.ETag()
	}

	initial := check(output.ErrConflict, "todo", b.Body, "start", "work")
	started := check("", "in-progress", b.Body, "start", "work", "--if-match", initial)
	check(output.ErrConflict, "in-progress", b.Body, "scrap", "work", "--if-match", initial, "--reason", "Stale")
	check(output.ErrConflict, "in-progress", b.Body, "complete", "work", "--if-match", initial, "--summary", "Stale")
	check("", "completed", b.Body+"\n\n## Summary of Changes\n\nFixed\nVerified",
		"complete", "work", "--if-match", started, "--summary", `Fixed\nVerified`)
}
