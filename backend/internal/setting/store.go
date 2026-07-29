// Package setting 系统设置的加载与保存。整份配置以 JSON 存在 settings 表
// （key=app_settings），缓存统一用 Redis：读取先查 Redis，未命中回源数据库并回填，
// 保存时写库后刷新 Redis。
package setting

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"vue-go-app/backend/internal/model"
	"vue-go-app/backend/internal/secretbox"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	storeKey = "app_settings"
	cacheKey = "vm:settings:app_settings"
	cacheTTL = 24 * time.Hour
)

type Store struct {
	db  *gorm.DB
	rdb *redis.Client
}

func NewStore(db *gorm.DB, rdb *redis.Client) *Store {
	return &Store{db: db, rdb: rdb}
}

// decryptSecrets 敏感字段（易支付商户密钥、SMTP 密码）读取后解密，历史明文原样返回
func decryptSecrets(s model.AppSettings) model.AppSettings {
	s.PayKey = secretbox.Decrypt(s.PayKey)
	s.SMTPPass = secretbox.Decrypt(s.SMTPPass)
	return s
}

// encryptSecrets 敏感字段落库前 AES-GCM 加密
func encryptSecrets(s model.AppSettings) model.AppSettings {
	s.PayKey = secretbox.Encrypt(s.PayKey)
	s.SMTPPass = secretbox.Encrypt(s.SMTPPass)
	return s
}

// Get 返回当前配置：先查 Redis 缓存，未命中读数据库并回填，都没有则用默认值
func (st *Store) Get() model.AppSettings {
	if data, ok := st.cacheGet(); ok {
		// 先填默认值再覆盖，旧缓存缺少新增字段时用默认值兜底
		s := model.DefaultSettings()
		if json.Unmarshal(data, &s) == nil {
			return decryptSecrets(s)
		}
		log.Println("⚠️ 解析 Redis 中的系统设置失败，回退数据库")
	}

	s := model.DefaultSettings()
	var row model.Setting
	if err := st.db.First(&row, "key = ?", storeKey).Error; err == nil {
		if err := json.Unmarshal([]byte(row.Value), &s); err != nil {
			log.Println("⚠️ 解析系统设置失败，使用默认值:", err)
		} else {
			st.cacheSet([]byte(row.Value))
		}
	}
	return decryptSecrets(s)
}

// Save 持久化到数据库并刷新 Redis 缓存（敏感字段加密后落库/入缓存）
func (st *Store) Save(s model.AppSettings) error {
	data, err := json.Marshal(encryptSecrets(s))
	if err != nil {
		return err
	}
	err = st.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "key"}},
		DoUpdates: clause.AssignmentColumns([]string{"value"}),
	}).Create(&model.Setting{Key: storeKey, Value: string(data)}).Error
	if err != nil {
		return err
	}
	st.cacheSet(data)
	return nil
}

func (st *Store) cacheGet() ([]byte, bool) {
	if st.rdb == nil {
		return nil, false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	data, err := st.rdb.Get(ctx, cacheKey).Bytes()
	if err != nil {
		return nil, false
	}
	return data, true
}

func (st *Store) cacheSet(data []byte) {
	if st.rdb == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := st.rdb.Set(ctx, cacheKey, data, cacheTTL).Err(); err != nil {
		log.Println("⚠️ 写入系统设置 Redis 缓存失败:", err)
	}
}

