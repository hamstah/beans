package commands

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/hamstah/beans"
)

var initAgents = []string{"omp", "codex", "claude", "opencode", "warp"}

type initEdit func([]byte) ([]byte, error)

func (p *initPlan) addAgent(agent string) error {
	const server = `{"command":"beans","args":["mcp"]}`
	switch agent {
	case "omp":
		if err := p.add(".omp/mcp.json", addServer(server, "mcpServers")); err != nil {
			return err
		}
		if err := p.add(".omp/APPEND_SYSTEM.md", ompPrompt); err != nil {
			return err
		}
		return p.extension(".omp/extensions/beans.ts")
	case "codex":
		if err := p.add(".codex/config.toml", codexServer); err != nil {
			return err
		}
		return p.add(".codex/hooks.json", addPrimeHook(agent))
	case "claude":
		if err := p.add(".mcp.json", addServer(server, "mcpServers")); err != nil {
			return err
		}
		return p.add(".claude/settings.json", addPrimeHook(agent))
	case "opencode":
		path := "opencode.jsonc"
		if _, err := p.root.Lstat(path); os.IsNotExist(err) {
			path = "opencode.json"
		}
		if err := p.add(path, openCodeServer); err != nil {
			return err
		}
		return p.extension(".opencode/plugin/beans-prime.ts")
	case "warp":
		return p.add(".warp/.mcp.json", addServer(`{"command":"beans","args":["mcp","--read-only"]}`, "mcpServers"))
	}
	return fmt.Errorf("unknown agent %q", agent)
}

func (p *initPlan) extension(path string) error {
	return p.add(path, func(old []byte) ([]byte, error) {
		if old != nil {
			return old, nil // Installed extensions belong to the user.
		}
		return beans.AgentFiles.ReadFile(path)
	})
}

func (p *initPlan) add(path string, edit initEdit) error {
	info, err := p.root.Lstat(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	var old []byte
	if info != nil {
		if !info.Mode().IsRegular() {
			return fmt.Errorf("%s is not a regular file", path)
		}
		old, err = p.root.ReadFile(path)
		if err != nil {
			return err
		}
	}
	data, err := edit(old)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	if !bytes.Equal(data, old) {
		p.files = append(p.files, initFile{path: path, data: data, old: old, info: info})
	}
	return nil
}

func ompPrompt(old []byte) ([]byte, error) {
	if bytes.Contains(old, []byte("beans prime")) {
		return old, nil
	}
	return appendSection(old, "Before implementing tracked work, run `beans prime omp --mcp` and follow its instructions.\n"), nil
}

func codexServer(old []byte) ([]byte, error) {
	var cfg struct {
		Servers map[string]any `toml:"mcp_servers"`
	}
	if err := toml.Unmarshal(old, &cfg); err != nil {
		return nil, err
	}
	if _, ok := cfg.Servers["beans"]; ok {
		return old, nil
	}
	data := appendSection(old, "[mcp_servers.beans]\ncommand = \"beans\"\nargs = [\"mcp\"]\n")
	// A sealed inline table cannot be extended by appending another table.
	if err := toml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("cannot append [mcp_servers.beans]: %w", err)
	}
	return data, nil
}

func appendSection(old []byte, section string) []byte {
	if len(old) != 0 {
		section = "\n" + section
		if old[len(old)-1] != '\n' {
			section = "\n" + section
		}
	}
	if bytes.Contains(old, []byte("\r\n")) {
		section = strings.ReplaceAll(section, "\n", "\r\n")
	}
	return append(old, section...)
}

func addServer(server string, path ...string) initEdit {
	return func(old []byte) ([]byte, error) {
		return insertJSON(old, old, path, "beans", server)
	}
}

func addPrimeHook(agent string) initEdit {
	return func(old []byte) ([]byte, error) {
		group := `{"hooks":[{"type":"command","command":"beans prime ` + agent + `"}]}`
		return insertJSON(old, old, []string{"hooks", "SessionStart"}, "", group)
	}
}

func hasPrimeHook(data []byte) (bool, error) {
	var groups []struct {
		Hooks []struct{ Command string }
	}
	if err := json.Unmarshal(data, &groups); err != nil {
		return false, err
	}
	for _, group := range groups {
		for _, hook := range group.Hooks {
			if strings.Contains(hook.Command, "beans prime") {
				return true, nil
			}
		}
	}
	return false, nil
}
