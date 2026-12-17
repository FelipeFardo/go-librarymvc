package repositories

import (
	"errors"
	"librarymvc/internal/users/models"
	"sync"
)

type UserRepository struct {
	users  map[int64]*models.User
	mu     sync.RWMutex
	nextId int64
}

func NewUserRepository() models.UserRepository {
	return &UserRepository{
		users:  make(map[int64]*models.User),
		nextId: 1,
	}
}

func (u *UserRepository) CreateUser(user *models.User) error {
	u.mu.Lock()
	defer u.mu.Unlock()

	user.ID = u.nextId
	u.nextId++
	u.users[user.ID] = user
	return nil
}

func (u *UserRepository) DeleteUser(id int64) error {
	u.mu.Lock()
	defer u.mu.Unlock()

	_, exists := u.users[id]
	if !exists {
		return errors.New("User not found")
	}

	delete(u.users, id)
	return nil
}

func (u *UserRepository) GetAllUsers() ([]*models.User, error) {
	u.mu.Lock()
	defer u.mu.Unlock()

	users := make([]*models.User, 0, len(u.users))
	for _, user := range u.users {
		users = append(users, user)
	}

	return users, nil
}

func (u *UserRepository) GetUser(id int64) (*models.User, error) {
	u.mu.Lock()
	defer u.mu.Unlock()

	user, exists := u.users[id]
	if !exists {
		return nil, errors.New("User not found")
	}

	return user, nil
}

func (u *UserRepository) UpdateUser(id int64, userUpdate *models.User) error {
	u.mu.Lock()
	defer u.mu.Unlock()

	existingUser, exists := u.users[id]
	if !exists {
		return errors.New("User not found")
	}

	userUpdate.ID = id
	userUpdate.CreatedAt = existingUser.CreatedAt
	u.users[id] = userUpdate

	return nil
}
