package ctxtree_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/mickamy/ctxlens/analysis/ctxtree"
	"github.com/mickamy/ctxlens/graph"
)

func TestAnalyzer(t *testing.T) {
	t.Parallel()

	testdata := analysistest.TestData()
	results := analysistest.Run(t, testdata, ctxtree.Analyzer, "basic")

	if len(results) == 0 {
		t.Fatal("no results")
	}

	tree, ok := results[0].Result.(*graph.ContextTree)
	if !ok {
		t.Fatal("result is not *graph.ContextTree")
	}

	// basic.go defines 4 functions producing these roots:
	//   simple():        Background → WithCancel
	//   nested():        Background → WithCancel → WithValue
	//   multipleRoots(): Background, TODO
	//   fromParam():     WithCancel (unresolved parent)
	//
	// Total roots: 5

	if got := len(tree.Roots); got != 5 {
		t.Fatalf("roots = %d, want 5", got)
	}

	assertRoot(t, tree.Roots[0], graph.KindBackground, 1, "simple")
	assertKind(t, tree.Roots[0].Children[0], graph.KindWithCancel, "simple child")

	assertRoot(t, tree.Roots[1], graph.KindBackground, 1, "nested")
	assertKind(t, tree.Roots[1].Children[0], graph.KindWithCancel, "nested child")
	if got := len(tree.Roots[1].Children[0].Children); got != 1 {
		t.Fatalf("nested grandchildren = %d, want 1", got)
	}
	assertKind(t, tree.Roots[1].Children[0].Children[0], graph.KindWithValue, "nested grandchild")

	assertRoot(t, tree.Roots[2], graph.KindBackground, 0, "multipleRoots Background")
	assertRoot(t, tree.Roots[3], graph.KindTODO, 0, "multipleRoots TODO")

	assertRoot(t, tree.Roots[4], graph.KindWithCancel, 0, "fromParam (unresolved)")
}

func assertRoot(t *testing.T, node *graph.ContextNode, kind graph.ContextKind, children int, label string) {
	t.Helper()
	if node.Kind != kind {
		t.Errorf("%s: kind = %v, want %v", label, node.Kind, kind)
	}
	if got := len(node.Children); got != children {
		t.Errorf("%s: children = %d, want %d", label, got, children)
	}
}

func assertKind(t *testing.T, node *graph.ContextNode, kind graph.ContextKind, label string) {
	t.Helper()
	if node.Kind != kind {
		t.Errorf("%s: kind = %v, want %v", label, node.Kind, kind)
	}
}
