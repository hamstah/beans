package commands

import (
	"bytes"
	"crypto/rand"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/hamstah/beans/internal/gitutil"
	"github.com/hamstah/beans/internal/output"
	"github.com/hamstah/beans/pkg/beancore"
	"github.com/hamstah/beans/pkg/config"
	"github.com/spf13/cobra"
)

func RegisterInitCmd(root *cobra.Command) {
	var jsonOutput bool
	var agents []string
	cmd := &cobra.Command{
		Use:   "init",
		Short: "Initialize a Beans project or fill in missing setup",
		Long: `Initialize the current directory without replacing existing project settings.
Use --agent to add project-local MCP and workflow files. Repeat for multiple clients.
With --beans-path, initialize only the specified data directory.`,
		Example: "  beans init\n  beans init --agent omp\n  beans init --agent codex --agent claude",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			for _, agent := range agents {
				if !slices.Contains(initAgents, agent) {
					return cmdError(jsonOutput, output.ErrValidation, "unknown agent %q (choose %s)", agent, strings.Join(initAgents, ", "))
				}
			}
			if len(agents) > 0 && (beansPath != "" || configPath != "") {
				return cmdError(jsonOutput, output.ErrValidation, "run init --agent from the project root without --beans-path or --config")
			}
			path, err := initProject(beansPath, agents)
			if err != nil {
				return cmdError(jsonOutput, output.ErrFileError, "failed to initialize: %v", err)
			}
			if jsonOutput {
				return output.SuccessInit(path)
			}
			fmt.Fprintln(cmd.OutOrStdout(), "Initialized beans project")
			return nil
		},
	}
	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Output as JSON")
	cmd.Flags().StringArrayVar(&agents, "agent", nil, "Set up a local agent ("+strings.Join(initAgents, ", ")+"; repeatable)")
	root.AddCommand(cmd)
}

func initProject(path string, agents []string) (string, error) {
	if path != "" {
		// An explicit data directory need not be inside a project.
		return path, beancore.New(path, nil).Init()
	}
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return "", err
	}
	defer root.Close()
	plan := initPlan{root: root}
	cfgPath := filepath.Join(dir, config.ConfigFileName)
	if _, err := root.Lstat(config.ConfigFileName); os.IsNotExist(err) {
		name := filepath.Base(dir)
		cfg := config.DefaultWithPrefix(name + "-")
		cfg.Project.Name = name
		if baseRef, ok := gitutil.DefaultRemoteBranch(dir, "origin"); ok {
			cfg.Worktree.BaseRef = baseRef
		}
		data, err := cfg.YAML()
		if err != nil {
			return "", err
		}
		plan.files = append(plan.files, initFile{path: config.ConfigFileName, data: data})
		path = filepath.Join(dir, config.DefaultBeansPath)
	} else if err != nil {
		return "", err
	} else {
		cfg, err := config.Load(cfgPath)
		if err != nil {
			return "", fmt.Errorf("%s: %w", cfgPath, err)
		}
		path = cfg.ResolveBeansPath()
	}
	// Validate all requested clients before changing any files.
	for i, agent := range agents {
		if !slices.Contains(agents[:i], agent) {
			if err := plan.addAgent(agent); err != nil {
				return "", err
			}
		}
	}
	if err := beancore.New(path, nil).Init(); err != nil {
		return "", err
	}
	for _, file := range plan.files {
		if err := file.write(root); err != nil {
			return "", fmt.Errorf("%s: %w", file.path, err)
		}
	}
	return path, nil
}

type initPlan struct {
	root  *os.Root
	files []initFile
}

type initFile struct {
	path string
	data []byte
	old  []byte
	info os.FileInfo
}

// Create missing files exclusively. For merges, keep the old file in place
// until the entire replacement is ready and the original still matches.
func (f initFile) write(root *os.Root) error {
	dir := filepath.Dir(f.path)
	if err := root.MkdirAll(dir, 0755); err != nil {
		return err
	}
	name := f.path
	mode := os.FileMode(0644)
	if f.info != nil {
		name = filepath.Join(dir, ".beans-init-"+rand.Text())
		mode = 0600
	}
	out, err := root.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	_, err = out.Write(f.data)
	if err == nil && f.info != nil {
		err = out.Chmod(f.info.Mode().Perm())
	}
	if closeErr := out.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		root.Remove(name)
		return err
	}
	if f.info == nil {
		return nil
	}
	defer root.Remove(name)
	current, err := root.ReadFile(f.path)
	if err != nil {
		return err
	}
	if !bytes.Equal(current, f.old) {
		return fmt.Errorf("file changed during init; rerun to merge")
	}
	return root.Rename(name, f.path)
}
