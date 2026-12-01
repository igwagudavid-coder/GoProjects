package services

import (
	"math"
	"testing"
	"virtual-bank/internal/models"
)

func TestDeposit_Errors(t *testing.T) {
	tests := []struct {
		name      string
		account   *models.BankAccount
		amount    int64
		reference string
	}{
		{name: "nil_account",
			account:   nil,
			amount:    500,
			reference: "Test reference",
		},
		{
			name:      "nil_reference",
			account:   &models.BankAccount{Status: "Active", Balance: 1000},
			amount:    500,
			reference: "",
		},
		{
			name:      "Frozen_account",
			account:   &models.BankAccount{Status: "Frozen", Balance: 1000},
			amount:    500,
			reference: "Test reference",
		},
		{
			name:    "Amount_overflow",
			account: &models.BankAccount{Status: "Active", Balance: math.MaxInt64},
			amount:  1000,
		},
		{
			name:    "Negative_amount",
			account: &models.BankAccount{Status: "Active", Balance: 1000},
			amount:  -500,
		},
	}
	for _, test_case := range tests {
		t.Run(test_case.name, func(t *testing.T) {
			_, err := Deposit(test_case.account, test_case.amount, test_case.reference)
			if err == nil {
				t.Fatalf("Expected an error for test case %v, but got none", test_case.name)
			}
		})
	}
}

func TestWithdraw_Errors(t *testing.T) {
	tests := []struct {
		name      string
		account   *models.BankAccount
		amount    int64
		reference string
	}{
		{name: "nil_account",
			account:   nil,
			amount:    500,
			reference: "Test reference",
		},
		{
			name:      "nil_reference",
			account:   &models.BankAccount{Status: "Active", Balance: 1000},
			amount:    500,
			reference: "",
		},
		{
			name:      "Frozen_account",
			account:   &models.BankAccount{Status: "Frozen", Balance: 1000},
			amount:    500,
			reference: "Test reference",
		},
		{
			name:      "Inasufficient_funds",
			account:   &models.BankAccount{Status: "Active", Balance: 500},
			amount:    1000,
			reference: "Test reference",
		},
		{
			name:      "Negative_amount",
			account:   &models.BankAccount{Status: "Active", Balance: 1000},
			amount:    -500,
			reference: "Test reference",
		},
	}
	for _, test_case := range tests {
		t.Run(test_case.name, func(t *testing.T) {
			_, err := Withdraw(test_case.account, test_case.amount, test_case.reference)
			if err == nil {
				t.Fatalf("Expected an error for test case %v, but got none", test_case.name)
			}
		})
	}
}

func TestTransfer_Errors(t *testing.T) {

	tests := []struct {
		name        string
		fromAccount *models.BankAccount
		toAccount   *models.BankAccount
		amount      int64
		reference   string
	}{
		{
			name:        "nil_fromAccount",
			fromAccount: nil,
			toAccount:   &models.BankAccount{Status: "Active", Balance: 1000},
			reference:   "Test reference",
			amount:      500,
		},
		{
			name:        "nil_toAccount",
			fromAccount: &models.BankAccount{Status: "Active", Balance: 1000},
			toAccount:   nil,
			reference:   "Test reference",
			amount:      500,
		},
		{
			name:        "FromAccount = ToAccount",
			fromAccount: &models.BankAccount{ID: 1, Status: "Active", Balance: 1000},
			toAccount:   &models.BankAccount{ID: 1, Status: "Active", Balance: 1000},
			reference:   "Test reference",
			amount:      500,
		},
		{
			name:        "FromAccount Frozen",
			fromAccount: &models.BankAccount{Status: "Frozen", Balance: 1000},
			toAccount:   &models.BankAccount{Status: "Active", Balance: 1000},
			reference:   "Test reference",
		},
		{
			name:        "ToAccount Frozen",
			fromAccount: &models.BankAccount{Status: "Active", Balance: 1000},
			toAccount:   &models.BankAccount{Status: "Frozen", Balance: 1000},
			reference:   "Test reference",
		},
		{
			name:        "Nil_reference",
			fromAccount: &models.BankAccount{Status: "Active", Balance: 1000},
			toAccount:   &models.BankAccount{Status: "Active", Balance: 1000},
			reference:   "",
			amount:      500,
		},
		{
			name:        "Negative_amount",
			fromAccount: &models.BankAccount{Status: "Active", Balance: 1000},
			toAccount:   &models.BankAccount{Status: "Active", Balance: 1000},
			reference:   "Test reference",
			amount:      -500,
		},
		{
			name:        "Insufficient_funds",
			fromAccount: &models.BankAccount{Status: "Active", Balance: 500},
			toAccount:   &models.BankAccount{Status: "Active", Balance: 1000},
			reference:   "Test reference",
			amount:      1000,
		},
		{
			name:        "Amount_overflow",
			fromAccount: &models.BankAccount{Status: "Active", Balance: 1000},
			toAccount:   &models.BankAccount{Status: "Active", Balance: math.MaxInt64},
			reference:   "Test reference",
			amount:      1000,
		},
	}
	for _, test_case := range tests {
		t.Run(test_case.name, func(t *testing.T) {
			_, err := Transfer(test_case.fromAccount, test_case.toAccount, test_case.amount, test_case.reference)
			if err == nil {
				t.Fatalf("Expected an error for test case %v, but got none", test_case.name)
			}
		})
	}
}
