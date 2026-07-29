package handler

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"vue-go-app/backend/internal/mailfetch"
	"vue-go-app/backend/internal/model"
	"vue-go-app/backend/internal/service"
	"vue-go-app/backend/internal/setting"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// errInsufficient 事务内余额不足的哨兵错误
var errInsufficient = errors.New("insufficient balance")

// ShopHandler 用户端商城：服务列表、购买取件权、我的取件权与按服务取件。
// 取件复用 mailfetch 拉件逻辑，但严格按 purchase 记录鉴权、发件人锁定为所购服务。
type ShopHandler struct {
	DB       *gorm.DB
	Store    *service.Store
	Settings *setting.Store
	MB       *MailboxHandler
}

func NewShopHandler(db *gorm.DB, store *service.Store, st *setting.Store, mb *MailboxHandler) *ShopHandler {
	return &ShopHandler{DB: db, Store: store, Settings: st, MB: mb}
}

// Services 购买面板的服务列表：只返上架服务，库存档位实时统计（复用后台口径），
// 附带取件单价（priceOurs）。
func (h *ShopHandler) Services(c *gin.Context) {
	list, err := h.Store.List()
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, "加载失败"))
		return
	}
	counts := h.Store.AvailableCounts(list)
	items := make([]gin.H, 0, len(list))
	for _, s := range list {
		if s.Status != model.ServiceActive {
			continue
		}
		items = append(items, gin.H{
			"id":        s.ID,
			"name":      s.Name,
			"logo":      s.Logo,
			"stock":     stockLevel(counts[s.ID]),
			"available": counts[s.ID],
		})
	}
	c.JSON(http.StatusOK, model.SuccessResponse(gin.H{
		"items": items,
		"price": h.Settings.Get().PriceOurs,
	}))
}

// Showcase 首页公开橱窗：无需登录，返回上架服务的名称/Logo/库存档位与已售取件权数。
func (h *ShopHandler) Showcase(c *gin.Context) {
	list, err := h.Store.List()
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, "加载失败"))
		return
	}
	counts := h.Store.AvailableCounts(list)
	sold := map[string]int64{}
	var rows []struct {
		ServiceName string
		N           int64
	}
	h.DB.Model(&model.Purchase{}).Select("service_name, COUNT(*) AS n").Group("service_name").Scan(&rows)
	for _, r := range rows {
		sold[r.ServiceName] = r.N
	}
	items := make([]gin.H, 0, len(list))
	for _, s := range list {
		if s.Status != model.ServiceActive {
			continue
		}
		items = append(items, gin.H{
			"name":  s.Name,
			"logo":  s.Logo,
			"stock": stockLevel(counts[s.ID]),
			"sold":  sold[s.Name],
		})
	}
	c.JSON(http.StatusOK, model.SuccessResponse(gin.H{"items": items}))
}

type buyReq struct {
	ServiceID uint `json:"service_id" binding:"required"`
}

