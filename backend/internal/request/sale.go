package request

import "scaffold/internal/models"

type SaleItemCreate struct {
	ProductID int              `json:"product_id" binding:"required"`
	Qty       float64          `json:"qty" binding:"required,gt=0"`
	Discount  float64          `json:"discount" binding:"gte=0"`
	UnitID    int              `json:"unit_id"`
	PriceType models.PriceType `json:"price_type" gorm:"type:enum('SALE','WHOLESALE');not null;default:SALE"`
}

type PaymentCreate struct {
	Method     models.Method   `json:"method" binding:"required,oneof=cash bank card"`
	Amount     float64         `json:"amount" binding:"required,gt=0"`
	Currency   models.Currency `gorm:"column:currency;type:enum('USD','KHR');not null;default:USD" json:"currency"`
	BaseAmount float64         `json:"base_amount" gorm:"type:decimal(12,2);not null;default:0"`
}

type SaleRequestCreate struct {
	CustomerID *int             `json:"customer_id"`
	Discount   float64          `json:"discount" binding:"gte=0"`
	Items      []SaleItemCreate `json:"items" binding:"required,min=1,dive"`
	Payments   []PaymentCreate  `json:"payments" binding:"dive"`
}

type SalePaymentCreate struct {
	Method     models.Method   `json:"method" binding:"required,oneof=cash bank card"`
	Amount     float64         `json:"amount" binding:"required,gt=0"`
	Currency   models.Currency `gorm:"column:currency;type:enum('USD','KHR');not null;default:USD" json:"currency"`
	BaseAmount float64         `json:"base_amount" gorm:"type:decimal(12,2);not null;default:0"`
}

type SaleItemsAdd struct {
	Items []SaleItemCreate `json:"items" binding:"required,min=1,dive"`
}
