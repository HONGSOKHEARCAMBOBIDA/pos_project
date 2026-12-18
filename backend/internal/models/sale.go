package models

import (
	"scaffold/internal/models/base"
)

type StatusSale string

const (
	StatusSaleCOMPLETED StatusSale = "completed"
	StatusSaleVOID      StatusSale = "void"
	StatusSalePENDING   StatusSale = "pending"
)

type Sale struct {
	base.ModelBaseID
	InvoiceNo    string     `gorm:"column:invoice_no;type:varchar(30);not null;unique" json:"invoice_no"`
	CustomerID   *int       `gorm:"column:customer_id" json:"customer_id"`
	UserID       int        `gorm:"column:user_id;not null;index" json:"user_id"`
	SaleDate     string     `gorm:"column:sale_date;not null;default:CURRENT_TIMESTAMP;index:idx_sales_date" json:"sale_date"`
	Subtotal     float64    `gorm:"column:subtotal;type:decimal(12,2);not null;default:0.00" json:"subtotal"`
	Discount     float64    `gorm:"column:discount;type:decimal(12,2);not null;default:0.00" json:"discount"`
	Tax          float64    `gorm:"column:tax;type:decimal(12,2);not null;default:0.00" json:"tax"`
	Total        float64    `gorm:"column:total;type:decimal(12,2);not null;default:0.00" json:"total"`
	PaidAmount   float64    `gorm:"column:paid_amount;type:decimal(12,2);not null;default:0.00" json:"paid_amount"`
	ChangeAmount float64    `gorm:"column:change_amount;type:decimal(12,2);not null;default:0.00" json:"change_amount"`
	Currency     Currency   `gorm:"column:currency;type:enum('USD','KHR');not null;default:USD" json:"currency"`
	ExchangeRate float64    `gorm:"column:exchange_rate;type:decimal(12,4);not null;default:1.0000" json:"exchange_rate"`
	Status       StatusSale `gorm:"column:status;type:enum('completed','void','pending');not null;default:completed" json:"status"`
	base.ModelBaseBranchID
}
