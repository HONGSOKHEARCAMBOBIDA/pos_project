package handler

import (
	"net/http"
	"scaffold/internal/request"
	"scaffold/internal/service"
	"scaffold/internal/utils"

	"github.com/gin-gonic/gin"
)

type ProductUnitPriceHandler struct {
	svc service.ProductUnitPriceService
}

func NewProductUnitPriceHandler(svc service.ProductUnitPriceService) *ProductUnitPriceHandler {
	return &ProductUnitPriceHandler{svc: svc}
}

func (h *ProductUnitPriceHandler) GetProductUnitPrices(c *gin.Context) {
	id, ok := utils.GetParamID(c)
	if !ok {
		return
	}
	data, err := h.svc.GetProductUnitPrices(c, id)
	if err != nil {
		utils.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.RespondDate(c, http.StatusOK, data)
}

func (h *ProductUnitPriceHandler) AddProductUnitPrice(c *gin.Context) {
	var req request.ProductUnitPriceRequestCreate
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ResponseError(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.svc.AddProductUnitPrice(c, req); err != nil {
		utils.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.ResponseSuccess(c, http.StatusOK, "Created")
}

func (h *ProductUnitPriceHandler) UpdateProductUnitPrice(c *gin.Context) {
	id, ok := utils.GetParamID(c)
	if !ok {
		return
	}
	var req request.ProductUnitPriceRequestUpdate
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ResponseError(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.svc.UpdateProductUnitPrice(c, id, req); err != nil {
		utils.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.ResponseSuccess(c, http.StatusOK, "Updated")
}
