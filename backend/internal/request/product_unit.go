package request

type ProductUnitItemInput struct {
	UnitID int     `json:"unit_id" gorm:"column:unit_id"`
	Factor float64 `json:"factor" gorm:"column:factor"`
}

type ProductUnitRequestCreate struct {
	ProductID int                    `json:"product_id" gorm:"column:product_id"`
	Items     []ProductUnitItemInput `json:"items"`
}

type ProductUnitRequestUpdate struct {
	UnitID *int     `json:"unit_id" gorm:"column:unit_id"`
	Factor *float64 `json:"factor" gorm:"column:factor"`
}
