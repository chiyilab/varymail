package main

import (
	"log"
	"vue-go-app/backend/internal/config"
	"vue-go-app/backend/internal/database"
	"vue-go-app/backend/internal/handler"
	"vue-go-app/backend/internal/mail"
	"vue-go-app/backend/internal/router"
	"vue-go-app/backend/internal/setting"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Connect to PostgreSQL
	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatal("❌ Failed to connect to database:", err)
	}

	// Auto migrate database models
	database.AutoMigrate(db)

	// Connect to Redis
	rdb, err := database.ConnectRedis(cfg)
	if err != nil {
		log.Println("⚠️ Redis unavailable:", err)
	}

	// 系统设置（后台可改，存 settings 表，Redis 缓存）与邮件发送器
	settingStore := setting.NewStore(db, rdb)

	// 一次性迁移：base64 / 旧 /uploads 图片转存到 static/images
	handler.MigrateImages(db, settingStore)

	mailer := mail.NewSender(settingStore)
	if !mailer.Enabled() {
		log.Println("⚠️ SMTP 未配置（后台 系统设置→邮件服务），验证码将以开发模式返回 dev_code")
	}

	// Setup and start Gin router
	r, mailboxHandler := router.Setup(db, rdb, cfg.JWTSecret, settingStore, mailer)

	// 半小时验活定时任务：邮箱分 6 个周期，每 5 分钟验活一个周期
	mailboxHandler.StartLiveness()

	log.Printf("🚀 Server running on http://localhost:%s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatal("❌ Failed to start server:", err)
	}
}
