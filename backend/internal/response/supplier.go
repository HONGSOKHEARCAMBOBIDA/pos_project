package response

import "scaffold/internal/models/base"

type Supplier struct {
	base.ModelBaseID
	Name    string  `gorm:"column:name;type:varchar(100);not null" json:"name"`
	Phone   *string `gorm:"column:phone;type:varchar(30)" json:"phone"`
	Address *string `gorm:"column:address;type:varchar(255)" json:"address"`
	base.ModelBaseBranchID
	base.ModelBaseBranchName
}
