package request

import (
	"scaffold/internal/models/base"
)

type CustomerRequestCreate struct {
	base.ModelBaseName
	Phone   *string `json:"phone" gorm:"type:varchar(30)"`
	Address *string `json:"address" gorm:"type:varchar(255)"`
	base.ModelBaseBranchID
}

type CustomerRequestUpdate struct {
	*base.ModelBaseName
	Phone   *string `json:"phone" gorm:"type:varchar(30)"`
	Address *string `json:"address" gorm:"type:varchar(255)"`
	*base.ModelBaseBranchID
}
