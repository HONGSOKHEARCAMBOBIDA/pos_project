package request

import "scaffold/internal/models/base"

type ExchangeRateRequestCreate struct {
	base.ModelBaseBranchID
	UsdToKhr float64 `json:"usd_to_khr" gorm:"column:usd_to_khr"`
}
