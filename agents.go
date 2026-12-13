// Package beans provides the project-local integrations shipped with the CLI.
package beans

import "embed"

// AgentFiles contains the same extensions used by this checkout.
//
//go:embed .omp/extensions/beans.ts .opencode/plugin/beans-prime.ts
var AgentFiles embed.FS
