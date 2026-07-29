package router

import (
	"os"
	"path/filepath"
	"strings"

	"vue-go-app/backend/internal/handler"
	"vue-go-app/backend/internal/mail"
	"vue-go-app/backend/internal/middleware"
	"vue-go-app/backend/internal/service"
	"vue-go-app/backend/internal/setting"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// Setup 注册路由。额外返回邮箱 handler，供 main 启动定时验活（共用同一个 SSE Hub）
func Setup(db *gorm.DB, rdb *redis.Client, jwtSecret string, st *setting.Store, mailer *mail.Sender) (*gin.Engine, *handler.MailboxHandler) {
	r := gin.Default()
	// 只信任本机反代（Nginx），其设置的 X-Forwarded-For 才被采信，防外部伪造
	_ = r.SetTrustedProxies([]string{"127.0.0.1"})

	// Middleware
	r.Use(middleware.CORS())

	// Handlers
	healthHandler := handler.NewHealthHandler(db, rdb)
	userHandler := handler.NewUserHandler(db)
	authHandler := handler.NewAuthHandler(db, rdb, jwtSecret, mailer, st)
	settingHandler := handler.NewSettingHandler(st, mailer)
	accountHandler := handler.NewAccountHandler(db, rdb, jwtSecret)
	mailboxHandler := handler.NewMailboxHandler(db)
	serviceStore := service.NewStore(db, rdb)
	serviceHandler := handler.NewServiceHandler(serviceStore)
	orderHandler := handler.NewOrderHandler(db, st)
	purchaseHandler := handler.NewPurchaseHandler(db)
	shopHandler := handler.NewShopHandler(db, serviceStore, st, mailboxHandler)
	dashboardHandler := handler.NewDashboardHandler(db)
	payHandler := handler.NewPayHandler(db, st)
	noticeHandler := handler.NewNoticeHandler(db, st)

	// Routes
	api := r.Group("/api")
	{
		// Health
		api.GET("/health", healthHandler.Check)

		// 公开站点配置（前台读取站点信息 / 注册开关等，不含敏感项）
		api.GET("/site-config", settingHandler.SiteConfig)

		// Auth
		auth := api.Group("/auth")
		{
			auth.POST("/send-code", authHandler.SendCode)
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
			auth.POST("/reset-password", authHandler.ResetPassword)
			auth.POST("/logout", middleware.RequireAuth(db, rdb, jwtSecret), authHandler.Logout)
			auth.GET("/me", middleware.RequireAuth(db, rdb, jwtSecret), authHandler.Me)
		}

		// 当前登录用户的自助操作（改密码、API Key）
		me := api.Group("/me", middleware.RequireAuth(db, rdb, jwtSecret))
		{
			me.PUT("/password", accountHandler.ChangePassword)
			me.GET("/apikey", accountHandler.GetAPIKey)
			me.POST("/apikey", accountHandler.RegenAPIKey)
			// 公告与已读状态
			me.GET("/notice", noticeHandler.Get)
			me.POST("/notice/seen", noticeHandler.Seen)
		}

		// Stats（仅管理员，后台用户管理统计卡用）
		api.GET("/stats", middleware.RequireAuth(db, rdb, jwtSecret), middleware.RequireAdmin(), userHandler.GetStats)

		// 系统设置（仅管理员）
		settings := api.Group("/settings", middleware.RequireAuth(db, rdb, jwtSecret), middleware.RequireAdmin())
		{
			settings.GET("", settingHandler.Get)
			settings.PUT("", settingHandler.Update)
			settings.POST("/test-mail", settingHandler.TestMail)
		}

		// 邮箱管理（仅管理员）
		mailboxes := api.Group("/mailboxes", middleware.RequireAuth(db, rdb, jwtSecret), middleware.RequireAdmin())
		{
			mailboxes.GET("", mailboxHandler.List)
			mailboxes.POST("/import", mailboxHandler.Import)
			// SSE 监听导入/重验邮箱的验证状态（fetch 流式读取，Authorization Bearer 头鉴权）
			mailboxes.GET("/status-stream", mailboxHandler.StatusStream)
			mailboxes.POST("/batch-delete", mailboxHandler.BatchDelete)
			mailboxes.DELETE("/:id", mailboxHandler.Delete)
			mailboxes.GET("/:id/services", mailboxHandler.Services)
			mailboxes.GET("/:id/messages", mailboxHandler.Messages)
			// SSE 实时新邮件（放 /:id/stream，避免与 /:id/messages/:msgId 路由冲突）
			mailboxes.GET("/:id/stream", mailboxHandler.Stream)
			mailboxes.GET("/:id/messages/:msgId", mailboxHandler.MessageDetail)
		}

		// 服务管理（仅管理员，Redis 缓存热点数据）
		services := api.Group("/services", middleware.RequireAuth(db, rdb, jwtSecret), middleware.RequireAdmin())
		{
			services.GET("", serviceHandler.List)
			services.POST("", serviceHandler.Create)
			services.PUT("/:id", serviceHandler.Update)
			services.DELETE("/:id", serviceHandler.Delete)
		}

		// Users CRUD（仅管理员）
		users := api.Group("/users", middleware.RequireAuth(db, rdb, jwtSecret), middleware.RequireAdmin())
		{
			users.GET("", userHandler.GetUsers)
			users.GET("/:id", userHandler.GetUser)
			users.POST("", userHandler.CreateUser)
			users.PUT("/:id", userHandler.UpdateUser)
			users.DELETE("/:id", userHandler.DeleteUser)
			// 后台充值：加金额并记一笔已支付订单
			users.POST("/:id/recharge", orderHandler.Recharge)
		}

		// 充值订单（仅管理员）
		orders := api.Group("/orders", middleware.RequireAuth(db, rdb, jwtSecret), middleware.RequireAdmin())
		{
			orders.GET("", orderHandler.List)
		}

		// 我的充值订单（登录用户）
		api.GET("/my/orders", middleware.RequireAuth(db, rdb, jwtSecret), orderHandler.MyList)

		// 在线充值（易支付）：下单 / 状态 / 继续支付 / 长轮询等待支付结果
		payGroup := api.Group("/pay", middleware.RequireAuth(db, rdb, jwtSecret))
		{
			payGroup.POST("/orders", payHandler.Create)
			payGroup.GET("/orders/:orderNo", payHandler.Get)
			payGroup.POST("/orders/:orderNo/continue", payHandler.Continue)
			// 挂起不回复，到账/超时才响应（最长挂到订单过期）
			payGroup.GET("/orders/:orderNo/wait", payHandler.Wait)
		}
		// 易支付异步通知（公开，由支付平台服务器回调）
		api.GET("/pay/notify", payHandler.Notify)

		// 用户端商城：可购服务列表（登录用户）
		api.GET("/shop/services", middleware.RequireAuth(db, rdb, jwtSecret), shopHandler.Services)

		// 首页公开橱窗：服务名/Logo/库存/已售（无需登录）
		api.GET("/shop/showcase", shopHandler.Showcase)

		// 我的取件权：购买、列表与按所购服务取件（登录用户，严格按归属鉴权）
		my := api.Group("/my/purchases", middleware.RequireAuth(db, rdb, jwtSecret))
		{
			my.GET("", middleware.RequireJWT(), shopHandler.MyPurchases)
			my.POST("", shopHandler.Buy)
			my.GET("/:id/messages", middleware.RequireJWT(), shopHandler.Messages)
			// 取验证码：仅 API Key 对接使用
			my.GET("/:id/code", middleware.RequireAPIKey(), shopHandler.Codes)
			// SSE 实时新邮件（fetch 流式读取，Authorization Bearer 头鉴权）
			my.GET("/:id/stream", shopHandler.Stream)
			my.GET("/:id/messages/:msgId", middleware.RequireJWT(), shopHandler.MessageDetail)
		}

		// 取件权购买记录（仅管理员）
		purchases := api.Group("/purchases", middleware.RequireAuth(db, rdb, jwtSecret), middleware.RequireAdmin())
		{
			purchases.GET("", purchaseHandler.List)
		}

		// 仪表盘统计（仅管理员）
		api.GET("/dashboard", middleware.RequireAuth(db, rdb, jwtSecret), middleware.RequireAdmin(), dashboardHandler.Get)

		// 图片上传（仅管理员）：保存到本地静态目录，返回 URL
		api.POST("/upload", middleware.RequireAuth(db, rdb, jwtSecret), middleware.RequireAdmin(), handler.Upload)
	}

	// 上传的图片静态目录（图片归类到 static/images）
	r.Static("/static", handler.StaticRoot)

	// 静态托管前端构建产物（./dist 存在时），SPA 路由回退到 index.html
	if distDir := "./dist"; dirExists(distDir) {
		r.Static("/assets", filepath.Join(distDir, "assets"))
		r.StaticFile("/favicon.ico", filepath.Join(distDir, "favicon.ico"))
		r.NoRoute(func(c *gin.Context) {
			if strings.HasPrefix(c.Request.URL.Path, "/api/") {
				c.JSON(404, gin.H{"code": 404, "message": "not found"})
				return
			}
			c.File(filepath.Join(distDir, "index.html"))
		})
	}

	return r, mailboxHandler
}

func dirExists(p string) bool {
	info, err := os.Stat(p)
	return err == nil && info.IsDir()
}

