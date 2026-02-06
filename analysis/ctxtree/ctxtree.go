package ctxtree

import (
	"go/ast"
	"go/types"
	"reflect"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/mickamy/ctxlens/graph"
	"github.com/mickamy/ctxlens/internal/ctxcall"
)

// Analyzer builds a context derivation tree from context creation and wrapping calls.
// The result type is *graph.ContextTree.
var Analyzer = &analysis.Analyzer{
	Name:       "ctxtree",
	Doc:        "builds a context derivation tree from context creation and wrapping calls",
	Requires:   []*analysis.Analyzer{inspect.Analyzer},
	Run:        run,
	ResultType: reflect.TypeFor[*graph.ContextTree](),
}

var rootContextFuncs = map[string]graph.ContextKind{
	"Background": graph.KindBackground,
	"TODO":       graph.KindTODO,
}

var derivedContextFuncs = map[string]graph.ContextKind{
	"WithCancel":        graph.KindWithCancel,
	"WithCancelCause":   graph.KindWithCancelCause,
	"WithTimeout":       graph.KindWithTimeout,
	"WithTimeoutCause":  graph.KindWithTimeoutCause,
	"WithDeadline":      graph.KindWithDeadline,
	"WithDeadlineCause": graph.KindWithDeadlineCause,
	"WithValue":         graph.KindWithValue,
	"WithoutCancel":     graph.KindWithoutCancel,
}

func run(pass *analysis.Pass) (any, error) {
	tree := graph.NewTree()
	insp := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector) //nolint:forcetypeassert // guaranteed by framework

	nodeFilter := []ast.Node{
		(*ast.FuncDecl)(nil),
		(*ast.FuncLit)(nil),
	}

	insp.Preorder(nodeFilter, func(n ast.Node) {
		var funcName string
		var body *ast.BlockStmt

		switch f := n.(type) {
		case *ast.FuncDecl:
			funcName = f.Name.Name
			body = f.Body
		case *ast.FuncLit:
			funcName = "(anonymous)"
			body = f.Body
		}

		if body == nil {
			return
		}

		analyzeFunc(pass, tree, body, funcName)
	})

	return tree, nil
}

func analyzeFunc(
	pass *analysis.Pass, tree *graph.ContextTree, body *ast.BlockStmt, funcName string,
) {
	ctxMap := map[types.Object]*graph.ContextNode{}

	ast.Inspect(body, func(n ast.Node) bool {
		// Don't descend into nested function literals;
		// they are analyzed separately by the Preorder visitor.
		if _, ok := n.(*ast.FuncLit); ok {
			return false
		}

		assign, ok := n.(*ast.AssignStmt)
		if !ok {
			return true
		}

		if len(assign.Rhs) != 1 {
			return true
		}

		call, ok := assign.Rhs[0].(*ast.CallExpr)
		if !ok {
			return true
		}

		name, ok := ctxcall.Name(pass.TypesInfo, call)
		if !ok {
			return true
		}

		pos := pass.Fset.Position(call.Pos())

		if kind, ok := rootContextFuncs[name]; ok {
			node := tree.AddRoot(kind, pos, funcName)
			mapLHS(pass, assign, ctxMap, node)
			return true
		}

		if kind, ok := derivedContextFuncs[name]; ok {
			parentNode := resolveParent(pass, call, ctxMap)

			var node *graph.ContextNode
			if parentNode != nil {
				node = tree.AddChild(parentNode, kind, pos, funcName)
			} else {
				// Parent is unresolved (e.g. from a function parameter).
				node = tree.AddRoot(kind, pos, funcName)
			}

			mapLHS(pass, assign, ctxMap, node)
			return true
		}

		return true
	})
}

func resolveParent(
	pass *analysis.Pass, call *ast.CallExpr, ctxMap map[types.Object]*graph.ContextNode,
) *graph.ContextNode {
	if len(call.Args) == 0 {
		return nil
	}

	ident, ok := call.Args[0].(*ast.Ident)
	if !ok {
		return nil
	}

	obj := pass.TypesInfo.ObjectOf(ident)
	if obj == nil {
		return nil
	}

	return ctxMap[obj]
}

// mapLHS maps the first LHS variable of the assignment to the given node.
func mapLHS(
	pass *analysis.Pass, assign *ast.AssignStmt, ctxMap map[types.Object]*graph.ContextNode, node *graph.ContextNode,
) {
	if len(assign.Lhs) == 0 {
		return
	}

	ident, ok := assign.Lhs[0].(*ast.Ident)
	if !ok || ident.Name == "_" {
		return
	}

	obj := pass.TypesInfo.ObjectOf(ident)
	if obj == nil {
		return
	}

	ctxMap[obj] = node
}
