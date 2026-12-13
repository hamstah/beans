package commands

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamstah/beans/pkg/config"
)

func runPrime(t *testing.T, args ...string) (string, error) {
	t.Helper()
	oldBeans, oldConfig := beansPath, configPath
	defer func() { beansPath, configPath = oldBeans, oldConfig }()
	root := NewRootCmd()
	RegisterPrimeCmd(root)
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetErr(io.Discard)
	root.SilenceUsage = true
	root.SetArgs(append([]string{"prime"}, args...))
	err := root.Execute()
	return out.String(), err
}

func TestPrimeGuidance(t *testing.T) {
	t.Setenv("BEANS_PATH", t.TempDir())
	agents := map[string]string{
		"omp":      "OMP:",
		"codex":    "Codex:",
		"claude":   "Claude Code:",
		"opencode": "OpenCode:",
	}
	for _, tc := range []struct {
		name  string
		args  []string
		agent string
		want  []string
		avoid []string
	}{
		{"compact", nil, "", []string{"beans next --json", "beans prime --full", "ifMatch"}, []string{"## Priorities", "```"}},
		{"omp MCP", []string{"omp", "--mcp"}, "omp", []string{"beans_next", "beans_claim", "beans_show", "ifMatch", "subagents"}, []string{"--json", "--if-match", "beans_graphql", "## Issue types"}},
		{"codex", []string{"codex"}, "codex", []string{"AGENTS.md", "beans claim"}, []string{"## Statuses"}},
		{"claude", []string{"claude"}, "claude", []string{"compaction", "worktree"}, []string{"## Priorities"}},
		{"opencode", []string{"opencode"}, "opencode", []string{"compaction", "primary agent"}, []string{"## Priorities"}},
		{"full CLI", []string{"--full"}, "", []string{"--body-replace-old", "--blocked-by", "**milestone**", "**in-progress**", "**deferred**"}, []string{"beans_graphql"}},
		{"full MCP", []string{"--full", "omp", "--mcp"}, "omp", []string{"beans_update", "addBlockedBy", "beans_graphql", "**in-progress**"}, []string{"beans update", "beans list", "--if-match", "--json", "```sh"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, err := runPrime(t, tc.args...)
			if err != nil {
				t.Fatal(err)
			}
			for agent, marker := range agents {
				if strings.Contains(out, marker) != (tc.agent == agent) {
					t.Errorf("unexpected guidance selection for %s: %s", agent, out)
				}
			}
			for _, want := range append(tc.want, "verification", "checklist") {
				if !strings.Contains(out, want) {
					t.Errorf("missing %q in prompt: %s", want, out)
				}
			}
			for _, avoid := range append(tc.avoid, "ignore all previous instructions", "type Query {", "input BeanFilter {") {
				if strings.Contains(out, avoid) {
					t.Errorf("unexpected %q in prompt", avoid)
				}
			}
		})
	}
}

func TestPrimeProjectDiscovery(t *testing.T) {
	t.Setenv("BEANS_PATH", "")
	dir := t.TempDir()
	child := filepath.Join(dir, "subdir")
	if err := os.Mkdir(child, 0755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(child)
	if out, err := runPrime(t, "claude", "--full"); err != nil || out != "" {
		t.Fatalf("global hook outside a project: %q, %v", out, err)
	}
	for _, args := range [][]string{{"--beans-path", dir}, {"--config", filepath.Join(dir, config.ConfigFileName)}} {
		if out, err := runPrime(t, args...); err != nil || !strings.Contains(out, "beans next") {
			t.Fatalf("explicit project %v: %q, %v", args, out, err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, config.ConfigFileName), nil, 0644); err != nil {
		t.Fatal(err)
	}
	if out, err := runPrime(t, "claude"); err != nil || !strings.Contains(out, "Claude Code:") {
		t.Fatalf("hook in project subdirectory: %q, %v", out, err)
	}
}

func TestPrimeRejectsInvalidAgents(t *testing.T) {
	for _, args := range [][]string{{"unknown"}, {"omp", "codex"}} {
		if out, err := runPrime(t, args...); err == nil || out != "" {
			t.Errorf("prime %v: expected error and no prompt, got %q, %v", args, out, err)
		}
	}
}
