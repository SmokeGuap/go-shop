package auth

import (
	"context"
	"net/http"
	"strings"
)

type claimsKey struct{}

func WithClaims(ctx context.Context, tc TokenClaims) context.Context {
	return context.WithValue(ctx, claimsKey{}, tc)
}

func ClaimsFromContext(ctx context.Context) (TokenClaims, bool) {
	tc, ok := ctx.Value(claimsKey{}).(TokenClaims)
	return tc, ok
}

type Middleware struct {
	tokens *TokenManager
}

func NewMiddleware(tokens *TokenManager) *Middleware {
	return &Middleware{tokens: tokens}
}

func (m *Middleware) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Fields(r.Header.Get("Authorization"))
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			writeUnauthorized(w)
			return
		}

		tokenClaims, err := m.tokens.Parse(parts[1])
		if err != nil {
			writeUnauthorized(w)
			return
		}

		ctx := WithClaims(r.Context(), tokenClaims)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (m *Middleware) RequireRole(role string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			tokenClaims, ok := ClaimsFromContext(r.Context())
			if !ok {
				writeUnauthorized(w)
				return
			}

			currentRole := tokenClaims.Role
			if currentRole != role {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func writeUnauthorized(w http.ResponseWriter) {
	w.Header().Set("WWW-Authenticate", `Bearer realm="go-shop"`)
	w.WriteHeader(http.StatusUnauthorized)
}
