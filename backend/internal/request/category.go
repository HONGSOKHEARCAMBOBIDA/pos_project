package request

import "scaffold/internal/models/base"

type CategoryRequest struct {
	base.ModelBaseName
	base.ModelBaseBranchID
}

type CategoryRequestUpdate struct {
	*base.ModelBaseName
	*base.ModelBaseBranchID
}
