package models
import "fmt"
type BankAccount struct {
	ID            int64
	AccountNumber string
	UserID        int64
	AccountType   string
	Balance       int64 // this is in units of kobo, it will be divided by 100 to find out how much in naira. All transactions will be converted to kobo first.
	Status        string
}

func CreateAccount(account *BankAccount){

	fmt.Println("Enter Account ID: ")
	fmt.Scanln(&account.ID)

	fmt.Println("Enter Account Number: ")
	fmt.Scanln(&account.AccountNumber)

	fmt.Println("Enter User ID: ")
	fmt.Scanln(&account.UserID)

	fmt.Println("Enter Account Type: ")
	fmt.Scanln(&account.AccountType)

	fmt.Println("Enter Balance: ")
	fmt.Scanln(&account.Balance)

	fmt.Println("Enter Account Status: ")
	fmt.Scanln(&account.Status)
	
}