package commands

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BurntSushi/toml"
	"github.com/hamstah/beans/pkg/config"
	"github.com/tidwall/pretty"
)

func runInit(t *testing.T, args ...string) error {
	t.Helper()
	oldBeans, oldConfig := beansPath, configPath
	defer func() { beansPath, configPath = oldBeans, oldConfig }()
	root := NewRootCmd()
	RegisterInitCmd(root)
	root.SetOut(io.Discard)
	root.SetErr(io.Discard)
	root.SilenceUsage = true
	root.SetArgs(append([]string{"init"}, args...))
	return root.Execute()
}

func seedInitFile(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
}

func initContents(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestInitPreservesProject(t *testing.T) {
	t.Chdir(t.TempDir())
	const settings = "# Custom settings\nbeans:\n  path: tracker\n  prefix: custom-\n  require_if_match: true\nserver:\n  port: 4321\n"
	seedInitFile(t, ".beans.yml", settings)
	seedInitFile(t, "tracker/.gitignore", "# Private\r\nlocal/")
	seedInitFile(t, "tracker/custom-item.md", "user content")
	for range 2 {
		if err := runInit(t); err != nil {
			t.Fatal(err)
		}
		if initContents(t, ".beans.yml") != settings || initContents(t, "tracker/custom-item.md") != "user content" {
			t.Fatal("existing project was changed")
		}
		if got := initContents(t, "tracker/.gitignore"); got != "# Private\r\nlocal/\r\n.conversations/\r\n" {
			t.Fatalf("ignore rules: %q", got)
		}
	}
	for _, path := range []string{".beans", ".omp", ".codex", ".claude", ".warp", ".opencode"} {
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatalf("unexpected %s", path)
		}
	}
}

func TestInitAgentRepair(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	if err := runInit(t, "--agent", "omp", "--agent", "omp"); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load(".beans.yml")
	if err != nil || cfg.Beans.Prefix != filepath.Base(dir)+"-" || cfg.Project.Name != filepath.Base(dir) {
		t.Fatalf("project defaults: %+v, %v", cfg, err)
	}
	const server = `{"mcpServers":{"beans":{"command":"mise","args":["run","beans","--","mcp"]}}}`
	seedInitFile(t, ".omp/mcp.json", server)
	seedInitFile(t, ".omp/extensions/beans.ts", "// my own extension")
	if err := os.Remove(".omp/APPEND_SYSTEM.md"); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(".beans/.gitignore"); err != nil {
		t.Fatal(err)
	}
	if err := runInit(t, "--agent", "omp", "--agent", "codex"); err != nil {
		t.Fatal(err)
	}
	if initContents(t, ".omp/mcp.json") != server || initContents(t, ".omp/extensions/beans.ts") != "// my own extension" {
		t.Fatal("replaced custom OMP setup")
	}
	if !strings.Contains(initContents(t, ".omp/APPEND_SYSTEM.md"), "beans prime omp --mcp") || !strings.Contains(initContents(t, ".beans/.gitignore"), ".conversations/") {
		t.Fatal("missing project or agent files were not repaired")
	}
	if !strings.Contains(initContents(t, ".codex/config.toml"), "[mcp_servers.beans]") {
		t.Fatal("second client was not added")
	}
}

