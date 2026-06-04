package logger

import (
	"context"

	"go.uber.org/zap"

	"lythra.ai/pkg/scope"
)

type ctxKey struct{}

func Into(ctx context.Context, l *zap.Logger) context.Context {
	return context.WithValue(ctx, ctxKey{}, l)
}

func Named(ctx context.Context, name string) context.Context {
	return Into(ctx, base(ctx).Named(name))
}

func From(ctx context.Context) *zap.Logger {
	l := base(ctx)
	if id, ok := scope.RequestID(ctx); ok {
		l = l.With(zap.String("request_id", id))
	}
	if id, ok := scope.TraceID(ctx); ok {
		l = l.With(zap.String("trace_id", id))
	}
	return l
}

func base(ctx context.Context) *zap.Logger {
	if ctx == nil {
		return zap.L()
	}
	if l, ok := ctx.Value(ctxKey{}).(*zap.Logger); ok {
		return l
	}
	return zap.L()
}
