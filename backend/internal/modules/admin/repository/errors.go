package repository

import "errors"

var (
	ErrUserNotFound   = errors.New("user not found")
	ErrTradieNotFound = errors.New("tradie not found")
	ErrJobNotFound    = errors.New("job not found")
)
