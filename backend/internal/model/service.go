package model

import "time"

// 服务上下架状态
const (
	ServiceActive   = "active"   // 上架
	ServiceInactive = "inactive" // 下架
)

// Service 后台「服务管理」的服务项。sender_email 为该服务通知邮件的发件地址，
// 供取件时按发件人过滤；code_regex 为从邮件正文提取验证码的正则。
type Service struct {
	ID          uint      `json:"id" gorm:"primarykey"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"-"`
	Name        string    `json:"name" gorm:"not null"`
	Logo        string    `json:"logo" gorm:"type:text;default:''"`
	SenderEmail string    `json:"sender_email" gorm:"column:sender_email;type:text;default:''"`
	CodeRegex   string    `json:"code_regex" gorm:"column:code_regex;type:text;default:''"`
	Status      string    `json:"status" gorm:"index;default:'active'"`
	Stock       string    `json:"stock" gorm:"default:'ok'"`
}
