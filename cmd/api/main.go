package main

import (
	"fmt"
	"virtual-bank/internal/models"
)

func main() {

	u := models.User{}
	user := CreateUser(&u)
	fmt.Println(user.FirstName)
}
func CreateUser(user *models.User) models.User {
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

	return *user
}
