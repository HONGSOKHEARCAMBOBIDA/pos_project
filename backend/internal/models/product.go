package models

import "scaffold/internal/models/base"

type Product struct {
	base.ModelBaseID
	Name       string  `json:"name"`
	Barcode    *string `json:"barcode" gorm:"type:varchar(50);uniqueIndex"`
	CategoryID *uint   `json:"category_id" gorm:"index"`
	CostPrice  float64 `json:"cost_price" gorm:"type:decimal(12,2);not null;default:0.00"`
	SalePrice  float64 `json:"sale_price" gorm:"type:decimal(12,2);not null;default:0.00"`
	StockQty   float64 `json:"stock_qty" gorm:"type:decimal(12,2);not null;default:0.00"`
	MinStock   float64 `json:"min_stock" gorm:"type:decimal(12,2);not null;default:0.00"`
	Image      *string `json:"image" gorm:"type:varchar(255)"`
	BaseUnitID int     `json:"base_unit_id" gorm:"column:base_unit_id"`
	base.ModelBaseBranchID
}
