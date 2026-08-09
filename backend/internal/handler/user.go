package handler

import (
	"net/http"
	"strconv"
	"vue-go-app/backend/internal/model"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type UserHandler struct {
	DB *gorm.DB
}

func NewUserHandler(db *gorm.DB) *UserHandler {
	return &UserHandler{DB: db}
}

// GetUsers godoc
// GET /api/users
func (h *UserHandler) GetUsers(c *gin.Context) {
	var users []model.User
	query := h.DB.Model(&model.User{})

	// Search by name or email
	if search := c.Query("search"); search != "" {
		query = query.Where("name ILIKE ? OR email ILIKE ?", "%"+search+"%", "%"+search+"%")
	}

	// Filter by status
	if status := c.Query("status"); status != "" {
		query = query.Where("status = ?", status)
	}

	// Pagination
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}
	offset := (page - 1) * pageSize

	var total int64
	query.Count(&total)

	if err := query.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&users).Error; err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, "Failed to get users"))
		return
	}

	// 累计充值金额：已支付充值订单按用户求和
	totals := map[uint]float64{}
	if len(users) > 0 {
		ids := make([]uint, 0, len(users))
		for _, u := range users {
			ids = append(ids, u.ID)
		}
		var rows []struct {
			UserID uint
			Total  float64
		}
		h.DB.Model(&model.RechargeOrder{}).
			Select("user_id, COALESCE(SUM(amount), 0) AS total").
			Where("user_id IN ? AND status = ?", ids, model.OrderPaid).
			Group("user_id").Scan(&rows)
		for _, r := range rows {
			totals[r.UserID] = r.Total
		}
	}
	type userWithTotal struct {
		model.User
		TotalRecharged float64 `json:"total_recharged"`
	}
	list := make([]userWithTotal, 0, len(users))
	for _, u := range users {
		list = append(list, userWithTotal{User: u, TotalRecharged: totals[u.ID]})
	}

	c.JSON(http.StatusOK, model.Response{
		Code:    200,
		Message: "success",
		Data: gin.H{
			"list":      list,
			"total":     total,
			"page":      page,
			"page_size": pageSize,
		},
	})
}

// GetUser godoc
// GET /api/users/:id
func (h *UserHandler) GetUser(c *gin.Context) {
	id := c.Param("id")
	var user model.User

	if err := h.DB.First(&user, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, model.ErrorResponse(404, "User not found"))
			return
		}
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(user))
}

// CreateUser godoc
// POST /api/users
func (h *UserHandler) CreateUser(c *gin.Context) {
	var req model.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, err.Error()))
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, "密码处理失败"))
		return
	}
	if req.Recharged < 0 {
		req.Recharged = 0
	}
	user := model.User{
		Name:      req.Name,
		Email:     req.Email,
		Password:  string(hash),
		Recharged: req.Recharged,
		Role:      req.Role,
		Status:    req.Status,
	}
	if user.Role == "" {
		user.Role = "user"
	}
	if user.Status == "" {
		user.Status = "active"
	}

	if err := h.DB.Create(&user).Error; err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "Email already exists or invalid data"))
		return
	}

	c.JSON(http.StatusCreated, model.SuccessResponse(user))
}

// UpdateUser godoc
// PUT /api/users/:id
func (h *UserHandler) UpdateUser(c *gin.Context) {
	id := c.Param("id")
	var user model.User

	if err := h.DB.First(&user, id).Error; err != nil {
		c.JSON(http.StatusNotFound, model.ErrorResponse(404, "User not found"))
		return
	}

	var req model.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, err.Error()))
		return
	}

	updates := map[string]interface{}{}
	if req.Name != "" {
		updates["name"] = req.Name
	}
	if req.Email != "" {
		updates["email"] = req.Email
	}
	if req.Role != "" {
		updates["role"] = req.Role
	}
	if req.Status != "" {
		updates["status"] = req.Status
	}

	if err := h.DB.Model(&user).Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}
	// 重新载入，返回更新后的数据
	if err := h.DB.First(&user, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, err.Error()))
		return
	}

	c.JSON(http.StatusOK, model.SuccessResponse(user))
}

// DeleteUser godoc
// DELETE /api/users/:id
func (h *UserHandler) DeleteUser(c *gin.Context) {
	id := c.Param("id")
	var user model.User

	if err := h.DB.First(&user, id).Error; err != nil {
		c.JSON(http.StatusNotFound, model.ErrorResponse(404, "User not found"))
		return
	}

	// 硬删除：name/email 有唯一索引，软删除的行会一直占用，导致同名/同邮箱无法再注册
	h.DB.Unscoped().Delete(&user)
	c.JSON(http.StatusOK, model.SuccessResponse(gin.H{"message": "User deleted successfully"}))
}

// GetStats godoc
// GET /api/stats
func (h *UserHandler) GetStats(c *gin.Context) {
	var total, active, inactive, adminCount int64

	h.DB.Model(&model.User{}).Count(&total)
	h.DB.Model(&model.User{}).Where("status = ?", "active").Count(&active)
	h.DB.Model(&model.User{}).Where("status = ?", "inactive").Count(&inactive)
	h.DB.Model(&model.User{}).Where("role = ?", "admin").Count(&adminCount)

	c.JSON(http.StatusOK, model.SuccessResponse(gin.H{
		"total_users":    total,
		"active_users":   active,
		"inactive_users": inactive,
		"admin_count":    adminCount,
	}))
}

