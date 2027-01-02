package response

import (
	"scaffold/internal/models"
)

type Payment struct {
	SaleList
	SaleID   uint          `json:"sale_id" gorm:"not null;index"`
	Method   models.Method `json:"method" gorm:"type:enum('cash','bank','card');not null"`
	Amount   float64       `json:"amount" gorm:"type:decimal(12,2);not null"`
	PaidAt   string        `json:"paid_at" gorm:"not null;default:CURRENT_TIMESTAMP"`
	Currency string        `json:"payment_currency" gorm:"column:payment_currency"`
}
