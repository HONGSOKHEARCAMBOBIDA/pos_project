package handler

import (
	"net/http"
	"scaffold/internal/request"
	"scaffold/internal/service"
	"scaffold/internal/utils"

	"github.com/gin-gonic/gin"
)

type PaymentHandler struct {
	svc service.PaymentService
}

func NewPaymentHandler(svc service.PaymentService) *PaymentHandler {
	return &PaymentHandler{svc: svc}
}

func (h *PaymentHandler) GetPayments(c *gin.Context) {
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

	data, meta, err := h.svc.GetPayments(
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
