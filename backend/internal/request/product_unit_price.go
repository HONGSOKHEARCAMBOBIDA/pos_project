package request

import (
	"scaffold/internal/models"
)

type ProductUnitPriceRequestCreate struct {
	ProductUnitID int              `json:"product_unit_id" gorm:"column:product_unit_id"`
	PriceType     models.PriceType `json:"price_type" gorm:"column:price_type"`
	Price         float64          `json:"price" gorm:"column:price"`
}

type ProductUnitPriceRequestUpdate struct {
	PriceType *models.PriceType `json:"price_type" gorm:"column:price_type"`
	Price     *float64          `json:"price" gorm:"column:price"`
}
