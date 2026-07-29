package handler

import (
	"fmt"
	"log"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"vue-go-app/backend/internal/model"
	"vue-go-app/backend/internal/pay"
	"vue-go-app/backend/internal/setting"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// PayHandler 在线充值（易支付）：下单、订单状态、继续支付、长轮询等待结果、异步通知
type PayHandler struct {
	DB       *gorm.DB
	Settings *setting.Store
	Hub      *pay.Hub
}

func NewPayHandler(db *gorm.DB, st *setting.Store) *PayHandler {
	return &PayHandler{DB: db, Settings: st, Hub: pay.NewHub()}
}

func (h *PayHandler) epay() (*pay.Epay, model.AppSettings) {
	s := h.Settings.Get()
	return &pay.Epay{APIBase: s.PayApiURL, PID: s.PayPid, Key: s.PayKey}, s
}

// 异步通知回调地址：优先用后台配置的站点 URL（X-Forwarded-* 可被伪造，不作为依据），
// 未配置时退化为当前请求的 Host
func (h *PayHandler) notifyBase(c *gin.Context) string {
	if u := strings.TrimRight(strings.TrimSpace(h.Settings.Get().SiteURL), "/"); u != "" {
		return u
	}
	scheme := "http"
	if c.Request.TLS != nil {
		scheme = "https"
	}
	return scheme + "://" + c.Request.Host
}

func payOrderJSON(o *model.RechargeOrder) gin.H {
	var expiresAt int64
	if o.ExpiresAt != nil {
		expiresAt = o.ExpiresAt.Unix()
	}
	return gin.H{
		"id":          o.OrderNo,
		"amount":      o.Amount,
		"pay_channel": o.PayChannel,
		"status":      o.Status,
		"pay_info":    o.PayInfo,
		"pay_kind":    o.PayKind,
		"created_at":  o.CreatedAt.Format("2006-01-02 15:04"),
		"expires_at":  expiresAt,
		"server_now":  time.Now().Unix(),
	}
}

// cancelExpired 惰性取消已超时的待支付在线订单
func (h *PayHandler) cancelExpired() {
	h.DB.Model(&model.RechargeOrder{}).
		Where("status = ? AND method = ? AND expires_at IS NOT NULL AND expires_at < ?",
			model.OrderPending, model.OrderMethodOnline, time.Now()).
		Update("status", model.OrderCancelled)
}

type payCreateReq struct {
	Amount  float64 `json:"amount" binding:"required,gt=0"`
	Channel string  `json:"channel" binding:"required"`
}

// Create 下单：校验配置与金额，写入待支付订单并向易支付发起下单
func (h *PayHandler) Create(c *gin.Context) {
	user := c.MustGet("user").(model.User)
	var req payCreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "请求参数不正确"))
		return
	}
	client, s := h.epay()
	if !s.PayEnabled {
		c.JSON(http.StatusForbidden, model.ErrorResponse(403, "在线充值已关闭"))
		return
	}
	if client.APIBase == "" || client.PID == "" || client.Key == "" {
		c.JSON(http.StatusServiceUnavailable, model.ErrorResponse(503, "支付未配置，请联系管理员"))
		return
	}
	if (req.Channel != "wxpay" && req.Channel != "alipay") ||
		(req.Channel == "wxpay" && !s.PayWechat) || (req.Channel == "alipay" && !s.PayAlipay) {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "不支持的支付方式"))
		return
	}
	req.Amount = math.Floor(req.Amount*100) / 100
	min := s.PayMinAmount
	if min < 0.01 {
		min = 0.01
	}
	if req.Amount < min {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, fmt.Sprintf("充值金额不能低于 %.2f 元", min)))
		return
	}

	// 先向易支付下单拿二维码，成功后才落库创建订单，避免产生无效的已取消订单
	orderNo, err := newOrderNo()
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, "创建订单失败"))
		return
	}
	res, err := client.Create(c.Request.Context(), pay.CreateReq{
		OutTradeNo: orderNo,
		Type:       req.Channel,
		Name:       fmt.Sprintf("余额充值 %.2f 元", req.Amount),
		Money:      strconv.FormatFloat(req.Amount, 'f', 2, 64),
		NotifyURL:  h.notifyBase(c) + "/api/pay/notify",
		ReturnURL:  h.notifyBase(c) + "/orders",
		ClientIP:   c.ClientIP(),
	})
	if err != nil {
		c.JSON(http.StatusBadGateway, model.ErrorResponse(502, "发起支付失败："+err.Error()))
		return
	}
	expires := time.Now().Add(model.OrderTTL)
	order := model.RechargeOrder{
		OrderNo:    orderNo,
		UserID:     user.ID,
		UserName:   user.Name,
		Amount:     req.Amount,
		Method:     model.OrderMethodOnline,
		PayChannel: req.Channel,
		TradeNo:    res.TradeNo,
		PayInfo:    res.PayInfo,
		PayKind:    res.PayKind,
		Status:     model.OrderPending,
		ExpiresAt:  &expires,
	}
	if err := h.DB.Create(&order).Error; err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, "创建订单失败"))
		return
	}
	c.JSON(http.StatusOK, model.SuccessResponse(payOrderJSON(&order)))
}

