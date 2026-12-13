package commands

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/hamstah/beans/pkg/bean"
	"github.com/hamstah/beans/pkg/beancore"
	"github.com/hamstah/beans/pkg/config"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func connectMCP(t *testing.T, readOnly, graphql bool) (*mcp.ClientSession, *beancore.Core) {
	t.Helper()
	c := beancore.New(t.TempDir(), config.DefaultWithPrefix("test-"))
	t.Cleanup(func() { c.Close() })
	server := newMCPServer(c, readOnly, graphql)
	client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil)
	st, ct := mcp.NewInMemoryTransports()
	ss, err := server.Connect(t.Context(), st, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ss.Close() })
	cs, err := client.Connect(t.Context(), ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cs.Close() })
	return cs, c
}

func callMCP(t *testing.T, cs *mcp.ClientSession, name string, args map[string]any, wantErr string) map[string]any {
	t.Helper()
	res, err := cs.CallTool(t.Context(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatal(err)
	}
	text := res.Content[0].(*mcp.TextContent).Text
	if res.IsError != (wantErr != "") || !strings.Contains(text, wantErr) {
		t.Fatalf("%s: %s, expected error %q", name, text, wantErr)
	}
	if res.IsError {
		return nil
	}
	out, ok := res.StructuredContent.(map[string]any)
	if !ok || !json.Valid([]byte(text)) {
		t.Fatalf("missing JSON result: %+v", res)
	}
	return out
}

func TestMCPDiscovery(t *testing.T) {
	for _, tc := range []struct {
		name              string
		readOnly, graphql bool
		tools             []string
	}{
		{"default", false, false, []string{"beans_claim", "beans_complete", "beans_next", "beans_search", "beans_show", "beans_start", "beans_update"}},
		{"read-only", true, false, []string{"beans_next", "beans_search", "beans_show"}},
		{"opt-in", false, true, []string{"beans_claim", "beans_complete", "beans_graphql", "beans_next", "beans_search", "beans_show", "beans_start", "beans_update"}},
		{"read-only graphql", true, true, []string{"beans_graphql", "beans_next", "beans_search", "beans_show"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cs, _ := connectMCP(t, tc.readOnly, tc.graphql)
			list, err := cs.ListTools(t.Context(), nil)
			if err != nil {
				t.Fatal(err)
			}
			var names []string
			for _, tool := range list.Tools {
				names = append(names, tool.Name)
				if tc.readOnly && !tool.Annotations.ReadOnlyHint {
					t.Errorf("not read-only: %s", tool.Name)
				}
			}
			slices.Sort(names)
			if !slices.Equal(names, tc.tools) {
				t.Fatalf("tools = %v", names)
			}
			payload, err := json.Marshal(list)
			if err != nil {
				t.Fatal(err)
			}
			discovery := cs.InitializeResult().Instructions + string(payload)
			for _, marker := range []string{"type Query {", "type Mutation {", "input BeanFilter {", "Beans Usage Guide for Agents"} {
				if strings.Contains(discovery, marker) {
					t.Errorf("startup leaked %q", marker)
				}
			}
		})
	}
}

func TestMCPWorkflow(t *testing.T) {
	cs, c := connectMCP(t, false, false)
	for _, b := range []*bean.Bean{
		{ID: "test-gate", Title: "Fix login", Status: "todo", Priority: "low", Body: "\nReproduce failure"},
		{ID: "test-wait", Title: "Deploy login", Status: "todo", Priority: "critical", BlockedBy: []string{"test-gate"}},
	} {
		if err := c.Create(b); err != nil {
			t.Fatal(err)
		}
	}
	next := func() any { return callMCP(t, cs, "beans_next", map[string]any{}, "")["bean"] }
	b := next().(map[string]any)
	if b["id"] != "test-gate" || b["body"] != nil {
		t.Fatal(b)
	}
	search := callMCP(t, cs, "beans_search", map[string]any{"query": "login", "limit": 1, "offset": 1}, "")
	page := search["beans"].([]any)
	if search["total"] != float64(2) || len(page) != 1 || page[0].(map[string]any)["body"] != nil {
		t.Fatal(search)
	}
	callMCP(t, cs, "beans_search", map[string]any{"limit": 51}, "limit")
	callMCP(t, cs, "beans_show", map[string]any{"id": "missing"}, "not found")
	callMCP(t, cs, "beans_start", map[string]any{"id": "gate"}, "ifMatch")
	started := callMCP(t, cs, "beans_start", map[string]any{"id": "gate", "ifMatch": b["etag"]}, "")
	if started["status"] != "in-progress" || next() != nil {
		t.Fatal(started)
	}
	callMCP(t, cs, "beans_complete", map[string]any{"id": "gate", "ifMatch": b["etag"], "summary": "stale"}, "etag mismatch")
	callMCP(t, cs, "beans_update", map[string]any{"id": "gate", "ifMatch": started["etag"], "title": "Bad edit", "addBlockedBy": []string{"wait"}}, "cycl")
	updated := callMCP(t, cs, "beans_update", map[string]any{"id": "gate", "ifMatch": started["etag"], "append": "Verified", "addTags": []string{"auth"}}, "")
	done := callMCP(t, cs, "beans_complete", map[string]any{"id": "gate", "ifMatch": updated["etag"], "summary": "Fixed"}, "")
	if done["status"] != "completed" || next().(map[string]any)["id"] != "test-wait" {
		t.Fatal(done)
	}
	if err := c.Load(); err != nil {
		t.Fatal(err)
	}
	shown := callMCP(t, cs, "beans_show", map[string]any{"id": "test-gate"}, "")
	if shown["title"] != "Fix login" || shown["etag"] != done["etag"] || shown["body"] != "\nReproduce failure\n\nVerified\n\n## Summary of Changes\n\nFixed" || shown["tags"].([]any)[0] != "auth" {
		t.Fatal(shown)
	}
}

func TestMCPGraphQL(t *testing.T) {
	for _, readOnly := range []bool{false, true} {
		cs, c := connectMCP(t, readOnly, true)
		b := createQueryTestBean(t, c, "test-item", "Original", "todo")
		query := func(q string, vars map[string]any, wantErr string) map[string]any {
			t.Helper()
			args := map[string]any{"query": q}
			if vars != nil {
				args["variables"] = vars
			}
			return callMCP(t, cs, "beans_graphql", args, wantErr)
		}
		got := query(`query($id:ID!){ bean(id:$id){...Details} } fragment Details on Bean { title etag }`, map[string]any{"id": "item"}, "")
		if got["bean"].(map[string]any)["etag"] != b.ETag() {
			t.Fatal(got)
		}
		fields := query(`{ __type(name:"Query"){ fields { name } } }`, nil, "")["__type"].(map[string]any)["fields"].([]any)
		if len(fields) != 2 {
			t.Fatalf("unexpected query fields: %v", fields)
		}
		query(`{ __schema { types { name } } }`, nil, "__schema")
		query(`{ ...Hidden } fragment Hidden on Query { alias: worktrees { id } }`, nil, "worktrees")
		query(`subscription { beanChanged { type } }`, nil, "subscription")
		mutation := `mutation($tag:String!){ updateBean(id:"item",input:{status:"completed",ifMatch:$tag}) {status} }`
		if readOnly {
			query(mutation, map[string]any{"tag": b.ETag()}, "mutation")
			current, _ := c.Get(b.ID)
			if current.Status != "todo" {
				t.Fatal("read-only update persisted")
			}
			continue
		}
		query(`mutation { deleteBean(id:"item") }`, nil, "deleteBean")
		query(`mutation { updateBean(id:"item",input:{title:"Blind"}) {id} }`, nil, "etag is required")
		query(mutation, map[string]any{"tag": "stale"}, "etag mismatch")
		result := query(mutation, map[string]any{"tag": b.ETag()}, "")
		if result["updateBean"].(map[string]any)["status"] != "completed" {
			t.Fatal(result)
		}
	}
}

func TestMCPClaim(t *testing.T) {
	cs, c := connectMCP(t, false, false)
	b := createQueryTestBean(t, c, "test-work", "Build", "todo")
	args := map[string]any{"id": "work", "ifMatch": b.ETag()}
	callMCP(t, cs, "beans_claim", map[string]any{"id": "work"}, "ifMatch")
	callMCP(t, cs, "beans_claim", map[string]any{"ifMatch": b.ETag()}, "requires a bean ID")
	callMCP(t, cs, "beans_claim", map[string]any{"id": "", "ifMatch": b.ETag()}, "blank")

	// The incoming blocker is new on disk; the target's own ETag hasn't changed.
	other := beancore.New(c.Root(), config.DefaultWithPrefix("test-"))
	defer other.Close()
	gate := &bean.Bean{ID: "test-gate", Status: "todo", Title: "Gate", Blocking: []string{b.ID}}
	if err := other.Create(gate); err != nil {
		t.Fatal(err)
	}
	callMCP(t, cs, "beans_claim", args, "not ready")
	first := callMCP(t, cs, "beans_claim", map[string]any{}, "")["bean"].(map[string]any)
	if first["id"] != gate.ID || first["status"] != "in-progress" || first["etag"] == gate.ETag() || first["body"] != nil {
		t.Fatalf("unexpected claim: %v", first)
	}
	callMCP(t, cs, "beans_complete", map[string]any{"id": gate.ID, "ifMatch": first["etag"]}, "")
	second := callMCP(t, cs, "beans_claim", args, "")["bean"].(map[string]any)
	if second["id"] != b.ID || second["status"] != "in-progress" || second["etag"] == b.ETag() {
		t.Fatalf("unexpected named claim: %v", second)
	}
	callMCP(t, cs, "beans_claim", args, "etag mismatch")
	callMCP(t, cs, "beans_claim", map[string]any{"id": b.ID, "ifMatch": second["etag"]}, "not ready")
	if result := callMCP(t, cs, "beans_claim", map[string]any{}, ""); result["bean"] != nil || len(result) != 1 {
		t.Fatalf("expected empty queue, got %v", result)
	}
}

func TestMCPExternalChangesBeforeWatcherRefresh(t *testing.T) {
	cs, c := connectMCP(t, false, false)
	b := createQueryTestBean(t, c, "test-item", "Original", "todo")
	path := filepath.Join(c.Root(), b.Path)
	if err := os.WriteFile(path, []byte("---\ntitle: External\nstatus: todo\n---\n"), 0644); err != nil {
		t.Fatal(err)
	}
	disk, err := c.StoredETag(b.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, etag := range []string{b.ETag(), disk} {
		callMCP(t, cs, "beans_start", map[string]any{"id": b.ID, "ifMatch": etag}, "etag mismatch")
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	callMCP(t, cs, "beans_start", map[string]any{"id": b.ID, "ifMatch": b.ETag()}, "checking stored version")
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("stale update recreated deleted bean")
	}
}
