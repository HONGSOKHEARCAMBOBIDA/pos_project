package models

import "scaffold/internal/models/base"

type PriceType string

const (
	PriceTypeCOST      PriceType = "COST"
	PriceTypeSALE      PriceType = "SALE"
	PriceTypeWHOLESALE PriceType = "WHOLESALE"
)

type ProductUnitPrice struct {
	base.ModelBaseID
	ProductUnitID int       `json:"product_unit_id" gorm:"column:product_unit_id"`
	PriceType     PriceType `json:"price_type" gorm:"column:price_type"`
	Price         float64   `json:"price" gorm:"column:price"`
}
