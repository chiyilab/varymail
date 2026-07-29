package model

import "time"

// Purchase 用户购买的邮箱取件权记录，有效性以对应邮箱（mailboxes.status）为准
type Purchase struct {
	ID          uint       `json:"id" gorm:"primarykey"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"-"`
	UserID      uint       `json:"user_id" gorm:"index"`
	UserName    string     `json:"user" gorm:"size:64;index"`
	ServiceID   uint       `json:"service_id" gorm:"index"`
	ServiceName string     `json:"service" gorm:"size:64;index;uniqueIndex:idx_purchase_mailbox_service"`
	MailboxID   uint       `json:"mailbox_id" gorm:"index;uniqueIndex:idx_purchase_mailbox_service"`
	Email       string     `json:"email" gorm:"size:128;index"`
	ExpireAt    *time.Time `json:"expire_at"`
}
