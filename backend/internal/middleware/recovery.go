package middleware

import (
	"fmt"
	"log/slog"
	"net/http"

	"tradieconnect/backend/internal/common/response"
)

// Recovery prevents process crashes and returns a consistent 500 response.
func Recovery(logger *slog.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				recovered := recover()
				if recovered == nil {
					return
				}

				logger.Error("panic_recovered",
					"request_id", RequestIDFromContext(r.Context()),
					"error", fmt.Sprint(recovered),
				)

				response.Error(w, http.StatusInternalServerError, "something went wrong", []response.ErrorItem{{
					Code:    "INTERNAL_SERVER_ERROR",
					Message: "An unexpected error occurred.",
				}})
			}()

			next.ServeHTTP(w, r)
		})
	}
}
