package models

import (
	"scaffold/internal/models/base"
	"time"
)

type Expense struct {
	base.ModelBaseID
	Title        string    `json:"title" gorm:"type:varchar(150);not null"`
	Amount       float64   `json:"amount" gorm:"type:decimal(12,2);not null"`
	Currency     string    `json:"currency" gorm:"type:enum('USD','KHR');not null;default:USD"`
	ExchangeRate float64   `json:"exchange_rate" gorm:"type:decimal(12,4);not null;default:1.0000"`
	ExpenseDate  time.Time `json:"expense_date" gorm:"type:date;not null"`
}
