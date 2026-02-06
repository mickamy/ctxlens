package ctxcall_test

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"

	"github.com/mickamy/ctxlens/internal/ctxcall"
)

func TestName(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		src    string
		want   string
		wantOK bool
	}{
		{
			name:   "context.Background",
			src:    `package p; import "context"; var _ = context.Background()`,
			want:   "Background",
			wantOK: true,
		},
		{
			name:   "context.WithCancel",
			src:    `package p; import "context"; var bg = context.Background(); var _, _ = context.WithCancel(bg)`,
			want:   "WithCancel",
			wantOK: true,
		},
		{
			name:   "non-context call",
			src:    `package p; import "fmt"; var _ = fmt.Sprintf("")`,
			want:   "",
			wantOK: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			info, calls := parseAndCheck(t, tt.src)

			if len(calls) == 0 {
				t.Fatal("no call expressions found")
			}

			// Test the last (outermost) call expression.
			call := calls[len(calls)-1]
			got, ok := ctxcall.Name(info, call)
			if ok != tt.wantOK {
				t.Fatalf("ok = %v, want %v", ok, tt.wantOK)
			}
			if got != tt.want {
				t.Errorf("name = %q, want %q", got, tt.want)
			}
		})
	}
}

func parseAndCheck(t *testing.T, src string) (*types.Info, []*ast.CallExpr) {
	t.Helper()

	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "p.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}

	info := &types.Info{
		Uses: make(map[*ast.Ident]types.Object),
		Defs: make(map[*ast.Ident]types.Object),
	}
	conf := types.Config{Importer: importer.Default()}
	if _, err := conf.Check("p", fset, []*ast.File{f}, info); err != nil {
		t.Fatal(err)
	}

	var calls []*ast.CallExpr
	ast.Inspect(f, func(n ast.Node) bool {
		if c, ok := n.(*ast.CallExpr); ok {
			calls = append(calls, c)
		}
		return true
	})

	return info, calls
}
