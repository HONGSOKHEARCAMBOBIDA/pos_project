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
	ProductID    int               `gorm:"column:product_id;not null;index:idx_stock_product" json:"product_id"`
	Type         TypeStockMovement `gorm:"column:type;type:enum('in','out','adjust');not null" json:"type"`
	QtyrenceType *string           `gorm:"column:reference_type;type:varchar(30)" json:"reference_type"`
	Refer        float64           `gorm:"column:qty;type:decimal(12,2);not null" json:"qty"`
	RefeenceID   *int              `gorm:"column:reference_id" json:"reference_id"`
}
