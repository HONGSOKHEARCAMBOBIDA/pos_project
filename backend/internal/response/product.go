package response

import "scaffold/internal/models/base"

type Product struct {
	base.ModelBaseID
	base.ModelBaseName
	Barcode        *string `json:"barcode" gorm:"type:varchar(50);uniqueIndex"`
	CategoryID     *uint   `json:"category_id" gorm:"index"`
	CategoryName   string  `json:"cateogry_name" gorm:"column:cateogry_name"`
	CostPrice      float64 `json:"cost_price" gorm:"type:decimal(12,2);not null;default:0.00"`
	SalePrice      float64 `json:"sale_price" gorm:"type:decimal(12,2);not null;default:0.00"`
	StockQty       float64 `json:"stock_qty" gorm:"type:decimal(12,2);not null;default:0.00"`
	MinStock       float64 `json:"min_stock" gorm:"type:decimal(12,2);not null;default:0.00"`
	Image          *string `json:"image" gorm:"column:image"`
	CurrencySymbol string  `json:"currency_symbol" gorm:"column:currency_symbol"`
	BranchName     string  `json:"branch_name" gorm:"column:branch_name"`
	BaseUnitID     int     `json:"base_unit_id" gorm:"column:base_unit_id"`
	BaseUnitName   string  `json:"base_unit_name" gorm:"column:base_unit_name"`
	base.ModelBaseBranchID
	Units []ProductUnit `json:"units" gorm:"-"`
}
