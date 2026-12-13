package commands

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/tidwall/pretty"
)

func openCodeServer(old []byte) ([]byte, error) {
	// Spec masks comments and trailing commas without changing byte offsets.
	spec := pretty.Spec(old)
	var cfg struct {
		MCP map[string]json.RawMessage `json:"mcp"`
	}
	if len(spec) != 0 {
		if err := json.Unmarshal(spec, &cfg); err != nil {
			return nil, err
		}
	}
	path := []string{"mcp", "servers"}
	if len(cfg.MCP) > 0 && cfg.MCP["servers"] == nil {
		// Older OpenCode projects put local server names directly under mcp.
		path = path[:1]
	}
	return insertJSON(old, spec, path, "beans", `{"type":"local","command":["beans","mcp"]}`)
}

// insertJSON inserts a missing named server or an unnamed SessionStart group.
// Locate the container in the parsed JSON but splice into the original bytes:
// re-encoding user settings would lose comments, ordering and number precision.
func insertJSON(old, spec []byte, path []string, name, value string) ([]byte, error) {
	if len(spec) == 0 {
		old = []byte("{}\n")
		spec = old
	}
	if !json.Valid(spec) {
		return nil, fmt.Errorf("invalid JSON; fix the file and rerun init")
	}
	obj := bytes.TrimSpace(spec)
	offset := len(spec) - len(bytes.TrimLeft(spec, " \r\n\t"))
	depth := 0
	for ; depth < len(path); depth++ {
		start, end, err := jsonMember(obj, path[depth])
		if err != nil {
			return nil, err
		}
		if start < 0 {
			break
		}
		offset += start
		obj = obj[start:end]
	}
	if depth < len(path) {
		if name == "" {
			value = "[" + value + "]"
		} else {
			value = fmt.Sprintf(`{%q:%s}`, name, value)
		}
		for i := len(path) - 1; i > depth; i-- {
			value = fmt.Sprintf(`{%q:%s}`, path[i], value)
		}
		name = path[depth]
	} else if name == "" {
		if obj[0] != '[' {
			return nil, fmt.Errorf("hooks.SessionStart must be an array")
		}
		if found, err := hasPrimeHook(obj); err != nil || found {
			return old, err
		}
	} else if start, _, err := jsonMember(obj, name); err != nil || start >= 0 {
		return old, err
	}
	indent := strings.Repeat("  ", depth)
	var field bytes.Buffer
	field.WriteString("\n" + indent + "  ")
	if name != "" {
		fmt.Fprintf(&field, `%q: `, name)
	}
	if err := json.Indent(&field, []byte(value), indent+"  ", "  "); err != nil {
		return nil, err
	}
	if len(bytes.TrimSpace(obj[1:len(obj)-1])) != 0 {
		field.WriteByte(',')
	} else {
		field.WriteString("\n" + indent)
	}
	addition := field.Bytes()
	if bytes.Contains(old, []byte("\r\n")) {
		addition = bytes.ReplaceAll(addition, []byte("\n"), []byte("\r\n"))
	}
	at := offset + 1
	data := make([]byte, 0, len(old)+len(addition))
	data = append(data, old[:at]...)
	data = append(data, addition...)
	return append(data, old[at:]...), nil
}

// jsonMember returns the byte range of a key's value in a validated object.
func jsonMember(obj []byte, key string) (int, int, error) {
	if obj[0] != '{' {
		return -1, -1, fmt.Errorf("expected an object containing %q", key)
	}
	d := json.NewDecoder(bytes.NewReader(obj))
	d.Token() // opening brace
	start, end := -1, -1
	var raw json.RawMessage
	for d.More() {
		k, err := d.Token()
		if err != nil {
			return -1, -1, err
		}
		if err := d.Decode(&raw); err != nil {
			return -1, -1, err
		}
		if k == key {
			if start >= 0 {
				return -1, -1, fmt.Errorf("duplicate key %q", key)
			}
			end = int(d.InputOffset())
			start = end - len(raw)
		}
	}
	return start, end, nil
}
