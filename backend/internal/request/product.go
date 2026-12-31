package request

import "scaffold/internal/models/base"

type ProductRequestCreate struct {
	Name       string  `json:"name" form:"name" binding:"required"`
	Barcode    *string `json:"barcode" form:"barcode"`
	CategoryID *uint   `json:"category_id" form:"category_id"`
	// CostPrice  float64 `json:"cost_price" form:"cost_price"`
	// SalePrice  float64 `json:"sale_price" form:"sale_price"`
	// StockQty   float64 `json:"stock_qty" form:"stock_qty"`
	// MinStock   float64 `json:"min_stock" form:"min_stock"`
	Image      *string `json:"-" form:"-"`
	BaseUnitID int     `json:"base_unit_id" form:"base_unit_id"`
	base.ModelBaseBranchID
}

type ProductRequestUpdate struct {
	Name       *string  `json:"name" form:"name"`
	Barcode    *string  `json:"barcode" form:"barcode"`
	CategoryID *uint    `json:"category_id" form:"category_id"`
	CostPrice  *float64 `json:"cost_price" form:"cost_price"`
	SalePrice  *float64 `json:"sale_price" form:"sale_price"`
	StockQty   *float64 `json:"stock_qty" form:"stock_qty"`
	MinStock   *float64 `json:"min_stock" form:"min_stock"`
	Image      *string  `json:"-" form:"-"`
	BaseUnitID *int     `json:"base_unit_id" form:"base_unit_id"`
	*base.ModelBaseBranchID
}
