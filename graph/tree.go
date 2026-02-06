package graph

import (
	"fmt"
	"go/token"
	"time"
)

// ContextTree holds all context root nodes and provides node construction.
type ContextTree struct {
	Roots []*ContextNode
	seq   int
}

// NewTree creates an empty ContextTree.
func NewTree() *ContextTree {
	return &ContextTree{}
}

// AddRoot creates a root context node and appends it to the tree.
func (t *ContextTree) AddRoot(kind ContextKind, pos token.Position, funcName string) *ContextNode {
	n := &ContextNode{
		ID:       t.nextID(),
		Kind:     kind,
		Pos:      pos,
		FuncName: funcName,
	}
	t.Roots = append(t.Roots, n)
	return n
}

// AddChild creates a child context node under the given parent.
func (t *ContextTree) AddChild(
	parent *ContextNode, kind ContextKind, pos token.Position, funcName string,
) *ContextNode {
	n := &ContextNode{
		ID:       t.nextID(),
		Kind:     kind,
		Pos:      pos,
		FuncName: funcName,
	}
	parent.AddChild(n)
	return n
}

// AddChildWithTimeout creates a child context node with a timeout duration.
func (t *ContextTree) AddChildWithTimeout(
	parent *ContextNode, kind ContextKind, pos token.Position, funcName string, timeout time.Duration,
) *ContextNode {
	n := t.AddChild(parent, kind, pos, funcName)
	n.Timeout = timeout
	return n
}

// AddChildWithValue creates a child context node with a value key.
func (t *ContextTree) AddChildWithValue(
	parent *ContextNode, pos token.Position, funcName string, valueKey string,
) *ContextNode {
	n := t.AddChild(parent, KindWithValue, pos, funcName)
	n.ValueKey = valueKey
	return n
}

// Walk calls f for every node in the tree in depth-first pre-order.
func (t *ContextTree) Walk(f func(*ContextNode) bool) {
	for _, root := range t.Roots {
		root.Walk(f)
	}
}

// Len returns the total number of nodes in the tree.
func (t *ContextTree) Len() int {
	var count int
	t.Walk(func(_ *ContextNode) bool {
		count++
		return true
	})
	return count
}

func (t *ContextTree) nextID() string {
	t.seq++
	return fmt.Sprintf("ctx#%d", t.seq)
}
