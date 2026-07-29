package handler

import (
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"

	"vue-go-app/backend/internal/model"
	"vue-go-app/backend/internal/setting"

	"gorm.io/gorm"
)

// MigrateImages 一次性迁移图片存储到 static/images：
//  1. base64 data URI 的 logo 解码转存为文件；
//  2. 旧的 /uploads/xxx 文件移动到 static/images 并更新引用。
//
// 覆盖服务 logo 与站点 SiteLogo，已是 /static/images/ 的跳过（幂等）。
func MigrateImages(db *gorm.DB, st *setting.Store) {
	var services []model.Service
	if err := db.Where("logo LIKE ? OR logo LIKE ?", "data:%", legacyURLPrefix+"%").Find(&services).Error; err == nil {
		for _, s := range services {
			if url, ok := migrateLogo(s.Logo); ok {
				if err := db.Model(&model.Service{}).Where("id = ?", s.ID).Update("logo", url).Error; err != nil {
					log.Printf("⚠️ 更新服务(%d) logo 引用失败: %v", s.ID, err)
				}
			}
		}
	}

	cur := st.Get()
	if url, ok := migrateLogo(cur.SiteLogo); ok {
		cur.SiteLogo = url
		if err := st.Save(cur); err != nil {
			log.Println("⚠️ 更新站点 Logo 引用失败:", err)
		}
	}
	log.Println("✅ 图片存储迁移检查完成")
}

// migrateLogo 迁移单个 logo 值，返回新 URL；无需迁移时 ok=false
func migrateLogo(logo string) (string, bool) {
	switch {
	case strings.HasPrefix(logo, "data:"):
		data, ext, ok := decodeDataURI(logo)
		if !ok {
			log.Println("⚠️ 跳过无法解析的 base64 图片")
			return "", false
		}
		url, err := saveImageBytes(data, ext)
		if err != nil {
			log.Println("⚠️ base64 图片转存失败:", err)
			return "", false
		}
		return url, true
	case strings.HasPrefix(logo, legacyURLPrefix):
		return moveLegacyFile(logo)
	}
	return "", false
}

// moveLegacyFile 把 /uploads/<name> 的文件移动到 static/images（保持同名），返回新 URL
func moveLegacyFile(url string) (string, bool) {
	name := filepath.Base(strings.TrimPrefix(url, legacyURLPrefix))
	if name == "" || name == "." || name == ".." {
		return "", false
	}
	if err := os.MkdirAll(ImageDir, 0o755); err != nil {
		log.Println("⚠️ 创建图片目录失败:", err)
		return "", false
	}
	src := filepath.Join(LegacyUploadDir, name)
	dst := filepath.Join(ImageDir, name)
	if err := os.Rename(src, dst); err != nil {
		if copyErr := copyFile(src, dst); copyErr != nil {
			// 源文件已不存在等：仅更新引用（旧链已失效，指向新目录不会更糟）
			log.Printf("⚠️ 迁移旧上传文件 %s 失败: %v（仅更新引用）", name, copyErr)
		} else {
			os.Remove(src)
		}
	}
	return ImageURLPrefix + name, true
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Sync()
}
