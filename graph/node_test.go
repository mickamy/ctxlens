package graph_test

import (
	"go/token"
	"testing"
	"time"

	"github.com/mickamy/ctxlens/graph"
)

func TestContextKind_String(t *testing.T) {
	t.Parallel()

	tests := []struct {
		kind graph.ContextKind
		want string
	}{
		{graph.KindBackground, "Background"},
		{graph.KindTODO, "TODO"},
		{graph.KindWithCancel, "WithCancel"},
		{graph.KindWithCancelCause, "WithCancelCause"},
		{graph.KindWithTimeout, "WithTimeout"},
		{graph.KindWithTimeoutCause, "WithTimeoutCause"},
		{graph.KindWithDeadline, "WithDeadline"},
		{graph.KindWithDeadlineCause, "WithDeadlineCause"},
		{graph.KindWithValue, "WithValue"},
		{graph.KindWithoutCancel, "WithoutCancel"},
		{graph.ContextKind(-1), "Unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			t.Parallel()

			if got := tt.kind.String(); got != tt.want {
				t.Errorf("ContextKind.String() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestContextKind_IsRoot(t *testing.T) {
	t.Parallel()

	tests := []struct {
		kind graph.ContextKind
		want bool
	}{
		{graph.KindBackground, true},
		{graph.KindTODO, true},
		{graph.KindWithCancel, false},
		{graph.KindWithTimeout, false},
		{graph.KindWithValue, false},
	}

	for _, tt := range tests {
		t.Run(tt.kind.String(), func(t *testing.T) {
			t.Parallel()

			if got := tt.kind.IsRoot(); got != tt.want {
				t.Errorf("ContextKind(%v).IsRoot() = %v, want %v", tt.kind, got, tt.want)
			}
		})
	}
}

func TestContextNode_AddChild(t *testing.T) {
	t.Parallel()

	parent := &graph.ContextNode{
		ID:   "ctx#1",
		Kind: graph.KindBackground,
	}
	child := &graph.ContextNode{
		ID:   "ctx#2",
		Kind: graph.KindWithCancel,
	}

	parent.AddChild(child)

	if len(parent.Children) != 1 {
		t.Fatalf("parent.Children length = %d, want 1", len(parent.Children))
	}
	if parent.Children[0] != child {
		t.Error("parent.Children[0] is not the added child")
	}
	if child.Parent != parent {
		t.Error("child.Parent is not the parent node")
	}
}

func TestContextNode_IsRoot(t *testing.T) {
	t.Parallel()

	root := &graph.ContextNode{ID: "ctx#1", Kind: graph.KindBackground}
	child := &graph.ContextNode{ID: "ctx#2", Kind: graph.KindWithCancel}
	root.AddChild(child)

	if !root.IsRoot() {
		t.Error("root node should be root")
	}
	if child.IsRoot() {
		t.Error("child node should not be root")
	}
}

func TestContextNode_Walk(t *testing.T) {
	t.Parallel()

	root := &graph.ContextNode{ID: "ctx#1", Kind: graph.KindBackground}
	child1 := &graph.ContextNode{ID: "ctx#2", Kind: graph.KindWithCancel}
	child2 := &graph.ContextNode{ID: "ctx#3", Kind: graph.KindWithTimeout}
	grandchild := &graph.ContextNode{ID: "ctx#4", Kind: graph.KindWithValue}

	root.AddChild(child1)
	root.AddChild(child2)
	child1.AddChild(grandchild)

	var visited []string
	root.Walk(func(n *graph.ContextNode) bool {
		visited = append(visited, n.ID)
		return true
	})

	want := []string{"ctx#1", "ctx#2", "ctx#4", "ctx#3"}
	if len(visited) != len(want) {
		t.Fatalf("visited %d nodes, want %d", len(visited), len(want))
	}
	for i, id := range want {
		if visited[i] != id {
			t.Errorf("visited[%d] = %q, want %q", i, visited[i], id)
		}
	}
}

func TestContextNode_Walk_StopDescend(t *testing.T) {
	t.Parallel()

	root := &graph.ContextNode{ID: "ctx#1", Kind: graph.KindBackground}
	child := &graph.ContextNode{ID: "ctx#2", Kind: graph.KindWithCancel}
	grandchild := &graph.ContextNode{ID: "ctx#3", Kind: graph.KindWithValue}

	root.AddChild(child)
	child.AddChild(grandchild)

	var visited []string
	root.Walk(func(n *graph.ContextNode) bool {
		visited = append(visited, n.ID)
		return n.ID != "ctx#2" // stop descending at child
	})

	want := []string{"ctx#1", "ctx#2"}
	if len(visited) != len(want) {
		t.Fatalf("visited %d nodes, want %d", len(visited), len(want))
	}
	for i, id := range want {
		if visited[i] != id {
			t.Errorf("visited[%d] = %q, want %q", i, visited[i], id)
		}
	}
}

func TestContextNode_Fields(t *testing.T) {
	t.Parallel()

	n := &graph.ContextNode{
		ID:   "ctx#1",
		Kind: graph.KindWithTimeout,
		Pos: token.Position{
			Filename: "handler.go",
			Line:     21,
			Column:   5,
		},
		FuncName: "handleRequest",
		Timeout:  5 * time.Second,
	}

	if n.Pos.Filename != "handler.go" {
		t.Errorf("Pos.Filename = %q, want %q", n.Pos.Filename, "handler.go")
	}
	if n.FuncName != "handleRequest" {
		t.Errorf("FuncName = %q, want %q", n.FuncName, "handleRequest")
	}
	if n.Timeout != 5*time.Second {
		t.Errorf("Timeout = %v, want %v", n.Timeout, 5*time.Second)
	}
}
