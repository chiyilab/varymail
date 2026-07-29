package handler

import (
	"net/http"
	"strconv"
	"strings"

	"vue-go-app/backend/internal/model"
	"vue-go-app/backend/internal/service"

	"github.com/gin-gonic/gin"
)

type ServiceHandler struct {
	Store *service.Store
}

func NewServiceHandler(st *service.Store) *ServiceHandler {
	return &ServiceHandler{Store: st}
}

// stockLevel 按可用邮箱数划分库存档位：0 不足，1-99 少量，100+ 充足
func stockLevel(available int) string {
	switch {
	case available <= 0:
		return "out"
	case available < 100:
		return "low"
	}
	return "ok"
}

// serviceDTO 输出结构：created_at 为东八区 YYYY-MM-DD HH:mm:ss，与后台其它页面一致；
// available 为该服务的可用邮箱数（实时统计），库存档位由它推导
func serviceDTO(s model.Service, available int) gin.H {
	return gin.H{
		"id":           s.ID,
		"name":         s.Name,
		"logo":         s.Logo,
		"sender_email": s.SenderEmail,
		"code_regex":   s.CodeRegex,
		"status":       s.Status,
		"stock":        stockLevel(available),
		"available":    available,
		"created_at":   fmtCST(s.CreatedAt, layoutSecond),
	}
}

// List 返回服务列表（走 Redis 缓存；可用邮箱数实时统计），
// 支持 keyword（名称模糊）/ status / stock（按推导档位）过滤与 page/pageSize 分页，
// 返回 {items, total}
func (h *ServiceHandler) List(c *gin.Context) {
	list, err := h.Store.List()
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, "加载失败"))
		return
	}
	keyword := strings.ToLower(strings.TrimSpace(c.Query("keyword")))
	status := strings.TrimSpace(c.Query("status"))
	stock := strings.TrimSpace(c.Query("stock"))
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}
	counts := h.Store.AvailableCounts(list)
	matched := make([]model.Service, 0, len(list))
	for _, s := range list {
		if keyword != "" && !strings.Contains(strings.ToLower(s.Name), keyword) {
			continue
		}
		if status != "" && s.Status != status {
			continue
		}
		if stock != "" && stockLevel(counts[s.ID]) != stock {
			continue
		}
		matched = append(matched, s)
	}
	total := len(matched)
	start := (page - 1) * pageSize
	if start > total {
		start = total
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	items := make([]gin.H, 0, end-start)
	for _, s := range matched[start:end] {
		items = append(items, serviceDTO(s, counts[s.ID]))
	}
	c.JSON(http.StatusOK, model.SuccessResponse(gin.H{"items": items, "total": total}))
}

type serviceReq struct {
	Name        string `json:"name"`
	Logo        string `json:"logo"`
	SenderEmail string `json:"sender_email"`
	CodeRegex   string `json:"code_regex"`
	Status      string `json:"status"`
}

// validate 校验必填项，返回首个缺失项的提示
func (r serviceReq) validate() string {
	switch {
	case r.Name == "":
		return "服务名称必填"
	case r.Logo == "":
		return "Logo 必填"
	case strings.HasPrefix(r.Logo, "data:"):
		return "Logo 不支持 base64，请上传图片文件"
	case r.SenderEmail == "":
		return "接收邮箱配置必填"
	case r.CodeRegex == "":
		return "正则匹配规则必填"
	case r.Status == "":
		return "状态必填"
	}
	return ""
}

// Create 新建服务
func (h *ServiceHandler) Create(c *gin.Context) {
	var req serviceReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "参数格式不正确"))
		return
	}
	if msg := req.validate(); msg != "" {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, msg))
		return
	}
	if h.Store.NameExists(req.Name, 0) {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "服务名称已存在"))
		return
	}
	s := model.Service{
		Name:        req.Name,
		Logo:        req.Logo,
		SenderEmail: req.SenderEmail,
		CodeRegex:   req.CodeRegex,
		Status:      req.Status,
	}
	if err := h.Store.Create(&s); err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, "创建失败"))
		return
	}
	counts := h.Store.AvailableCounts([]model.Service{s})
	c.JSON(http.StatusOK, model.SuccessResponse(serviceDTO(s, counts[s.ID])))
}

// Update 更新服务，全字段必填（库存由可用邮箱数实时推导，不再存储）
func (h *ServiceHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "无效的 id"))
		return
	}
	var req serviceReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "参数格式不正确"))
		return
	}
	if msg := req.validate(); msg != "" {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, msg))
		return
	}
	if h.Store.NameExists(req.Name, uint(id)) {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "服务名称已存在"))
		return
	}
	if _, err := h.Store.Get(uint(id)); err != nil {
		c.JSON(http.StatusNotFound, model.ErrorResponse(404, "服务不存在"))
		return
	}
	fields := map[string]any{
		"name":         req.Name,
		"logo":         req.Logo,
		"sender_email": req.SenderEmail,
		"code_regex":   req.CodeRegex,
		"status":       req.Status,
	}
	if err := h.Store.Update(uint(id), fields); err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, "保存失败"))
		return
	}
	s, _ := h.Store.Get(uint(id))
	counts := h.Store.AvailableCounts([]model.Service{s})
	c.JSON(http.StatusOK, model.SuccessResponse(serviceDTO(s, counts[s.ID])))
}

// Delete 删除服务
func (h *ServiceHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "无效的 id"))
		return
	}
	s, _ := h.Store.Get(uint(id))
	if err := h.Store.Delete(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, "删除失败"))
		return
	}
	// 连同上传的 logo 文件一起删除
	RemoveUpload(s.Logo)
	c.JSON(http.StatusOK, model.SuccessResponse(nil))
}
