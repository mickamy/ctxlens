package report

import (
	"io"

	"github.com/mickamy/ctxlens/graph"
)

// Reporter writes a context tree to the given writer.
type Reporter interface {
	Report(w io.Writer, tree *graph.ContextTree) error
}
