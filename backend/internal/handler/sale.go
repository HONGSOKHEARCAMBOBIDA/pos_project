package handler

import (
	"fmt"
	"net/http"
	"scaffold/internal/request"
	"scaffold/internal/service"
	"scaffold/internal/utils"

	"github.com/gin-gonic/gin"
)

type SaleHandler struct {
	svc service.SaleService
}

func NewSaleHandler(svc service.SaleService) *SaleHandler {
	return &SaleHandler{svc: svc}
}

func (h *SaleHandler) GetSales(c *gin.Context) {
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
		"invoice_no": c.Query("invoice_no"),
		"status":     c.Query("status"),
		"date_from":  c.Query("date_from"),
		"date_to":    c.Query("date_to"),
		"branch_id":  c.Query("branch_id"),
	}

	data, meta, err := h.svc.GetSales(
		c.Request.Context(),
		request.Pagination{
			Page:     page,
			PageSize: pageSize,
		},
		filter, roleLevel, branchID,
	)

	if err != nil {
		utils.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.ResponsePagination(c, http.StatusOK, data, meta)
}

func (h *SaleHandler) GetSalesPending(c *gin.Context) {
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
		"invoice_no": c.Query("invoice_no"),
		"date_from":  c.Query("date_from"),
		"date_to":    c.Query("date_to"),
		"branch_id":  c.Query("branch_id"),
	}

	data, meta, err := h.svc.GetSalesPending(
		c.Request.Context(),
		request.Pagination{
			Page:     page,
			PageSize: pageSize,
		},
		filter, roleLevel, branchID,
	)

	if err != nil {
		utils.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.ResponsePagination(c, http.StatusOK, data, meta)
}

