package repository

import "errors"

var (
	ErrTradieProfileNotFound = errors.New("tradie profile not found")
	ErrTradieProfileConflict = errors.New("tradie profile conflict")
)
