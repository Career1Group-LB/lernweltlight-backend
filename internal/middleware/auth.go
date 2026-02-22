package middleware

import (
	"encoding/json"
	"net/http"
	"strings"
)

type apiError struct {
	Message    string `json:"message"`
	StatusCode int    `json:"statusCode"`
}

// RequireAuth schützt einen Handler – gibt 401 zurück wenn kein Bearer Token vorhanden.
// Das Frontend (src/shared/api/client.ts) hängt den Token automatisch an jeden Request.
// Bei 401 leitet das Frontend automatisch zu /login weiter.
func RequireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")

		if !strings.HasPrefix(auth, "Bearer ") || len(auth) <= len("Bearer ") {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			json.NewEncoder(w).Encode(apiError{ //nolint:errcheck
				Message:    "Unauthorized",
				StatusCode: 401,
			})
			return
		}

		next(w, r)
	}
}
