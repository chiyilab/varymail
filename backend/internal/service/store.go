// Package service 服务项的读写。服务是热点数据，整份列表以 JSON 缓存到 Redis：
// 读取先查 Redis，未命中回源数据库并回填；增删改后刷新缓存（与系统设置一致）。
package service

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"vue-go-app/backend/internal/model"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

const (
	cacheKey = "vm:services:all"
	cacheTTL = 24 * time.Hour
)

type Store struct {
	db  *gorm.DB
	rdb *redis.Client
}

func NewStore(db *gorm.DB, rdb *redis.Client) *Store {
	return &Store{db: db, rdb: rdb}
}

// List 返回全部服务（id 倒序）：先查 Redis，未命中读数据库并回填
func (st *Store) List() ([]model.Service, error) {
	if data, ok := st.cacheGet(); ok {
		var list []model.Service
		if json.Unmarshal(data, &list) == nil {
			return list, nil
		}
		log.Println("⚠️ 解析 Redis 中的服务列表失败，回退数据库")
	}
	return st.loadAndCache()
}

// Get 按 id 取单个服务
func (st *Store) Get(id uint) (model.Service, error) {
	var s model.Service
	err := st.db.First(&s, id).Error
	return s, err
}

// AvailableCounts 实时统计各服务的可用邮箱数（邮箱有效且尚未开通该服务），不走缓存
func (st *Store) AvailableCounts(list []model.Service) map[uint]int {
	counts := make(map[uint]int, len(list))
	var boxes []model.Mailbox
	if err := st.db.Select("services").Where("status = ?", model.MailboxActive).Find(&boxes).Error; err != nil {
		log.Println("⚠️ 统计可用邮箱数失败:", err)
		return counts
	}
	used := map[string]int{}
	for _, mb := range boxes {
		var svcs []string
		if json.Unmarshal([]byte(mb.Services), &svcs) != nil {
			continue
		}
		seen := map[string]bool{}
		for _, name := range svcs {
			if !seen[name] {
				seen[name] = true
				used[name]++
			}
		}
	}
	for _, s := range list {
		counts[s.ID] = len(boxes) - used[s.Name]
	}
	return counts
}

// NameExists 检查服务名称是否已存在（excludeID 用于编辑时排除自身）
func (st *Store) NameExists(name string, excludeID uint) bool {
	var n int64
	st.db.Model(&model.Service{}).Where("name = ? AND id <> ?", name, excludeID).Count(&n)
	return n > 0
}

// Create 新增服务并刷新缓存
func (st *Store) Create(s *model.Service) error {
	if err := st.db.Create(s).Error; err != nil {
		return err
	}
	st.refresh()
	return nil
}

// Update 更新服务指定字段并刷新缓存
func (st *Store) Update(id uint, fields map[string]any) error {
	if err := st.db.Model(&model.Service{}).Where("id = ?", id).Updates(fields).Error; err != nil {
		return err
	}
	st.refresh()
	return nil
}

// Delete 删除服务并刷新缓存
func (st *Store) Delete(id uint) error {
	if err := st.db.Delete(&model.Service{}, id).Error; err != nil {
		return err
	}
	st.refresh()
	return nil
}

// loadAndCache 从数据库读全部服务并回填 Redis
func (st *Store) loadAndCache() ([]model.Service, error) {
	var list []model.Service
	if err := st.db.Order("id desc").Find(&list).Error; err != nil {
		return nil, err
	}
	if data, err := json.Marshal(list); err == nil {
		st.cacheSet(data)
	}
	return list, nil
}

// refresh 增删改后重建缓存
func (st *Store) refresh() {
	if _, err := st.loadAndCache(); err != nil {
		log.Println("⚠️ 刷新服务 Redis 缓存失败:", err)
	}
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
		log.Println("⚠️ 写入服务 Redis 缓存失败:", err)
	}
}
