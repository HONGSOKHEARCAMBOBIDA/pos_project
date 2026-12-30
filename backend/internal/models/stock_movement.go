package models

import "scaffold/internal/models/base"

type TypeStockMovement string

const (
	TypeStockMovementIN     TypeStockMovement = "in"
	TypeStockMovementOUT    TypeStockMovement = "out"
	TypeStockMovementADJUST TypeStockMovement = "adjust"
)

type StockMovement struct {
	base.ModelBaseID
	ProductID     int               `gorm:"column:product_id;not null;index:idx_stock_product" json:"product_id"`
	ProductUnitID int               `json:"product_unit_id"`
	Type          TypeStockMovement `gorm:"column:type;type:enum('in','out','adjust');not null" json:"type"`
	ReferenceType *string           `gorm:"column:reference_type;type:varchar(30)" json:"reference_type"`
	Qty           float64           `gorm:"column:qty;type:decimal(12,2);not null" json:"qty"`
	Factor        float64           `json:"factor" gorm:"type:decimal(12,3);not null"`
	BaseQty       float64           `json:"base_qty" gorm:"type:decimal(12,3);not null"`
	ReferenceID   *int              `gorm:"column:reference_id" json:"reference_id"`
	//	UnitCost      float64           `json:"unit_cost" gorm:"type:decimal(12,4);not null"` // per base unit
	base.ModelBaseBranchID
}
