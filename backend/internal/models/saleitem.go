package models

import "scaffold/internal/models/base"

type SaleItem struct {
	base.ModelBaseID
	SaleID        int       `gorm:"column:sale_id;not null;index:idx_sale_items_sale" json:"sale_id"`
	ProductID     int       `gorm:"column:product_id;not null;index" json:"product_id"`
	ProductUnitID int       `json:"product_unit_id" gorm:"not null"`
	PriceType     PriceType `json:"price_type" gorm:"type:enum('SALE','WHOLESALE');not null;default:SALE"`
	Qty           float64   `gorm:"column:qty;type:decimal(12,2);not null" json:"qty"`
	Factor        float64   `json:"factor" gorm:"type:decimal(12,3);not null"`
	BaseQty       float64   `json:"base_qty" gorm:"type:decimal(12,3);not null"`
	UnitPrice     float64   `gorm:"column:unit_price;type:decimal(12,2);not null" json:"unit_price"`
	UnitCost      float64   `gorm:"column:unit_cost;type:decimal(12,2);not null" json:"unit_cost"`
	Discount      float64   `gorm:"column:discount;type:decimal(12,2);not null;default:0.00" json:"discount"`
	LineTotal     float64   `gorm:"column:line_total;type:decimal(12,2);not null" json:"line_total"`
}

func (SaleItem) TableName() string {
	return "sale_items"
}
