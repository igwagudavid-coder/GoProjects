package main

import (
	"fmt"
	"virtual-bank/internal/models"
)

func main() {

	user1 := models.User{
		ID:           1,
		FirstName:    "Davids",
		LastName:     "Davidson",
		Email:        "dd@gmail.com",
		PasswordHash: "Xc00v4bDDexH"}

	fmt.Println(user1.FirstName)
	var a int = 5
	var aptr *int = &a
	fmt.Println(aptr)
}
