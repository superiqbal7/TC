package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"tradieconnect/backend/internal/modules/auth/dto"
	"tradieconnect/backend/internal/modules/auth/model"
	"tradieconnect/backend/internal/modules/auth/repository"
	"tradieconnect/backend/internal/modules/auth/service"
)

type mockRepo struct {
	createUserWithRoleFn func(ctx context.Context, email, passwordHash, role string) (model.UserWithRole, error)
	getUserByEmailFn     func(ctx context.Context, email string) (model.UserWithRole, error)
	getUserByIDFn        func(ctx context.Context, userID int64) (model.UserWithRole, error)
}

func (m mockRepo) CreateUserWithRole(ctx context.Context, email, passwordHash, role string) (model.UserWithRole, error) {
	return m.createUserWithRoleFn(ctx, email, passwordHash, role)
}

func (m mockRepo) GetUserByEmail(ctx context.Context, email string) (model.UserWithRole, error) {
	return m.getUserByEmailFn(ctx, email)
}

func (m mockRepo) GetUserByID(ctx context.Context, userID int64) (model.UserWithRole, error) {
	return m.getUserByIDFn(ctx, userID)
}

func TestRegisterSuccess(t *testing.T) {
	t.Parallel()

	var receivedHash string
	svc := service.New(
		mockRepo{
			createUserWithRoleFn: func(_ context.Context, email, passwordHash, role string) (model.UserWithRole, error) {
				receivedHash = passwordHash
				if email != "new@tradieconnect.com" {
					t.Fatalf("unexpected email: %s", email)
				}
				if role != "customer" {
					t.Fatalf("unexpected role: %s", role)
				}
				return model.UserWithRole{
					User: model.User{ID: 1, Email: email, PasswordHash: passwordHash},
					Role: role,
				}, nil
			},
			getUserByEmailFn: func(_ context.Context, _ string) (model.UserWithRole, error) {
				return model.UserWithRole{}, errors.New("unused")
			},
			getUserByIDFn: func(_ context.Context, _ int64) (model.UserWithRole, error) {
				return model.UserWithRole{}, errors.New("unused")
			},
		},
		service.NewTokenManager("test-secret", time.Hour),
	)

	result, err := svc.Register(context.Background(), dto.RegisterRequest{
		Email:    "new@tradieconnect.com",
		Password: "password123",
		Role:     "customer",
	})
	if err != nil {
		t.Fatalf("register returned error: %v", err)
	}

	if result.Token == "" {
		t.Fatal("expected token to be generated")
	}

	if receivedHash == "" || receivedHash == "password123" {
		t.Fatalf("expected hashed password, got: %s", receivedHash)
	}

	if compareErr := bcrypt.CompareHashAndPassword([]byte(receivedHash), []byte("password123")); compareErr != nil {
		t.Fatalf("stored hash should match original password: %v", compareErr)
	}
}

func TestRegisterInvalidRole(t *testing.T) {
	t.Parallel()

	svc := service.New(
		mockRepo{
			createUserWithRoleFn: func(_ context.Context, _, _, _ string) (model.UserWithRole, error) {
				return model.UserWithRole{}, nil
			},
			getUserByEmailFn: func(_ context.Context, _ string) (model.UserWithRole, error) {
				return model.UserWithRole{}, nil
			},
			getUserByIDFn: func(_ context.Context, _ int64) (model.UserWithRole, error) {
				return model.UserWithRole{}, nil
			},
		},
		service.NewTokenManager("test-secret", time.Hour),
	)

	_, err := svc.Register(context.Background(), dto.RegisterRequest{
		Email:    "user@tradieconnect.com",
		Password: "password123",
		Role:     "admin",
	})

	var validationErr service.ValidationError
	if !errors.As(err, &validationErr) {
		t.Fatalf("expected validation error, got: %v", err)
	}
}

func TestLoginInvalidCredentials(t *testing.T) {
	t.Parallel()

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte("correct-password"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}

	svc := service.New(
		mockRepo{
			createUserWithRoleFn: func(_ context.Context, _, _, _ string) (model.UserWithRole, error) {
				return model.UserWithRole{}, errors.New("unused")
			},
			getUserByEmailFn: func(_ context.Context, _ string) (model.UserWithRole, error) {
				return model.UserWithRole{
					User: model.User{ID: 10, Email: "user@tradieconnect.com", PasswordHash: string(hashedPassword)},
					Role: "customer",
				}, nil
			},
			getUserByIDFn: func(_ context.Context, _ int64) (model.UserWithRole, error) {
				return model.UserWithRole{}, errors.New("unused")
			},
		},
		service.NewTokenManager("test-secret", time.Hour),
	)

	_, err = svc.Login(context.Background(), dto.LoginRequest{
		Email:    "user@tradieconnect.com",
		Password: "wrong-password",
	})
	if !errors.Is(err, service.ErrInvalidCredentials) {
		t.Fatalf("expected invalid credentials error, got: %v", err)
	}
}

func TestMeUserNotFound(t *testing.T) {
	t.Parallel()

	svc := service.New(
		mockRepo{
			createUserWithRoleFn: func(_ context.Context, _, _, _ string) (model.UserWithRole, error) {
				return model.UserWithRole{}, errors.New("unused")
			},
			getUserByEmailFn: func(_ context.Context, _ string) (model.UserWithRole, error) {
				return model.UserWithRole{}, errors.New("unused")
			},
			getUserByIDFn: func(_ context.Context, _ int64) (model.UserWithRole, error) {
				return model.UserWithRole{}, repository.ErrUserNotFound
			},
		},
		service.NewTokenManager("test-secret", time.Hour),
	)

	_, err := svc.Me(context.Background(), 999)
	if !errors.Is(err, service.ErrUserNotFound) {
		t.Fatalf("expected user not found error, got: %v", err)
	}
}
