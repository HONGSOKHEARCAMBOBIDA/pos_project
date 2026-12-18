package response

import "scaffold/internal/models/base"

type User struct {
	base.ModelBaseID
	base.ModelBaseName
	UserName string `json:"username" gorm:"column:username"`
	RoleID   int    `json:"role_id" gorm:"column:role_id"`
	RoleName string `json:"role_name" gorm:"column:role_name"`
	base.ModelBaseActive
	BranchName string `json:"branch_name" gorm:"column:branch_name"`
	base.ModelBaseBranchID
}
