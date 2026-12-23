package models

import "scaffold/internal/models/base"

type Setting struct {
	base.ModelBaseID
	Key   string  `gorm:"column:key;type:varchar(100);not null;unique" json:"key"`
	Value *string `gorm:"column:value;type:text" json:"value"`
	Group string  `gorm:"column:group;type:varchar(100);not null" json:"group"`
	base.ModelBaseBranchID
}

type StockMode string

const (
	StockDisabled StockMode = "DISABLED"
	StockTracking StockMode = "TRACKING"
)
