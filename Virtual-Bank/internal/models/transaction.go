package models

import "time"

type Transaction struct {
	ID        int64
	AccountID int64
	Type      string
	Amount    int64
	Reference string
	CreatedAt time.Time
}
