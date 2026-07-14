package repository

import "errors"

var (
	ErrCustomerProfileNotFound = errors.New("customer profile not found")
	ErrTradieProfileNotFound   = errors.New("tradie profile not found")
	ErrJobNotFound             = errors.New("job not found")
	ErrMatchNotFound           = errors.New("match not found")
)
