package handler

import (
	"net/http"
	"strconv"
	"strings"

	"vue-go-app/backend/internal/model"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type PurchaseHandler struct {
	DB *gorm.DB
}

func NewPurchaseHandler(db *gorm.DB) *PurchaseHandler {
	return &PurchaseHandler{DB: db}
}

// List 取件权购买记录（仅管理员）：支持分页、用户/邮箱/服务搜索
func (h *PurchaseHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	q := h.DB.Model(&model.Purchase{})
	if k := strings.TrimSpace(c.Query("keyword")); k != "" {
		like := "%" + k + "%"
		q = q.Where("user_name LIKE ? OR email LIKE ? OR service_name LIKE ?", like, like, like)
	}

	var total int64
	q.Count(&total)

	var list []model.Purchase
	q.Order("id desc").Offset((page - 1) * pageSize).Limit(pageSize).Find(&list)

	// 服务 logo 映射
	logos := map[string]string{}
	var services []model.Service
	h.DB.Select("name, logo").Find(&services)
	for _, s := range services {
		logos[s.Name] = s.Logo
	}

	items := make([]gin.H, 0, len(list))
	for _, p := range list {
		items = append(items, gin.H{
			"id":         p.ID,
			"user":       p.UserName,
			"service":    p.ServiceName,
			"logo":       logos[p.ServiceName],
			"email":      p.Email,
			"created_at": p.CreatedAt.Format("2006-01-02 15:04"),
		})
	}
	c.JSON(http.StatusOK, model.SuccessResponse(gin.H{"items": items, "total": total}))
}
