package repo

import (
	"fmt"
	"sync"

	"github.com/vakshit/lld/cab-booking/domain"
)

type IUserRepo interface {
	CreateUser(user *domain.User) error
	GetUserById(userId string) (domain.User, error)
}

type UserRepo struct {
	lock *sync.RWMutex
	db   map[string]domain.User // map of userId to User
}

func NewUserRepo() IUserRepo {
	return &UserRepo{&sync.RWMutex{}, make(map[string]domain.User, 0)}
}

func (repo *UserRepo) CreateUser(user *domain.User) error {
	repo.lock.Lock()
	defer repo.lock.Unlock()
	_, ok := repo.db[user.Id()]
	if ok {
		return fmt.Errorf("User with id: %s already exists\n", user.Id())
	}
	repo.db[user.Id()] = *user
	return nil
}

func (repo *UserRepo) GetUserById(userId string) (domain.User, error) {
	repo.lock.RLock()
	defer repo.lock.RUnlock()
	user, ok := repo.db[userId]
	if ok {
		return user, nil
	}
	return domain.User{}, fmt.Errorf("User with id %s not found\n", userId)
}
