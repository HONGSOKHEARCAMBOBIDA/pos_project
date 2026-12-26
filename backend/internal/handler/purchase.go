package handler

import (
	"errors"
	"net/http"
	"scaffold/internal/models"
	"scaffold/internal/request"
	"scaffold/internal/service"
	"scaffold/internal/utils"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type PurchaseHandler struct {
	svc service.PurchaseService
}

func NewPurchaseHandler(svc service.PurchaseService) *PurchaseHandler {
	return &PurchaseHandler{svc: svc}
}

// writeBranch returns the branch to write to and blocks cashiers.
// Admin may choose another branch with ?branch_id=
func writeBranch(c *gin.Context) (int, bool) {
	roleLevel, ok := utils.GetRoleLevel(c)
	if !ok {
		return 0, false
	}
	branchID, ok := utils.GetBranchID(c)
	if !ok {
		return 0, false
	}
	switch roleLevel {
	case models.LevelAdmin:
		if id, err := strconv.Atoi(c.Query("branch_id")); err == nil && id > 0 {
			branchID = id
		}
	case models.LevelManager:
	default:
		utils.ResponseError(c, http.StatusForbidden, "forbidden")
		return 0, false
	}
	return branchID, true
}

func stockError(c *gin.Context, err error) {
	status := http.StatusInternalServerError
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		status = http.StatusNotFound
	case errors.Is(err, service.ErrPurchaseEmpty),
		errors.Is(err, service.ErrSupplierNotFound),
		errors.Is(err, service.ErrProductNotFound),
		errors.Is(err, service.ErrInvalidQuantity),
		errors.Is(err, service.ErrInvalidCost),
		errors.Is(err, service.ErrInvalidDate),
		errors.Is(err, service.ErrPurchaseVoided),
		errors.Is(err, service.ErrStockAlreadyUsed),
		errors.Is(err, service.ErrStockDisabled):
		status = http.StatusBadRequest
	}
	utils.ResponseError(c, status, err.Error())
}

func (h *PurchaseHandler) GetPurchases(c *gin.Context) {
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
		"supplier_id": c.Query("supplier_id"),
		"date_from":   c.Query("date_from"),
		"date_to":     c.Query("date_to"),
		"branch_id":   c.Query("branch_id"),
	}
	data, meta, err := h.svc.GetPurchases(c.Request.Context(),
		request.Pagination{Page: page, PageSize: pageSize}, filter, roleLevel, branchID)
	if err != nil {
		stockError(c, err)
		return
	}
	utils.ResponsePagination(c, http.StatusOK, data, meta)
}

func (h *PurchaseHandler) GetPurchase(c *gin.Context) {
	id, ok := utils.GetParamID(c)
	if !ok {
		return
	}
	roleLevel, ok := utils.GetRoleLevel(c)
	if !ok {
		return
	}
	branchID, ok := utils.GetBranchID(c)
	if !ok {
		return
	}
	data, err := h.svc.GetPurchase(c.Request.Context(), id, roleLevel, branchID)
	if err != nil {
		stockError(c, err)
		return
	}
	utils.RespondDate(c, http.StatusOK, data)
}

func (h *PurchaseHandler) CreatePurchase(c *gin.Context) {
	branchID, ok := writeBranch(c)
	if !ok {
		return
	}
	var req request.PurchaseRequestCreate
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ResponseError(c, http.StatusBadRequest, err.Error())
		return
	}
	if _, err := h.svc.CreatePurchase(c.Request.Context(), branchID, req); err != nil {
		stockError(c, err)
		return
	}
	utils.ResponseSuccess(c, http.StatusOK, "Created")
}

func (h *PurchaseHandler) VoidPurchase(c *gin.Context) {
	id, ok := utils.GetParamID(c)
	if !ok {
		return
	}
	// writeBranch blocks cashiers
	if _, ok := writeBranch(c); !ok {
		return
	}
	roleLevel, ok := utils.GetRoleLevel(c)
	if !ok {
		return
	}
	branchID, ok := utils.GetBranchID(c)
	if !ok {
		return
	}
	if err := h.svc.VoidPurchase(c.Request.Context(), id, roleLevel, branchID); err != nil {
		stockError(c, err)
		return
	}
	utils.ResponseSuccess(c, http.StatusOK, "Voided")
}
