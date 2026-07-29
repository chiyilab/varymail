package handler

import (
	"net/http"
	"time"

	"vue-go-app/backend/internal/model"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type DashboardHandler struct {
	DB *gorm.DB
}

func NewDashboardHandler(db *gorm.DB) *DashboardHandler {
	return &DashboardHandler{DB: db}
}

// Get 仪表盘统计（仅管理员）：用户/邮箱池/服务/取件权总量、今日与近 14 天充值、热门服务、最近订单
func (h *DashboardHandler) Get(c *gin.Context) {
	now := time.Now().In(cstZone)
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	yesterdayStart := todayStart.AddDate(0, 0, -1)

	// 用户
	var totalUsers, activeUsers, todayUsers int64
	h.DB.Model(&model.User{}).Count(&totalUsers)
	h.DB.Model(&model.User{}).Where("status = ?", "active").Count(&activeUsers)
	h.DB.Model(&model.User{}).Where("created_at >= ?", todayStart).Count(&todayUsers)

	// 邮箱池
	var boxTotal, boxActive, boxExpired, boxValidating int64
	h.DB.Model(&model.Mailbox{}).Count(&boxTotal)
	h.DB.Model(&model.Mailbox{}).Where("status = ?", model.MailboxActive).Count(&boxActive)
	h.DB.Model(&model.Mailbox{}).Where("status = ?", model.MailboxExpired).Count(&boxExpired)
	h.DB.Model(&model.Mailbox{}).Where("status = ?", model.MailboxValidating).Count(&boxValidating)

	// 服务
	var svcTotal, svcActive int64
	h.DB.Model(&model.Service{}).Count(&svcTotal)
	h.DB.Model(&model.Service{}).Where("status = ?", model.ServiceActive).Count(&svcActive)

	// 取件权
	var purActive, purExpired, todayPurchases int64
	h.DB.Table("purchases AS p").Joins("LEFT JOIN mailboxes m ON m.id = p.mailbox_id").
		Where("m.status = ?", model.MailboxActive).Count(&purActive)
	h.DB.Table("purchases AS p").Joins("LEFT JOIN mailboxes m ON m.id = p.mailbox_id").
		Where("m.status IS NULL OR m.status <> ?", model.MailboxActive).Count(&purExpired)
	h.DB.Model(&model.Purchase{}).Where("created_at >= ?", todayStart).Count(&todayPurchases)

	// 充值：今日 / 昨日 / 累计（仅已支付）
	paid := h.DB.Model(&model.RechargeOrder{}).Where("status = ?", model.OrderPaid)
	var todayAmount, yesterdayAmount, totalAmount float64
	var todayOrders int64
	paid.Session(&gorm.Session{}).Where("paid_at >= ?", todayStart).Count(&todayOrders)
	paid.Session(&gorm.Session{}).Select("COALESCE(SUM(amount),0)").Where("paid_at >= ?", todayStart).Scan(&todayAmount)
	paid.Session(&gorm.Session{}).Select("COALESCE(SUM(amount),0)").Where("paid_at >= ? AND paid_at < ?", yesterdayStart, todayStart).Scan(&yesterdayAmount)
	paid.Session(&gorm.Session{}).Select("COALESCE(SUM(amount),0)").Scan(&totalAmount)

	// 近 14 天每日充值趋势（已支付，按支付日期分组）
	trendStart := todayStart.AddDate(0, 0, -13)
	var rows []struct {
		D      time.Time
		Amount float64
		Orders int64
	}
	h.DB.Model(&model.RechargeOrder{}).
		Select("date(paid_at) AS d, COALESCE(SUM(amount),0) AS amount, COUNT(*) AS orders").
		Where("status = ? AND paid_at >= ?", model.OrderPaid, trendStart).
		Group("date(paid_at)").Scan(&rows)
	byDay := map[string]struct {
		Amount float64
		Orders int64
	}{}
	for _, r := range rows {
		byDay[r.D.Format("2006-01-02")] = struct {
			Amount float64
			Orders int64
		}{r.Amount, r.Orders}
	}
	trend := make([]gin.H, 0, 14)
	for i := 0; i < 14; i++ {
		d := trendStart.AddDate(0, 0, i)
		v := byDay[d.Format("2006-01-02")]
		trend = append(trend, gin.H{
			"day":    d.Format("01-02"),
			"amount": v.Amount,
			"orders": v.Orders,
		})
	}

	// 热门服务：按取件权购买数排名 top 5
	var top []struct {
		ServiceName string
		Count       int64
	}
	h.DB.Model(&model.Purchase{}).
		Select("service_name, COUNT(*) AS count").
		Group("service_name").Order("count desc").Limit(5).Scan(&top)
	logos := map[string]string{}
	var services []model.Service
	h.DB.Select("name, logo").Find(&services)
	for _, s := range services {
		logos[s.Name] = s.Logo
	}
	topServices := make([]gin.H, 0, len(top))
	for _, t := range top {
		topServices = append(topServices, gin.H{
			"name":  t.ServiceName,
			"logo":  logos[t.ServiceName],
			"count": t.Count,
		})
	}

	// 最近充值订单
	var recent []model.RechargeOrder
	h.DB.Order("id desc").Limit(5).Find(&recent)
	recentOrders := make([]gin.H, 0, len(recent))
	for _, o := range recent {
		recentOrders = append(recentOrders, gin.H{
			"id":         o.OrderNo,
			"user":       o.UserName,
			"amount":     o.Amount,
			"status":     o.Status,
			"created_at": fmtCST(o.CreatedAt, "2006-01-02 15:04:05"),
		})
	}

	c.JSON(http.StatusOK, model.SuccessResponse(gin.H{
		"users":     gin.H{"total": totalUsers, "active": activeUsers, "today": todayUsers},
		"mailboxes": gin.H{"total": boxTotal, "active": boxActive, "expired": boxExpired, "validating": boxValidating},
		"services":  gin.H{"total": svcTotal, "active": svcActive},
		"purchases": gin.H{"active": purActive, "expired": purExpired, "today": todayPurchases},
		"orders": gin.H{
			"today_amount":     todayAmount,
			"today_orders":     todayOrders,
			"yesterday_amount": yesterdayAmount,
			"total_amount":     totalAmount,
		},
		"trend":         trend,
		"top_services":  topServices,
		"recent_orders": recentOrders,
	}))
}
