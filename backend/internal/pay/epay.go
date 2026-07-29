// Package pay 对接易支付（mapi.php 下单 + MD5 签名，兼容 ezfpy）。
// POST {payApiUrl}/mapi.php → JSON {code, msg, trade_no, payurl, qrcode}，code=1 成功。
package pay

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

// Epay 商户配置（来自系统设置）
type Epay struct {
	APIBase string // 易支付 API 根地址，自动拼 /mapi.php
	PID     string // 商户ID
	Key     string // 商户密钥
}

// CreateReq 下单参数
type CreateReq struct {
	OutTradeNo string
	Type       string // wxpay / alipay
	Name       string
	Money      string // "10.00"
	NotifyURL  string
	ReturnURL  string
	ClientIP   string
}

// CreateResult 下单结果
type CreateResult struct {
	TradeNo string // 平台订单号
	PayInfo string // 二维码内容 / 支付链接
	PayKind string // qrcode（扫码）/ payurl（跳转支付页）
}

type mapiResp struct {
	Code    int    `json:"code"`
	Msg     string `json:"msg"`
	TradeNo string `json:"trade_no"`
	QRCode  string `json:"qrcode"`
	PayURL  string `json:"payurl"`
}

var httpClient = &http.Client{Timeout: 20 * time.Second}

// Sign MD5 签名：去掉 sign/sign_type/空值，按键名 ASCII 升序拼 k=v&k=v，
// 末尾拼商户密钥后取 MD5 小写。
func Sign(params map[string]string, key string) string {
	keys := make([]string, 0, len(params))
	for k, v := range params {
		if k == "sign" || k == "sign_type" || v == "" {
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	for i, k := range keys {
		if i > 0 {
			b.WriteByte('&')
		}
		b.WriteString(k)
		b.WriteByte('=')
		b.WriteString(params[k])
	}
	b.WriteString(key)
	sum := md5.Sum([]byte(b.String()))
	return hex.EncodeToString(sum[:])
}

// Create 下单：优先用 qrcode，部分通道只返回 payurl（收银台链接），同样作为扫码内容返回
func (e *Epay) Create(ctx context.Context, req CreateReq) (*CreateResult, error) {
	params := map[string]string{
		"pid":          e.PID,
		"type":         req.Type,
		"out_trade_no": req.OutTradeNo,
		"notify_url":   req.NotifyURL,
		"return_url":   req.ReturnURL,
		"name":         req.Name,
		"money":        req.Money,
		"clientip":     req.ClientIP,
		"sign_type":    "MD5",
	}
	params["sign"] = Sign(params, e.Key)

	form := url.Values{}
	for k, v := range params {
		form.Set(k, v)
	}
	endpoint := strings.TrimRight(e.APIBase, "/") + "/mapi.php"
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := httpClient.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	var out mapiResp
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("易支付响应异常: %s", strings.TrimSpace(string(body)))
	}
	if out.Code != 1 {
		msg := out.Msg
		if msg == "" {
			msg = "下单失败"
		}
		return nil, fmt.Errorf("%s", msg)
	}
	if qr := strings.TrimSpace(out.QRCode); qr != "" {
		return &CreateResult{TradeNo: out.TradeNo, PayInfo: qr, PayKind: "qrcode"}, nil
	}
	if u := strings.TrimSpace(out.PayURL); u != "" {
		return &CreateResult{TradeNo: out.TradeNo, PayInfo: u, PayKind: "payurl"}, nil
	}
	return nil, fmt.Errorf("易支付未返回二维码或支付链接（qrcode/payurl），请检查通道配置")
}

// VerifyNotify 校验异步通知的 MD5 签名
func (e *Epay) VerifyNotify(params map[string]string) bool {
	got := strings.TrimSpace(params["sign"])
	if got == "" {
		return false
	}
	return strings.EqualFold(got, Sign(params, e.Key))
}
