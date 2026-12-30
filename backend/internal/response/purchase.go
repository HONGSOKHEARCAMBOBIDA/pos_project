package response

import "scaffold/internal/response/base"

type PurchaseList struct {
	ID           int     `json:"id"`
	SupplierID   uint    `json:"supplier_id"`
	SupplierName string  `json:"supplier_name"`
	PurchaseDate string  `json:"purchase_date"`
	Total        float64 `json:"total"`
	Status       string  `json:"status"`
	BranchID     int     `json:"branch_id"`
	BranchName   string  `json:"branch_name"`
}

type PurchaseItem struct {
	ID          int     `json:"id"`
	ProductID   int     `json:"product_id"`
	ProductName string  `json:"product_name"`
	CostPrice   float64 `json:"cost_price"`
	base.ProductUnitBase
	base.BaseQty
	base.QtyBase
	base.Factor
}

type PurchaseDetail struct {
	PurchaseList
	Items []PurchaseItem `json:"items" gorm:"-"`
}

type StockMovement struct {
	ID                  int     `json:"id"`
	ProductID           int     `json:"product_id"`
	ProductName         string  `json:"product_name"`
	ProductBaseUnitName string  `json:"product_base_unit_name"`
	Type                string  `json:"type"`
	ReferenceType       *string `json:"reference_type"`
	ReferenceID         *int    `json:"reference_id"`
	CreatedAt           string  `json:"created_at"`
	base.ProductUnitBase
	base.QtyBase
	base.BaseQty
	base.Factor
}
