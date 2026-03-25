package middleware

import (
	"strings"
	"net/http"
)

func AuthMiddleware_APIKey(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if !strings.HasPrefix(auth, "Bearer ") {
			http.Error(w, "Unauthorized", 401)
			return
		}

		key := strings.TrimPrefix(auth, "Bearer ")
		if !verifyAPIKey(key) {
			http.Error(w, "Invalid API key", 401)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func verifyAPIKey(key string) bool {
	// todo: implement API key verification logic
	// hash key
	// query db
	// check status + quota
	panic("unimplemented")
}