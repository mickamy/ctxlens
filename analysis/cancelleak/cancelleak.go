package cancelleak

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// Analyzer reports context cancel functions that are not called or deferred.
var Analyzer = &analysis.Analyzer{
	Name:     "cancelleak",
	Doc:      "reports context cancel functions that are not called or deferred",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

var contextWithFuncs = map[string]bool{
	"WithCancel":        true,
	"WithCancelCause":   true,
	"WithTimeout":       true,
	"WithTimeoutCause":  true,
	"WithDeadline":      true,
	"WithDeadlineCause": true,
}

func run(pass *analysis.Pass) (interface{}, error) {
	insp := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	nodeFilter := []ast.Node{
		(*ast.AssignStmt)(nil),
	}

	insp.WithStack(nodeFilter, func(n ast.Node, push bool, stack []ast.Node) bool {
		if !push {
			return true
		}

		assign := n.(*ast.AssignStmt)

		if len(assign.Lhs) < 2 || len(assign.Rhs) != 1 {
			return true
		}

		call, ok := assign.Rhs[0].(*ast.CallExpr)
		if !ok {
			return true
		}

		funcName, ok := contextWithFuncName(pass, call)
		if !ok {
			return true
		}

		cancelIdent, ok := assign.Lhs[1].(*ast.Ident)
		if !ok {
			return true
		}

		if cancelIdent.Name == "_" {
			pass.Reportf(cancelIdent.Pos(),
				"cancel function returned by %s is discarded", funcName)
			return true
		}

		funcBody := enclosingFuncBody(stack)
		if funcBody == nil {
			return true
		}

		cancelObj := pass.TypesInfo.ObjectOf(cancelIdent)
		if cancelObj == nil {
			return true
		}

		if !isCancelCalled(pass, cancelObj, funcBody) {
			pass.Reportf(cancelIdent.Pos(),
				"cancel function %q is not called or deferred", cancelIdent.Name)
		}

		return true
	})

	return nil, nil
}

func contextWithFuncName(pass *analysis.Pass, call *ast.CallExpr) (string, bool) {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return "", false
	}

	ident, ok := sel.X.(*ast.Ident)
	if !ok {
		return "", false
	}

	obj := pass.TypesInfo.ObjectOf(ident)
	if obj == nil {
		return "", false
	}

	pkgName, ok := obj.(*types.PkgName)
	if !ok {
		return "", false
	}

	if pkgName.Imported().Path() != "context" {
		return "", false
	}

	if !contextWithFuncs[sel.Sel.Name] {
		return "", false
	}

	return "context." + sel.Sel.Name, true
}

func enclosingFuncBody(stack []ast.Node) *ast.BlockStmt {
	for i := len(stack) - 1; i >= 0; i-- {
		switch f := stack[i].(type) {
		case *ast.FuncDecl:
			return f.Body
		case *ast.FuncLit:
			return f.Body
		}
	}
	return nil
}

func isCancelCalled(pass *analysis.Pass, cancelObj types.Object, body *ast.BlockStmt) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		if found {
			return false
		}

		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}

		if ident, ok := call.Fun.(*ast.Ident); ok {
			if pass.TypesInfo.ObjectOf(ident) == cancelObj {
				found = true
				return false
			}
		}

		for _, arg := range call.Args {
			if ident, ok := arg.(*ast.Ident); ok {
				if pass.TypesInfo.ObjectOf(ident) == cancelObj {
					found = true
					return false
				}
			}
		}

		return true
	})
	return found
}
