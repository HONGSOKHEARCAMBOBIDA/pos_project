package handler

import (
	"net/http"
	"scaffold/internal/request"
	"scaffold/internal/service"
	"scaffold/internal/utils"

	"github.com/gin-gonic/gin"
)

type ProductUnitHandler struct {
	svc service.ProductUnitService
}

func NewProductUnitHandler(svc service.ProductUnitService) *ProductUnitHandler {
	return &ProductUnitHandler{svc: svc}
}

func (h *ProductUnitHandler) AddProductUnit(c *gin.Context) {
	var req request.ProductUnitRequestCreate
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ResponseError(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.svc.AddProductUnit(c, req); err != nil {
		utils.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.ResponseSuccess(c, http.StatusOK, "Created")
}

func (h *ProductUnitHandler) UpdateProductUnit(c *gin.Context) {
	id, ok := utils.GetParamID(c)
	if !ok {
		return
	}
	var req request.ProductUnitRequestUpdate
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ResponseError(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.svc.UpdateProductUnit(c, id, req); err != nil {
		utils.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.ResponseSuccess(c, http.StatusOK, "Updated")
}

func (h *ProductUnitHandler) GetProductUnit(c *gin.Context) {
	id, ok := utils.GetParamID(c)
	if !ok {
		return
	}
	data, err := h.svc.GetProductUnit(c, id)
	if err != nil {
		utils.ResponseError(c, http.StatusInsufficientStorage, err.Error())
		return
	}
	utils.RespondDate(c, http.StatusOK, data)
}
