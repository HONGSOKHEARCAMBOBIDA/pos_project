package base

type ProductUnitBase struct {
	ProductUnitID   int    `json:"product_unit_id"`
	ProductUnitName string `json:"product_unit_name"`
}

type QtyBase struct {
	Qty float64 `gorm:"column:qty;type:decimal(12,2);not null" json:"qty"`
}

type Factor struct {
	Factor float64 `json:"factor" gorm:"type:decimal(12,3);not null"`
}

type BaseQty struct {
	BaseQty float64 `json:"base_qty" gorm:"type:decimal(12,3);not null"`
}
