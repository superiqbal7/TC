package repository

import "errors"

var (
	ErrCustomerProfileNotFound = errors.New("customer profile not found")
	ErrCustomerProfileConflict = errors.New("customer profile conflict")
)
