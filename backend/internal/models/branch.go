package models

import "scaffold/internal/models/base"

type Branch struct {
	base.ModelBaseID
	base.ModelBaseName
	base.ModelBaseActive
}
