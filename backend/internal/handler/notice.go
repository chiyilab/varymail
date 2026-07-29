package handler

import (
	"crypto/sha1"
	"encoding/hex"
	"net/http"
	"strings"

	"vue-go-app/backend/internal/model"
	"vue-go-app/backend/internal/setting"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// NoticeHandler 公告已读状态：按公告内容哈希记在用户表，公告更新哈希变化即全员重新未读
type NoticeHandler struct {
	DB       *gorm.DB
	Settings *setting.Store
}

func NewNoticeHandler(db *gorm.DB, st *setting.Store) *NoticeHandler {
	return &NoticeHandler{DB: db, Settings: st}
}

func noticeHash(content string) string {
	sum := sha1.Sum([]byte(content))
	return hex.EncodeToString(sum[:])
}

// Get 当前公告与该用户是否已读
func (h *NoticeHandler) Get(c *gin.Context) {
	user := c.MustGet("user").(model.User)
	s := h.Settings.Get()
	content := strings.TrimSpace(s.NoticeContent)
	if !s.NoticeEnabled || content == "" {
		c.JSON(http.StatusOK, model.SuccessResponse(gin.H{"enabled": false, "content": "", "seen": true}))
		return
	}
	c.JSON(http.StatusOK, model.SuccessResponse(gin.H{
		"enabled": true,
		"content": s.NoticeContent,
		"seen":    user.NoticeSeen == noticeHash(content),
	}))
}

// Seen 标记当前用户已读当前公告
func (h *NoticeHandler) Seen(c *gin.Context) {
	user := c.MustGet("user").(model.User)
	content := strings.TrimSpace(h.Settings.Get().NoticeContent)
	if err := h.DB.Model(&user).Update("notice_seen", noticeHash(content)).Error; err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, "保存失败"))
		return
	}
	c.JSON(http.StatusOK, model.SuccessResponse(gin.H{"seen": true}))
}
