package middleware

import "net/http"

func APIKeyAuth(next http.Handler, apiKey string) http.Handler {

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		clientKey := r.Header.Get("X-API-Key")

		if clientKey != apiKey {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		next.ServeHTTP(w, r)
	})
}