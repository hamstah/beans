package commands

import (
	"fmt"

	"github.com/hamstah/beans/internal/output"
	"github.com/hamstah/beans/internal/ui"
	"github.com/hamstah/beans/pkg/beangraph"
	"github.com/hamstah/beans/pkg/beangraph/model"
	"github.com/spf13/cobra"
)

type milestoneReport struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Status   string `json:"status"`
	Priority string `json:"priority"`
	progressReport
}

func RegisterMilestonesCmd(root *cobra.Command) {
	var all, jsonOutput bool
	cmd := &cobra.Command{
		Use:   "milestones",
		Short: "List milestones by priority with completed and total direct children",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			resolver := &beangraph.CoreResolver{Core: core}
			filter := &model.BeanFilter{Type: []string{"milestone"}}
			if !all {
				filter.ExcludeStatus = []string{"completed", "scrapped"}
			}
			milestones, err := resolver.Beans(ctx, filter)
			if err != nil {
				return cmdError(jsonOutput, output.ErrValidation, "querying milestones: %v", err)
			}
			sortBeans(milestones, "priority", cfg)
			rows := make([]milestoneReport, 0, len(milestones))
			for _, m := range milestones {
				children, err := resolver.BeanChildren(ctx, m, nil)
				if err != nil {
					return cmdError(jsonOutput, output.ErrValidation, "querying children of %s: %v", m.ID, err)
				}
				priority := m.Priority
				if priority == "" {
					priority = "normal"
				}
				rows = append(rows, milestoneReport{
					ID: m.ID, Title: m.Title, Status: m.Status, Priority: priority,
					progressReport: summarizeProgress(children, nil),
				})
			}
			if jsonOutput {
				return writeReportJSON(cmd, rows)
			}
			out := styledOutput(cmd)
			if len(rows) == 0 {
				fmt.Fprintln(out, ui.Muted.Render("No milestones found."))
			}
			for _, m := range rows {
				colors := cfg.GetBeanColors(m.Status, "milestone", m.Priority)
				fmt.Fprintf(out, "%s  %s  %s  %d/%d completed  %s\n", ui.ID.Render(m.ID),
					ui.RenderPriorityWithColor(m.Priority, colors.PriorityColor),
					ui.RenderStatusTextWithColor(m.Status, colors.StatusColor, colors.IsArchive),
					m.Completed, m.Total, m.Title)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&all, "all", false, "Include completed and scrapped milestones")
	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Output milestone summaries as JSON")
	root.AddCommand(cmd)
}
