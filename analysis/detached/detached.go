package detached

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// Analyzer reports context.Background() and context.TODO() usage
// in functions that already have access to a context.
var Analyzer = &analysis.Analyzer{
	Name:     "detached",
	Doc:      "reports detached context creation in functions that already have access to a context",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

var rootContextFuncs = map[string]bool{
	"Background": true,
	"TODO":       true,
}

func run(pass *analysis.Pass) (interface{}, error) {
	insp := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	nodeFilter := []ast.Node{
		(*ast.CallExpr)(nil),
	}

	insp.WithStack(nodeFilter, func(n ast.Node, push bool, stack []ast.Node) bool {
		if !push {
			return true
		}

		call := n.(*ast.CallExpr)

		funcName, ok := rootContextCallName(pass, call)
		if !ok {
			return true
		}

		funcDecl, funcType := enclosingFunc(stack)
		if funcType == nil {
			return true
		}

		if isEntryPoint(funcDecl) {
			return true
		}

		if hasContextParam(pass, funcType) {
			pass.Reportf(call.Pos(),
				"%s creates a new root context in a function that already has a context parameter", funcName)
			return true
		}

		if hasContextProvider(pass, funcType) {
			pass.Reportf(call.Pos(),
				"%s creates a new root context, but a parameter of this function provides a context", funcName)
			return true
		}

		return true
	})

	return nil, nil
}

func rootContextCallName(pass *analysis.Pass, call *ast.CallExpr) (string, bool) {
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

	if !rootContextFuncs[sel.Sel.Name] {
		return "", false
	}

	return "context." + sel.Sel.Name + "()", true
}

func enclosingFunc(stack []ast.Node) (*ast.FuncDecl, *ast.FuncType) {
	for i := len(stack) - 1; i >= 0; i-- {
		switch f := stack[i].(type) {
		case *ast.FuncDecl:
			return f, f.Type
		case *ast.FuncLit:
			return nil, f.Type
		}
	}
	return nil, nil
}

func isEntryPoint(funcDecl *ast.FuncDecl) bool {
	if funcDecl == nil || funcDecl.Recv != nil {
		return false
	}
	name := funcDecl.Name.Name
	return name == "main" || name == "init" ||
		strings.HasPrefix(name, "Test") ||
		strings.HasPrefix(name, "Benchmark") ||
		strings.HasPrefix(name, "Example") ||
		strings.HasPrefix(name, "Fuzz")
}

func hasContextParam(pass *analysis.Pass, funcType *ast.FuncType) bool {
	if funcType == nil || funcType.Params == nil {
		return false
	}
	for _, field := range funcType.Params.List {
		typ := pass.TypesInfo.TypeOf(field.Type)
		if typ != nil && typ.String() == "context.Context" {
			return true
		}
	}
	return false
}

// hasContextProvider reports whether any parameter type has a
// Context() context.Context method (e.g. *http.Request, *gin.Context, echo.Context).
func hasContextProvider(pass *analysis.Pass, funcType *ast.FuncType) bool {
	if funcType == nil || funcType.Params == nil {
		return false
	}
	for _, field := range funcType.Params.List {
		typ := pass.TypesInfo.TypeOf(field.Type)
		if typ == nil {
			continue
		}
		if providesContext(typ) {
			return true
		}
	}
	return false
}

func providesContext(typ types.Type) bool {
	mset := types.NewMethodSet(typ)
	for i := range mset.Len() {
		sel := mset.At(i)
		if sel.Obj().Name() != "Context" {
			continue
		}
		sig, ok := sel.Obj().Type().(*types.Signature)
		if !ok {
			continue
		}
		if sig.Params().Len() != 0 {
			continue
		}
		if sig.Results().Len() == 1 && sig.Results().At(0).Type().String() == "context.Context" {
			return true
		}
	}
	return false
}
