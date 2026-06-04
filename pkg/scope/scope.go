package scope

import (
	"context"

	"github.com/google/uuid"
)

type key string

const (
	userKey      key = "user_id"
	workspaceKey key = "workspace_id"
	roleKey      key = "role"
	requestKey   key = "request_id"
	traceKey     key = "trace_id"
)

func WithUser(ctx context.Context, id uuid.UUID) context.Context {
	return context.WithValue(ctx, userKey, id)
}

func User(ctx context.Context) (uuid.UUID, bool) {
	v, ok := ctx.Value(userKey).(uuid.UUID)
	return v, ok
}

func MustUser(ctx context.Context) uuid.UUID {
	v, ok := User(ctx)
	if !ok {
		panic("scope: user missing from context")
	}
	return v
}

func WithWorkspace(ctx context.Context, id uuid.UUID) context.Context {
	return context.WithValue(ctx, workspaceKey, id)
}

func Workspace(ctx context.Context) (uuid.UUID, bool) {
	v, ok := ctx.Value(workspaceKey).(uuid.UUID)
	return v, ok
}

func MustWorkspace(ctx context.Context) uuid.UUID {
	v, ok := Workspace(ctx)
	if !ok {
		panic("scope: workspace missing from context")
	}
	return v
}

func WithRole(ctx context.Context, role string) context.Context {
	return context.WithValue(ctx, roleKey, role)
}

func Role(ctx context.Context) (string, bool) {
	v, ok := ctx.Value(roleKey).(string)
	return v, ok
}

func MustRole(ctx context.Context) string {
	v, ok := Role(ctx)
	if !ok {
		panic("scope: role missing from context")
	}
	return v
}

func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestKey, id)
}

func RequestID(ctx context.Context) (string, bool) {
	v, ok := ctx.Value(requestKey).(string)
	return v, ok
}

func MustRequestID(ctx context.Context) string {
	v, ok := RequestID(ctx)
	if !ok {
		panic("scope: request_id missing from context")
	}
	return v
}

func WithTraceID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, traceKey, id)
}

func TraceID(ctx context.Context) (string, bool) {
	v, ok := ctx.Value(traceKey).(string)
	return v, ok
}

func MustTraceID(ctx context.Context) string {
	v, ok := TraceID(ctx)
	if !ok {
		panic("scope: trace_id missing from context")
	}
	return v
}
