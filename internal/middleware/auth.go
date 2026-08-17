// Package middleware provides HTTP middleware: authentication, authorization,
// and request logging.
package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/Sahithyavangala/SupportIQ/internal/auth"
	"github.com/Sahithyavangala/SupportIQ/pkg/response"
)

type contextKey string

const claimsContextKey contextKey = "claims"

// RequireAuth validates the Authorization: Bearer <token> header and injects
// the parsed claims into the request context.
func RequireAuth(issuer *auth.TokenIssuer) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			token, found := strings.CutPrefix(header, "Bearer ")
			if !found || token == "" {
				response.Error(w, http.StatusUnauthorized, "missing bearer token")
				return
			}

			claims, err := issuer.Parse(token)
			if err != nil {
				response.Error(w, http.StatusUnauthorized, "invalid or expired token")
				return
			}

			ctx := context.WithValue(r.Context(), claimsContextKey, claims)
			next(w, r.WithContext(ctx))
		}
	}
}

func ClaimsFromContext(ctx context.Context) (*auth.Claims, bool) {
	claims, ok := ctx.Value(claimsContextKey).(*auth.Claims)
	return claims, ok
}
