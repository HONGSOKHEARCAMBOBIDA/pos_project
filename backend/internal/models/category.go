package models

import "scaffold/internal/models/base"

type Category struct {
	base.ModelBaseID
	base.ModelBaseName
	base.ModelBaseBranchID
}
