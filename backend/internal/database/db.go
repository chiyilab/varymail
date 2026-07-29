package database

import (
	"fmt"
	"log"
	"vue-go-app/backend/internal/config"
	"vue-go-app/backend/internal/model"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func Connect(cfg *config.Config) (*gorm.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s TimeZone=Asia/Shanghai",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPass, cfg.DBName, cfg.DBSSLMode,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect database: %w", err)
	}

	log.Println("✅ Database connected successfully")
	return db, nil
}

func AutoMigrate(db *gorm.DB) {
	// purchases 的 (mailbox_id, service_name) 唯一索引建立前，先清理历史重复（保留最新一条）
	if db.Migrator().HasTable(&model.Purchase{}) {
		db.Exec(`DELETE FROM purchases a USING purchases b
			WHERE a.mailbox_id = b.mailbox_id AND a.service_name = b.service_name AND a.id < b.id`)
	}
	if err := db.AutoMigrate(&model.User{}, &model.Setting{}, &model.Mailbox{}, &model.Service{}, &model.RechargeOrder{}, &model.Purchase{}); err != nil {
		log.Fatal("Failed to auto migrate:", err)
	}
	log.Println("✅ Database migration completed")
}
