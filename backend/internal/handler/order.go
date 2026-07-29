package handler

import (
	"crypto/rand"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"vue-go-app/backend/internal/model"
	"vue-go-app/backend/internal/setting"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type OrderHandler struct {
	DB       *gorm.DB
	Settings *setting.Store
}

func NewOrderHandler(db *gorm.DB, st *setting.Store) *OrderHandler {
	return &OrderHandler{DB: db, Settings: st}
}

// List 充值订单列表（仅管理员）：支持分页、订单号/用户名搜索、状态与充值方式过滤
func (h *OrderHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	q := h.DB.Model(&model.RechargeOrder{})
	if k := strings.TrimSpace(c.Query("keyword")); k != "" {
		like := "%" + k + "%"
		q = q.Where("order_no LIKE ? OR user_name LIKE ?", like, like)
	}
	if s := c.Query("status"); s != "" {
		q = q.Where("status = ?", s)
	}
	if m := c.Query("method"); m != "" {
		q = q.Where("method = ?", m)
	}

	var total int64
	q.Count(&total)

	var list []model.RechargeOrder
	q.Order("id desc").Offset((page - 1) * pageSize).Limit(pageSize).Find(&list)

	items := make([]gin.H, 0, len(list))
	for _, o := range list {
		paidAt := ""
		if o.PaidAt != nil {
			paidAt = o.PaidAt.Format("2006-01-02 15:04")
		}
		items = append(items, gin.H{
			"id":         o.OrderNo,
			"user":       o.UserName,
			"amount":     o.Amount,
			"method":     o.Method,
			"status":     o.Status,
			"created_at": o.CreatedAt.Format("2006-01-02 15:04"),
			"paid_at":    paidAt,
		})
	}
	c.JSON(http.StatusOK, model.SuccessResponse(gin.H{"items": items, "total": total}))
}

// MyList 我的充值订单（当前登录用户）：支持分页、订单号搜索、状态过滤
func (h *OrderHandler) MyList(c *gin.Context) {
	user := c.MustGet("user").(model.User)
	// 惰性取消已超时的待支付在线订单
	h.DB.Model(&model.RechargeOrder{}).
		Where("status = ? AND method = ? AND expires_at IS NOT NULL AND expires_at < ?",
			model.OrderPending, model.OrderMethodOnline, time.Now()).
		Update("status", model.OrderCancelled)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	q := h.DB.Model(&model.RechargeOrder{}).Where("user_id = ?", user.ID)
	if k := strings.TrimSpace(c.Query("keyword")); k != "" {
		q = q.Where("order_no LIKE ?", "%"+k+"%")
	}
	if s := c.Query("status"); s != "" {
		q = q.Where("status = ?", s)
	}

	var total int64
	q.Count(&total)

	var list []model.RechargeOrder
	q.Order("id desc").Offset((page - 1) * pageSize).Limit(pageSize).Find(&list)

	now := time.Now().Unix()
	items := make([]gin.H, 0, len(list))
	for _, o := range list {
		paidAt := ""
		if o.PaidAt != nil {
			paidAt = o.PaidAt.Format("2006-01-02 15:04")
		}
		var expiresAt int64
		if o.ExpiresAt != nil {
			expiresAt = o.ExpiresAt.Unix()
		}
		items = append(items, gin.H{
			"id":          o.OrderNo,
			"amount":      o.Amount,
			"method":      o.Method,
			"pay_channel": o.PayChannel,
			"status":      o.Status,
			"created_at":  o.CreatedAt.Format("2006-01-02 15:04"),
			"paid_at":     paidAt,
			"expires_at":  expiresAt,
			"server_now":  now,
		})
	}
	c.JSON(http.StatusOK, model.SuccessResponse(gin.H{"items": items, "total": total}))
}

type rechargeReq struct {
	Amount float64 `json:"amount" binding:"required,gt=0"`
}

// Recharge 后台充值（仅管理员）：给用户加金额并记一笔已支付的后台充值订单
func (h *OrderHandler) Recharge(c *gin.Context) {
	var user model.User
	if err := h.DB.First(&user, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, model.ErrorResponse(404, "用户不存在"))
		return
	}
	var req rechargeReq
	if err := c.ShouldBindJSON(&req); err != nil || req.Amount <= 0 {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "充值金额必须大于 0"))
		return
	}
	// 金额保留两位小数（舍弃多余位），且不低于系统设置的最低充值金额
	req.Amount = math.Floor(req.Amount*100) / 100
	min := h.Settings.Get().PayMinAmount
	if min < 0.01 {
		min = 0.01
	}
	if req.Amount < min {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, fmt.Sprintf("充值金额不能低于 %.2f 元", min)))
		return
	}

	orderNo, err := newOrderNo()
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, "充值失败"))
		return
	}
	now := time.Now()
	order := model.RechargeOrder{
		OrderNo:  orderNo,
		UserID:   user.ID,
		UserName: user.Name,
		Amount:   req.Amount,
		Method:   model.OrderMethodAdmin,
		Status:   model.OrderPaid,
		PaidAt:   &now,
	}
	err = h.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&order).Error; err != nil {
			return err
		}
		return tx.Model(&model.User{}).Where("id = ?", user.ID).
			Update("recharged", gorm.Expr("recharged + ?", req.Amount)).Error
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, "充值失败"))
		return
	}
	c.JSON(http.StatusOK, model.SuccessResponse(gin.H{
		"order_no":  order.OrderNo,
		"recharged": user.Recharged + req.Amount,
	}))
}

// 订单号：12 位大写字母+数字（拒绝采样保证均匀分布）
func newOrderNo() (string, error) {
	const chars = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	const limit = 256 - 256%len(chars)
	out := make([]byte, 0, 12)
	buf := make([]byte, 16)
	for len(out) < 12 {
		if _, err := rand.Read(buf); err != nil {
			return "", err
		}
		for _, v := range buf {
			if int(v) >= limit || len(out) >= 12 {
				continue
			}
			out = append(out, chars[int(v)%len(chars)])
		}
	}
	return string(out), nil
}

