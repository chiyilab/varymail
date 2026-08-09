package handler

import (
	"crypto/rand"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"vue-go-app/backend/internal/auth"
	"vue-go-app/backend/internal/mail"
	"vue-go-app/backend/internal/model"
	"vue-go-app/backend/internal/setting"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthHandler struct {
	DB        *gorm.DB
	RDB       *redis.Client
	JWTSecret string
	Mailer    *mail.Sender
	Settings  *setting.Store
}

func NewAuthHandler(db *gorm.DB, rdb *redis.Client, jwtSecret string, mailer *mail.Sender, st *setting.Store) *AuthHandler {
	return &AuthHandler{DB: db, RDB: rdb, JWTSecret: jwtSecret, Mailer: mailer, Settings: st}
}

type registerReq struct {
	Name     string `json:"name"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
	Code     string `json:"code"`
}

type loginReq struct {
	// account: 用户名或邮箱
	Account  string `json:"account" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type sendCodeReq struct {
	// register 场景为邮箱；reset 场景可为用户名或邮箱
	Email string `json:"email" binding:"required"`
	// scene: register | reset
	Scene string `json:"scene"`
}

type resetPasswordReq struct {
	// account: 用户名或邮箱
	Account  string `json:"account" binding:"required"`
	Code     string `json:"code" binding:"required,len=6"`
	Password string `json:"password" binding:"required,min=8"`
}

const (
	codeKeyPrefix   = "email_code:"    // email_code:<scene>:<email>，10 分钟有效
	codeCooldownKey = "email_code_cd:" // 发送冷却 120 秒
	codeTTL         = 10 * time.Minute
	codeCooldown    = 120 * time.Second

	// 登录/注册/找回共用的失败计数：IP 与账号标识（用户名/邮箱）各自独立计数，
	// 任一维度连错 3 次锁 10 分钟，到期自动清零重新计数，成功也清零
	failKeyPrefix = "auth_fail:"
	failMax       = 3
	failLockTTL   = 10 * time.Minute
)

const failLockMsg = "失败次数过多，请稍后再试"

// failKeys 当前请求的计数键：IP + 调用方传入的账号标识（用户名/邮箱，忽略空值）
func failKeys(c *gin.Context, ids ...string) []string {
	keys := []string{failKeyPrefix + "ip:" + c.ClientIP()}
	for _, id := range ids {
		id = strings.ToLower(strings.TrimSpace(id))
		if id != "" {
			keys = append(keys, failKeyPrefix+"id:"+id)
		}
	}
	return keys
}

// failLocked IP 或任一账号标识达到上限即锁定
func (h *AuthHandler) failLocked(c *gin.Context, ids ...string) bool {
	if h.RDB == nil {
		return false
	}
	ctx := c.Request.Context()
	for _, key := range failKeys(c, ids...) {
		if n, err := h.RDB.Get(ctx, key).Int(); err == nil && n >= failMax {
			return true
		}
	}
	return false
}

// failMark IP 与各账号标识各记一次失败，每次失败刷新 10 分钟窗口
func (h *AuthHandler) failMark(c *gin.Context, ids ...string) {
	if h.RDB == nil {
		return
	}
	ctx := c.Request.Context()
	for _, key := range failKeys(c, ids...) {
		h.RDB.Incr(ctx, key)
		h.RDB.Expire(ctx, key, failLockTTL)
	}
}

// failClear 成功后清零（IP 与各账号标识）
func (h *AuthHandler) failClear(c *gin.Context, ids ...string) {
	if h.RDB != nil {
		h.RDB.Del(c.Request.Context(), failKeys(c, ids...)...)
	}
}

// 密码规则：只允许字母、数字与 ()`!@#$%^&*_-+=|{}[]:;'<>,.?，
// 且至少包含一个大写、一个小写、一个数字、一个特殊符号
var (
	emailRe       = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)
	emailLocalRe  = regexp.MustCompile(`^[A-Za-z0-9]+$`)
	nameRe        = regexp.MustCompile(`^[A-Za-z0-9]{6,18}$`)
	passAllowedRe = regexp.MustCompile("^[A-Za-z0-9()`!@#$%^&*_\\-+=|{}\\[\\]:;'<>,.?]+$")
	passUpperRe   = regexp.MustCompile(`[A-Z]`)
	passLowerRe   = regexp.MustCompile(`[a-z]`)
	passDigitRe   = regexp.MustCompile(`[0-9]`)
	passSpecialRe = regexp.MustCompile("[()`!@#$%^&*_\\-+=|{}\\[\\]:;'<>,.?]")
)

const passwordRuleMsg = "密码 8-18 位，只能用字母、数字和 ()`!@#$%^&*_-+=|{}[]:;'<>,.?，且需包含大写、小写、数字、特殊符号各一个"

func validPassword(p string) bool {
	return len(p) >= 8 && len(p) <= 18 && passAllowedRe.MatchString(p) &&
		passUpperRe.MatchString(p) && passLowerRe.MatchString(p) &&
		passDigitRe.MatchString(p) && passSpecialRe.MatchString(p)
}

// findUserByAccount 按用户名或邮箱查找用户
func (h *AuthHandler) findUserByAccount(account string) (model.User, error) {
	var user model.User
	account = strings.TrimSpace(account)
	return user, h.DB.Where("name = ? OR email = ?", account, strings.ToLower(account)).First(&user).Error
}

// checkEmailLocal 校验邮箱 @ 前只包含大小写字母和数字，杜绝 +、. 等别名裂变
func checkEmailLocal(email string) bool {
	i := strings.LastIndex(email, "@")
	if i <= 0 {
		return false
	}
	return emailLocalRe.MatchString(email[:i])
}

// checkEmailSuffix 校验邮箱后缀是否在后台允许列表内（列表为空 = 不限制）
func (h *AuthHandler) checkEmailSuffix(email string) bool {
	suffixes := h.Settings.Get().AllowedSuffixes
	if len(suffixes) == 0 {
		return true
	}
	domain := ""
	if i := strings.LastIndex(email, "@"); i >= 0 {
		domain = email[i+1:]
	}
	for _, s := range suffixes {
		if strings.EqualFold(domain, strings.TrimPrefix(s, "@")) {
			return true
		}
	}
	return false
}

// SendCode 发送邮箱验证码（注册 / 找回密码）。同一邮箱同场景 120 秒冷却。
func (h *AuthHandler) SendCode(c *gin.Context) {
	var req sendCodeReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "邮箱格式不正确"))
		return
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))
	scene := req.Scene
	if scene != "reset" {
		scene = "register"
	}
	ctx := c.Request.Context()
	cfg := h.Settings.Get()

	purpose := "注册"
	if scene == "register" {
		if !cfg.EmailCodeRequired {
			c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "当前无需邮箱验证码"))
			return
		}
		if !emailRe.MatchString(email) {
			c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "邮箱格式不正确"))
			return
		}
		if !cfg.OpenRegister {
			c.JSON(http.StatusForbidden, model.ErrorResponse(403, "当前未开放注册"))
			return
		}
		if !h.checkEmailSuffix(email) {
			c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "该邮箱域名不允许注册"))
			return
		}
		if !checkEmailLocal(email) {
			c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "邮箱 @ 前只能包含字母和数字"))
			return
		}
		var exists int64
		h.DB.Model(&model.User{}).Where("email = ?", email).Count(&exists)
		if exists > 0 {
			c.JSON(http.StatusConflict, model.ErrorResponse(409, "该邮箱已注册"))
			return
		}
	} else {
		purpose = "找回密码"
		if !cfg.AllowReset {
			c.JSON(http.StatusForbidden, model.ErrorResponse(403, "当前不支持找回密码"))
			return
		}
		// 找回密码支持用户名或邮箱，验证码发到账号绑定邮箱。
		// 账号不存在时返回与成功一致的响应（不发信），避免被用来枚举已注册账号
		user, err := h.findUserByAccount(req.Email)
		if err != nil {
			c.JSON(http.StatusOK, model.SuccessResponse(gin.H{"sent": true}))
			return
		}
		email = user.Email
	}

	if h.RDB == nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, "服务暂不可用"))
		return
	}
	ok, err := h.RDB.SetNX(ctx, codeCooldownKey+scene+":"+email, 1, codeCooldown).Result()
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, "服务暂不可用"))
		return
	}
	if !ok {
		c.JSON(http.StatusTooManyRequests, model.ErrorResponse(429, "发送太频繁，请 120 秒后再试"))
		return
	}

	code, err := genCode()
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, "生成验证码失败"))
		return
	}
	if err := h.RDB.Set(ctx, codeKey(scene, email), code, codeTTL).Err(); err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, "服务暂不可用"))
		return
	}

	if err := h.Mailer.SendCode(email, code, purpose); err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, "邮件发送失败，请稍后重试或联系管理员"))
		return
	}

	resp := gin.H{"sent": true}
	if !h.Mailer.Enabled() {
		// 开发模式：SMTP 未配置，验证码直接返回方便测试
		resp["dev_code"] = code
	}
	c.JSON(http.StatusOK, model.SuccessResponse(resp))
}

