package handler

import (
	"net/http"
	"scaffold/internal/request"
	"scaffold/internal/service"
	"scaffold/internal/utils"

	"github.com/gin-gonic/gin"
)

type CustomerHandler struct {
	svc service.CustomerService
}

func NewCustomerHandler(svc service.CustomerService) *CustomerHandler {
	return &CustomerHandler{svc: svc}
}

func (h *CustomerHandler) AddCustomer(c *gin.Context) {
	var req request.CustomerRequestCreate
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ResponseError(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.svc.AddCustomer(c, req); err != nil {
		utils.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.ResponseSuccess(c, http.StatusOK, "Created")
}

func (h *CustomerHandler) UpdateCustomer(c *gin.Context) {
	id, ok := utils.GetParamID(c)
	if !ok {
		return
	}
	var req request.CustomerRequestUpdate
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ResponseError(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.svc.UpdateCustomer(c, id, req); err != nil {
		utils.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.ResponseSuccess(c, http.StatusOK, "Updated")
}

func (h *CustomerHandler) GetCustomer(c *gin.Context) {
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

	data, meta, err := h.svc.GetCustomer(c.Request.Context(), request.Pagination{
		Page:     page,
		PageSize: pageSize,
	}, filter, roleLevel, branchID)
	if err != nil {

		utils.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.ResponsePagination(c, 200, data, meta)
}
