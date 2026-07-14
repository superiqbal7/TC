package repository

import "errors"

var (
	ErrCustomerProfileNotFound = errors.New("customer profile not found")
	ErrJobNotFound             = errors.New("job not found")
	ErrReviewNotFound          = errors.New("review not found")
	ErrReviewConflict          = errors.New("review conflict")
	ErrTradieNotFound          = errors.New("tradie not found")
)