func codeKey(scene, email string) string {
	return codeKeyPrefix + scene + ":" + email
}

// verifyCode 校验并消费验证码（一次性）
func (h *AuthHandler) verifyCode(c *gin.Context, scene, email, code string) bool {
	if h.RDB == nil {
		return false
	}
	ctx := c.Request.Context()
	stored, err := h.RDB.Get(ctx, codeKey(scene, email)).Result()
	if err != nil || stored == "" || stored != code {
		return false
	}
	h.RDB.Del(ctx, codeKey(scene, email))
	return true
}

// genCode 生成 6 位数字验证码
func genCode() (string, error) {
	b := make([]byte, 4)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	n := uint32(b[0])<<24 | uint32(b[1])<<16 | uint32(b[2])<<8 | uint32(b[3])
	return fmt.Sprintf("%06d", n%1000000), nil
}

// Register 注册。是否需要验证码、是否开放注册、邮箱后缀限制均由后台设置控制。
// 第一个注册的账号自动成为管理员（不受「开放注册」限制）。
func (h *AuthHandler) Register(c *gin.Context) {
	var req registerReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "请检查邮箱和密码（至少 8 位）"))
		return
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))
	cfg := h.Settings.Get()

	name := strings.TrimSpace(req.Name)
	if name == "" {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "用户名必填"))
		return
	}
	if !nameRe.MatchString(name) {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "用户名 6-18 位，只能包含大小写字母和数字"))
		return
	}
	if !validPassword(req.Password) {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, passwordRuleMsg))
		return
	}

	var total int64
	h.DB.Model(&model.User{}).Count(&total)
	isFirst := total == 0

	// 先查重再消费验证码，避免重名/重邮箱时白白烧掉验证码
	var exists int64
	h.DB.Model(&model.User{}).Where("email = ?", email).Count(&exists)
	if exists > 0 {
		c.JSON(http.StatusConflict, model.ErrorResponse(409, "该邮箱已注册"))
		return
	}
	var nameTaken int64
	h.DB.Model(&model.User{}).Where("name = ?", name).Count(&nameTaken)
	if nameTaken > 0 {
		c.JSON(http.StatusConflict, model.ErrorResponse(409, "该用户名已被使用"))
		return
	}

	if !isFirst {
		if !cfg.OpenRegister {
			c.JSON(http.StatusForbidden, model.ErrorResponse(403, "当前未开放注册"))
			return
		}
		if !h.checkEmailSuffix(email) {
			c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "该邮箱域名不允许注册"))
			return
		}
		if !checkEmailLocal(email) {
			c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "邮箱 @ 前只能包含字母和数字"))
			return
		}
		if cfg.EmailCodeRequired {
			if h.failLocked(c, name, email) {
				c.JSON(http.StatusTooManyRequests, model.ErrorResponse(429, failLockMsg))
				return
			}
			if !h.verifyCode(c, "register", email, req.Code) {
				h.failMark(c, name, email)
				c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "验证码错误或已过期"))
				return
			}
		}
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, "密码加密失败"))
		return
	}

	role := "user"
	if isFirst {
		role = "admin"
	}

	now := time.Now()
	user := model.User{Name: name, Email: email, Password: string(hash), Role: role, Status: "active", LastLoginAt: &now, LastLoginIP: c.ClientIP()}
	if err := h.DB.Create(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, "注册失败"))
		return
	}
	h.failClear(c, name, email)

	token, err := auth.Issue(c.Request.Context(), h.RDB, h.JWTSecret, user.ID, user.Name, user.Role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, "创建会话失败"))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(gin.H{"token": token, "user": user}))
}

