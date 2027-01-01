package models

import (
	"scaffold/internal/models/base"
)

type Method string

const (
	MethodCASE Method = "cash"
	MethodBANK Method = "bank"
	MethodCARD Method = "card"
)

type Payment struct {
	base.ModelBaseID
	SaleID       uint     `json:"sale_id" gorm:"not null;index"`
	Method       Method   `json:"method" gorm:"type:enum('cash','bank','card');not null"`
	Amount       float64  `json:"amount" gorm:"type:decimal(12,2);not null"`
	Currency     Currency `json:"currency" gorm:"type:enum('USD','KHR');not null;default:USD"`
	ExchangeRate float64  `json:"exchange_rate" gorm:"type:decimal(12,4);not null;default:1.0000"`
	BaseAmount   float64  `json:"base_amount" gorm:"type:decimal(12,2);not null;default:0"` // in sale currency
	PaidAt       string   `json:"paid_at" gorm:"not null;default:CURRENT_TIMESTAMP"`
}
