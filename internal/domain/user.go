package domain

import (
	"github.com/golang-jwt/jwt/v5"
)

type User struct {
	ID       string
	Username string
	Admin    bool
	PassHash string
}

type Credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type HashCredentials struct {
	Username string
	PassHash string
}

type JwtClaims struct {
	User ResponseUser `json:"user"`
	jwt.RegisteredClaims
}

type AuthentificationResponse struct {
	Token string `json:"token"`
}

type ResponseUser struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Admin    bool   `json:"admin"`
}
