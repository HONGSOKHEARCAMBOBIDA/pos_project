package request

import "scaffold/internal/models/base"

type SupplierRequestCreate struct {
	Name    string  `gorm:"column:name;type:varchar(100);not null" json:"name"`
	Phone   *string `gorm:"column:phone;type:varchar(30)" json:"phone"`
	Address *string `gorm:"column:address;type:varchar(255)" json:"address"`
	base.ModelBaseBranchID
}

type SupplierRequestUpdate struct {
	*base.ModelBaseName
	Phone   *string `gorm:"column:phone;type:varchar(30)" json:"phone"`
	Address *string `gorm:"column:address;type:varchar(255)" json:"address"`
	*base.ModelBaseBranchID
}
