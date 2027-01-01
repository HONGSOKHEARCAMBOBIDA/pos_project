package response

import "scaffold/internal/models/base"

type ExchangeRate struct {
	base.ModelBaseID
	base.ModelBaseBranchID
	UsdToKhr float64 `json:"usd_to_khr" gorm:"column:usd_to_khr"`
}
