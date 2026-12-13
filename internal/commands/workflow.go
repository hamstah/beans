package commands

import (
	"errors"
	"fmt"
	"strings"

	"github.com/hamstah/beans/internal/output"
	"github.com/hamstah/beans/internal/ui"
	"github.com/hamstah/beans/pkg/bean"
	"github.com/hamstah/beans/pkg/beancore"
	"github.com/hamstah/beans/pkg/beangraph"
	"github.com/hamstah/beans/pkg/beangraph/model"
	"github.com/spf13/cobra"
)

func RegisterNextCmd(root *cobra.Command) {
	var jsonOutput bool
	cmd := &cobra.Command{
		Use:   "next",
		Short: "Show the highest-priority bean ready to start",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			resolver := &beangraph.CoreResolver{Core: core}
			b, err := resolver.NextBean(cmd.Context())
			if err != nil {
				return cmdError(jsonOutput, output.ErrValidation, "querying beans: %v", err)
			}
			if jsonOutput {
				return output.SuccessSingle(b)
			}
			if b == nil {
				fmt.Fprintln(styledOutput(cmd), ui.Muted.Render("No beans ready to start. Try 'beans list --is-blocked' or 'beans list'."))
				return nil
			}

			showStyledBeans(cmd, b)
			return nil
		},
	}
	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Output the bean as JSON, or null if none are ready")
	root.AddCommand(cmd)
}

type statusFlags struct {
	json    bool
	ifMatch string
}

func (f *statusFlags) bind(cmd *cobra.Command) {
	cmd.Flags().BoolVar(&f.json, "json", false, "Output as JSON")
	cmd.Flags().StringVar(&f.ifMatch, "if-match", "", "Only update if etag matches (optimistic locking)")
}

func (f *statusFlags) update(cmd *cobra.Command, id, status string, bodyMod *model.BodyModification) (*bean.Bean, error) {
	input := model.UpdateBeanInput{Status: &status, BodyMod: bodyMod}
	if f.ifMatch != "" {
		input.IfMatch = &f.ifMatch
	}
	resolver := &beangraph.CoreResolver{Core: core}
	b, err := resolver.UpdateBean(cmd.Context(), id, input)
	if errors.Is(err, beancore.ErrNotFound) {
		return nil, cmdError(f.json, output.ErrNotFound, "bean not found: %s", id)
	}
	if err != nil {
		return nil, mutationError(f.json, err)
	}
	return b, nil
}

func RegisterClaimCmd(root *cobra.Command) {
	var flags statusFlags
	cmd := &cobra.Command{
		Use:   "claim [id]",
		Short: "Atomically start a ready bean, defaulting to the highest-priority one",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			var id, match *string
			if len(args) == 1 {
				id = &args[0]
			}
			if cmd.Flags().Changed("if-match") {
				match = &flags.ifMatch
			}
			resolver := &beangraph.CoreResolver{Core: core}
			b, err := resolver.ClaimBean(cmd.Context(), id, match)
			if errors.Is(err, beancore.ErrNotFound) {
				return cmdError(flags.json, output.ErrNotFound, "bean not found: %s", args[0])
			}
			if errors.Is(err, beancore.ErrNotReady) {
				return cmdError(flags.json, output.ErrConflict, "%v", err)
			}
			if err != nil {
				return mutationError(flags.json, err)
			}
			if b == nil {
				const empty = "No beans ready to claim."
				if flags.json {
					return output.SuccessMessage(empty)
				}
				fmt.Fprintln(styledOutput(cmd), ui.Muted.Render(empty))
				return nil
			}
			return flags.confirm(cmd, b, "Claimed")
		},
	}
	flags.bind(cmd)
	root.AddCommand(cmd)
}

func RegisterStartCmd(root *cobra.Command) {
	var flags statusFlags
	cmd := &cobra.Command{
		Use:   "start <id>",
		Short: "Mark a bean in-progress and show its details",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			b, err := flags.update(cmd, args[0], "in-progress", nil)
			if err != nil {
				return err
			}
			if flags.json {
				return output.Success(b, "Bean started")
			}
			showStyledBeans(cmd, b)
			return nil
		},
	}
	flags.bind(cmd)
	root.AddCommand(cmd)
}

func completionSummary(text string) *model.BodyModification {
	if strings.TrimSpace(text) == "" {
		return nil
	}
	note := "## Summary of Changes\n\n" + text
	return &model.BodyModification{Append: &note}
}

func (f *statusFlags) finish(cmd *cobra.Command, id, status, action string, note *model.BodyModification) error {
	b, err := f.update(cmd, id, status, note)
	if err != nil {
		return err
	}
	return f.confirm(cmd, b, action)
}

func (f *statusFlags) confirm(cmd *cobra.Command, b *bean.Bean, action string) error {
	if f.json {
		return output.Success(b, action+" "+b.ID+": "+b.Title)
	}
	fmt.Fprintf(styledOutput(cmd), "%s %s: %s\n", ui.Success.Render(action), ui.ID.Render(b.ID), b.Title)
	return nil
}

func RegisterCompleteCmd(root *cobra.Command) {
	var flags statusFlags
	var summary string
	cmd := &cobra.Command{
		Use:   "complete <id>",
		Short: "Mark a bean completed and optionally append a summary",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			var bodyMod *model.BodyModification
			if summary != "" {
				text, err := resolveAppendContent(summary)
				if err != nil {
					return cmdError(flags.json, output.ErrValidation, "%v", err)
				}
				bodyMod = completionSummary(text)
			}
			return flags.finish(cmd, args[0], "completed", "Completed", bodyMod)
		},
	}
	flags.bind(cmd)
	cmd.Flags().StringVar(&summary, "summary", "", "Append a Summary of Changes section (use '-' for stdin)")
	root.AddCommand(cmd)
}

func RegisterScrapCmd(root *cobra.Command) {
	var flags statusFlags
	var reason string
	cmd := &cobra.Command{
		Use:   "scrap <id> --reason <text>",
		Short: "Mark a bean scrapped and append the required reason",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			text, err := resolveAppendContent(reason)
			if err != nil {
				return cmdError(flags.json, output.ErrValidation, "%v", err)
			}
			if strings.TrimSpace(text) == "" {
				return cmdError(flags.json, output.ErrValidation, "--reason is required and must not be blank")
			}
			note := "## Reasons for Scrapping\n\n" + text
			return flags.finish(cmd, args[0], "scrapped", "Scrapped", &model.BodyModification{Append: &note})
		},
	}
	flags.bind(cmd)
	cmd.Flags().StringVar(&reason, "reason", "", "Why the bean is being scrapped (required; use '-' for stdin)")
	root.AddCommand(cmd)
}
