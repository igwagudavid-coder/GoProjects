package services
import (
	"virtual-bank/internal/models"
	"testing"
	//"math"
)
func TestDeposit_Success(t *testing.T){

	acc:= &models.BankAccount{Status:"Active", Balance:1000}
	err := Deposit(acc, 500)
	if err != nil{
		t.Fatalf("Expected no error, got %v", err)
	}

	if (*acc).Balance!= 1500{
		t.Errorf("Expected balance 1500, got %v", (*acc).Balance)
	}

}

func TestDeposit_ZeroAmmount(t *testing.T){

	acc := &models.BankAccount{Status:"Active", Balance: 1000}
	err:= Deposit(acc,0)
	if err == nil{
		t.Fatalf("expected an error but somehoe got none")
	}

	if (*acc).Balance!=1000{
		t.Errorf("Expected balance to return 1000, got %v",(*acc).Balance )
	}
}