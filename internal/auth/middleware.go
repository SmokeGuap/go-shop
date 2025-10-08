package auth

import (
	"context"
	"net/http"
	"strings"

	"go-shop/internal/helpers"
)

type claimsKey struct{}

func WithClaims(ctx context.Context, tc TokenClaims) context.Context {
	return context.WithValue(ctx, claimsKey{}, tc)
}

func ClaimsFromContext(ctx context.Context) (TokenClaims, bool) {
	tc, ok := ctx.Value(claimsKey{}).(TokenClaims)
	return tc, ok
}

type UserState struct {
	Role     string
	IsActive bool
}

type UserStateProvider interface {
	GetState(ctx context.Context, userID uint) (UserState, error)
}

type Middleware struct {
	tokens *TokenManager
	users  UserStateProvider
}

func NewMiddleware(tokens *TokenManager, users UserStateProvider) *Middleware {
	return &Middleware{tokens: tokens, users: users}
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

		state, err := m.users.GetState(r.Context(), tokenClaims.UserID)
		if err != nil {
			helpers.WriteError(w, http.StatusInternalServerError, helpers.MsgInternal)
			return
		}
		if state.Role == "" || !state.IsActive {
			writeUnauthorized(w)
			return
		}
		tokenClaims.Role = state.Role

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
				helpers.WriteError(w, http.StatusForbidden, helpers.MsgForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func writeUnauthorized(w http.ResponseWriter) {
	w.Header().Set("WWW-Authenticate", `Bearer realm="go-shop"`)
	helpers.WriteError(w, http.StatusUnauthorized, helpers.MsgUnauthorized)
}
