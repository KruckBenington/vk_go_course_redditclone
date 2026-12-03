package user

import (
	"fmt"
	"redditclone/internal/domain"
	"strconv"
	"strings"
	"sync"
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
	lastUserId     int
}

func NewInMemoryUserRepo() *InMemoryUserRepo {
	users := []*domain.User{
		{ID: "1", Username: "admin", Admin: true, PassHash: "123456"},
		{ID: "2", Username: "alex", Admin: false, PassHash: "123456"},
		{ID: "3", Username: "maria", Admin: false, PassHash: "123456"},
		{ID: "4", Username: "dmitry", Admin: true, PassHash: "123456"},
		{ID: "5", Username: "elena", Admin: false, PassHash: "123456"},
		{ID: "6", Username: "ivan_dev", Admin: false, PassHash: "123456"},
		{ID: "7", Username: "kate", Admin: false, PassHash: "123456"},
		{ID: "8", Username: "moderator_max", Admin: true, PassHash: "123456"},
		{ID: "9", Username: "sergey", Admin: false, PassHash: "123456"},
		{ID: "10", Username: "olga", Admin: false, PassHash: "123456"},
	}

	usernameToUsersMap := make(map[string]*domain.User)

	for _, u := range users {
		usernameToUsersMap[strings.ToLower(u.Username)] = u
	}

	return &InMemoryUserRepo{
		users:          users,
		nameToUsersMap: usernameToUsersMap,
		lastUserId:     11,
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

func (r *InMemoryUserRepo) getLastUserId() string {
	id := r.lastUserId
	r.lastUserId++
	return strconv.Itoa(id)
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
		ID:       r.getLastUserId(),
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
