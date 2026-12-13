package commands

import (
	"strings"
	"testing"

	"github.com/hamstah/beans/pkg/bean"
	"github.com/hamstah/beans/pkg/config"
	"github.com/spf13/cobra"
)

func TestShowOutputProfiles(t *testing.T) {
	testCore, cleanup := setupQueryTestCore(t)
	defer cleanup()
	oldCfg := cfg
	defer func() { cfg = oldCfg }()
	cfg = config.Default()

	b := &bean.Bean{ID: "test-1", Title: "Check colors", Status: "todo", Type: "task", Body: "# Details\n\nA **bold** word."}
	if err := testCore.Create(b); err != nil {
		t.Fatal(err)
	}

	t.Setenv("TERM", "xterm-256color")
	t.Setenv("TTY_FORCE", "")
	t.Setenv("CLICOLOR", "")
	for _, tt := range []struct {
		name, force, noColor string
		wantANSI             bool
	}{
		{"pipe", "", "", false},
		{"forced color", "1", "", true},
		{"NO_COLOR overrides forced color", "1", "yes", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("CLICOLOR_FORCE", tt.force)
			t.Setenv("NO_COLOR", tt.noColor)
			var out strings.Builder
			cmd := &cobra.Command{}
			cmd.SetOut(&out)
			if err := showCmd.RunE(cmd, []string{b.ID}); err != nil {
				t.Fatal(err)
			}
			got := out.String()
			if strings.Contains(got, "\x1b") != tt.wantANSI {
				t.Errorf("expected ANSI=%t, got %q", tt.wantANSI, got)
			}
			for _, want := range []string{b.ID, b.Title, "# Details", "A **bold** word."} {
				if !strings.Contains(got, want) {
					t.Errorf("missing %q in redirected output: %q", want, got)
				}
			}
		})
	}
}
