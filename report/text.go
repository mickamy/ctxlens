package report

import (
	"fmt"
	"io"
	"strings"

	"github.com/mickamy/ctxlens/graph"
)

// TextReporter renders a context tree as an indented text tree.
type TextReporter struct{}

func (r *TextReporter) Report(w io.Writer, tree *graph.ContextTree) error {
	for i, root := range tree.Roots {
		if i > 0 {
			if _, err := fmt.Fprintln(w); err != nil {
				return fmt.Errorf("writing separator: %w", err)
			}
		}
		if err := writeNode(w, root, "", true); err != nil {
			return err // already wrapped
		}
	}
	return nil
}

func writeNode(w io.Writer, node *graph.ContextNode, prefix string, isLast bool) error {
	var line string
	if node.IsRoot() {
		line = formatNode(node)
	} else {
		connector := "├── "
		if isLast {
			connector = "└── "
		}
		line = prefix + connector + formatNode(node)
	}

	if _, err := fmt.Fprintln(w, line); err != nil {
		return fmt.Errorf("writing node: %w", err)
	}

	childPrefix := prefix
	if !node.IsRoot() {
		if isLast {
			childPrefix += "    "
		} else {
			childPrefix += "│   "
		}
	}

	for i, child := range node.Children {
		if err := writeNode(w, child, childPrefix, i == len(node.Children)-1); err != nil {
			return err
		}
	}

	return nil
}

func formatNode(node *graph.ContextNode) string {
	var b strings.Builder
	fmt.Fprintf(&b, "[%s] %s", node.ID, node.Kind)

	if node.Timeout > 0 {
		fmt.Fprintf(&b, " %s", node.Timeout)
	}
	if node.ValueKey != "" {
		fmt.Fprintf(&b, " %s", node.ValueKey)
	}

	if node.Pos.Filename != "" {
		fmt.Fprintf(&b, " (%s:%d", node.Pos.Filename, node.Pos.Line)
		if node.FuncName != "" {
			fmt.Fprintf(&b, ", func %s", node.FuncName)
		}
		b.WriteString(")")
	}

	return b.String()
}
