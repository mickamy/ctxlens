package cancelleak

import (
	"context"
	"time"
)

// --- Good patterns: no diagnostics expected ---

func goodDeferCancel() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	_ = ctx
}

func goodDeferTimeout() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	_ = ctx
}

func goodDeferDeadline() {
	ctx, cancel := context.WithDeadline(context.Background(), time.Now())
	defer cancel()
	_ = ctx
}

func goodCallCancel() {
	ctx, cancel := context.WithCancel(context.Background())
	_ = ctx
	cancel()
}

func goodPassToFunc(f func(func())) {
	ctx, cancel := context.WithCancel(context.Background())
	_ = ctx
	f(cancel)
}

func goodCancelInClosure() {
	ctx, cancel := context.WithCancel(context.Background())
	_ = ctx
	go func() {
		defer cancel()
	}()
}

// --- Bad patterns: diagnostics expected ---

func badDiscardWithCancel() {
	ctx, _ := context.WithCancel(context.Background()) // want `cancel function returned by context\.WithCancel is discarded`
	_ = ctx
}

func badDiscardWithTimeout() {
	ctx, _ := context.WithTimeout(context.Background(), time.Second) // want `cancel function returned by context\.WithTimeout is discarded`
	_ = ctx
}

func badDiscardWithDeadline() {
	ctx, _ := context.WithDeadline(context.Background(), time.Now()) // want `cancel function returned by context\.WithDeadline is discarded`
	_ = ctx
}

func badNotCalled() {
	ctx, cancel := context.WithCancel(context.Background()) // want `cancel function "cancel" is not called or deferred`
	_ = ctx
	_ = cancel
}

func badNotCalledTimeout() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second) // want `cancel function "cancel" is not called or deferred`
	_ = ctx
	_ = cancel
}
