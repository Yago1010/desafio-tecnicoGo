package domain

import "errors"

var (
	ErrEmailInUse     = errors.New("email already registered")
	ErrInvalidCreds   = errors.New("invalid credentials")
	ErrInvalidEmail   = errors.New("invalid email")
	ErrWeakPassword   = errors.New("password too short")
)