// Login 登录。签发新 JWT 并覆盖 Redis 中的旧值，旧登录会被挤下线。
func (h *AuthHandler) Login(c *gin.Context) {
	var req loginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "账号或密码格式不正确"))
		return
	}
	if h.failLocked(c, req.Account) {
		c.JSON(http.StatusTooManyRequests, model.ErrorResponse(429, failLockMsg))
		return
	}
	user, err := h.findUserByAccount(req.Account)
	if err != nil {
		h.failMark(c, req.Account)
		c.JSON(http.StatusUnauthorized, model.ErrorResponse(401, "账号或密码错误"))
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)) != nil {
		h.failMark(c, req.Account)
		c.JSON(http.StatusUnauthorized, model.ErrorResponse(401, "账号或密码错误"))
		return
	}
	if user.Status != "active" {
		c.JSON(http.StatusForbidden, model.ErrorResponse(403, "账号已被禁用"))
		return
	}

	token, err := auth.Issue(c.Request.Context(), h.RDB, h.JWTSecret, user.ID, user.Name, user.Role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, "创建会话失败"))
		return
	}
	h.failClear(c, req.Account)

	now := time.Now()
	ip := c.ClientIP()
	h.DB.Model(&user).Updates(map[string]any{"last_login_at": now, "last_login_ip": ip})
	user.LastLoginAt = &now
	user.LastLoginIP = ip

	c.JSON(http.StatusOK, model.SuccessResponse(gin.H{"token": token, "user": user}))
}

