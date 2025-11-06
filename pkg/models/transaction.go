package models

import "time"

type TransactionType string

const (
	Income  TransactionType = "income"
	Expense TransactionType = "expense"
)

type Transaction struct {
	ID              int
	Type            TransactionType
	Amount          float64
	Category        string
	Description     string
	Date            time.Time
	TransactionDate time.Time
}
