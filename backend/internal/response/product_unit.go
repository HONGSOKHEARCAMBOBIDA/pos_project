package response

import "scaffold/internal/models/base"

type ProductUnitResponse struct {
	base.ModelBaseID
	ProductID    int     `json:"product_id"`
	UnitID       int     `json:"unit_id"`
	UnitName     string  `json:"unit_name"`
	Factor       float64 `json:"factor"`
	BaseUnitID   int     `json:"base_unit_id"`
	BaseUnitName string  `json:"base_unit_name"`
}