// Get 查询自己的订单状态（弹窗轮询兜底）
func (h *PayHandler) Get(c *gin.Context) {
	user := c.MustGet("user").(model.User)
	h.cancelExpired()
	var order model.RechargeOrder
	if err := h.DB.Where("order_no = ? AND user_id = ?", c.Param("orderNo"), user.ID).
		First(&order).Error; err != nil {
		c.JSON(http.StatusNotFound, model.ErrorResponse(404, "订单不存在"))
		return
	}
	c.JSON(http.StatusOK, model.SuccessResponse(payOrderJSON(&order)))
}

// Continue 继续支付：待支付且未过期直接复用原二维码；已过期/已取消则按原金额与方式重新下单
func (h *PayHandler) Continue(c *gin.Context) {
	user := c.MustGet("user").(model.User)
	h.cancelExpired()
	var order model.RechargeOrder
	if err := h.DB.Where("order_no = ? AND user_id = ? AND method = ?",
		c.Param("orderNo"), user.ID, model.OrderMethodOnline).First(&order).Error; err != nil {
		c.JSON(http.StatusNotFound, model.ErrorResponse(404, "订单不存在"))
		return
	}
	if order.Status == model.OrderPaid {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "订单已支付"))
		return
	}
	if order.Status == model.OrderPending && order.PayInfo != "" &&
		order.ExpiresAt != nil && time.Now().Before(*order.ExpiresAt) {
		c.JSON(http.StatusOK, model.SuccessResponse(payOrderJSON(&order)))
		return
	}

	// 已过期/已取消：easypay 的商户订单号不能复用，按原金额重新下单（新订单号）
	client, s := h.epay()
	if !s.PayEnabled {
		c.JSON(http.StatusForbidden, model.ErrorResponse(403, "在线充值已关闭"))
		return
	}
	if client.APIBase == "" || client.PID == "" || client.Key == "" {
		c.JSON(http.StatusServiceUnavailable, model.ErrorResponse(503, "支付未配置，请联系管理员"))
		return
	}
	// 先向易支付下单拿二维码，成功后才落库创建新订单
	orderNo, err := newOrderNo()
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, "创建订单失败"))
		return
	}
	res, err := client.Create(c.Request.Context(), pay.CreateReq{
		OutTradeNo: orderNo,
		Type:       order.PayChannel,
		Name:       fmt.Sprintf("余额充值 %.2f 元", order.Amount),
		Money:      strconv.FormatFloat(order.Amount, 'f', 2, 64),
		NotifyURL:  h.notifyBase(c) + "/api/pay/notify",
		ReturnURL:  h.notifyBase(c) + "/orders",
		ClientIP:   c.ClientIP(),
	})
	if err != nil {
		c.JSON(http.StatusBadGateway, model.ErrorResponse(502, "发起支付失败："+err.Error()))
		return
	}
	expires := time.Now().Add(model.OrderTTL)
	fresh := model.RechargeOrder{
		OrderNo:    orderNo,
		UserID:     user.ID,
		UserName:   user.Name,
		Amount:     order.Amount,
		Method:     model.OrderMethodOnline,
		PayChannel: order.PayChannel,
		TradeNo:    res.TradeNo,
		PayInfo:    res.PayInfo,
		PayKind:    res.PayKind,
		Status:     model.OrderPending,
		ExpiresAt:  &expires,
	}
	if err := h.DB.Create(&fresh).Error; err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, "创建订单失败"))
		return
	}
	c.JSON(http.StatusOK, model.SuccessResponse(payOrderJSON(&fresh)))
}

