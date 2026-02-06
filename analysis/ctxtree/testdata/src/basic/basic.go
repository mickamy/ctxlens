package basic

import "context"

func simple() {
	ctx := context.Background()
	ctx2, cancel := context.WithCancel(ctx)
	defer cancel()
	_ = ctx2
}

func nested() {
	ctx := context.Background()
	ctx2, cancel := context.WithCancel(ctx)
	defer cancel()
	ctx3 := context.WithValue(ctx2, "key", "val")
	_ = ctx3
}

func multipleRoots() {
	ctx1 := context.Background()
	ctx2 := context.TODO()
	_ = ctx1
	_ = ctx2
}

func fromParam(ctx context.Context) {
	ctx2, cancel := context.WithCancel(ctx)
	defer cancel()
	_ = ctx2
}
