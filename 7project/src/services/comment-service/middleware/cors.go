package middleware

import (
	"net/http"
	"os"
)

// EnableCORS middleware to allow CORS requests including Authorization and credentials.
// Set ALLOWED_ORIGIN in env to your front origin (ex: http://localhost:3000). If empty, will echo any Origin.
func EnableCORS(next http.HandlerFunc) http.HandlerFunc {
	allowedOrigin := os.Getenv("ALLOWED_ORIGIN") // optional

	return func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")

		// If ALLOWED_ORIGIN env is set, validate; otherwise echo back the Origin header (dev convenience).
		if allowedOrigin != "" {
			// if allowedOrigin is '*' keep '*' behaviour (not recommended with credentials)
			if allowedOrigin == "*" {
				w.Header().Set("Access-Control-Allow-Origin", "*")
			} else {
				// echo allowed origin only if matches Origin header
				if origin == allowedOrigin {
					w.Header().Set("Access-Control-Allow-Origin", origin)
					w.Header().Set("Access-Control-Allow-Credentials", "true")
					w.Header().Set("Vary", "Origin")
				} else {
					// Not matching — you may choose to reject here. For now, send the allowedOrigin.
					w.Header().Set("Access-Control-Allow-Origin", allowedOrigin)
				}
			}
		} else {
			// No ALLOWED_ORIGIN set -> echo origin (development)
			if origin == "" {
				w.Header().Set("Access-Control-Allow-Origin", "*")
			} else {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Access-Control-Allow-Credentials", "true")
				w.Header().Set("Vary", "Origin")
			}
		}

		// Methods and headers
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		// IMPORTANT: include Authorization and Content-Type and any custom headers you use
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With, Accept")
		w.Header().Set("Access-Control-Expose-Headers", "Content-Length, Content-Type")
		w.Header().Set("Access-Control-Max-Age", "600")

		// Preflight handled here
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	}
}
