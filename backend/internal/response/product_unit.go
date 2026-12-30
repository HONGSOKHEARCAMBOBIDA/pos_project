package response

import "scaffold/internal/models/base"

type ProductUnitResponse struct {
	base.ModelBaseID
	ProductID    int      `json:"product_id"`
	UnitID       int      `json:"unit_id"`
	UnitName     string   `json:"unit_name"`
	Factor       float64  `json:"factor"`
	BaseUnitID   int      `json:"base_unit_id"`
	BaseUnitName string   `json:"base_unit_name"`
	CostPrice    *float64 `json:"cost_price"`
}

type ProductUnit struct {
	ID        uint               `json:"id"`
	ProductID uint               `json:"-"`
	UnitID    uint               `json:"unit_id"`
	UnitName  string             `json:"unit_name"`
	Factor    float64            `json:"factor"`
	Prices    map[string]float64 `json:"prices" gorm:"-"`
}
