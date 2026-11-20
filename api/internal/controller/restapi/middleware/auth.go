package middleware

import (
	"context"
	"net/http"
	"slices"
	"strings"

	"github.com/0sokrat0/marketplace/pkg/jwt"
)

const _bearerPrefix = "Bearer "

type userIDKey struct{}

func Auth(jwtManager *jwt.Manager, roles ...string) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, req *http.Request) {
			token, found := strings.CutPrefix(req.Header.Get("Authorization"), _bearerPrefix)
			if !found {
				w.WriteHeader(http.StatusUnauthorized)

				return
			}

			claims, err := jwtManager.ParseToken(token)
			if err != nil {
				w.WriteHeader(http.StatusUnauthorized)

				return
			}

			if len(roles) > 0 && !slices.Contains(roles, claims.Role) {
				w.WriteHeader(http.StatusForbidden)

				return
			}

			next(w, req.WithContext(context.WithValue(req.Context(), userIDKey{}, claims.UserID)))
		}
	}
}

func UserID(ctx context.Context) int {
	id, ok := ctx.Value(userIDKey{}).(int)
	if !ok {
		return 0
	}

	return id
}
