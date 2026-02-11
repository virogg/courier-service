package errors

import (
	"errors"
)

var (
	ErrNotFound = errors.New("resource not found")
	ErrDB       = errors.New("database")
)
