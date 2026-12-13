package commands

import (
	"context"
	"errors"
	"fmt"

	"github.com/hamstah/beans/internal/version"
	"github.com/hamstah/beans/pkg/bean"
	"github.com/hamstah/beans/pkg/beancore"
	"github.com/hamstah/beans/pkg/beangraph"
	"github.com/hamstah/beans/pkg/beangraph/model"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/cobra"
)

func RegisterMCPCmd(root *cobra.Command) {
	var readOnly, enableGraphQL bool
	cmd := &cobra.Command{
		Use: "mcp", Short: "Serve this project's bean tools over MCP stdio",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			defer core.Close()
			server := newMCPServer(core, readOnly, enableGraphQL)
			if err := core.StartWatching(); err != nil {
				return fmt.Errorf("watching beans: %w", err)
			}
			return server.Run(cmd.Context(), &mcp.StdioTransport{})
		},
	}
	cmd.Flags().BoolVar(&readOnly, "read-only", false, "Expose only queries, including in GraphQL")
	cmd.Flags().BoolVar(&enableGraphQL, "graphql", false, "Also expose scoped bean GraphQL operations")
	root.AddCommand(cmd)
}

// Keep the full bean (and potentially large Markdown body) opt-in via beans_show.
type beanSummary struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Status   string `json:"status"`
	Type     string `json:"type"`
	Priority string `json:"priority"`
	ETag     string `json:"etag"`
}

func summarizeBean(b *bean.Bean) beanSummary {
	return beanSummary{ID: b.ID, Title: b.Title, Status: b.Status, Type: b.Type, Priority: b.Priority, ETag: b.ETag()}
}

type searchArgs struct {
	Query  string   `json:"query,omitempty" jsonschema:"Full-text search; omit to list beans"`
	Status []string `json:"status,omitempty"`
	Type   []string `json:"type,omitempty"`
	Tags   []string `json:"tags,omitempty"`
	Limit  int      `json:"limit,omitempty" jsonschema:"Default 10; maximum 50"`
	Offset int      `json:"offset,omitempty"`
}

type showArgs struct {
	ID string `json:"id"`
}

type writeArgs struct {
	ID      string `json:"id"`
	IfMatch string `json:"ifMatch" jsonschema:"Latest bean etag; re-read on conflict"`
}

type claimArgs struct {
	ID      *string `json:"id,omitempty" jsonschema:"Omit to claim the next ready bean"`
	IfMatch *string `json:"ifMatch,omitempty" jsonschema:"Current etag; required with id only"`
}

func queueResult(b *bean.Bean) map[string]any {
	if b == nil {
		return map[string]any{"bean": nil}
	}
	return map[string]any{"bean": summarizeBean(b)}
}

type completeArgs struct {
	writeArgs
	Summary string `json:"summary,omitempty" jsonschema:"Appended as a Summary of Changes section"`
}

type updateArgs struct {
	writeArgs
	Title           *string  `json:"title,omitempty"`
	Status          *string  `json:"status,omitempty"`
	Type            *string  `json:"type,omitempty"`
	Priority        *string  `json:"priority,omitempty"`
	Body            *string  `json:"body,omitempty" jsonschema:"Replace all Markdown"`
	Append          *string  `json:"append,omitempty" jsonschema:"Append Markdown instead of replacing body"`
	AddTags         []string `json:"addTags,omitempty"`
	RemoveTags      []string `json:"removeTags,omitempty"`
	Parent          *string  `json:"parent,omitempty" jsonschema:"Parent ID; empty string clears"`
	AddBlocking     []string `json:"addBlocking,omitempty"`
	RemoveBlocking  []string `json:"removeBlocking,omitempty"`
	AddBlockedBy    []string `json:"addBlockedBy,omitempty"`
	RemoveBlockedBy []string `json:"removeBlockedBy,omitempty"`
}

// The SDK validates typed inputs. Use any for outputs to send structured JSON
// and its text fallback without advertising duplicate result schemas in tools/list.
func addMCPTool[In any](s *mcp.Server, name, description string, readOnly bool, call func(context.Context, In) (any, error)) {
	closed := false
	tool := &mcp.Tool{Name: name, Description: description, Annotations: &mcp.ToolAnnotations{ReadOnlyHint: readOnly, OpenWorldHint: &closed}}
	mcp.AddTool(s, tool, func(ctx context.Context, _ *mcp.CallToolRequest, in In) (*mcp.CallToolResult, any, error) {
		out, err := call(ctx, in)
		return nil, out, err
	})
}

