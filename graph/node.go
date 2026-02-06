package graph

import (
	"go/token"
	"time"

	"github.com/mickamy/ctxlens/diagnostic"
)

// ContextKind represents the type of context creation.
type ContextKind int

const (
	KindBackground ContextKind = iota
	KindTODO
	KindWithCancel
	KindWithCancelCause
	KindWithTimeout
	KindWithTimeoutCause
	KindWithDeadline
	KindWithDeadlineCause
	KindWithValue
	KindWithoutCancel
)

func (k ContextKind) String() string {
	switch k {
	case KindBackground:
		return "Background"
	case KindTODO:
		return "TODO"
	case KindWithCancel:
		return "WithCancel"
	case KindWithCancelCause:
		return "WithCancelCause"
	case KindWithTimeout:
		return "WithTimeout"
	case KindWithTimeoutCause:
		return "WithTimeoutCause"
	case KindWithDeadline:
		return "WithDeadline"
	case KindWithDeadlineCause:
		return "WithDeadlineCause"
	case KindWithValue:
		return "WithValue"
	case KindWithoutCancel:
		return "WithoutCancel"
	default:
		return "Unknown"
	}
}

// IsRoot reports whether the kind represents a root context.
func (k ContextKind) IsRoot() bool {
	return k == KindBackground || k == KindTODO
}

// ContextNode represents a single context in the derivation tree.
type ContextNode struct {
	ID       string
	Kind     ContextKind
	Parent   *ContextNode
	Children []*ContextNode
	Pos      token.Position
	FuncName string
	Timeout  time.Duration
	ValueKey string
	Warnings []diagnostic.Diagnostic
}

// AddChild appends a child node and sets its parent.
func (n *ContextNode) AddChild(child *ContextNode) {
	child.Parent = n
	n.Children = append(n.Children, child)
}

// IsRoot reports whether this node is a root (has no parent).
func (n *ContextNode) IsRoot() bool {
	return n.Parent == nil
}

// Walk calls f for n and each descendant in depth-first pre-order.
// If f returns false, Walk does not descend into that node's children.
func (n *ContextNode) Walk(f func(*ContextNode) bool) {
	if !f(n) {
		return
	}
	for _, child := range n.Children {
		child.Walk(f)
	}
}
