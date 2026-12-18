package handler

import (
	"errors"
	"net/http"
	"scaffold/internal/request"
	"scaffold/internal/service"
	"scaffold/internal/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ProductHandler struct {
	svc service.ProductService
}

func NewProductHandler(svc service.ProductService, storageDir string) *ProductHandler {
	return &ProductHandler{svc: svc}
}

func (h *ProductHandler) AddProduct(c *gin.Context) {
	var input request.ProductRequestCreate
	if err := c.ShouldBind(&input); err != nil {
		utils.ResponseError(c, http.StatusBadRequest, err.Error())
		return
	}

	if fh, err := c.FormFile("image"); err == nil {
		path, err := utils.SaveImage(fh, "./storage", "products", c.SaveUploadedFile)
		if err != nil {
			utils.ResponseError(c, http.StatusBadRequest, err.Error())
			return
		}
		input.Image = &path
	}

	if err := h.svc.AddProduct(c.Request.Context(), input); err != nil {
		// DB failed, so remove the orphaned file
		if input.Image != nil {
			utils.RemoveImage(*input.Image)
		}
		utils.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.ResponseSuccess(c, http.StatusOK, "Created")
}

func (h *ProductHandler) Update(c *gin.Context) {
	id, ok := utils.GetParamID(c)
	if !ok {
		return
	}

	var input request.ProductRequestUpdate
	if err := c.ShouldBind(&input); err != nil {
		utils.ResponseError(c, http.StatusBadRequest, err.Error())
		return
	}

	if fh, err := c.FormFile("image"); err == nil {
		path, err := utils.SaveImage(fh, utils.StorageDir, "products", c.SaveUploadedFile)
		if err != nil {
			utils.ResponseError(c, http.StatusBadRequest, err.Error())
			return
		}
		input.Image = &path
	} else if c.PostForm("remove_image") == "true" {
		empty := ""
		input.Image = &empty
	}

	oldImage, err := h.svc.UpdateProduct(c.Request.Context(), id, input)
	if err != nil {
		if input.Image != nil && *input.Image != "" {
			utils.RemoveImage(*input.Image)
		}
		if errors.Is(err, gorm.ErrRecordNotFound) {
			utils.ResponseError(c, http.StatusNotFound, err.Error())
			return
		}
		utils.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.RemoveImage(oldImage)
	utils.ResponseSuccess(c, http.StatusOK, "Updated")
}

func (h *ProductHandler) GetProduct(c *gin.Context) {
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
		"name":        c.Query("name"),
		"branch_id":   c.Query("branch_id"),
		"category_id": c.Query("category_id"),
	}

	data, meta, err := h.svc.GetProduct(c.Request.Context(), request.Pagination{
		Page:     page,
		PageSize: pageSize,
	}, filter, roleLevel, branchID)
	if err != nil {

		utils.ResponseError(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.ResponsePagination(c, 200, data, meta)
}
