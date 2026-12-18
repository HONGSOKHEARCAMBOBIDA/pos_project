package response

import "scaffold/internal/models/base"

type Category struct {
	base.ModelBaseID
	base.ModelBaseName
	base.ModelBaseBranchID
	BranchName string `json:"branch_name" gorm:"column:branch_name"`
}
