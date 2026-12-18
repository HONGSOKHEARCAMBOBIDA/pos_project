package models

import "scaffold/internal/models/base"

type User struct {
	base.ModelBaseID
	base.ModelBaseName
	UserName     string `json:"username" gorm:"column:username"`
	PasswordHash string `json:"password_hash" gorm:"column:password_hash"`
	RoleID       int    `json:"role_id" gorm:"column:role_id"`
	base.ModelBaseActive
	base.ModelBaseBranchID
	Role Role
}

const (
	LevelCashier = 1
	LevelManager = 2
	LevelAdmin   = 3
)
