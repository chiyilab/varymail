package model

// Setting 系统设置 KV 表，整份配置以 JSON 存在 value（key 固定 app_settings）
type Setting struct {
	Key   string `gorm:"primaryKey;size:64" json:"key"`
	Value string `gorm:"type:text" json:"value"`
}

// AppSettings 后台「系统设置」的完整配置，JSON 键与前端表单字段一致
type AppSettings struct {
	// 站点信息
	SiteName     string `json:"siteName"`
	SiteURL      string `json:"siteUrl"` // 站点对外访问地址（支付回调等使用），如 https://example.com
	SiteDesc     string `json:"siteDesc"`
	SupportEmail string `json:"supportEmail"`
	SiteLogo     string `json:"siteLogo"`
	QQLink       string `json:"qqLink"`
	QQGroup      string `json:"qqGroup"`
	ShopURL      string `json:"shopUrl"`

	// 公告
	NoticeEnabled  bool   `json:"noticeEnabled"`
	NoticeContent  string `json:"noticeContent"`
	NoticeClosable bool   `json:"noticeClosable"`

	// 价格展示（首页对比）
	PriceOther float64 `json:"priceOther"` // 其他平台整邮单价
	PriceOurs  float64 `json:"priceOurs"`  // VarYMail 取件单价

	// 充值（易支付）
	PayEnabled   bool    `json:"payEnabled"`
	PayApiURL    string  `json:"payApiUrl"`
	PayPid       string  `json:"payPid"`
	PayKey       string  `json:"payKey"`
	PayWechat    bool    `json:"payWechat"`
	PayAlipay    bool    `json:"payAlipay"`
	PayMinAmount float64 `json:"payMinAmount"`

	// 注册与登录
	OpenRegister      bool     `json:"openRegister"`
	EmailCodeRequired bool     `json:"emailCodeRequired"`
	AllowReset        bool     `json:"allowReset"`
	AllowedSuffixes   []string `json:"allowedSuffixes"`

	// 邮件服务（SMTP）
	SMTPHost     string `json:"smtpHost"`
	SMTPPort     int    `json:"smtpPort"`
	SMTPUser     string `json:"smtpUser"`
	SMTPPass     string `json:"smtpPass"`
	SMTPFrom     string `json:"smtpFrom"`
	SMTPStarttls bool   `json:"smtpStarttls"`
}

// DefaultSettings 首次启动的默认配置
func DefaultSettings() AppSettings {
	return AppSettings{
		SiteName:          "VarYMail",
		SiteDesc:          "按服务取件的共享邮箱平台——只买你要的那份，花更少的钱办同样的事。",
		SupportEmail:      "support@varymail.io",
		NoticeClosable:    true,
		PriceOther:        0.06,
		PriceOurs:         0.02,
		PayWechat:         true,
		PayAlipay:         true,
		PayMinAmount:      0.01,
		OpenRegister:      true,
		EmailCodeRequired: false,
		AllowReset:        true,
		AllowedSuffixes:   []string{},
		SMTPPort:          0,
	}
}
