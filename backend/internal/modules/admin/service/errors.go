package service

import "errors"

var (
	ErrUserNotFound      = errors.New("user not found")
	ErrTradieNotFound    = errors.New("tradie not found")
	ErrJobNotFound       = errors.New("job not found")
	ErrInvalidRole       = errors.New("invalid role filter")
	ErrInvalidTradieID   = errors.New("invalid tradie id")
	ErrInvalidJobID      = errors.New("invalid job id")
	ErrInvalidCategoryID = errors.New("invalid category id")
)
