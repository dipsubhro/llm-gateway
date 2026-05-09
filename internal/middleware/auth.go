package middleware

import (
	"encoding/json"
	"net/http"
	"strings"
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
		// Extract Bearer token
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			writeJSON(w, http.StatusUnauthorized, "missing authorization header")
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			writeJSON(w, http.StatusUnauthorized, "invalid authorization format, use: Bearer <key>")
			return
		}

		token := parts[1]
		if !a.validKeys[token] {
			writeJSON(w, http.StatusUnauthorized, "invalid api key")
			return
		}

		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}