func TestInitAgentsMergeOnce(t *testing.T) {
	t.Chdir(t.TempDir())
	const custom = `"other": {"command":"example", "id":9007199254740993}`
	const codex = "# User preferences\nmodel = 'my-model'\n[mcp_servers.other]\ncommand = 'tool'"
	const hook = `{"hooks":[{"type":"command","command":"echo hello"}]}`
	seedInitFile(t, ".omp/mcp.json", `{"extra":true,"mcpServers":{`+custom+`}}`)
	seedInitFile(t, ".omp/APPEND_SYSTEM.md", "Keep this instruction.")
	seedInitFile(t, ".codex/config.toml", codex)
	seedInitFile(t, ".claude/settings.json", `{"permissions":{"allow":["Read"]},"hooks":{"SessionStart":[`+hook+`],"Stop":[]}}`)
	seedInitFile(t, "opencode.jsonc", "{\n // Keep this comment\n \"mcp\":{\"servers\":{"+custom+",}},\n}\n")
	args := []string{"--agent", "omp", "--agent", "codex", "--agent", "claude", "--agent", "warp", "--agent", "opencode"}
	if err := runInit(t, args...); err != nil {
		t.Fatal(err)
	}
	for path, command := range map[string]string{
		".omp/mcp.json":   `"command":"beans","args":["mcp"]`,
		".mcp.json":       `"command":"beans","args":["mcp"]`,
		".warp/.mcp.json": `"command":"beans","args":["mcp","--read-only"]`,
		"opencode.jsonc":  `"type":"local","command":["beans","mcp"]`,
	} {
		text := initContents(t, path)
		data := pretty.Spec([]byte(text))
		if !json.Valid(data) || !strings.Contains(string(pretty.Ugly(data)), `"beans":{`+command+`}`) {
			t.Fatalf("%s: %s", path, text)
		}
	}
	if !strings.Contains(initContents(t, ".omp/mcp.json"), custom) || !strings.HasPrefix(initContents(t, ".omp/APPEND_SYSTEM.md"), "Keep this instruction.") {
		t.Fatal("OMP settings changed")
	}
	if got := initContents(t, "opencode.jsonc"); !strings.Contains(got, custom) || !strings.Contains(got, "// Keep this comment") {
		t.Fatalf("lost JSONC settings: %s", got)
	}
	if _, err := os.Stat("opencode.json"); !os.IsNotExist(err) {
		t.Fatal("created a competing OpenCode config")
	}
	if got := initContents(t, ".claude/settings.json"); !json.Valid([]byte(got)) || !strings.Contains(got, hook) || !strings.Contains(got, `"allow":["Read"]`) || !strings.Contains(got, "beans prime claude") {
		t.Fatalf("Claude settings: %s", got)
	}
	var cfg struct {
		Servers map[string]struct{ Command string } `toml:"mcp_servers"`
	}
	if got := initContents(t, ".codex/config.toml"); !strings.HasPrefix(got, codex) || toml.Unmarshal([]byte(got), &cfg) != nil || cfg.Servers["beans"].Command != "beans" || cfg.Servers["other"].Command != "tool" {
		t.Fatalf("Codex settings: %s", got)
	}
	if !strings.Contains(initContents(t, ".codex/hooks.json"), "beans prime codex") {
		t.Fatal("missing Codex session hook")
	}
	// An idempotent invocation must not even touch timestamps on disk.
	stamp := time.Unix(1600000000, 0)
	paths := []string{".beans.yml", ".beans/.gitignore", ".omp/mcp.json", ".omp/extensions/beans.ts", ".omp/APPEND_SYSTEM.md", ".codex/config.toml", ".codex/hooks.json", ".mcp.json", ".claude/settings.json", ".warp/.mcp.json", "opencode.jsonc", ".opencode/plugin/beans-prime.ts"}
	for _, path := range paths {
		if err := os.Chtimes(path, stamp, stamp); err != nil {
			t.Fatal(err)
		}
	}
	if err := runInit(t, args...); err != nil {
		t.Fatal(err)
	}
	for _, path := range paths {
		info, err := os.Stat(path)
		if err != nil || !info.ModTime().Equal(stamp) || info.Size() == 0 {
			t.Errorf("unexpected rewrite or missing file: %s, %v", path, err)
		}
	}
}

func TestInitRejectsUnsafeSetup(t *testing.T) {
	for _, tc := range []struct{ path, data, agent string }{
		{".beans.yml", "beans: [", "omp"},
		{".omp/mcp.json", "{", "omp"},
		{".omp/mcp.json", `{"mcpServers":null}`, "omp"},
		{".mcp.json", `{"mcpServers":{},"mcpServers":{}}`, "claude"},
		{".claude/settings.json", `{"hooks":{"SessionStart":{}}}`, "claude"},
		{".codex/config.toml", "[mcp_servers", "codex"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			t.Chdir(t.TempDir())
			seedInitFile(t, tc.path, tc.data)
			err := runInit(t, "--agent", "warp", "--agent", tc.agent)
			if err == nil || !strings.Contains(err.Error(), tc.path) || initContents(t, tc.path) != tc.data {
				t.Fatalf("expected a non-destructive error for %s, got %v", tc.path, err)
			}
			for _, path := range []string{".warp", ".beans"} {
				if _, err := os.Stat(path); !os.IsNotExist(err) {
					t.Errorf("partial setup: %s", path)
				}
			}
		})
	}
}

func TestInitDataOnly(t *testing.T) {
	t.Chdir(t.TempDir())
	if runInit(t, "--agent", "unknown") == nil || runInit(t, "--agent", "omp", "--beans-path", "data") == nil {
		t.Fatal("expected invalid setup to fail")
	}
	if err := runInit(t, "--beans-path", "data"); err != nil {
		t.Fatal(err)
	}
	if initContents(t, "data/.gitignore") == "" {
		t.Fatal("missing ignore rules")
	}
	entries, err := os.ReadDir(".")
	if err != nil || len(entries) != 1 || entries[0].Name() != "data" {
		t.Fatalf("unexpected project files: %v, %v", entries, err)
	}
}