// Buy 购买某服务的取件权：验活挑一个可用邮箱（死的标记失效换下一个，直到有活的），
// 扣积分并写购买记录；(mailbox_id, service_name) 唯一索引保证同邮箱同服务只卖一次。
func (h *ShopHandler) Buy(c *gin.Context) {
	user := c.MustGet("user").(model.User)
	var req buyReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "参数格式不正确"))
		return
	}
	svc, err := h.Store.Get(req.ServiceID)
	if err != nil {
		c.JSON(http.StatusNotFound, model.ErrorResponse(404, "服务不存在"))
		return
	}
	if svc.Status != model.ServiceActive {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "该服务已下架"))
		return
	}

	cost := h.Settings.Get().PriceOurs
	if cost < 0 {
		cost = 0
	}
	// 先拦一次余额（真正扣减时再原子校验，防并发超扣）
	var cur model.User
	if err := h.DB.Select("recharged").First(&cur, user.ID).Error; err != nil {
		c.JSON(http.StatusUnauthorized, model.ErrorResponse(401, "用户不存在"))
		return
	}
	if cur.Recharged < cost {
		c.JSON(http.StatusPaymentRequired, model.ErrorResponse(402, "余额不足，请先充值"))
		return
	}

	tried := make([]uint, 0, 8)
	for {
		// 挑一个 active 且尚未开通该服务的邮箱
		var mb model.Mailbox
		q := h.DB.Where("status = ? AND NOT jsonb_exists(services::jsonb, ?)", model.MailboxActive, svc.Name)
		if len(tried) > 0 {
			q = q.Where("id NOT IN ?", tried)
		}
		if err := q.Order("random()").First(&mb).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				c.JSON(http.StatusConflict, model.ErrorResponse(409, "该服务暂时无可用邮箱，请稍后再试"))
				return
			}
			c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, "购买失败"))
			return
		}
		tried = append(tried, mb.ID)

		// 验活：死的已被标记失效，换下一个
		if !h.MB.VerifyMailbox(mb.ID) {
			continue
		}

		// 扣积分 + 记购买 + 把服务写进邮箱（同一事务，任一步失败全回滚）
		p := model.Purchase{
			UserID: user.ID, UserName: user.Name,
			ServiceID: svc.ID, ServiceName: svc.Name,
			MailboxID: mb.ID, Email: mb.Email,
		}
		conflict := false
		txErr := h.DB.Transaction(func(tx *gorm.DB) error {
			if e := tx.Create(&p).Error; e != nil {
				conflict = true // 多为唯一索引冲突（并发买到同一邮箱），换下一个
				return e
			}
			res := tx.Model(&model.User{}).Where("id = ? AND recharged >= ?", user.ID, cost).
				Update("recharged", gorm.Expr("recharged - ?", cost))
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected == 0 {
				return errInsufficient
			}
			// 数据库端原子追加，避免并发读改写覆盖丢失其他服务标记
			mark := tx.Exec(
				`UPDATE mailboxes SET services = (services::jsonb || to_jsonb(?::text))::text
				 WHERE id = ? AND NOT jsonb_exists(services::jsonb, ?)`,
				svc.Name, mb.ID, svc.Name)
			if mark.Error != nil {
				return mark.Error
			}
			if mark.RowsAffected == 0 {
				conflict = true // 标记已存在：并发下同服务已卖出，换下一个邮箱
				return errors.New("service already marked")
			}
			return nil
		})
		if txErr != nil {
			if errors.Is(txErr, errInsufficient) {
				c.JSON(http.StatusPaymentRequired, model.ErrorResponse(402, "余额不足，请先充值"))
				return
			}
			if conflict {
				continue
			}
			c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, "购买失败"))
			return
		}

		// 余额以扣减后的库内实值为准，避免并发购买时展示偏高
		balance := cur.Recharged - cost
		var after model.User
		if e := h.DB.Select("recharged").First(&after, user.ID).Error; e == nil {
			balance = after.Recharged
		}
		c.JSON(http.StatusOK, model.SuccessResponse(gin.H{
			"item": gin.H{
				"id":         p.ID,
				"email":      p.Email,
				"service":    p.ServiceName,
				"logo":       svc.Logo,
				"status":     "active",
				"created_at": p.CreatedAt.Format("2006-01-02 15:04"),
			},
			"balance": balance,
		}))
		return
	}
}

