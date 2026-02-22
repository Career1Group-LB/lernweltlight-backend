package middleware

import "net/http"

// CORS erlaubt Requests vom Vite Dev-Server (localhost:5173) zum Mock-Server (localhost:3000).
// In Produktion wird dieser Mock-Server nicht verwendet – CORS spielt dann keine Rolle.
func CORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")

		// OPTIONS = Browser-Preflight-Request – einfach mit 204 beantworten
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
