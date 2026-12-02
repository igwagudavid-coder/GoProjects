package repository

import (
	"errors"
	"sync"
	"virtual-bank/internal/models"
)

type MemoryRepository struct {
	mu                sync.RWMutex
	users             map[int64]models.User
	accounts          map[int64]models.BankAccount
	transactions      []models.Transaction
	usedReferences    map[string]bool
	nextUserID        int64
	nextAccountID     int64
	nextTransactionID int64
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		users:          make(map[int64]models.User),
		accounts:       make(map[int64]models.BankAccount),
		usedReferences: make(map[string]bool),
	}
}

func (r *MemoryRepository) CreateUser(user models.User) (*models.User, error) {

	r.mu.Lock()
	defer r.mu.Unlock()

	//GUARD CLAUSES
	if user.Email == "" {
		return &models.User{}, nil
	}

	for _, existing := range r.users {
		if existing.Email == user.Email {
			return &models.User{}, errors.New("Email already exists")
		}
	}
	r.nextUserID++
	user.ID = r.nextUserID
	r.users[user.ID] = user
	return &user, nil
}

func (r *MemoryRepository) GetUserByID(id int64) (*models.User, error) {

	r.mu.RLock()
	defer r.mu.RUnlock()

	user, exists := r.users[id]

	if !exists {
		return &models.User{}, errors.New("User not found")
	}

	return &user, nil

}
