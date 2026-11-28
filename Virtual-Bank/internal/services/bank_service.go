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

func Transfer(fromAccount *models.BankAccount, toAccount *models.BankAccount, amount int64, reference string) ([]models.Transaction, error) {

	//GUARD CLAUSES

	if fromAccount == nil {
		return nil, errors.New("sending account undefined")
	}

	if toAccount == nil {
		return nil, errors.New("receiving account undefined")
	}

	if fromAccount == toAccount || (fromAccount.ID != 0 && fromAccount.ID == toAccount.ID) {
		return nil, errors.New("self transfer prohibited")
	}

	if fromAccount.Status != "Active" {
		return nil, errors.New("sending account inactive")
	}

	if toAccount.Status != "Active" {
		return nil, errors.New("sending account inactive")
	}

	if reference == "" {
		return nil, errors.New("invalid transaction reference")
	}

	if amount <= 0 {
		return nil, errors.New("Invalid transaction amount. Must be greater than 0")
	}

	if amount > fromAccount.Balance {
		return nil, errors.New("insufficient funds to complete this traansaction")
	}

	if math.MaxInt64-toAccount.Balance < amount {
		return nil, errors.New("Receiving account amount overflow")
	}

	//FUNCTION LOGIC

	fromAccount.Balance -= amount
	toAccount.Balance += amount
	now := time.Now().UTC()
	return []models.Transaction{
		{
			AccountID: fromAccount.ID,
			Type:      "TransferOut",
			Amount:    amount,
			Reference: reference,
			CreatedAt: now,
		},
		{
			AccountID: toAccount.ID,
			Type:      "TransferIn",
			Amount:    amount,
			Reference: reference,
			CreatedAt: now,
		},
	}, nil
}