// ResetPassword 找回密码：用户名或邮箱 + 邮件验证码重置，重置后旧登录全部失效。
func (h *AuthHandler) ResetPassword(c *gin.Context) {
	var req resetPasswordReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "请检查账号、验证码和新密码（至少 8 位）"))
		return
	}

	if !h.Settings.Get().AllowReset {
		c.JSON(http.StatusForbidden, model.ErrorResponse(403, "当前不支持找回密码"))
		return
	}

	if h.failLocked(c, req.Account) {
		c.JSON(http.StatusTooManyRequests, model.ErrorResponse(429, failLockMsg))
		return
	}
	// 账号不存在时返回与验证码错误一致的响应，避免被用来枚举已注册账号
	user, err := h.findUserByAccount(req.Account)
	if err != nil {
		h.failMark(c, req.Account)
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "验证码错误或已过期"))
		return
	}

	if !h.verifyCode(c, "reset", user.Email, req.Code) {
		h.failMark(c, req.Account)
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "验证码错误或已过期"))
		return
	}

	if !validPassword(req.Password) {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, passwordRuleMsg))
		return
	}

	// 新密码不能与原密码相同
	if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)) == nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "新密码不能与原密码相同"))
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, "密码加密失败"))
		return
	}
	if err := h.DB.Model(&user).Update("password", string(hash)).Error; err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, "重置失败"))
		return
	}

	// 重置后强制所有旧登录下线
	auth.Revoke(c.Request.Context(), h.RDB, user.ID)
	h.failClear(c, req.Account)

	c.JSON(http.StatusOK, model.SuccessResponse(gin.H{"reset": true}))
}

// Logout 退出登录
func (h *AuthHandler) Logout(c *gin.Context) {
	if v, ok := c.Get("user"); ok {
		auth.Revoke(c.Request.Context(), h.RDB, v.(model.User).ID)
	}
	c.JSON(http.StatusOK, model.SuccessResponse(nil))
}

// Me 获取当前登录用户（附带累计充值金额：已支付充值订单之和）
func (h *AuthHandler) Me(c *gin.Context) {
	user := c.MustGet("user").(model.User)
	var totalRecharged float64
	h.DB.Model(&model.RechargeOrder{}).
		Where("user_id = ? AND status = ?", user.ID, model.OrderPaid).
		Select("COALESCE(SUM(amount), 0)").Scan(&totalRecharged)
	c.JSON(http.StatusOK, model.SuccessResponse(gin.H{
		"id":              user.ID,
		"created_at":      user.CreatedAt,
		"updated_at":      user.UpdatedAt,
		"name":            user.Name,
		"email":           user.Email,
		"role":            user.Role,
		"status":          user.Status,
		"avatar":          user.Avatar,
		"points":          user.Points,
		"recharged":       user.Recharged,
		"total_recharged": totalRecharged,
		"last_login_at":   user.LastLoginAt,
		"last_login_ip":   user.LastLoginIP,
	}))
}

