package commands

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/hamstah/beans/internal/output"
	"github.com/hamstah/beans/internal/ui"
	"github.com/hamstah/beans/pkg/bean"
	"github.com/hamstah/beans/pkg/beangraph"
	"github.com/spf13/cobra"
)

type progressReport struct {
	Total     int            `json:"total"`
	Completed int            `json:"completed"`
	Percent   int            `json:"percent"`
	ByStatus  map[string]int `json:"by_status,omitempty"`
}

// Match the tree view: scrapped beans count toward the total, not the numerator.
func summarizeProgress(beans []*bean.Bean, counts map[string]int) progressReport {
	p := progressReport{Total: len(beans), ByStatus: counts}
	for _, b := range beans {
		if counts != nil {
			counts[b.Status]++
		}
		if b.Status == "completed" {
			p.Completed++
		}
	}
	if p.Total > 0 {
		p.Percent = (100*p.Completed + p.Total/2) / p.Total
	}
	return p
}

func writeReportJSON(cmd *cobra.Command, report any) error {
	enc := json.NewEncoder(cmd.OutOrStdout())
	enc.SetIndent("", "  ")
	return enc.Encode(report)
}

func RegisterProgressCmd(root *cobra.Command) {
	var parentID string
	var jsonOutput bool
	cmd := &cobra.Command{
		Use:   "progress",
		Short: "Show status counts and the percentage of beans completed",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			resolver := &beangraph.CoreResolver{Core: core}
			var beans []*bean.Bean
			var err error
			if cmd.Flags().Changed("parent") {
				parent, lookupErr := resolver.Bean(ctx, parentID)
				if lookupErr != nil {
					return cmdError(jsonOutput, output.ErrValidation, "%v", lookupErr)
				}
				if parent == nil {
					return cmdError(jsonOutput, output.ErrNotFound, "bean not found: %s", parentID)
				}
				beans, err = resolver.BeanChildren(ctx, parent, nil)
			} else {
				beans, err = resolver.Beans(ctx, nil)
			}
			if err != nil {
				return cmdError(jsonOutput, output.ErrValidation, "querying beans: %v", err)
			}

			statuses := cfg.StatusNames()
			counts := make(map[string]int, len(statuses))
			for _, name := range statuses {
				counts[name] = 0
			}
			p := summarizeProgress(beans, counts)
			if jsonOutput {
				return writeReportJSON(cmd, p)
			}

			// Include legacy status names after the standard workflow states.
			standard := len(statuses)
			for name := range counts {
				if cfg.GetStatus(name) == nil {
					statuses = append(statuses, name)
				}
			}
			slices.Sort(statuses[standard:])
			out := styledOutput(cmd)
			for _, name := range statuses {
				fmt.Fprintf(out, "%4d  %s\n", counts[name], ui.RenderStatusText(name))
			}
			filled := (p.Percent + 2) / 5
			fmt.Fprintf(out, "\n%s%s  %d%% complete (%d/%d)\n", ui.Success.Render(strings.Repeat("━", filled)),
				ui.Muted.Render(strings.Repeat("─", 20-filled)), p.Percent, p.Completed, p.Total)
			return nil
		},
	}
	cmd.Flags().StringVar(&parentID, "parent", "", "Count only direct children of this bean, e.g. a milestone or epic")
	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Output counts and percentage as JSON")
	root.AddCommand(cmd)
}
