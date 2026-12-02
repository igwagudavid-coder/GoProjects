package repository

import (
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

func CreateUser(user models.User) (*models.User, error) {
	return &models.User{}, nil
}
