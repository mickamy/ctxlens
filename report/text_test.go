package report_test

import (
	"bytes"
	"go/token"
	"testing"
	"time"

	"github.com/mickamy/ctxlens/graph"
	"github.com/mickamy/ctxlens/report"
)

func TestTextReporter_Report(t *testing.T) {
	t.Parallel()

	tree := graph.NewTree()
	root := tree.AddRoot(graph.KindBackground, token.Position{Filename: "main.go", Line: 12}, "main")
	cancel := tree.AddChild(root, graph.KindWithCancel, token.Position{Filename: "server.go", Line: 34}, "startServer")
	tree.AddChildWithTimeout(cancel, graph.KindWithTimeout,
		token.Position{Filename: "handler.go", Line: 21}, "handleRequest", 5*time.Second)
	tree.AddChildWithValue(cancel, token.Position{Filename: "middleware.go", Line: 15}, "authMiddleware", "userIDKey")

	var buf bytes.Buffer
	r := &report.TextReporter{}
	if err := r.Report(&buf, tree); err != nil {
		t.Fatal(err)
	}

	want := "[ctx#1] Background (main.go:12, func main)\n" +
		"└── [ctx#2] WithCancel (server.go:34, func startServer)\n" +
		"    ├── [ctx#3] WithTimeout 5s (handler.go:21, func handleRequest)\n" +
		"    └── [ctx#4] WithValue userIDKey (middleware.go:15, func authMiddleware)\n"

	if buf.String() != want {
		t.Errorf("got:\n%s\nwant:\n%s", buf.String(), want)
	}
}

func TestTextReporter_EmptyTree(t *testing.T) {
	t.Parallel()

	tree := graph.NewTree()
	var buf bytes.Buffer
	r := &report.TextReporter{}
	if err := r.Report(&buf, tree); err != nil {
		t.Fatal(err)
	}

	if buf.String() != "" {
		t.Errorf("empty tree should produce empty output, got: %q", buf.String())
	}
}

func TestTextReporter_MultipleRoots(t *testing.T) {
	t.Parallel()

	tree := graph.NewTree()
	tree.AddRoot(graph.KindBackground, token.Position{Filename: "main.go", Line: 10}, "main")
	tree.AddRoot(graph.KindTODO, token.Position{Filename: "worker.go", Line: 5}, "startWorker")

	var buf bytes.Buffer
	r := &report.TextReporter{}
	if err := r.Report(&buf, tree); err != nil {
		t.Fatal(err)
	}

	want := "[ctx#1] Background (main.go:10, func main)\n" +
		"\n" +
		"[ctx#2] TODO (worker.go:5, func startWorker)\n"

	if buf.String() != want {
		t.Errorf("got:\n%s\nwant:\n%s", buf.String(), want)
	}
}

func TestTextReporter_DeepNesting(t *testing.T) {
	t.Parallel()

	tree := graph.NewTree()
	root := tree.AddRoot(graph.KindBackground, token.Position{Filename: "main.go", Line: 1}, "main")
	child := tree.AddChild(root, graph.KindWithCancel, token.Position{Filename: "a.go", Line: 2}, "a")
	grandchild := tree.AddChild(child, graph.KindWithCancel, token.Position{Filename: "b.go", Line: 3}, "b")
	tree.AddChild(grandchild, graph.KindWithCancel, token.Position{Filename: "c.go", Line: 4}, "c")

	var buf bytes.Buffer
	r := &report.TextReporter{}
	if err := r.Report(&buf, tree); err != nil {
		t.Fatal(err)
	}

	want := "[ctx#1] Background (main.go:1, func main)\n" +
		"└── [ctx#2] WithCancel (a.go:2, func a)\n" +
		"    └── [ctx#3] WithCancel (b.go:3, func b)\n" +
		"        └── [ctx#4] WithCancel (c.go:4, func c)\n"

	if buf.String() != want {
		t.Errorf("got:\n%s\nwant:\n%s", buf.String(), want)
	}
}
