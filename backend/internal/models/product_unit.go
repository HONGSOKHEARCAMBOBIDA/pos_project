package models

import "scaffold/internal/models/base"

type ProductUnit struct {
	base.ModelBaseID
	ProductID int     `json:"product_id" gorm:"column:product_id"`
	UnitID    int     `json:"unit_id" gorm:"column:unit_id"`
	Factor    float64 `json:"factor" gorm:"column:factor"`
}
