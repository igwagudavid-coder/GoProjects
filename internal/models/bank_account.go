package models

type BankAccount struct {
	ID            int64
	AccountNumber string
	UserID        int64
	AccountType   string
	Balance       int64 // this is in units of kobo, it will be divided by 100 to find out how much in naira. All transactions will be converted to kobo first.
	Status        string
}
