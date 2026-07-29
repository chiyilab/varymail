package model

import (
	"time"

	"vue-go-app/backend/internal/secretbox"
)

// 邮箱有效性状态
const (
	MailboxValidating = "validating" // 验证中
	MailboxActive     = "active"     // 正常
	MailboxExpired    = "expired"    // 失效
)

// Mailbox 后台导入的 Outlook/微软邮箱凭据（Graph 取件用 client_id + refresh_token）
type Mailbox struct {
	ID           uint       `json:"id" gorm:"primarykey"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	Email        string     `json:"email" gorm:"uniqueIndex;not null"`
	Password     string     `json:"-" gorm:"default:''"`
	ClientID     string     `json:"-" gorm:"column:client_id;type:text;default:''"`
	RefreshToken string     `json:"-" gorm:"column:refresh_token;type:text;default:''"`
	Status       string     `json:"status" gorm:"index;default:'validating'"`
	Cycle        int        `json:"cycle" gorm:"index;not null;default:0"` // 半小时验活周期 1~6，0=未分配
	Services     string     `json:"-" gorm:"type:text;default:'[]'"`       // 已开通服务，JSON 数组文本
	LastCheckAt  *time.Time `json:"last_check_at"`
}

// PlainPassword 解密后的邮箱密码（Password 列以 AES-GCM 密文存储）。
func (m Mailbox) PlainPassword() string { return secretbox.Decrypt(m.Password) }

// PlainRefreshToken 解密后的 RefreshToken（RefreshToken 列以 AES-GCM 密文存储）。
func (m Mailbox) PlainRefreshToken() string { return secretbox.Decrypt(m.RefreshToken) }

// PlainClientID 解密后的 ClientID（ClientID 列以 AES-GCM 密文存储）。
func (m Mailbox) PlainClientID() string { return secretbox.Decrypt(m.ClientID) }

