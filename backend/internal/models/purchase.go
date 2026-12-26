package models

import "scaffold/internal/models/base"

type StatusPurchase string

const (
	StatusPurchaseCOMPLETED StatusPurchase = "completed"
	StatusPurchaseVOID      StatusPurchase = "void"
)

type Purchase struct {
	base.ModelBaseID
	SupplierID   uint           `json:"supplier_id" gorm:"not null;index"`
	PurchaseDate string         `json:"purchase_date" gorm:"type:date;not null"`
	Total        float64        `json:"total" gorm:"type:decimal(12,2);not null;default:0.00"`
	Status       StatusPurchase `json:"status" gorm:"type:enum('completed','void');not null;default:completed"`
	base.ModelBaseBranchID
}
