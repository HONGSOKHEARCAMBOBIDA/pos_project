package response

import "scaffold/internal/models/base"

type Branch struct {
	base.ModelBaseID
	base.ModelBaseName
	base.ModelBaseActive
	TotalUser int `json:"total_user" gorm:"column:total_user"`
}
