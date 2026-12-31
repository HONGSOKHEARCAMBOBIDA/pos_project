package response

import (
	"scaffold/internal/models"
	"scaffold/internal/models/base"
	responsebase "scaffold/internal/response/base"
)

type SaleList struct {
	ID           int               `json:"id"`
	InvoiceNo    string            `json:"invoice_no"`
	SaleDate     string            `json:"sale_date"`
	CustomerName *string           `json:"customer_name"`
	CashierName  string            `json:"cashier_name"`
	Total        float64           `json:"total"`
	PaidAmount   float64           `json:"paid_amount"`
	Currency     models.Currency   `json:"currency"`
	Status       models.StatusSale `json:"status"`
	BranchName   string            `json:"branch_name"`
	base.ModelBaseBranchID
}

type SaleItem struct {
	ID          int    `json:"id"`
	ProductID   int    `json:"product_id"`
	ProductName string `json:"product_name"`
	responsebase.ProductUnitBase
	responsebase.BaseQty
	responsebase.QtyBase
	responsebase.Factor
	PriceType models.PriceType `json:"price_type" gorm:"type:enum('SALE','WHOLESALE');not null;default:SALE"`
	UnitPrice float64          `json:"unit_price"`
	Discount  float64          `json:"discount"`
	LineTotal float64          `json:"line_total"`
}

type SalePayment struct {
	ID     int           `json:"id"`
	Method models.Method `json:"method"`
	Amount float64       `json:"amount"`
	PaidAt string        `json:"paid_at"`
}

type SaleDetail struct {
	SaleList
	Subtotal     float64       `json:"subtotal"`
	Discount     float64       `json:"discount"`
	Tax          float64       `json:"tax"`
	ChangeAmount float64       `json:"change_amount"`
	ExchangeRate float64       `json:"exchange_rate"`
	Items        []SaleItem    `json:"items" gorm:"-"`
	Payments     []SalePayment `json:"payments" gorm:"-"`
}
