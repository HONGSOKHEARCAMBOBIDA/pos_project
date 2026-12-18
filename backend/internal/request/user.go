package request

import "scaffold/internal/models/base"

type UserRequestCreate struct {
	base.ModelBaseName
	UserName     string `json:"username" gorm:"column:username"`
	PasswordHash string `json:"password_hash" gorm:"column:password_hash"`
	RoleID       int    `json:"role_id" gorm:"column:role_id"`
	base.ModelBaseBranchID
}

type UserRequestUpdate struct {
	*base.ModelBaseName
	UserName *string `json:"username" gorm:"column:username"`
	RoleID   *int    `json:"role_id" gorm:"column:role_id"`
	*base.ModelBaseActive
	*base.ModelBaseBranchID
}
