package commands

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/99designs/gqlgen/graphql/executor"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/hamstah/beans/internal/graph"
	"github.com/hamstah/beans/pkg/beangraph"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/vektah/gqlparser/v2/ast"
)

type graphArgs struct {
	Query         string         `json:"query"`
	Variables     map[string]any `json:"variables,omitempty"`
	OperationName string         `json:"operationName,omitempty"`
}

// Validate against a separate view of the existing schema, not a string filter
// on queries. Aliases, fragments and nested selections use the same allowlist.
func mcpSchema(readOnly bool) *ast.Schema {
	full := graph.NewExecutableSchema(graph.Config{}).Schema()
	schema := &ast.Schema{Directives: full.Directives, Types: make(map[string]*ast.Definition), PossibleTypes: make(map[string][]*ast.Definition)}
	for name, t := range full.Types {
		if t.BuiltIn || strings.HasPrefix(name, "__") {
			schema.Types[name] = t
		}
	}
	schema.AddTypes(full.Types["Bean"], full.Types["BeanFilter"], full.Types["Time"])
	query := *full.Query
	query.Fields = ast.FieldList{full.Query.Fields.ForName("bean"), full.Query.Fields.ForName("beans"), full.Query.Fields.ForName("__type")}
	schema.Query = &query
	schema.AddTypes(&query)
	if !readOnly {
		mutation := *full.Mutation
		mutation.Fields = ast.FieldList{full.Mutation.Fields.ForName("updateBean")}
		schema.Mutation = &mutation
		schema.AddTypes(&mutation, full.Types["UpdateBeanInput"], full.Types["BodyModification"], full.Types["ReplaceOperation"])
	}
	// All objects in this view are concrete; fragment validation uses this map.
	for name, t := range schema.Types {
		if t.Kind == ast.Object {
			schema.AddPossibleType(name, t)
		}
	}
	return schema
}

func addMCPGraphQL(s *mcp.Server, r *beangraph.CoreResolver, readOnly bool) {
	exec := executor.New(graph.NewExecutableSchema(graph.Config{Schema: mcpSchema(readOnly), Resolvers: &graph.Resolver{CoreResolver: r}}))
	exec.Use(extension.Introspection{})
	description := `Query bean or beans. Inspect one type with __type(name:"Bean").`
	if !readOnly {
		description += " Mutate via updateBean with input.ifMatch."
	}
	addMCPTool(s, "beans_graphql", description, readOnly, func(ctx context.Context, in graphArgs) (any, error) {
		data, err := runQuery(ctx, exec, in.Query, in.Variables, in.OperationName)
		return json.RawMessage(data), err
	})
}
