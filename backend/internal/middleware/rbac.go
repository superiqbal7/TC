package middleware

import "net/http"

// RBACPlaceholder is a temporary role-check middleware for Step 03.
// Role enforcement is implemented in the authentication/authorization step.
func RBACPlaceholder(_ ...string) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(w, r)
		})
	}
}
