package middleware

import "net/http"

// AuthPlaceholder is a temporary auth middleware for Step 03.
// Real token validation is implemented in the authentication step.
func AuthPlaceholder() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(w, r)
		})
	}
}
