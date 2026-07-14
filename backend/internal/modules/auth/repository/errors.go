package repository

import "errors"

var (
	ErrUserNotFound     = errors.New("auth user not found")
	ErrEmailAlreadyUsed = errors.New("email already in use")
	ErrRoleNotFound     = errors.New("role not found")
)
