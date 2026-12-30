package models

import "scaffold/internal/models/base"

type PurchaseItem struct {
	base.ModelBaseID
	PurchaseID    uint    `json:"purchase_id" gorm:"not null;index"`
	ProductID     uint    `json:"product_id" gorm:"not null;index"`
	ProductUnitID int     `json:"product_unit_id"`
	Qty           float64 `json:"qty" gorm:"type:decimal(12,2);not null"`
	Factor        float64 `json:"factor" gorm:"type:decimal(12,3);not null"`
	BaseQty       float64 `json:"base_qty" gorm:"type:decimal(12,3);not null"`
	CostPrice     float64 `json:"cost_price" gorm:"type:decimal(12,2);not null"`
	Subtotal      float64 `json:"subtotal" gorm:"type:decimal(12,2);not null"`
}
