package handler

import (
	"net/http"
	"scaffold/internal/request"
	"scaffold/internal/service"
	"scaffold/internal/utils"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	svc service.UserService
}

func NewUserHandler(svc service.UserService) *UserHandler {
	return &UserHandler{svc: svc}
}

func (h *UserHandler) AddUser(c *gin.Context) {
	var req request.UserRequestCreate
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ResponseError(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.svc.AddUser(c, req); err != nil {
		utils.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.ResponseSuccess(c, http.StatusOK, "Created")
}

func (h *UserHandler) UpdateUser(c *gin.Context) {
	id, ok := utils.GetParamID(c)
	if !ok {
		return
	}
	var req request.UserRequestUpdate
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ResponseError(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.svc.UpdateUser(c, id, req); err != nil {
		utils.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.ResponseSuccess(c, http.StatusOK, "Updated")
}

func (h *UserHandler) GetUser(c *gin.Context) {
	page, pageSize := utils.GetPagination(c)
	filter := map[string]string{
		"name":      c.Query("name"),
		"branch_id": c.Query("branch_id"),
	}
	userID, ok := utils.GetUserID(c)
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
	data, meta, err := h.svc.GetUser(c.Request.Context(), request.Pagination{
		Page:     page,
		PageSize: pageSize,
	}, filter, roleLevel, branchID, userID)
	if err != nil {

		utils.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.ResponsePagination(c, 200, data, meta)
}

func (h *UserHandler) GetRole(c *gin.Context) {
	data, err := h.svc.GetRole(c)
	if err != nil {
		utils.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.RespondDate(c, http.StatusOK, data)
}
