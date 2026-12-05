// Package requestmeta carries server-issued correlation identifiers, never credentials.
package requestmeta

import "context"

type IDs struct{ RequestID, TraceID, SpanID string }
type key struct{}

func With(ctx context.Context, ids IDs) context.Context { return context.WithValue(ctx, key{}, ids) }
func From(ctx context.Context) IDs                      { ids, _ := ctx.Value(key{}).(IDs); return ids }
