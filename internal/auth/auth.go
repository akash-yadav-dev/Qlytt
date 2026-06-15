package auth

import (
	"context"
	"crypto/subtle"
	"net/http"
	"strings"
)

type Middleware struct {
	token string
	admin *AdminService
}

type sessionContextKey struct{}

func New(token string, admin *AdminService) Middleware { return Middleware{token: token, admin: admin} }

func (m Middleware) Wrap(next http.Handler) http.Handler {
	if m.token == "" && m.admin == nil {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		provided := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if m.token != "" && len(provided) == len(m.token) && subtle.ConstantTimeCompare([]byte(provided), []byte(m.token)) == 1 {
			next.ServeHTTP(w, r)
			return
		}
		if m.admin != nil {
			session, err := m.admin.Authenticate(r.Context(), r)
			if err == nil {
				if isUnsafe(r.Method) && !m.admin.ValidateCSRF(r, session) {
					http.Error(w, "invalid csrf token", http.StatusForbidden)
					return
				}
				next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), sessionContextKey{}, session)))
				return
			}
		}
		w.Header().Set("WWW-Authenticate", "Bearer")
		http.Error(w, "unauthorized", http.StatusUnauthorized)
	})
}

func SessionFromContext(ctx context.Context) (Session, bool) {
	session, ok := ctx.Value(sessionContextKey{}).(Session)
	return session, ok
}

func isUnsafe(method string) bool {
	return method != http.MethodGet && method != http.MethodHead && method != http.MethodOptions
}