// MyPurchases 我的取件权：分页 10 条、最新在前，支持关键词与状态过滤。
// 状态直接取自邮箱表——邮箱失效则取件权显示已过期。
func (h *ShopHandler) MyPurchases(c *gin.Context) {
	user := c.MustGet("user").(model.User)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}
	keyword := strings.TrimSpace(c.Query("keyword"))
	status := strings.TrimSpace(c.Query("status"))

	const eff = "CASE WHEN m.status = 'active' THEN 'active' ELSE 'expired' END"
	q := h.DB.Table("purchases AS p").
		Joins("LEFT JOIN mailboxes m ON m.id = p.mailbox_id").
		Where("p.user_id = ?", user.ID)
	if keyword != "" {
		like := "%" + keyword + "%"
		q = q.Where("p.email ILIKE ? OR p.service_name ILIKE ?", like, like)
	}
	if status != "" {
		q = q.Where(eff+" = ?", status)
	}
	var total int64
	q.Count(&total)

	type row struct {
		ID          uint
		ServiceName string
		Email       string
		Status      string
		CreatedAt   time.Time
	}
	var rows []row
	q.Select("p.id AS id, p.service_name AS service_name, p.email AS email, " + eff + " AS status, p.created_at AS created_at").
		Order("p.id desc").Offset((page - 1) * pageSize).Limit(pageSize).Scan(&rows)

	logos := map[string]string{}
	var services []model.Service
	h.DB.Select("name, logo").Find(&services)
	for _, s := range services {
		logos[s.Name] = s.Logo
	}
	items := make([]gin.H, 0, len(rows))
	for _, r := range rows {
		items = append(items, gin.H{
			"id":         r.ID,
			"email":      r.Email,
			"service":    r.ServiceName,
			"logo":       logos[r.ServiceName],
			"status":     r.Status,
			"created_at": r.CreatedAt.Format("2006-01-02 15:04"),
		})
	}
	c.JSON(http.StatusOK, model.SuccessResponse(gin.H{"items": items, "total": total}))
}

// ownedActive 载入当前用户拥有的取件权，返回对应邮箱与所购服务。
// 校验所有权与邮箱状态（以邮箱管理表 mailboxes.status 为准），杜绝越权取件。
func (h *ShopHandler) ownedActive(c *gin.Context) (model.Mailbox, model.Service, bool) {
	user := c.MustGet("user").(model.User)
	var p model.Purchase
	if err := h.DB.First(&p, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, model.ErrorResponse(404, "取件权不存在"))
		return model.Mailbox{}, model.Service{}, false
	}
	if p.UserID != user.ID {
		c.JSON(http.StatusForbidden, model.ErrorResponse(403, "无权访问该取件权"))
		return model.Mailbox{}, model.Service{}, false
	}
	var mb model.Mailbox
	if err := h.DB.First(&mb, p.MailboxID).Error; err != nil {
		c.JSON(http.StatusNotFound, model.ErrorResponse(404, "邮箱不存在"))
		return model.Mailbox{}, model.Service{}, false
	}
	if mb.Status != model.MailboxActive {
		c.JSON(http.StatusForbidden, model.ErrorResponse(403, "该邮箱已失效，无法取件"))
		return model.Mailbox{}, model.Service{}, false
	}
	// 服务被删除或未配置发件人时拒绝取件，否则发件人过滤为空会放行全部邮件
	var svc model.Service
	if err := h.DB.Where("name = ?", p.ServiceName).First(&svc).Error; err != nil || svc.SenderEmail == "" {
		c.JSON(http.StatusForbidden, model.ErrorResponse(403, "该服务已删除或配置缺失，无法取件"))
		return model.Mailbox{}, model.Service{}, false
	}
	return mb, svc, true
}

// Messages 取件：拉所购邮箱邮件头部，支持分页；发件人锁定为所购服务的发件地址。
func (h *ShopHandler) Messages(c *gin.Context) {
	mb, svc, ok := h.ownedActive(c)
	if !ok {
		return
	}
	sender := svc.SenderEmail
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 50 {
		pageSize = 20
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 25*time.Second)
	defer cancel()
	msgs, hasMore, err := h.MB.Fetch.ListMessages(ctx, mailfetch.Account{
		Email: mb.Email, ClientID: mb.PlainClientID(), RefreshToken: mb.PlainRefreshToken(),
	}, pageSize, (page-1)*pageSize, sender)
	if err != nil {
		// 仅凭据失效才回写状态；网络错误只提示，不杀邮箱
		if errors.Is(err, mailfetch.ErrAuthFailed) {
			h.DB.Model(&model.Mailbox{}).Where("id = ?", mb.ID).Update("status", model.MailboxExpired)
			c.JSON(http.StatusBadGateway, model.ErrorResponse(502, "取件失败，邮箱可能已失效"))
			return
		}
		c.JSON(http.StatusBadGateway, model.ErrorResponse(502, "网络错误，请稍后重试"))
		return
	}
	c.JSON(http.StatusOK, model.SuccessResponse(gin.H{"items": msgs, "has_more": hasMore, "page": page}))
}

