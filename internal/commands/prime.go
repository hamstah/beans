package commands

import (
	_ "embed"
	"os"
	"text/template"

	"github.com/hamstah/beans/pkg/config"
	"github.com/spf13/cobra"
)

//go:embed prompt.tmpl
var agentPromptTemplate string

type promptData struct {
	Agent      string
	MCP        bool
	Full       bool
	Types      []config.TypeConfig
	Statuses   []config.StatusConfig
	Priorities []config.PriorityConfig
}

func RegisterPrimeCmd(root *cobra.Command) {
	var full, mcp bool
	cmd := &cobra.Command{
		Use:       "prime [omp|codex|claude|opencode]",
		Short:     "Print concise issue-tracking instructions for coding agents",
		Long:      "Print the Beans workflow, optionally tailored to one agent. Outside a configured project, print nothing unless a project path is specified.",
		Example:   "  beans prime\n  beans prime omp --mcp\n  beans prime codex --full",
		ValidArgs: []string{"omp", "codex", "claude", "opencode"},
		Args:      cobra.MatchAll(cobra.MaximumNArgs(1), cobra.OnlyValidArgs),
		RunE: func(cmd *cobra.Command, args []string) error {
			// Global session hooks can also run outside Beans projects.
			if beansPath == "" && configPath == "" && os.Getenv("BEANS_PATH") == "" {
				cwd, err := os.Getwd()
				if err != nil {
					return nil
				}
				if file, err := config.FindConfig(cwd); err != nil || file == "" {
					return nil
				}
			}

			data := promptData{MCP: mcp, Full: full}
			if len(args) > 0 {
				data.Agent = args[0]
			}
			if full {
				data.Types = config.DefaultTypes
				data.Statuses = config.DefaultStatuses
				data.Priorities = config.DefaultPriorities
			}
			tmpl, err := template.New("prompt").Parse(agentPromptTemplate)
			if err != nil {
				return err
			}
			return tmpl.Execute(cmd.OutOrStdout(), data)
		},
	}
	cmd.Flags().BoolVar(&full, "full", false, "Include examples, relationships and field values")
	cmd.Flags().BoolVar(&mcp, "mcp", false, "Use only Beans MCP guidance, without CLI recipes")
	root.AddCommand(cmd)
}
