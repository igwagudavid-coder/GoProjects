package services

import (
	"errors"
	"math"
	"time"
	"virtual-bank/internal/models"
)

func Deposit(account *models.BankAccount, amount int64, reference string) (models.Transaction, error) {
	//GUARD CLAUSES
	if account == nil {
		return models.Transaction{}, errors.New("No account defined")
	}

	if reference == "" {
		return models.Transaction{}, errors.New("No transaction reference")
	}

	if account.Status != "Active" {

		return models.Transaction{}, errors.New("Account is not active")

	}

	if amount <= 0 {
		return models.Transaction{}, errors.New("Invalid deposit amount. Must be greater than 0")
	}

	if (math.MaxInt64 - amount) < (*account).Balance {
		return models.Transaction{}, errors.New("Deposit amount is too large. Balance will exceed maximum limit")
	}
	//FUNCTION LOGIC
	(*account).Balance += amount

	return models.Transaction{
		AccountID: (*account).ID,
		Type:      "Deposit",
		Amount:    amount,
		Reference: reference,
		CreatedAt: time.Now().UTC(),
	}, nil
}

func Withdraw(account *models.BankAccount, amount int64, reference string) (models.Transaction, error) {

	//GUARD CLAUSES
	if account == nil {
		return models.Transaction{}, errors.New("No account defined")
	}

	if reference == "" {
		return models.Transaction{}, errors.New("No transaction reference")
	}

	if account.Status != "Active" {
		return models.Transaction{}, errors.New("Account status is invalid. Must be Active to withdraw funds")
	}

	if amount <= 0 {
		return models.Transaction{}, errors.New("Invalid withdrawal amount. Must be greater than 0")
	}

	if amount > (*account).Balance {
		return models.Transaction{}, errors.New("Insufficient funds for withdrawal")
	}

	//FUNCTION LOGIC
	(*account).Balance -= amount

	return models.Transaction{
		AccountID: (*account).ID,
		Type:      "Withdrawal",
		Amount:    amount,
		Reference: reference,
		CreatedAt: time.Now().UTC(),
	}, nil
}