// Wait 长轮询等待支付结果：挂起请求不回复，直到到账回 paid、超时置取消回 cancelled
// （最长挂到订单过期）；客户端手动关闭弹窗时 abort 请求即断开。
func (h *PayHandler) Wait(c *gin.Context) {
	user := c.MustGet("user").(model.User)
	var order model.RechargeOrder
	if err := h.DB.Where("order_no = ? AND user_id = ?", c.Param("orderNo"), user.ID).
		First(&order).Error; err != nil {
		c.JSON(http.StatusNotFound, model.ErrorResponse(404, "订单不存在"))
		return
	}

	respond := func(status string) {
		c.JSON(http.StatusOK, model.SuccessResponse(gin.H{"order": order.OrderNo, "status": status}))
	}

	// 已是终态：直接回复
	switch order.Status {
	case model.OrderPaid:
		respond("paid")
		return
	case model.OrderCancelled:
		respond("cancelled")
		return
	}

	events := h.Hub.Subscribe(order.OrderNo)
	defer h.Hub.Unsubscribe(order.OrderNo, events)

	var expire <-chan time.Time
	if order.ExpiresAt != nil {
		expire = time.After(time.Until(*order.ExpiresAt))
	}
	fallback := time.NewTicker(5 * time.Second) // 兜底查库，防止通知事件丢失
	defer fallback.Stop()

	for {
		select {
		case ev := <-events:
			respond(ev)
			return
		case <-expire:
			// 超时：置为已取消并通知所有等待者
			h.DB.Model(&model.RechargeOrder{}).
				Where("order_no = ? AND status = ?", order.OrderNo, model.OrderPending).
				Update("status", model.OrderCancelled)
			h.Hub.Publish(order.OrderNo, "cancelled")
			respond("cancelled")
			return
		case <-fallback.C:
			var cur model.RechargeOrder
			if h.DB.Where("order_no = ?", order.OrderNo).First(&cur).Error == nil &&
				cur.Status != model.OrderPending {
				if cur.Status == model.OrderPaid {
					respond("paid")
				} else {
					respond("cancelled")
				}
				return
			}
		case <-c.Request.Context().Done():
			// 客户端断开（手动关闭弹窗 / 网络中断）
			return
		}
	}
}

// Notify 易支付异步通知（无需登录）：验签且 trade_status=TRADE_SUCCESS 即到账。
// 返回 success 告知支付平台停止重试。
func (h *PayHandler) Notify(c *gin.Context) {
	params := map[string]string{}
	for k, v := range c.Request.URL.Query() {
		if len(v) > 0 {
			params[k] = v[0]
		}
	}
	client, _ := h.epay()
	if client.Key == "" || !client.VerifyNotify(params) {
		c.String(http.StatusOK, "fail")
		return
	}
	if params["trade_status"] != "TRADE_SUCCESS" {
		c.String(http.StatusOK, "success")
		return
	}
	orderNo := params["out_trade_no"]
	var order model.RechargeOrder
	if err := h.DB.Where("order_no = ? AND method = ?", orderNo, model.OrderMethodOnline).
		First(&order).Error; err != nil {
		c.String(http.StatusOK, "fail")
		return
	}
	if order.Status == model.OrderPaid {
		c.String(http.StatusOK, "success")
		return
	}
	// 金额校验：按分比较，通知金额不能小于订单金额
	if money, err := strconv.ParseFloat(params["money"], 64); err != nil ||
		int64(math.Round(money*100)) < int64(math.Round(order.Amount*100)) {
		log.Printf("⚠️ 支付通知金额异常 order=%s money=%s", orderNo, params["money"])
		c.String(http.StatusOK, "fail")
		return
	}

	now := time.Now()
	err := h.DB.Transaction(func(tx *gorm.DB) error {
		// 二次校验状态，防止并发重复到账（迟到的通知对已取消订单同样到账）
		res := tx.Model(&model.RechargeOrder{}).
			Where("order_no = ? AND status <> ?", orderNo, model.OrderPaid).
			Updates(map[string]any{
				"status":   model.OrderPaid,
				"paid_at":  &now,
				"trade_no": strings.TrimSpace(params["trade_no"]),
			})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return nil // 已被其他通知处理
		}
		return tx.Model(&model.User{}).Where("id = ?", order.UserID).
			Update("recharged", gorm.Expr("recharged + ?", order.Amount)).Error
	})
	if err != nil {
		c.String(http.StatusOK, "fail")
		return
	}
	h.Hub.Publish(orderNo, "paid")
	c.String(http.StatusOK, "success")
}

