package domain

import "errors"

var (
	ErrLoginTaken    = errors.New("login already taken")
	ErrAgeRestricted = errors.New("registration requires age 18 or older")
)
