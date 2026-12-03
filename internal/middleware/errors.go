package middleware

import "errors"

var (
	ErrNoUserInContext = errors.New("no user in context")
)
