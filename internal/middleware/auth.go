package middleware

import (
	"errors"
	"net/http"
	"redditclone/internal/common"
	"redditclone/internal/domain"
	"strings"
)

type TokenParser interface {
	ParseToken(tokenStr string) (domain.ResponseUser, error)
}
type AuthMW struct {
	parser TokenParser
}

func NewAuthMW(parser TokenParser) *AuthMW {
	return &AuthMW{parser: parser}
}

func (mw *AuthMW) WithAuthorization(handlerFunc http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := strings.Fields(r.Header.Get("Authorization"))
		if len(authHeader) != 2 || !strings.EqualFold(authHeader[0], "Bearer") {
			common.WriteJSONError(w, http.StatusUnauthorized, domain.NewJsonError("unauthorized"), errors.New("blocked user with wrong unauthorized header"))
			return
		}

		responseUser, err := mw.parser.ParseToken(authHeader[1])
		if err != nil {
			common.WriteJSONError(w, http.StatusUnauthorized, domain.NewJsonError("unauthorized"), errors.New("blocked unauthorized user"))
			return
		}

		newReqWithCtx := r.WithContext(setUserToContext(r.Context(), &responseUser))
		handlerFunc.ServeHTTP(w, newReqWithCtx)
	}
}
