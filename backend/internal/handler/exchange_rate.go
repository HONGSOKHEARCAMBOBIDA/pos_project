package handler

import (
	"net/http"
	"scaffold/internal/request"
	"scaffold/internal/service"
	"scaffold/internal/utils"

	"github.com/gin-gonic/gin"
)

type ExchangeRateHandler struct {
	svc service.ExchangeRateService
}

func NewExchangeRateHandler(svc service.ExchangeRateService) *ExchangeRateHandler {
	return &ExchangeRateHandler{svc: svc}
}

func (h *ExchangeRateHandler) AddExchangeRate(c *gin.Context) {
	roleLevel, ok := utils.GetRoleLevel(c)
	if !ok {
		return
	}
	allowed, err := utils.CheckPermission(roleLevel)
	if !allowed {
		utils.ResponseError(c, http.StatusForbidden, "អ្នកមិនមានសិទ្ធិទេ")
		return
	}
	if err != nil {
		utils.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}
	var req request.ExchangeRateRequestCreate
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ResponseError(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.svc.AddExchangeRate(c, req); err != nil {
		utils.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.ResponseSuccess(c, http.StatusOK, "Created")
}

func (h *ExchangeRateHandler) GetExchangeRate(c *gin.Context) {

	branchID, ok := utils.GetBranchID(c)
	if !ok {
		return
	}

	data, err := h.svc.GetExchangeRate(c, branchID)
	if err != nil {
		utils.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.RespondDate(c, http.StatusOK, data)
}
