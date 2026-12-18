package utils

import (
	"scaffold/internal/models"
	"scaffold/internal/request"
)

func BuildPaginationMeta(pf request.Pagination, totalCount int64) *models.PaginationMetadata {
	totalPages := 0
	if pf.PageSize > 0 {
		totalPages = int((totalCount + int64(pf.PageSize) - 1) / int64(pf.PageSize))
	}
	return &models.PaginationMetadata{
		Page:        pf.Page,
		CurrentPage: pf.Page,
		PageSize:    pf.PageSize,
		TotalCount:  totalCount,
		TotalPages:  totalPages,
		HasNext:     pf.Page < totalPages,
		HasPrev:     pf.Page > 1,
	}
}
