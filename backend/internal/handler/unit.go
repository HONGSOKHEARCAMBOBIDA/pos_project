package handler

import (
	"net/http"
	"scaffold/internal/service"
	"scaffold/internal/utils"

	"github.com/gin-gonic/gin"
)

type UnitHandler struct {
	svc service.UnitService
}

func NewUnitHandler(svc service.UnitService) *UnitHandler {
	return &UnitHandler{svc: svc}
}

func (h *UnitHandler) GetUnit(c *gin.Context) {
	data, err := h.svc.GetUnit(c)
	if err != nil {
		utils.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.RespondDate(c, http.StatusOK, data)
}
