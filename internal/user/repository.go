package user

import (
	"fmt"
	"redditclone/internal/domain"
	"strings"
	"sync"

	"github.com/google/uuid"
)

type UserRepository interface {
	GetAll() ([]domain.User, error)
	Get(id string) (domain.User, error)
	Create(credentials domain.HashCredentials) (domain.ResponseUser, error)
	GetByUsername(username string) (domain.User, error)
}

type InMemoryUserRepo struct {
	mu             sync.RWMutex
	users          []*domain.User
	nameToUsersMap map[string]*domain.User
}

func NewInMemoryUserRepo() *InMemoryUserRepo {
	users := []*domain.User{
		{Username: "admin", Admin: true, PassHash: "123456"},
		{Username: "alex", Admin: false, PassHash: "123456"},
		{Username: "maria", Admin: false, PassHash: "123456"},
		{Username: "dmitry", Admin: true, PassHash: "123456"},
		{Username: "elena", Admin: false, PassHash: "123456"},
		{Username: "ivan_dev", Admin: false, PassHash: "123456"},
		{Username: "kate", Admin: false, PassHash: "123456"},
		{Username: "moderator_max", Admin: true, PassHash: "123456"},
		{Username: "sergey", Admin: false, PassHash: "123456"},
		{Username: "olga", Admin: false, PassHash: "123456"},
	}

	usernameToUsersMap := make(map[string]*domain.User)

	for _, u := range users {
		u.ID = getNewId()
		usernameToUsersMap[strings.ToLower(u.Username)] = u
	}

	return &InMemoryUserRepo{
		users:          users,
		nameToUsersMap: usernameToUsersMap,
	}
}

func (r *InMemoryUserRepo) GetAll() ([]domain.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]domain.User, 0, len(r.users))

	for _, u := range r.users {
		result = append(result, *u)
	}
	return result, nil
}

func (r *InMemoryUserRepo) Get(id string) (domain.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for i := range r.users {
		if r.users[i].ID == id {
			return *r.users[i], nil
		}
	}

	return domain.User{}, fmt.Errorf("[UserRepository] No user with such id: %s", id)
}

func getNewId() string {
	return uuid.New().String()
}

func (r *InMemoryUserRepo) Create(credentials domain.HashCredentials) (domain.ResponseUser, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	lowercaseUsername := strings.ToLower(credentials.Username)
	_, exists := r.nameToUsersMap[lowercaseUsername]
	if exists {
		return domain.ResponseUser{}, ErrUserAlreadyExists
	}

	user := &domain.User{
		ID:       getNewId(),
		Username: credentials.Username,
		PassHash: credentials.PassHash,
	}

	r.users = append(r.users, user)
	r.nameToUsersMap[lowercaseUsername] = user

	return domain.ResponseUser{ID: user.ID, Username: user.Username}, nil
}

func (r *InMemoryUserRepo) GetByUsername(username string) (domain.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	user, ok := r.nameToUsersMap[strings.ToLower(username)]
	if !ok {
		return domain.User{}, ErrUserNotFound
	}

	return *user, nil
}
