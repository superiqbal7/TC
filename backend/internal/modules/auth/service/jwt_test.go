package service_test

import (
	"testing"
	"time"

	"tradieconnect/backend/internal/modules/auth/service"
)

func TestTokenManagerGenerateAndParse(t *testing.T) {
	t.Parallel()

	manager := service.NewTokenManager("jwt-secret", time.Hour)
	token, _, err := manager.GenerateToken(42, "tradie")
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}

	claims, err := manager.ParseToken(token)
	if err != nil {
		t.Fatalf("parse token: %v", err)
	}

	if claims.UserID != 42 {
		t.Fatalf("expected user id 42, got %d", claims.UserID)
	}

	if claims.Role != "tradie" {
		t.Fatalf("expected role tradie, got %s", claims.Role)
	}
}