func newMCPServer(c *beancore.Core, readOnly, enableGraphQL bool) *mcp.Server {
	// This process owns its project config. Require conditional writes from
	// long-lived sessions even when short-lived CLI commands allow blind edits.
	c.Config().Beans.RequireIfMatch = true
	r := &beangraph.CoreResolver{Core: c}
	s := mcp.NewServer(&mcp.Implementation{Name: "beans", Version: version.Version}, nil)
	addMCPTool(s, "beans_next", "Get the highest-priority ready bean summary, or null. Does not start work.", true, func(ctx context.Context, _ struct{}) (any, error) {
		b, err := r.NextBean(ctx)
		if err != nil {
			return nil, err
		}
		return queueResult(b), nil
	})
	addMCPTool(s, "beans_search", "Search or list bean summaries with etags, without bodies.", true, func(ctx context.Context, in searchArgs) (any, error) {
		if in.Limit == 0 {
			in.Limit = 10
		}
		if in.Limit < 1 || in.Limit > 50 || in.Offset < 0 {
			return nil, errors.New("limit must be 1–50 and offset nonnegative")
		}
		matches, err := r.Beans(ctx, &model.BeanFilter{Search: &in.Query, Status: in.Status, Type: in.Type, Tags: in.Tags})
		if err != nil {
			return nil, err
		}
		start := min(in.Offset, len(matches))
		page := matches[start:min(start+in.Limit, len(matches))]
		result := make([]beanSummary, len(page))
		for i, b := range page {
			result[i] = summarizeBean(b)
		}
		return map[string]any{"beans": result, "total": len(matches)}, nil
	})
	addMCPTool(s, "beans_show", "Read one full bean by short or full ID, including Markdown, links and etag.", true, func(ctx context.Context, in showArgs) (any, error) {
		b, err := r.Bean(ctx, in.ID)
		if err == nil && b == nil {
			return nil, fmt.Errorf("bean not found: %s", in.ID)
		}
		return b, err
	})
	if enableGraphQL {
		addMCPGraphQL(s, r, readOnly)
	}
	if readOnly {
		return s
	}

	update := func(ctx context.Context, target writeArgs, input model.UpdateBeanInput) (any, error) {
		input.IfMatch = &target.IfMatch
		b, err := r.UpdateBean(ctx, target.ID, input)
		if err != nil {
			if isConflictError(err) {
				return nil, fmt.Errorf("%w; call beans_show and reconcile before retrying", err)
			}
			return nil, err
		}
		return summarizeBean(b), nil
	}
	addMCPTool(s, "beans_claim", "Atomically start the next ready bean, or a specific id with ifMatch. Returns {bean: summary or null}.", false, func(ctx context.Context, in claimArgs) (any, error) {
		if in.ID != nil && (in.IfMatch == nil || *in.IfMatch == "") {
			return nil, errors.New("ifMatch is required with id; call beans_show first")
		}
		b, err := r.ClaimBean(ctx, in.ID, in.IfMatch)
		if err != nil {
			return nil, err
		}
		return queueResult(b), nil
	})
	addMCPTool(s, "beans_start", "Set an explicit ID in-progress without checking readiness. Use beans_claim to compete for ready work.", false, func(ctx context.Context, in writeArgs) (any, error) {
		status := "in-progress"
		return update(ctx, in, model.UpdateBeanInput{Status: &status})
	})
	addMCPTool(s, "beans_complete", "Mark the bean completed and optionally append a summary in the same edit.", false, func(ctx context.Context, in completeArgs) (any, error) {
		status := "completed"
		return update(ctx, in.writeArgs, model.UpdateBeanInput{Status: &status, BodyMod: completionSummary(in.Summary)})
	})
	addMCPTool(s, "beans_update", "Edit only the supplied fields, tags and links atomically. Returns the new etag.", false, func(ctx context.Context, in updateArgs) (any, error) {
		input := model.UpdateBeanInput{
			Title: in.Title, Status: in.Status, Type: in.Type, Priority: in.Priority, Body: in.Body,
			AddTags: in.AddTags, RemoveTags: in.RemoveTags, Parent: in.Parent,
			AddBlocking: in.AddBlocking, RemoveBlocking: in.RemoveBlocking,
			AddBlockedBy: in.AddBlockedBy, RemoveBlockedBy: in.RemoveBlockedBy,
		}
		if in.Append != nil && *in.Append != "" {
			input.BodyMod = &model.BodyModification{Append: in.Append}
		}
		if !hasFieldUpdates(input) {
			return nil, errors.New("supply at least one change")
		}
		return update(ctx, in.writeArgs, input)
	})
	return s
}
