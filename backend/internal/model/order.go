package model

import "time"

// 充值订单状态 / 方式
const (
	OrderPaid      = "paid"
	OrderPending   = "pending"
	OrderCancelled = "cancelled"

	OrderMethodAdmin  = "admin"  // 后台充值
	OrderMethodOnline = "online" // 在线支付

	// OrderTTL 在线支付订单有效期，超时未支付自动取消
	OrderTTL = 5 * time.Minute
)

// RechargeOrder 充值订单
type RechargeOrder struct {
	ID         uint       `json:"-" gorm:"primarykey"`
	OrderNo    string     `json:"id" gorm:"uniqueIndex;size:32"`
	UserID     uint       `json:"user_id" gorm:"index"`
	UserName   string     `json:"user" gorm:"size:64;index"`
	Amount     float64    `json:"amount"`
	Method     string     `json:"method" gorm:"size:16;index;default:'online'"`
	PayChannel string     `json:"pay_channel" gorm:"size:16"` // wxpay / alipay
	TradeNo    string     `json:"-" gorm:"size:64"`           // 易支付平台订单号
	PayInfo    string     `json:"-" gorm:"size:512"`          // 支付二维码内容 / 跳转链接
	PayKind    string     `json:"-" gorm:"size:8"`            // qrcode / payurl
	Status     string     `json:"status" gorm:"size:16;index;default:'pending'"`
	ExpiresAt  *time.Time `json:"-"` // 在线订单支付截止时间
	CreatedAt  time.Time  `json:"-"`
	PaidAt     *time.Time `json:"-"`
}
