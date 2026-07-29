package handler

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"vue-go-app/backend/internal/model"

	"github.com/gin-gonic/gin"
)

// 上传目录与访问前缀：图片归类到 static/images，通过 /static 静态路由对外提供访问。
const (
	StaticRoot     = "./static"
	ImageDir       = StaticRoot + "/images"
	ImageURLPrefix = "/static/images/"

	// LegacyUploadDir 历史上传目录（旧的 /uploads/xxx），仅迁移时读取，迁移后不再使用
	LegacyUploadDir = "./uploads"
	legacyURLPrefix = "/uploads/"
)

const maxUploadSize = 2 << 20 // 2MB

// 上传白名单仅允许 png/jpg（不含 .svg：SVG 可内嵌脚本，存在存储型 XSS 风险）
var allowedImageExts = map[string]bool{
	".png": true, ".jpg": true, ".jpeg": true,
}

// storableImageExts 磁盘存储允许的扩展名：含 .svg，仅供迁移存量 base64 svg 使用
var storableImageExts = map[string]bool{
	".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".webp": true, ".ico": true, ".svg": true,
}

// mimeToExt 把图片 MIME 映射到文件扩展名（用于 base64 data URI 转存）
var mimeToExt = map[string]string{
	"image/png":                ".png",
	"image/jpeg":               ".jpg",
	"image/jpg":                ".jpg",
	"image/gif":                ".gif",
	"image/webp":               ".webp",
	"image/svg+xml":            ".svg",
	"image/x-icon":             ".ico",
	"image/vnd.microsoft.icon": ".ico",
}

// Upload 图片上传（仅管理员）：保存到 static/images，返回可直接引用的 URL。
// 可选表单字段 replace：被替换的旧图 URL，上传成功后删除旧文件
func Upload(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "请选择要上传的文件"))
		return
	}
	if file.Size > maxUploadSize {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "图片不能超过 2MB"))
		return
	}
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if !allowedImageExts[ext] {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "仅支持 png/jpg 图片"))
		return
	}

	name, err := randomName(ext)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, "生成文件名失败"))
		return
	}
	if err := os.MkdirAll(ImageDir, 0o755); err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, "创建上传目录失败"))
		return
	}
	if err := c.SaveUploadedFile(file, filepath.Join(ImageDir, name)); err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, "保存文件失败"))
		return
	}

	RemoveUpload(c.PostForm("replace"))

	c.JSON(http.StatusOK, model.SuccessResponse(gin.H{"url": ImageURLPrefix + name}))
}

// RemoveUpload 删除站内上传文件，url 必须是 /static/images/ 开头的站内地址，其它值忽略
func RemoveUpload(url string) {
	if !strings.HasPrefix(url, ImageURLPrefix) {
		return
	}
	name := filepath.Base(strings.TrimPrefix(url, ImageURLPrefix))
	if name == "" || name == "." || name == ".." {
		return
	}
	os.Remove(filepath.Join(ImageDir, name))
}

// randomName 生成 16 字节随机名 + 扩展名
func randomName(ext string) (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x%s", b, ext), nil
}

// saveImageBytes 把图片字节写入 static/images 并返回访问 URL
func saveImageBytes(data []byte, ext string) (string, error) {
	if !storableImageExts[ext] {
		ext = ".png"
	}
	name, err := randomName(ext)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(ImageDir, 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(ImageDir, name), data, 0o644); err != nil {
		return "", err
	}
	return ImageURLPrefix + name, nil
}

// decodeDataURI 解析 data:image/xxx;base64,.... ，返回原始字节与扩展名
func decodeDataURI(s string) (data []byte, ext string, ok bool) {
	if !strings.HasPrefix(s, "data:") {
		return nil, "", false
	}
	comma := strings.IndexByte(s, ',')
	if comma < 0 {
		return nil, "", false
	}
	meta := s[len("data:"):comma] // 形如 image/png;base64
	if !strings.Contains(meta, ";base64") {
		return nil, "", false
	}
	mime := strings.ToLower(strings.SplitN(meta, ";", 2)[0])
	ext, okExt := mimeToExt[mime]
	if !okExt {
		ext = ".png"
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(s[comma+1:]))
	if err != nil {
		return nil, "", false
	}
	return raw, ext, true
}
