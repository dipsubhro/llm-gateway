package middleware

import (
	"net/http"
)

type AuthMiddleware struct {
	validKeys map[string]bool
}

func NewAuth(keys []string) *AuthMiddleware {
	valid := make(map[string]bool)
	for _, k := range keys {
		valid[k] = true
	}
	return &AuthMiddleware{validKeys: valid}
}

func (a *AuthMiddleware) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)
	})
}
