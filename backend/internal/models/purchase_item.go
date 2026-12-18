package models

import "scaffold/internal/models/base"

type PurchaseItem struct {
	base.ModelBaseID
	PurchaseID uint    `json:"purchase_id" gorm:"not null;index"`
	ProductID  uint    `json:"product_id" gorm:"not null;index"`
	Qty        float64 `json:"qty" gorm:"type:decimal(12,2);not null"`
	CostPrice  float64 `json:"cost_price" gorm:"type:decimal(12,2);not null"`
}
