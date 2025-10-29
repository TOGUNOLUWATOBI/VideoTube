package middleware

import (
	"net/http"
)

// EnableCORS est un middleware pour activer les en-têtes CORS
func EnableCORS(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Autoriser toutes les origines (à adapter en production)
		w.Header().Set("Access-Control-Allow-Origin", "*")
		// Autoriser les méthodes HTTP
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		// Autoriser les en-têtes
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		// Gérer les requêtes OPTIONS (préflight)
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		// Passer à la fonction suivante
		next.ServeHTTP(w, r)
	}
}
