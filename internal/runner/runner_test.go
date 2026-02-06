package runner_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mickamy/ctxlens/analysis/cancelleak"
	"github.com/mickamy/ctxlens/analysis/ctxtree"
	"github.com/mickamy/ctxlens/graph"
	"github.com/mickamy/ctxlens/internal/runner"
)

func TestRun_Diagnostics(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	dir := setupTestModule(t, `package main

import "context"

func main() {
	_, _ = context.WithCancel(context.Background())
}
`)

	results, err := runner.Run(ctx, dir, []string{"."}, cancelleak.Analyzer)
	if err != nil {
		t.Fatal(err)
	}

	if len(results) == 0 {
		t.Fatal("no results")
	}

	var diagCount int
	for _, r := range results {
		diagCount += len(r.Diagnostics)
	}

	if diagCount == 0 {
		t.Error("expected diagnostics for cancel leak")
	}
}

func TestRun_Tree(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	dir := setupTestModule(t, `package main

import "context"

func main() {
	ctx := context.Background()
	ctx2, cancel := context.WithCancel(ctx)
	defer cancel()
	_ = ctx2
}
`)

	results, err := runner.Run(ctx, dir, []string{"."}, ctxtree.Analyzer)
	if err != nil {
		t.Fatal(err)
	}

	if len(results) == 0 {
		t.Fatal("no results")
	}

	tree, ok := results[0].Results[ctxtree.Analyzer].(*graph.ContextTree)
	if !ok {
		t.Fatal("result is not *graph.ContextTree")
	}

	if len(tree.Roots) == 0 {
		t.Error("expected at least one root node")
	}

	if tree.Roots[0].Kind != graph.KindBackground {
		t.Errorf("root kind = %v, want Background", tree.Roots[0].Kind)
	}
}

func TestRun_NoDiagnostics(t *testing.T) {
	t.Parallel()
	ctx := t.Context()

	dir := setupTestModule(t, `package main

import "context"

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	_ = ctx
}
`)

	results, err := runner.Run(ctx, dir, []string{"."}, cancelleak.Analyzer)
	if err != nil {
		t.Fatal(err)
	}

	for _, r := range results {
		if len(r.Diagnostics) > 0 {
			t.Errorf("unexpected diagnostics: %v", r.Diagnostics)
		}
	}
}

func setupTestModule(t *testing.T, src string) string {
	t.Helper()

	dir := t.TempDir()

	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module testpkg\n\ngo 1.24\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}

	return dir
}
