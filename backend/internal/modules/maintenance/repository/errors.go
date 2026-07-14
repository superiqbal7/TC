package repository

import "errors"

var (
	ErrPropertyNotFound = errors.New("property profile not found")
	ErrTaskNotFound     = errors.New("maintenance task not found")
)
