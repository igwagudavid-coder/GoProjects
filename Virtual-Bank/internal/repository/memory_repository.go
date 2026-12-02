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
	(*r).nextUserID++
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

func (r *MemoryRepository) CreateAccount(account models.BankAccount) (*models.BankAccount, error) {

	r.mu.Lock()
	defer r.mu.Unlock()

	//GUARD CLAUSES
	_, exists := r.accounts[account.UserID]

	if !exists {
		return &models.BankAccount{}, errors.New("User does not exist")
	}
	if account.AccountNumber == "" {
		return &models.BankAccount{}, errors.New("Account number cannot be empty")
	}

	for _, existing := range r.accounts {
		if existing.AccountNumber == account.AccountNumber {
			return &models.BankAccount{}, errors.New("Account number already exists")
		}
	}
	(*r).nextAccountID++
	account.ID = r.nextAccountID
	r.accounts[account.UserID] = account
	return &account, nil

}

func (r *MemoryRepository) GetAccountByNumber(accountNumber string) (models.BankAccount, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, account := range r.accounts {
		if account.AccountNumber == accountNumber {
			return account, nil
		}
	}

	return models.BankAccount{}, errors.New("account not found")
}

func (r *MemoryRepository) UpdateAccount(account models.BankAccount) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.accounts[account.ID]; !exists {
		return errors.New("account not found")
	}

	r.accounts[account.ID] = account
	return nil
}
