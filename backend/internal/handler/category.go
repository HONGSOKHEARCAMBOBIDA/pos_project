package handler

import (
	"net/http"
	"scaffold/internal/request"
	"scaffold/internal/service"
	"scaffold/internal/utils"

	"github.com/gin-gonic/gin"
)

type CategoryHandler struct {
	svc service.CategoryService
}

func NewCategoryHandler(svc service.CategoryService) *CategoryHandler {
	return &CategoryHandler{svc: svc}
}

func (h *CategoryHandler) AddCategory(c *gin.Context) {
	var req request.CategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ResponseError(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.svc.AddCategory(c, req); err != nil {
		utils.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.ResponseSuccess(c, http.StatusOK, "Created")
}

func (h *CategoryHandler) UpdateCategory(c *gin.Context) {
	id, ok := utils.GetParamID(c)
	if !ok {
		return
	}
	var req request.CategoryRequestUpdate
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ResponseError(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.svc.UpdateCategory(c, id, req); err != nil {
		utils.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.ResponseSuccess(c, http.StatusOK, "Updated")
}

func (h *CategoryHandler) GetCategory(c *gin.Context) {
	roleLevel, ok := utils.GetRoleLevel(c)
	if !ok {
		return
	}
	branchID, ok := utils.GetBranchID(c)
	if !ok {
		return
	}
	page, pageSize := utils.GetPagination(c)
	filter := map[string]string{
		"name":      c.Query("name"),
		"branch_id": c.Query("branch_id"),
	}
	data, meta, err := h.svc.GetCategory(c.Request.Context(), request.Pagination{
		Page:     page,
		PageSize: pageSize,
	}, filter, roleLevel, branchID)
	if err != nil {

		utils.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.ResponsePagination(c, 200, data, meta)
}
