package handler

import (
	"net/http"
	"scaffold/internal/request"
	"scaffold/internal/service"
	"scaffold/internal/utils"

	"github.com/gin-gonic/gin"
)

type StockHandler struct {
	svc service.StockService
}

func NewStockHandler(svc service.StockService) *StockHandler {
	return &StockHandler{svc: svc}
}

func (h *StockHandler) GetMovements(c *gin.Context) {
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
		"product_id": c.Query("product_id"),
		"type":       c.Query("type"),
		"branch_id":  c.Query("branch_id"),
	}
	data, meta, err := h.svc.GetMovements(c.Request.Context(),
		request.Pagination{Page: page, PageSize: pageSize}, filter, roleLevel, branchID)
	if err != nil {
		stockError(c, err)
		return
	}
	utils.ResponsePagination(c, http.StatusOK, data, meta)
}

func (h *StockHandler) AdjustStock(c *gin.Context) {
	branchID, ok := writeBranch(c)
	if !ok {
		return
	}
	var req request.StockAdjust
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ResponseError(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.svc.AdjustStock(c.Request.Context(), branchID, req); err != nil {
		stockError(c, err)
		return
	}
	utils.ResponseSuccess(c, http.StatusOK, "Adjusted")
}
