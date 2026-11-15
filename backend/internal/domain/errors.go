package domain

import "errors"

var (
	ErrLoginTaken         = errors.New("login already taken")
	ErrAgeRestricted      = errors.New("registration requires age 18 or older")
	ErrUserNotFound       = errors.New("user not found")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUnauthorized       = errors.New("unauthorized")
	ErrPremiumRequired    = errors.New("active premium subscription required")
)
