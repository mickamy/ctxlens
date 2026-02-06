package graph_test

import (
	"go/token"
	"testing"
	"time"

	"github.com/mickamy/ctxlens/graph"
)

func TestContextTree_AddRoot(t *testing.T) {
	t.Parallel()

	tree := graph.NewTree()
	pos := token.Position{Filename: "main.go", Line: 10}

	root := tree.AddRoot(graph.KindBackground, pos, "main")

	if len(tree.Roots) != 1 {
		t.Fatalf("Roots length = %d, want 1", len(tree.Roots))
	}
	if root.ID != "ctx#1" {
		t.Errorf("ID = %q, want %q", root.ID, "ctx#1")
	}
	if root.Kind != graph.KindBackground {
		t.Errorf("Kind = %v, want %v", root.Kind, graph.KindBackground)
	}
	if root.FuncName != "main" {
		t.Errorf("FuncName = %q, want %q", root.FuncName, "main")
	}
	if !root.IsRoot() {
		t.Error("root node should be root")
	}
}

func TestContextTree_AddChild(t *testing.T) {
	t.Parallel()

	tree := graph.NewTree()
	root := tree.AddRoot(graph.KindBackground, token.Position{}, "main")
	child := tree.AddChild(root, graph.KindWithCancel, token.Position{Filename: "server.go", Line: 34}, "startServer")

	if child.ID != "ctx#2" {
		t.Errorf("ID = %q, want %q", child.ID, "ctx#2")
	}
	if child.Parent != root {
		t.Error("child.Parent should be root")
	}
	if len(root.Children) != 1 {
		t.Fatalf("root.Children length = %d, want 1", len(root.Children))
	}
}

func TestContextTree_AddChildWithTimeout(t *testing.T) {
	t.Parallel()

	tree := graph.NewTree()
	root := tree.AddRoot(graph.KindBackground, token.Position{}, "main")
	child := tree.AddChildWithTimeout(root, graph.KindWithTimeout, token.Position{}, "handle", 5*time.Second)

	if child.Timeout != 5*time.Second {
		t.Errorf("Timeout = %v, want %v", child.Timeout, 5*time.Second)
	}
	if child.Kind != graph.KindWithTimeout {
		t.Errorf("Kind = %v, want %v", child.Kind, graph.KindWithTimeout)
	}
}

func TestContextTree_AddChildWithValue(t *testing.T) {
	t.Parallel()

	tree := graph.NewTree()
	root := tree.AddRoot(graph.KindBackground, token.Position{}, "main")
	child := tree.AddChildWithValue(root, token.Position{}, "middleware", "userIDKey")

	if child.Kind != graph.KindWithValue {
		t.Errorf("Kind = %v, want %v", child.Kind, graph.KindWithValue)
	}
	if child.ValueKey != "userIDKey" {
		t.Errorf("ValueKey = %q, want %q", child.ValueKey, "userIDKey")
	}
}

func TestContextTree_IDSequence(t *testing.T) {
	t.Parallel()

	tree := graph.NewTree()
	n1 := tree.AddRoot(graph.KindBackground, token.Position{}, "main")
	n2 := tree.AddChild(n1, graph.KindWithCancel, token.Position{}, "f")
	n3 := tree.AddRoot(graph.KindTODO, token.Position{}, "init")

	if n1.ID != "ctx#1" {
		t.Errorf("n1.ID = %q, want %q", n1.ID, "ctx#1")
	}
	if n2.ID != "ctx#2" {
		t.Errorf("n2.ID = %q, want %q", n2.ID, "ctx#2")
	}
	if n3.ID != "ctx#3" {
		t.Errorf("n3.ID = %q, want %q", n3.ID, "ctx#3")
	}
}

func TestContextTree_Walk(t *testing.T) {
	t.Parallel()

	tree := graph.NewTree()
	r1 := tree.AddRoot(graph.KindBackground, token.Position{}, "main")
	tree.AddChild(r1, graph.KindWithCancel, token.Position{}, "f")
	r2 := tree.AddRoot(graph.KindTODO, token.Position{}, "init")
	tree.AddChild(r2, graph.KindWithTimeout, token.Position{}, "g")

	var ids []string
	tree.Walk(func(n *graph.ContextNode) bool {
		ids = append(ids, n.ID)
		return true
	})

	want := []string{"ctx#1", "ctx#2", "ctx#3", "ctx#4"}
	if len(ids) != len(want) {
		t.Fatalf("walked %d nodes, want %d", len(ids), len(want))
	}
	for i, id := range want {
		if ids[i] != id {
			t.Errorf("ids[%d] = %q, want %q", i, ids[i], id)
		}
	}
}

func TestContextTree_Len(t *testing.T) {
	t.Parallel()

	tree := graph.NewTree()
	if tree.Len() != 0 {
		t.Errorf("empty tree Len() = %d, want 0", tree.Len())
	}

	root := tree.AddRoot(graph.KindBackground, token.Position{}, "main")
	tree.AddChild(root, graph.KindWithCancel, token.Position{}, "f")
	tree.AddChild(root, graph.KindWithTimeout, token.Position{}, "g")

	if tree.Len() != 3 {
		t.Errorf("Len() = %d, want 3", tree.Len())
	}
}
