package request

import "scaffold/internal/models/base"

type Branch struct {
	base.ModelBaseName
}

type BranchRequestUpdate struct {
	*base.ModelBaseName
	*base.ModelBaseActive
}