// MessageDetail 取单封邮件完整正文，并校验发件人属于所购服务，防止越权拉取其它邮件。
func (h *ShopHandler) MessageDetail(c *gin.Context) {
	mb, svc, ok := h.ownedActive(c)
	if !ok {
		return
	}
	sender := svc.SenderEmail
	ctx, cancel := context.WithTimeout(c.Request.Context(), 25*time.Second)
	defer cancel()
	msg, err := h.MB.Fetch.GetMessage(ctx, mailfetch.Account{
		Email: mb.Email, ClientID: mb.PlainClientID(), RefreshToken: mb.PlainRefreshToken(),
	}, c.Param("msgId"))
	if err != nil {
		c.JSON(http.StatusBadGateway, model.ErrorResponse(502, "读取邮件失败"))
		return
	}
	if sender != "" && !strings.EqualFold(msg.From, sender) {
		c.JSON(http.StatusForbidden, model.ErrorResponse(403, "无权查看该邮件"))
		return
	}
	c.JSON(http.StatusOK, model.SuccessResponse(msg))
}

// Codes 取验证码：取所购邮箱（含垃圾箱）最新一封来信，用服务配置的 code_regex 提取验证码。
// 无邮件返回空对象；有邮件但匹配不到验证码时 code 为空字符串。
func (h *ShopHandler) Codes(c *gin.Context) {
	mb, svc, ok := h.ownedActive(c)
	if !ok {
		return
	}
	acc := mailfetch.Account{Email: mb.Email, ClientID: mb.PlainClientID(), RefreshToken: mb.PlainRefreshToken()}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 25*time.Second)
	defer cancel()
	// 按发件人过滤时 Graph 不允许排序，多取几封在本地挑最新的
	msgs, _, err := h.MB.Fetch.ListMessages(ctx, acc, 10, 0, svc.SenderEmail)
	if err != nil {
		// 仅凭据失效才回写状态；网络错误只提示，不杀邮箱
		if errors.Is(err, mailfetch.ErrAuthFailed) {
			h.DB.Model(&model.Mailbox{}).Where("id = ?", mb.ID).Update("status", model.MailboxExpired)
			c.JSON(http.StatusBadGateway, model.ErrorResponse(502, "取件失败，邮箱可能已失效"))
			return
		}
		c.JSON(http.StatusBadGateway, model.ErrorResponse(502, "网络错误，请稍后重试"))
		return
	}
	if len(msgs) == 0 {
		c.JSON(http.StatusOK, model.SuccessResponse(gin.H{}))
		return
	}
	latest := msgs[0]
	for _, m := range msgs[1:] {
		if m.ReceivedAt.After(latest.ReceivedAt) {
			latest = m
		}
	}
	code := ""
	if re, e := regexp.Compile(svc.CodeRegex); e == nil && svc.CodeRegex != "" {
		code = re.FindString(latest.Subject)
		if code == "" {
			code = re.FindString(latest.Preview)
		}
		if code == "" {
			if full, e := h.MB.Fetch.GetMessage(ctx, acc, latest.ID); e == nil {
				code = re.FindString(full.Text)
			}
		}
	}
	c.JSON(http.StatusOK, model.SuccessResponse(gin.H{
		"id":          latest.ID,
		"from":        latest.From,
		"code":        code,
		"received_at": latest.ReceivedAt,
	}))
}

// Stream SSE 实时推送新邮件，发件人锁定为所购服务的发件地址。
func (h *ShopHandler) Stream(c *gin.Context) {
	mb, svc, ok := h.ownedActive(c)
	if !ok {
		return
	}
	sender := svc.SenderEmail
	streamMail(c, h.MB.Fetch, mailfetch.Account{
		Email: mb.Email, ClientID: mb.PlainClientID(), RefreshToken: mb.PlainRefreshToken(),
	}, sender)
}



