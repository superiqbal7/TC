package middleware

import (
	"context"
	"net/http"
	"slices"
	"strings"

	"tradieconnect/backend/internal/common/response"
	"tradieconnect/backend/internal/modules/auth/service"
)

// TokenParser is the small contract required by auth middleware.
type TokenParser interface {
	ParseToken(token string) (service.TokenClaims, error)
}

type contextKey string

const authContextKey contextKey = "auth_context"

// Context contains identity attributes extracted from JWT.
type Context struct {
	UserID int64
	Role   string
}

// Manager exposes route-level auth middleware helpers for modules.
type Manager struct {
	parser TokenParser
}

func New(parser TokenParser) *Manager {
	return &Manager{parser: parser}
}

func (m *Manager) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := extractBearerToken(r.Header.Get("Authorization"))
		if token == "" {
			response.Error(w, http.StatusUnauthorized, "authentication required", []response.ErrorItem{{
				Code:    "UNAUTHORIZED",
				Message: "missing bearer token",
			}})
			return
		}

		claims, err := m.parser.ParseToken(token)
		if err != nil {
			response.Error(w, http.StatusUnauthorized, "authentication required", []response.ErrorItem{{
				Code:    "UNAUTHORIZED",
				Message: "invalid bearer token",
			}})
			return
		}

		ctx := context.WithValue(r.Context(), authContextKey, Context{
			UserID: claims.UserID,
			Role:   claims.Role,
		})

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RequireRole enforces role-based access after a valid JWT is provided.
func (m *Manager) RequireRole(roles ...string) func(http.Handler) http.Handler {
	normalizedRoles := make([]string, 0, len(roles))
	for _, role := range roles {
		trimmed := strings.TrimSpace(strings.ToLower(role))
		if trimmed != "" {
			normalizedRoles = append(normalizedRoles, trimmed)
		}
	}

	return func(next http.Handler) http.Handler {
		return m.RequireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			actor, ok := ActorFromContext(r.Context())
			if !ok {
				response.Error(w, http.StatusUnauthorized, "authentication required", []response.ErrorItem{{
					Code:    "UNAUTHORIZED",
					Message: "missing auth context",
				}})
				return
			}

			if len(normalizedRoles) > 0 && !slices.Contains(normalizedRoles, strings.ToLower(actor.Role)) {
				response.Error(w, http.StatusForbidden, "forbidden", []response.ErrorItem{{
					Code:    "FORBIDDEN",
					Message: "insufficient role permissions",
				}})
				return
			}

			next.ServeHTTP(w, r)
		}))
	}
}

func ActorFromContext(ctx context.Context) (Context, bool) {
	actor, ok := ctx.Value(authContextKey).(Context)
	if !ok {
		return Context{}, false
	}

	return actor, true
}

func extractBearerToken(headerValue string) string {
	if headerValue == "" {
		return ""
	}

	parts := strings.SplitN(headerValue, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return ""
	}

	return strings.TrimSpace(parts[1])
}
