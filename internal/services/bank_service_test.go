package services
import (
	"virtual-bank/internal/models"
	"testing"
	"math"
)

func TestDeposit_Errors(t *testing.T){
	tests :=[]struct{

		name string
		account *models.BankAccount
		amount int64

	}{
	{	name : "nil_account",
		account:nil,
		amount: 500,
	},
	{
		name: "Frozen_account",
		account:&models.BankAccount{Status:"Frozen", Balance:1000},
		amount:500,
	},
	{
		name:"Amount_overflow",
		account: &models.BankAccount{Status:"Active", Balance:math.MaxInt64},
		amount: 1000,
	},
	{
		name: "Negative_amount",	
		account: &models.BankAccount{Status:"Active", Balance:1000},
		amount:-500,
	},
}
for _, test_case:= range tests{
	t.Run(test_case.name, func(t *testing.T){
		err := Deposit(test_case.account, test_case.amount)
		if err == nil{
			t.Fatalf("Expected an error for test case %v, but got none", test_case.name)
		}
	})
}
}

func TestWithdraw_Errors(t *testing.T){
	tests :=[]struct{

		name string
		account *models.BankAccount
		amount int64

	}{
	{	name : "nil_account",
		account:nil,
		amount: 500,
	},
	{
		name: "Frozen_account",
		account:&models.BankAccount{Status:"Frozen", Balance:1000},
		amount:500,
	},
	{
		name:"Inasufficient_funds",
		account: &models.BankAccount{Status:"Active", Balance:500},
		amount: 1000,
	},
	{
		name: "Negative_amount",	
		account: &models.BankAccount{Status:"Active", Balance:1000},
		amount:-500,
	},
}
for _, test_case:= range tests{
	t.Run(test_case.name, func(t *testing.T){
		err := Withdraw(test_case.account, test_case.amount)
		if err == nil{
			t.Fatalf("Expected an error for test case %v, but got none", test_case.name)
		}
	})
}
}