package handler

import (
	"math"
	"net/http"
	"strings"

	"vue-go-app/backend/internal/mail"
	"vue-go-app/backend/internal/model"
	"vue-go-app/backend/internal/setting"

	"github.com/gin-gonic/gin"
)

type SettingHandler struct {
	Settings *setting.Store
	Mailer   *mail.Sender
}

func NewSettingHandler(st *setting.Store, mailer *mail.Sender) *SettingHandler {
	return &SettingHandler{Settings: st, Mailer: mailer}
}

// 敏感字段脱敏：非空时返回固定 12 个 • 占位符，不泄露原文长度
func maskSecret(v string) string {
	if v == "" {
		return ""
	}
	return strings.Repeat("•", 12)
}

// 全为 • 占位符即视为未修改
func isMasked(v string) bool {
	return v != "" && strings.Trim(v, "•") == ""
}

// Get 管理员读取完整配置（商户密钥 / SMTP 密码脱敏返回）
func (h *SettingHandler) Get(c *gin.Context) {
	s := h.Settings.Get()
	s.PayKey = maskSecret(s.PayKey)
	s.SMTPPass = maskSecret(s.SMTPPass)
	c.JSON(http.StatusOK, model.SuccessResponse(s))
}

// Update 管理员保存配置
func (h *SettingHandler) Update(c *gin.Context) {
	var s model.AppSettings
	if err := c.ShouldBindJSON(&s); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "配置格式不正确"))
		return
	}
	if s.AllowedSuffixes == nil {
		s.AllowedSuffixes = []string{}
	}
	if strings.HasPrefix(s.SiteLogo, "data:") {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "站点 Logo 不支持 base64，请上传图片文件"))
		return
	}
	// 找回密码依赖邮箱验证码：关闭验证码时强制关闭找回密码
	if !s.EmailCodeRequired {
		s.AllowReset = false
	}
	// 最低充值金额：保留两位小数（舍弃多余位），不可小于 0.01
	s.PayMinAmount = math.Floor(s.PayMinAmount*100) / 100
	if s.PayMinAmount < 0.01 {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "最低充值金额不可以小于 0.01"))
		return
	}
	// 价格展示：保留两位小数，不可小于 0.01
	s.PriceOther = math.Floor(s.PriceOther*100) / 100
	s.PriceOurs = math.Floor(s.PriceOurs*100) / 100
	if s.PriceOther < 0.01 || s.PriceOurs < 0.01 {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "价格不可以小于 0.01"))
		return
	}
	// 密钥字段仍是 • 占位符或未传（空）时保留原值，防止部分更新误清空
	old := h.Settings.Get()
	if s.PayKey == "" || isMasked(s.PayKey) {
		s.PayKey = old.PayKey
	}
	if s.SMTPPass == "" || isMasked(s.SMTPPass) {
		s.SMTPPass = old.SMTPPass
	}
	if err := h.Settings.Save(s); err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, "保存失败"))
		return
	}
	res := h.Settings.Get()
	res.PayKey = maskSecret(res.PayKey)
	res.SMTPPass = maskSecret(res.SMTPPass)
	c.JSON(http.StatusOK, model.SuccessResponse(res))
}

type testMailReq struct {
	Email string `json:"email" binding:"required,email"`
}

// TestMail 用当前已保存的 SMTP 配置发测试邮件
func (h *SettingHandler) TestMail(c *gin.Context) {
	var req testMailReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "邮箱格式不正确"))
		return
	}
	if !h.Mailer.Enabled() {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "请先保存 SMTP 主机和用户名"))
		return
	}
	if err := h.Mailer.SendTest(req.Email); err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, "发送失败："+err.Error()))
		return
	}
	c.JSON(http.StatusOK, model.SuccessResponse(gin.H{"sent": true}))
}

// SiteConfig 公开的站点配置（前台用，不含密钥等敏感项）
func (h *SettingHandler) SiteConfig(c *gin.Context) {
	s := h.Settings.Get()
	c.JSON(http.StatusOK, model.SuccessResponse(gin.H{
		"siteName":          s.SiteName,
		"siteDesc":          s.SiteDesc,
		"supportEmail":      s.SupportEmail,
		"siteLogo":          s.SiteLogo,
		"qqLink":            s.QQLink,
		"qqGroup":           s.QQGroup,
		"shopUrl":           s.ShopURL,
		"noticeEnabled":     s.NoticeEnabled,
		"noticeContent":     s.NoticeContent,
		"noticeClosable":    s.NoticeClosable,
		"payEnabled":        s.PayEnabled,
		"payWechat":         s.PayWechat,
		"payAlipay":         s.PayAlipay,
		"payMinAmount":      s.PayMinAmount,
		"priceOther":        s.PriceOther,
		"priceOurs":         s.PriceOurs,
		"openRegister":      s.OpenRegister,
		"emailCodeRequired": s.EmailCodeRequired,
		"allowReset":        s.AllowReset,
		"allowedSuffixes":   s.AllowedSuffixes,
	}))
}

