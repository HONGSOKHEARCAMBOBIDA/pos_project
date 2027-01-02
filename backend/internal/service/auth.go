package service

import (
	"context"
	"errors"
	"net/http"
	"scaffold/internal/models"
	"scaffold/internal/request"
	"scaffold/internal/response"
	"scaffold/internal/utils"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthService interface {
	Login(ctx context.Context, input request.Login, c *gin.Context) (*response.Login, error)
}

type authService struct {
	db *gorm.DB
}

func NewAuthService(db *gorm.DB) AuthService {
	return &authService{db: db}
}

func (s *authService) Login(ctx context.Context, input request.Login, c *gin.Context) (*response.Login, error) {
	ctx, cancel := context.WithTimeout(ctx, utils.DefaultQueryTimeout)
	defer cancel()
	key := "login_attempt:" + input.UserName
	attempts, _ := utils.Redis.Get(utils.Ctx, key).Int()
	if attempts >= 10 {
		return nil, errors.New("អ្នកព្យាយាមចូលច្រើនពេក សូមព្យាយាមម្តងទៀតក្រោយ 10 នាទី")
	}
	var user models.User
	if err := s.db.Select("id,name,username,password_hash,branch_id").Where("username =?", input.UserName).First(&user).Error; err != nil {
		return nil, errors.New("ព័ត៌មានមិនត្រឹមត្រូវ ឬ អ្នកប្រើប្រាស់ត្រូវបានបិទគណនី")
	}
	var setting models.Setting
	if err := s.db.Table("settings s").Select("s.value").Where("s.key =? AND s.branch_id =?", "currency_symbol", user.BranchID).First(&setting).Error; err != nil {
		return nil, errors.New("មិនទាន់ដាក់រូបិយប័ណ្ណក្នុងស្ថាប័ន")
	}
	app_name, err := utils.GetSettingValue(c, s.db, "app_name", user.BranchID)
	if err != nil {
		utils.ResponseError(c, http.StatusNotFound, "setting app name not found")
	}
	phone, err := utils.GetSettingValue(c, s.db, "phone", user.BranchID)
	if err != nil {
		utils.ResponseError(c, http.StatusNotFound, "setting app name not found")
	}
	theme_navy, err := utils.GetSettingValue(c, s.db, "theme_navy", user.BranchID)
	if err != nil {
		utils.ResponseError(c, http.StatusNotFound, "setting app name not found")
	}
	if err := bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash),
		[]byte(input.PasswordHash),
	); err != nil {
		utils.Redis.Incr(utils.Ctx, key)
		utils.Redis.Expire(utils.Ctx, key, 10*time.Minute)
		return nil, errors.New("ព័ត៌មានមិនត្រឹមត្រូវ")
	}
	utils.Redis.Del(utils.Ctx, key)
	accessExpire := time.Now().Add(time.Duration(utils.ACCESS_TOKEN_EXPIRE_HOURS) * time.Hour)
	claims := jwt.MapClaims{
		"user_id":  user.ID,
		"username": user.UserName,
		"exp":      accessExpire.Unix(),
	}
	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	accessTokenStr, err := accessToken.SignedString(utils.Jwtkey)
	if err != nil {
		return nil, errors.New("failed to sign access token")
	}
	res := &response.Login{
		ModelBaseID:    user.ModelBaseID,
		ModelBaseName:  user.ModelBaseName,
		AccessToken:    accessTokenStr,
		CurrencySymbol: *setting.Value,
		AppName:        app_name,
		Phone:          phone,
		Themnavy:       theme_navy,
	}
	return res, nil
}
