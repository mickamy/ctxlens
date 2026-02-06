package ctxcall

import (
	"go/ast"
	"go/types"
)

// Name reports whether call is to a function in the "context" package.
// If so, it returns the unqualified function name (e.g. "WithCancel", "Background").
func Name(info *types.Info, call *ast.CallExpr) (string, bool) {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return "", false
	}

	ident, ok := sel.X.(*ast.Ident)
	if !ok {
		return "", false
	}

	obj := info.ObjectOf(ident)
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

	return sel.Sel.Name, true
}
