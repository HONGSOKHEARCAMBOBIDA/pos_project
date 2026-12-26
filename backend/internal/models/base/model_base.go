package base

type ModelBaseID struct {
	ID int `json:"id" gorm:"column:id"`
}

type ModelBaseName struct {
	Name string `json:"name" gorm:"column:name"`
}

type ModelBaseActive struct {
	Isactive bool `json:"is_active" gorm:"column:is_active"`
}

type ModelBaseBranchID struct {
	BranchID int `json:"branch_id" form:"branch_id" gorm:"column:branch_id"`
}

type ModelBaseBranchName struct {
	BranchName string `json:"branch_name" gorm:"column:branch_name"`
}
