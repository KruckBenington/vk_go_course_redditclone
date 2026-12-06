package user

import "errors"

var (
	ErrUserAlreadyExists    = errors.New("user already exists")
	ErrUsernameWrongLength  = errors.New("username len is wrong")
	ErrUsernameWrongPattern = errors.New("username pattern is wrong")
	ErrUserNotFound         = errors.New("user not found")
	ErrWrongPassword        = errors.New("invalid password")
	ErrWrongPasswordLength  = errors.New("invalid password length")
	ErrInvalidCredentials   = errors.New("invalid credentials")
	ErrInvalidToken         = errors.New("invalid token")
)
