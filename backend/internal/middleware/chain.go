package middleware

import "net/http"

// Middleware wraps an HTTP handler with reusable request behavior.
type Middleware func(http.Handler) http.Handler

// Chain applies middlewares from left to right for predictable execution order.
func Chain(handler http.Handler, middlewares ...Middleware) http.Handler {
	wrapped := handler
	for i := len(middlewares) - 1; i >= 0; i-- {
		wrapped = middlewares[i](wrapped)
	}

	return wrapped
}
