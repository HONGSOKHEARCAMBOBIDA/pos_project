package request

import "scaffold/internal/models/base"

type SettingRequestCreate struct {
	Key   string  `gorm:"column:key;type:varchar(100);not null;unique" json:"key"`
	Value *string `gorm:"column:value;type:text" json:"value"`
	Group string  `gorm:"column:group;type:varchar(100);not null" json:"group"`
	base.ModelBaseBranchID
}

type SettingRequestUpdate struct {
	Key   *string `gorm:"column:key;type:varchar(100);not null;unique" json:"key"`
	Value *string `gorm:"column:value;type:text" json:"value"`
	Group *string `gorm:"column:group;type:varchar(100);not null" json:"group"`
	*base.ModelBaseBranchID
}
