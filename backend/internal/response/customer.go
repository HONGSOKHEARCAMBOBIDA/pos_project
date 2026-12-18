package response

import "scaffold/internal/models/base"

type Customer struct {
	base.ModelBaseID
	base.ModelBaseName
	Phone      *string `json:"phone" gorm:"type:varchar(30)"`
	Address    *string `json:"address" gorm:"type:varchar(255)"`
	Points     int     `json:"points" gorm:"not null;default:0"`
	BranchName string  `json:"branch_name" gorm:"column:branch_name"`
	base.ModelBaseBranchID
}
