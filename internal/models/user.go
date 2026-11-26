package models
import "fmt"
type User struct {
	ID            int64
	FirstName     string
	LastName      string
	Email         string
	PasswordHash  string
	BankAccountID string
	//
}

func CreateUser(user *User)  {
	fmt.Println("Enter User firstname: ")
	fmt.Scanln(&(*user).FirstName)
	fmt.Println("Enter User lastname: ")
	fmt.Scanln(&(*user).LastName)
	fmt.Println("Enter User email: ")
	fmt.Scanln(&(*user).Email)
	fmt.Println("Enter User bankID: ")
	fmt.Scanln(&(*user).BankAccountID)

	fmt.Println("Enter User Password: ")
	fmt.Scanln(&(*user).PasswordHash)

	
}