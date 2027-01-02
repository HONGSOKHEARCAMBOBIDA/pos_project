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
	ChangeAmount float64 `gorm:"column:change_amount;type:decimal(12,2);not null;default:0.00" json:"change_amount"`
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
	ID       int           `json:"id"`
	Method   models.Method `json:"method"`
	Amount   float64       `json:"amount"`
	PaidAt   string        `json:"paid_at"`
	Currency models.Currency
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

type SaleDailyReport struct {
	SaleDate     string          `gorm:"column:sale_date" json:"sale_date"`
	BranchID     int             `gorm:"column:branch_id" json:"branch_id"`
	BranchName   string          `gorm:"column:branch_name" json:"branch_name"`
	Currency     models.Currency `gorm:"column:currency" json:"currency"`
	TotalInvoice int64           `gorm:"column:total_invoice" json:"total_invoice"`
	Subtotal     float64         `gorm:"column:subtotal" json:"subtotal"`
	Discount     float64         `gorm:"column:discount" json:"discount"`
	Tax          float64         `gorm:"column:tax" json:"tax"`
	Total        float64         `gorm:"column:total" json:"total"`
	PaidAmount   float64         `gorm:"column:paid_amount" json:"paid_amount"`
	ChangeAmount float64         `gorm:"column:change_amount" json:"change_amount"`
	DueAmount    float64         `gorm:"column:due_amount" json:"due_amount"`
	GrossProfit  float64         `json:"gross_profit"`
}

type TopSellingProduct struct {
	ProductID   int     `json:"product_id"`
	ProductName string  `json:"product_name"`
	TotalQty    float64 `json:"total_qty"`
	base.ModelBaseBranchName
	responsebase.ProductUnitBase
}

type TopRevenueProduct struct {
	ProductID   int     `json:"product_id"`
	ProductName string  `json:"product_name"`
	Revenue     float64 `json:"revenue_usd"`
	base.ModelBaseBranchName
}

type TopProfitProduct struct {
	ProductID   int     `json:"product_id"`
	ProductName string  `json:"product_name"`
	Profit      float64 `json:"profit_usd"`
	base.ModelBaseBranchName
}

type TopSellingCategory struct {
	CategoryID   int     `json:"category_id"`
	CategoryName string  `json:"category_name"`
	TotalQty     float64 `json:"total_qty"`
	base.ModelBaseBranchName
	responsebase.ProductUnitBase
}
