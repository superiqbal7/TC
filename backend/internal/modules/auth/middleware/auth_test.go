package middleware

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"tradieconnect/backend/internal/modules/auth/service"
)

type tokenParserStub struct {
	claims service.TokenClaims
	err    error
}

func (s tokenParserStub) ParseToken(token string) (service.TokenClaims, error) {
	if token == "" {
		return service.TokenClaims{}, errors.New("missing token")
	}
	if s.err != nil {
		return service.TokenClaims{}, s.err
	}
	return s.claims, nil
}

func TestRequireRoleRejectsWrongRole(t *testing.T) {
	manager := New(tokenParserStub{
		claims: service.TokenClaims{
			UserID: 123,
			Role:   "customer",
		},
	})

	handler := manager.RequireRole("admin")(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/users", nil)
	req.Header.Set("Authorization", "Bearer valid-token")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for wrong role, got %d", rec.Code)
	}
}

func TestRequireRoleAllowsExpectedRole(t *testing.T) {
	manager := New(tokenParserStub{
		claims: service.TokenClaims{
			UserID: 123,
			Role:   "admin",
		},
	})

	handler := manager.RequireRole("admin")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		actor, ok := ActorFromContext(r.Context())
		if !ok {
			t.Fatal("expected actor in context")
		}
		if actor.UserID != 123 || actor.Role != "admin" {
			t.Fatalf("unexpected actor: %+v", actor)
		}
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/users", nil)
	req.Header.Set("Authorization", "Bearer valid-token")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for matching role, got %d", rec.Code)
	}
}
