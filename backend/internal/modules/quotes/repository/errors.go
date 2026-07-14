package repository

import "errors"

var (
	ErrTradieProfileNotFound   = errors.New("tradie profile not found")
	ErrCustomerProfileNotFound = errors.New("customer profile not found")
	ErrMatchNotFound           = errors.New("match not found")
	ErrQuoteNotFound           = errors.New("quote not found")
	ErrQuoteAlreadyExists      = errors.New("quote already exists")
	ErrQuoteStatusConflict     = errors.New("quote status conflict")
)
