package models

import "scaffold/internal/models/base"

type Role struct {
	base.ModelBaseID
	base.ModelBaseName
	Level int `json:"level" gorm:"column:level"`
}
