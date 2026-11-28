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
