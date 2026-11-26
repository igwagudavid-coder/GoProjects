package services

import (
	"virtual-bank/internal/models"
	"errors"
	"math"
)

func Deposit(account *models.BankAccount, amount int64)  error{

	if (account == nil){
	return errors.New("No account defined")
	}

	if (account.Status != "Active"){

		return errors.New("Account is not active")

	}
	 if(amount>0){
		if (math.MaxInt64-amount)<(*account).Balance{
			return errors.New("Deposit amount is too large. Balance will exceed maximum limit")
		}
		(*account).Balance+=amount
		
		return nil
	}else{
		return errors.New("Invalid deposit amount. Must be greater than 0")
	}


}