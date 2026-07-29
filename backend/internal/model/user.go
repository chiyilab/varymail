package model

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID        uint           `json:"id" gorm:"primarykey"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
	Name      string         `json:"name" gorm:"uniqueIndex;not null" binding:"required"`
	Email     string         `json:"email" gorm:"uniqueIndex;not null" binding:"required,email"`
	Password  string         `json:"-" gorm:"default:''"`
	Role      string         `json:"role" gorm:"default:'user'"`
	Status    string         `json:"status" gorm:"default:'active'"`
	Avatar    string         `json:"avatar"`
	Points    int64          `json:"points" gorm:"default:0"`
	Recharged float64        `json:"recharged" gorm:"default:0"`
	APIKey    string         `json:"-" gorm:"column:api_key;default:''"`
	// 已读公告的内容哈希，公告更新后哈希不匹配即视为未读
	NoticeSeen string `json:"-" gorm:"column:notice_seen;default:''"`

	// 最近登录信息
	LastLoginAt *time.Time `json:"last_login_at"`
	LastLoginIP string     `json:"last_login_ip" gorm:"default:''"`
}

type CreateUserRequest struct {
	Name      string  `json:"name" binding:"required"`
	Email     string  `json:"email" binding:"required,email"`
	Password  string  `json:"password" binding:"required,min=8,max=18"`
	Recharged float64 `json:"recharged"`
	Role      string  `json:"role"`
	Status    string  `json:"status"`
}

type UpdateUserRequest struct {
	Name   string `json:"name"`
	Email  string `json:"email" binding:"omitempty,email"`
	Role   string `json:"role"`
	Status string `json:"status"`
}

type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func SuccessResponse(data interface{}) Response {
	return Response{Code: 200, Message: "success", Data: data}
}

func ErrorResponse(code int, msg string) Response {
	return Response{Code: code, Message: msg}
}
