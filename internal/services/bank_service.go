package services

import (
	"virtual-bank/internal/models"
	"errors"
	"math"
)

func Deposit(account *models.BankAccount, amount int64)  error{
//GUARD CLAUSES
	if (account == nil){
	return errors.New("No account defined")
	}

	if (account.Status != "Active"){

		return errors.New("Account is not active")

	}

	 if(amount<=0){
		return errors.New("Invalid deposit amount. Must be greater than 0")
	 }

	if (math.MaxInt64-amount)<(*account).Balance{
		return errors.New("Deposit amount is too large. Balance will exceed maximum limit")
	}
//FUNCTION LOGIC
	(*account).Balance+=amount
		
	return nil
	}

func Withdraw(account *models.BankAccount, amount int64) error{

//GUARD CLAUSES
	if (account == nil){
		return errors.New("No account defined")
	}

	if (account.Status != "Active") {return errors.New("Account status is invalid. Must be Active to withdraw funds")}

	if (amount<=0){return errors.New("Invalid withdrawal amount. Must be greater than 0")}

	if (amount>(*account).Balance){return errors.New("Insufficient funds for withdrawal")}

//FUNCTION LOGIC
	(*account).Balance-=amount

	return nil
}


