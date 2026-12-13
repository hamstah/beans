package beangraph

import "github.com/hamstah/beans/pkg/beancore"

// CoreResolver implements the shared bean operations used by the CLI and
// embedded by the server's full GraphQL resolver.
type CoreResolver struct {
	Core *beancore.Core
}
