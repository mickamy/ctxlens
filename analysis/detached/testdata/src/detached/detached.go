package detached

import (
	"context"
	"net/http"
)

// --- Good patterns: no diagnostics expected ---

func init() {
	_ = context.Background()
}

func noContextParam() {
	_ = context.Background()
	_ = context.TODO()
}

func closureWithoutCtx() {
	f := func() {
		_ = context.Background()
	}
	_ = f
}

func noContextMethod(w http.ResponseWriter) {
	_ = context.Background()
	_ = w
}

// --- Bad patterns: diagnostics expected ---

func withCtxBackground(ctx context.Context) {
	bg := context.Background() // want `context\.Background\(\) creates a new root context in a function that already has a context parameter`
	_ = ctx
	_ = bg
}

func withCtxTODO(ctx context.Context) {
	todo := context.TODO() // want `context\.TODO\(\) creates a new root context in a function that already has a context parameter`
	_ = ctx
	_ = todo
}

func closureWithCtx() {
	f := func(ctx context.Context) {
		bg := context.Background() // want `context\.Background\(\) creates a new root context in a function that already has a context parameter`
		_ = ctx
		_ = bg
	}
	_ = f
}

func httpHandler(w http.ResponseWriter, r *http.Request) {
	bg := context.Background() // want `context\.Background\(\) creates a new root context, but a parameter of this function provides a context`
	_ = w
	_ = r
	_ = bg
}

func httpHandlerTODO(w http.ResponseWriter, r *http.Request) {
	todo := context.TODO() // want `context\.TODO\(\) creates a new root context, but a parameter of this function provides a context`
	_ = w
	_ = r
	_ = todo
}

// frameworkContext simulates framework context types (gin.Context, echo.Context, etc.)
type frameworkContext interface {
	Context() context.Context
}

func frameworkHandler(c frameworkContext) {
	bg := context.Background() // want `context\.Background\(\) creates a new root context, but a parameter of this function provides a context`
	_ = c
	_ = bg
}

type myRequest struct{}

func (r *myRequest) Context() context.Context { return context.Background() }

func customHandler(r *myRequest) {
	bg := context.Background() // want `context\.Background\(\) creates a new root context, but a parameter of this function provides a context`
	_ = r
	_ = bg
}
