package graph

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/99designs/gqlgen/graphql"
	"github.com/99designs/gqlgen/graphql/executor"
)

func TestGraphQLETagRoundTripWithLoadDefaults(t *testing.T) {
	resolver, core := setupTestResolverWithRequireIfMatch(t)
	// Hand-written front matter, without the type, priority or timestamps
	// supplied on load. Rendering the loaded bean would change these bytes.
	const original = "---\nstatus: todo\ntitle: 'Original'\n---\n\nBody\n"
	if err := os.WriteFile(filepath.Join(core.Root(), "item.md"), []byte(original), 0644); err != nil {
		t.Fatal(err)
	}
	if err := core.Load(); err != nil {
		t.Fatal(err)
	}

	type result struct{ Title, Type, Priority, ETag string }
	exec := executor.New(NewExecutableSchema(Config{Resolvers: resolver}))
	run := func(query string, variables map[string]any) result {
		t.Helper()
		ctx := graphql.StartOperationTrace(t.Context())
		op, errs := exec.CreateOperationContext(ctx, &graphql.RawParams{Query: query, Variables: variables})
		if len(errs) != 0 {
			t.Fatal(errs)
		}
		handler, ctx := exec.DispatchOperation(graphql.WithOperationContext(ctx, op), op)
		resp := handler(ctx)
		if len(resp.Errors) != 0 {
			t.Fatal(resp.Errors)
		}
		var data struct{ Bean result }
		if err := json.Unmarshal(resp.Data, &data); err != nil {
			t.Fatal(err)
		}
		return data.Bean
	}

	const query = `{ bean(id: "item") { title type priority etag } }`
	before := run(query, nil)
	stored, err := core.StoredETag("item")
	if err != nil {
		t.Fatal(err)
	}
	if before.ETag != stored || before.Type != "task" || before.Priority != "normal" {
		t.Fatalf("query returned %+v, want loaded defaults and stored etag %q", before, stored)
	}

	updated := run(`mutation($etag: String!) {
		bean: updateBean(id: "item", input: {title: "Edited", ifMatch: $etag}) { title type priority etag }
	}`, map[string]any{"etag": before.ETag})
	current, err := core.StoredETag("item")
	if err != nil {
		t.Fatal(err)
	}
	if updated.Title != "Edited" || updated.ETag != current || current == stored {
		t.Fatalf("update returned %+v, want edited title and new stored etag %q", updated, current)
	}
	if err := core.Load(); err != nil {
		t.Fatal(err)
	}
	if reloaded := run(query, nil); reloaded != updated {
		t.Errorf("query after reload returned %+v, want mutation result %+v", reloaded, updated)
	}
}
