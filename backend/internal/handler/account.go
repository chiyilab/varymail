package handler

import (
	"crypto/rand"
	"net/http"

	"vue-go-app/backend/internal/auth"
	"vue-go-app/backend/internal/model"
	"vue-go-app/backend/internal/secretbox"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// AccountHandler 当前登录用户的自助操作：改密码、API Key
type AccountHandler struct {
	DB        *gorm.DB
	RDB       *redis.Client
	JWTSecret string
}

func NewAccountHandler(db *gorm.DB, rdb *redis.Client, jwtSecret string) *AccountHandler {
	return &AccountHandler{DB: db, RDB: rdb, JWTSecret: jwtSecret}
}

type changePasswordReq struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=8"`
}

// ChangePassword 修改密码：校验旧密码，改完旧登录全部下线并给当前会话签发新 token
func (h *AccountHandler) ChangePassword(c *gin.Context) {
	var req changePasswordReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "请检查当前密码和新密码（至少 8 位）"))
		return
	}
	user := c.MustGet("user").(model.User)

	if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.OldPassword)) != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "当前密码不正确"))
		return
	}

	if !validPassword(req.NewPassword) {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, passwordRuleMsg))
		return
	}

	// 新密码不能与原密码相同
	if req.NewPassword == req.OldPassword {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "新密码不能与原密码相同"))
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, "密码加密失败"))
		return
	}
	if err := h.DB.Model(&user).Update("password", string(hash)).Error; err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, "保存失败"))
		return
	}

	// 其它登录全部下线，当前会话换发新 token
	token, err := auth.Issue(c.Request.Context(), h.RDB, h.JWTSecret, user.ID, user.Name, user.Role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, "创建会话失败"))
		return
	}
	c.JSON(http.StatusOK, model.SuccessResponse(gin.H{"token": token}))
}

// GetAPIKey 获取 API Key：库中只存 SHA-256 哈希，无法回显已有 Key，
// 首次访问自动生成并返回明文（仅此一次），之后返回空串（前端显示占位符）。
func (h *AccountHandler) GetAPIKey(c *gin.Context) {
	user := c.MustGet("user").(model.User)
	if user.APIKey == "" {
		key, err := genAPIKey()
		if err != nil {
			c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, "生成失败"))
			return
		}
		if err := h.DB.Model(&user).Update("api_key", secretbox.HashToken(key)).Error; err != nil {
			c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, "保存失败"))
			return
		}
		c.JSON(http.StatusOK, model.SuccessResponse(gin.H{"api_key": key}))
		return
	}
	c.JSON(http.StatusOK, model.SuccessResponse(gin.H{"api_key": ""}))
}

// RegenAPIKey 重新生成 API Key，旧 Key 立即失效
func (h *AccountHandler) RegenAPIKey(c *gin.Context) {
	user := c.MustGet("user").(model.User)
	key, err := genAPIKey()
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, "生成失败"))
		return
	}
	if err := h.DB.Model(&user).Update("api_key", secretbox.HashToken(key)).Error; err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, "保存失败"))
		return
	}
	c.JSON(http.StatusOK, model.SuccessResponse(gin.H{"api_key": key}))
}

// API Key：18 位随机大写字母+数字
func genAPIKey() (string, error) {
	const chars = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, 18)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	for i := range b {
		b[i] = chars[int(b[i])%len(chars)]
	}
	return string(b), nil
}

