package user

import (
	"redditclone/internal/domain"
	"regexp"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	repo        UserRepository
	secretToken []byte
}

func NewUserService(token []byte) *UserService {
	return &UserService{repo: NewInMemoryUserRepo(), secretToken: token}
}

func (s *UserService) GetAll() ([]domain.User, error) {
	return s.repo.GetAll()
}

func (s *UserService) Get(id string) (domain.User, error) {
	return s.repo.Get(id)
}

func (s *UserService) createJwtToken(user *domain.ResponseUser) (string, error) {
	now := time.Now()
	claims := &domain.JwtClaims{
		User:      *user,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour * 24 * 7)),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(s.secretToken)
	if err != nil {
		return "", err
	}
	return tokenString, nil
}

func (s *UserService) validateCredentials(credentials domain.Credentials) error {
	usernameLen := len(credentials.Username)

	if usernameLen < 1 || usernameLen > 32 {
		return ErrUsernameWrongLength
	}

	matched, err := regexp.Match("^[a-zA-Z0-9_-]+$", []byte(credentials.Username))
	if err != nil || !matched {
		return ErrUsernameWrongPattern
	}

	passLen := len(credentials.Password)

	if passLen < 8 || passLen > 72 {
		return ErrWrongPasswordLength
	}

	return nil
}

func (s *UserService) Register(credentials domain.Credentials) (string, error) {
	if err := s.validateCredentials(credentials); err != nil {
		return "", err
	}

	hashBytes, err := bcrypt.GenerateFromPassword([]byte(credentials.Password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	passHash := string(hashBytes)

	user, err := s.repo.Create(domain.HashCredentials{Username: credentials.Username, PassHash: passHash})
	if err != nil {
		return "", err
	}

	return s.createJwtToken(&domain.ResponseUser{ID: user.ID, Username: user.Username})
}

func (s *UserService) Login(credentials domain.Credentials) (string, error) {
	if err := s.validateCredentials(credentials); err != nil {
		return "", err
	}

	user, err := s.repo.GetByUsername(credentials.Username)
	if err != nil {
		return "", err
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PassHash), []byte(credentials.Password))
	if err != nil {
		return "", ErrWrongPassword
	}

	return s.createJwtToken(&domain.ResponseUser{ID: user.ID, Username: user.Username})
}

func (s *UserService) ParseToken(tokenStr string) (domain.ResponseUser, error) {
	claims := &domain.JwtClaims{}
	token, err := jwt.ParseWithClaims(tokenStr, claims, func(token *jwt.Token) (any, error) {
		return s.secretToken, nil
	}, jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired(), jwt.WithIssuedAt())

	if err != nil || !token.Valid {
		return domain.ResponseUser{}, ErrInvalidToken
	}

	return claims.User, nil
}
