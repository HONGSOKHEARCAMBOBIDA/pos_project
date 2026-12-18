package utils

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func GetParamID(c *gin.Context) (int, bool) {
	paramID := c.Param("id")

	id, err := strconv.Atoi(paramID)
	if err != nil {
		return 0, false
	}

	return id, true
}

func GetUserID(c *gin.Context) (int, bool) {
	userID := c.GetInt("user_id")

	if userID <= 0 {
		ResponseError(c, http.StatusUnauthorized, "unauthorized")
		return 0, false
	}

	return userID, true
}

func GetRoleLevel(c *gin.Context) (int, bool) {
	roleLevel := c.GetInt("role_level")

	if roleLevel <= 0 {
		ResponseError(c, http.StatusUnauthorized, "unauthorized")
		return 0, false
	}

	return roleLevel, true
}

func GetBranchID(c *gin.Context) (int, bool) {
	brnchID := c.GetInt("branch_id")

	if brnchID <= 0 {
		ResponseError(c, http.StatusUnauthorized, "unauthorized")
		return 0, false
	}

	return brnchID, true
}
