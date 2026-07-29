package middleware

import (
	"errors"
	"net/http"
	"strings"

	"vue-go-app/backend/internal/auth"
	"vue-go-app/backend/internal/model"
	"vue-go-app/backend/internal/secretbox"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// isAPIKey 判断凭证是否为 API Key 格式：18 位大写字母+数字
func isAPIKey(s string) bool {
	if len(s) != 18 {
		return false
	}
	for _, ch := range s {
		if !(ch >= 'A' && ch <= 'Z') && !(ch >= '0' && ch <= '9') {
			return false
		}
	}
	return true
}

// RequireAuth 校验 Bearer 凭证，支持两种：
//  1. JWT：签名有效、未过期、与 Redis 中保存的一致（单点登录），
//     签发超过 2 小时自动续签，新 JWT 通过响应头 X-New-Token 返回，前端应替换本地保存的 token。
//  2. API Key：用户设置页生成的 18 位 Key，供脚本/自动化对接使用。
func RequireAuth(db *gorm.DB, rdb *redis.Client, jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		h := c.GetHeader("Authorization")
		tokenStr := ""
		if strings.HasPrefix(h, "Bearer ") {
			tokenStr = strings.TrimPrefix(h, "Bearer ")
		}
		if tokenStr == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, model.ErrorResponse(401, "未登录"))
			return
		}

		// API Key 鉴权：库中存 SHA-256 哈希，按哈希查用户（兼容存量明文 Key，命中后就地升级为哈希）
		if isAPIKey(tokenStr) {
			hashed := secretbox.HashToken(tokenStr)
			var user model.User
			if err := db.Where("api_key IN ?", []string{hashed, tokenStr}).First(&user).Error; err != nil {
				c.AbortWithStatusJSON(http.StatusUnauthorized, model.ErrorResponse(401, "API Key 无效"))
				return
			}
			if user.APIKey == tokenStr {
				db.Model(&model.User{}).Where("id = ?", user.ID).Update("api_key", hashed)
				user.APIKey = hashed
			}
			if user.Status != "active" {
				c.AbortWithStatusJSON(http.StatusForbidden, model.ErrorResponse(403, "账号已被禁用"))
				return
			}
			c.Set("user", user)
			c.Set("auth_via", "apikey")
			c.Next()
			return
		}

		claims, newToken, err := auth.Validate(c.Request.Context(), rdb, jwtSecret, tokenStr)
		if err != nil {
			msg := "登录已过期，请重新登录"
			if errors.Is(err, auth.ErrKickedOut) {
				msg = "账号已在其他设备登录"
			}
			c.AbortWithStatusJSON(http.StatusUnauthorized, model.ErrorResponse(401, msg))
			return
		}
		if newToken != "" {
			c.Header("X-New-Token", newToken)
		}

		var user model.User
		if err := db.First(&user, claims.UserID).Error; err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, model.ErrorResponse(401, "用户不存在"))
			return
		}
		if user.Status != "active" {
			c.AbortWithStatusJSON(http.StatusForbidden, model.ErrorResponse(403, "账号已被禁用"))
			return
		}

		c.Set("user", user)
		c.Next()
	}
}

// RequireJWT 仅允许 JWT 登录态访问（拒绝 API Key），需在 RequireAuth 之后使用
func RequireJWT() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.GetString("auth_via") == "apikey" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, model.ErrorResponse(401, "该接口不支持 API Key 访问"))
			return
		}
		c.Next()
	}
}

// RequireAPIKey 仅允许 API Key 访问（拒绝 JWT 登录态），需在 RequireAuth 之后使用
func RequireAPIKey() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.GetString("auth_via") != "apikey" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, model.ErrorResponse(401, "该接口仅支持 API Key 访问"))
			return
		}
		c.Next()
	}
}

// RequireAdmin 仅允许管理员访问，需在 RequireAuth 之后使用
func RequireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		v, ok := c.Get("user")
		if !ok || v.(model.User).Role != "admin" {
			c.AbortWithStatusJSON(http.StatusForbidden, model.ErrorResponse(403, "需要管理员权限"))
			return
		}
		c.Next()
	}
}

