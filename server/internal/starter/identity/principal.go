// Package identity is the provider-independent identity contract for business modules.
// Only authentication adapters may construct and attach a Principal.
package identity

import (
	"context"
	"errors"
	"strings"
)

var ErrUnauthenticated = errors.New("authentication required")

type contextKey struct{}

type Principal struct {
	Subject string `json:"subject"`
}

func GVA(userUUID string) Principal { return Principal{Subject: "gva:" + userUUID} }
func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, contextKey{}, p)
}
func FromContext(ctx context.Context) (Principal, error) {
	p, ok := ctx.Value(contextKey{}).(Principal)
	if !ok || strings.TrimSpace(p.Subject) == "" {
		return Principal{}, ErrUnauthenticated
	}
	return p, nil
}