func (h *SaleHandler) GetSale(c *gin.Context) {
	id, ok := utils.GetParamID(c)
	if !ok {
		return
	}
	data, err := h.svc.GetSale(c, id)
	if err != nil {
		utils.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.RespondDate(c, http.StatusOK, data)
}

func (h *SaleHandler) GetSaleDailyReport(c *gin.Context) {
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
		"date_from": c.Query("date_from"),
		"date_to":   c.Query("date_to"),
		"branch_id": c.Query("branch_id"),
	}

	data, meta, err := h.svc.GetSaleDailyReport(
		c.Request.Context(),
		request.Pagination{
			Page:     page,
			PageSize: pageSize,
		},
		filter, roleLevel, branchID,
	)

	if err != nil {
		utils.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.ResponsePagination(c, http.StatusOK, data, meta)
}

func (h *SaleHandler) GetSaleMonthlyReport(c *gin.Context) {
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
		"date_from": c.Query("date_from"),
		"date_to":   c.Query("date_to"),
		"branch_id": c.Query("branch_id"),
	}

	data, meta, err := h.svc.GetSaleMonthlyReport(
		c.Request.Context(),
		request.Pagination{
			Page:     page,
			PageSize: pageSize,
		},
		filter, roleLevel, branchID,
	)

	if err != nil {
		utils.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.ResponsePagination(c, http.StatusOK, data, meta)
}

func (h *SaleHandler) GetSaleYearReport(c *gin.Context) {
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
		"date_from": c.Query("date_from"),
		"date_to":   c.Query("date_to"),
		"branch_id": c.Query("branch_id"),
	}

	data, meta, err := h.svc.GetSaleYearlyReport(
		c.Request.Context(),
		request.Pagination{
			Page:     page,
			PageSize: pageSize,
		},
		filter, roleLevel, branchID,
	)

	if err != nil {
		utils.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.ResponsePagination(c, http.StatusOK, data, meta)
}

func (h *SaleHandler) CreateSale(c *gin.Context) {
	userID, ok := utils.GetUserID(c)
	if !ok {
		return
	}
	branchID, ok := utils.GetBranchID(c)
	if !ok {
		return
	}
	var req request.SaleRequestCreate
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ResponseError(c, http.StatusBadRequest, err.Error())
		return
	}
	id, err := h.svc.CreateSale(c.Request.Context(), userID, branchID, req)
	if err != nil {
		utils.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.ResponseSuccess(c, http.StatusOK, fmt.Sprintf("Create %d", id))
}

func (h *SaleHandler) AddPayment(c *gin.Context) {
	id, ok := utils.GetParamID(c)
	if !ok {
		return
	}
	branchID, ok := utils.GetBranchID(c)
	if !ok {
		return
	}
	var req request.SalePaymentCreate
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ResponseError(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.svc.AddPayment(c, branchID, id, req); err != nil {
		utils.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.ResponseSuccess(c, http.StatusOK, "Created")
}

func (h *SaleHandler) VoidSale(c *gin.Context) {
	id, ok := utils.GetParamID(c)
	if !ok {
		return
	}
	rolelevel, ok := utils.GetRoleLevel(c)
	if !ok {
		return
	}
	allowed, err := utils.CheckPermission(rolelevel)
	if !allowed {
		utils.ResponseError(c, http.StatusForbidden, "អ្នកមិនមានសិទ្ធិលុបការលក់នេះទេ")
		return
	}
	if err != nil {
		utils.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}
	if err := h.svc.VoidSale(c, id); err != nil {
		utils.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.ResponseSuccess(c, http.StatusOK, "Created")
}

func (h *SaleHandler) AddItems(c *gin.Context) {
	id, ok := utils.GetParamID(c)
	if !ok {
		return
	}
	branchID, ok := utils.GetBranchID(c)
	if !ok {
		return
	}
	var input request.SaleItemsAdd
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.ResponseError(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.svc.AddItems(c.Request.Context(), branchID, id, input); err != nil {
		utils.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.ResponseSuccess(c, http.StatusOK, "Created")
}

func (h *SaleHandler) GetTopSellingProducts(c *gin.Context) {
	roleLevel, ok := utils.GetRoleLevel(c)
	if !ok {
		return
	}
	branchID, ok := utils.GetBranchID(c)
	if !ok {
		return
	}
	filter := map[string]string{
		"date_from": c.Query("date_from"),
		"date_to":   c.Query("date_to"),
		"branch_id": c.Query("branch_id"),
	}

	data, err := h.svc.GetTopSellingProducts(
		c.Request.Context(),
		filter, roleLevel, branchID,
	)

	if err != nil {
		utils.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.RespondDate(c, http.StatusOK, data)
}

func (h *SaleHandler) GetSlowSellingProducts(c *gin.Context) {
	roleLevel, ok := utils.GetRoleLevel(c)
	if !ok {
		return
	}
	branchID, ok := utils.GetBranchID(c)
	if !ok {
		return
	}
	filter := map[string]string{
		"date_from": c.Query("date_from"),
		"date_to":   c.Query("date_to"),
		"branch_id": c.Query("branch_id"),
	}

	data, err := h.svc.GetSlowSellingProducts(
		c.Request.Context(),
		filter, roleLevel, branchID,
	)

	if err != nil {
		utils.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.RespondDate(c, http.StatusOK, data)
}

func (h *SaleHandler) GetTopRevenueProducts(c *gin.Context) {
	roleLevel, ok := utils.GetRoleLevel(c)
	if !ok {
		return
	}
	branchID, ok := utils.GetBranchID(c)
	if !ok {
		return
	}
	filter := map[string]string{
		"date_from": c.Query("date_from"),
		"date_to":   c.Query("date_to"),
		"branch_id": c.Query("branch_id"),
	}

	data, err := h.svc.GetTopRevenueProducts(
		c.Request.Context(),
		filter, roleLevel, branchID,
	)

	if err != nil {
		utils.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.RespondDate(c, http.StatusOK, data)
}

func (h *SaleHandler) GetTopProfitProducts(c *gin.Context) {
	roleLevel, ok := utils.GetRoleLevel(c)
	if !ok {
		return
	}
	branchID, ok := utils.GetBranchID(c)
	if !ok {
		return
	}
	filter := map[string]string{
		"date_from": c.Query("date_from"),
		"date_to":   c.Query("date_to"),
		"branch_id": c.Query("branch_id"),
	}

	data, err := h.svc.GetTopProfitProducts(
		c.Request.Context(),
		filter, roleLevel, branchID,
	)

	if err != nil {
		utils.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.RespondDate(c, http.StatusOK, data)
}

func (h *SaleHandler) GetTopSellingCategories(c *gin.Context) {
	roleLevel, ok := utils.GetRoleLevel(c)
	if !ok {
		return
	}
	branchID, ok := utils.GetBranchID(c)
	if !ok {
		return
	}
	filter := map[string]string{
		"date_from": c.Query("date_from"),
		"date_to":   c.Query("date_to"),
		"branch_id": c.Query("branch_id"),
	}

	data, err := h.svc.GetTopSellingCategories(
		c.Request.Context(),
		filter, roleLevel, branchID,
	)

	if err != nil {
		utils.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.RespondDate(c, http.StatusOK, data)
}
