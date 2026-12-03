package middleware

import (
	"context"
	"redditclone/internal/domain"
)

func GetUserFromContext(ctx context.Context) (*domain.ResponseUser, error) {
	user := ctx.Value("user")
	if user == nil {
		return nil, ErrNoUserInContext
	}

	convUser, ok := user.(*domain.ResponseUser)
	if !ok {
		return nil, ErrNoUserInContext
	}

	return convUser, nil
}

func setUserToContext(ctx context.Context, user *domain.ResponseUser) context.Context {
	return context.WithValue(ctx, "user", user)
}
