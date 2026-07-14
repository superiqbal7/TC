package repository

import "errors"

var (
	ErrCustomerProfileNotFound = errors.New("customer profile not found")
	ErrJobNotFound             = errors.New("job not found")
)
