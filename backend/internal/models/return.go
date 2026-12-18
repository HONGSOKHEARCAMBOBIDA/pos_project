package models

import (
	"scaffold/internal/models/base"
)

type Return struct {
	base.ModelBaseID
	SaleID       int     `gorm:"column:sale_id;not null" json:"sale_id"`
	ShiftID      int     `gorm:"column:shift_id;not null" json:"shift_id"`
	ProductID    int     `gorm:"column:product_id;not null" json:"product_id"`
	Qty          float64 `gorm:"column:qty;type:decimal(12,2);not null" json:"qty"`
	RefundAmount float64 `gorm:"column:refund_amount;type:decimal(12,2);not null;default:0.00" json:"refund_amount"`
	Reason       *string `gorm:"column:reason;type:varchar(255)" json:"reason"`
}
