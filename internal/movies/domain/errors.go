package domain

import "errors"

var (
	ErrMovieNotFound = errors.New("movie not found")
	ErrValidation    = errors.New("validation error")
)
