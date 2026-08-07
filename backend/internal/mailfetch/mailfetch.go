// Package mailfetch 通过 Microsoft Graph API 用 client_id + refresh_token 拉取 Outlook 邮箱邮件。
// 换 access_token 用 scope=.default（按 refresh_token 已授权权限换取，避免 AADSTS70000）。
// 按需求从简：不缓存 access_token、不做 401 自动重换、不做重试，换到即用。
package mailfetch

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

const (
	tokenURL   = "https://login.microsoftonline.com/common/oauth2/v2.0/token"
	graphScope = "https://graph.microsoft.com/.default"
	graphBase  = "https://graph.microsoft.com/v1.0"
)

var (
	ErrMissingCreds = errors.New("client_id / refresh_token 必填")
	ErrAuthFailed   = errors.New("邮箱鉴权失败")

	// senderRe 发件人过滤值的合法 email 格式（拼进 OData $filter 前校验）
	senderRe = regexp.MustCompile(`^[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}$`)
)

// Account 一条邮箱凭据
type Account struct {
	Email        string
	ClientID     string
	RefreshToken string
}

// Message 一封邮件。列表接口只返回头部，正文按需单独拉取。
type Message struct {
	ID         string    `json:"id"`
	From       string    `json:"from"`
	FromName   string    `json:"from_name"`
	Subject    string    `json:"subject"`
	Preview    string    `json:"preview,omitempty"`
	ReceivedAt time.Time `json:"received_at"`
	HTML       string    `json:"html,omitempty"`
	Text       string    `json:"text,omitempty"`
}

// Client 无状态可全局复用
type Client struct {
	http *http.Client
}

func New() *Client {
	return &Client{http: &http.Client{Timeout: 15 * time.Second}}
}

// Verify 用 refresh_token 换 access_token 校验凭据是否有效
func (c *Client) Verify(ctx context.Context, acc Account) error {
	_, err := c.accessToken(ctx, acc)
	return err
}

// ListMessages 取整个邮箱（含垃圾箱等所有文件夹）的邮件头部，支持分页与按发件人过滤。
// top 为每页条数，skip 为偏移；sender 非空时按发件人地址精确过滤。
// 始终按 receivedDateTime 倒序：Graph 要求 $orderby 的属性必须出现在 $filter 最前面，
// 因此过滤时在 $filter 前补一个恒真的 receivedDateTime 条件。
// 返回本页邮件与是否还有下一页。
func (c *Client) ListMessages(ctx context.Context, acc Account, top, skip int, sender string) ([]Message, bool, error) {
	if top < 1 {
		top = 20
	}
	tok, err := c.accessToken(ctx, acc)
	if err != nil {
		return nil, false, err
	}

	q := url.Values{}
	q.Set("$top", fmt.Sprintf("%d", top))
	if skip > 0 {
		q.Set("$skip", fmt.Sprintf("%d", skip))
	}
	q.Set("$select", "id,subject,from,receivedDateTime,bodyPreview")
	if sender != "" {
		// 严格校验 email 格式再拼 $filter，防 OData 注入
		if !senderRe.MatchString(sender) {
			return nil, false, fmt.Errorf("invalid sender filter: %q", sender)
		}
		q.Set("$filter", fmt.Sprintf("receivedDateTime ge 1970-01-01T00:00:00Z and from/emailAddress/address eq '%s'", sender))
	}
	q.Set("$orderby", "receivedDateTime desc")
	u := fmt.Sprintf("%s/me/messages?%s", graphBase, q.Encode())

	resp, err := c.graphGet(ctx, tok, u)
	if err != nil {
		return nil, false, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return nil, false, fmt.Errorf("graph status=%d", resp.StatusCode)
	}
	var data struct {
		Value    []graphMessage `json:"value"`
		NextLink string         `json:"@odata.nextLink"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, false, err
	}
	out := make([]Message, 0, len(data.Value))
	for _, m := range data.Value {
		t, _ := time.Parse(time.RFC3339, m.ReceivedDateTime)
		out = append(out, Message{
			ID:         m.ID,
			From:       m.From.EmailAddress.Address,
			FromName:   m.From.EmailAddress.Name,
			Subject:    m.Subject,
			Preview:    m.BodyPreview,
			ReceivedAt: t,
		})
	}
	hasMore := data.NextLink != "" || len(out) >= top
	return out, hasMore, nil
}

// GetMessage 按消息 ID 拉取单封完整正文（HTML + 纯文本）
func (c *Client) GetMessage(ctx context.Context, acc Account, msgID string) (Message, error) {
	tok, err := c.accessToken(ctx, acc)
	if err != nil {
		return Message{}, err
	}
	q := url.Values{}
	q.Set("$select", "id,subject,body,receivedDateTime,from")
	u := fmt.Sprintf("%s/me/messages/%s?%s", graphBase, url.PathEscape(msgID), q.Encode())

	resp, err := c.graphGet(ctx, tok, u)
	if err != nil {
		return Message{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return Message{}, fmt.Errorf("graph status=%d", resp.StatusCode)
	}
	var m graphMessage
	if err := json.NewDecoder(resp.Body).Decode(&m); err != nil {
		return Message{}, err
	}
	html, text := "", ""
	if strings.EqualFold(m.Body.ContentType, "html") {
		html = m.Body.Content
		text = stripHTML(m.Body.Content)
	} else {
		text = m.Body.Content
	}
	t, _ := time.Parse(time.RFC3339, m.ReceivedDateTime)
	return Message{
		ID:         m.ID,
		From:       m.From.EmailAddress.Address,
		FromName:   m.From.EmailAddress.Name,
		Subject:    m.Subject,
		ReceivedAt: t,
		HTML:       html,
		Text:       text,
	}, nil
}

// deltaSelect delta 拉取的头部字段，与列表一致
const deltaSelect = "id,subject,from,receivedDateTime,bodyPreview"

// AccessToken 换取 access_token，供需要在长连接内复用 token 的调用方（如 SSE 轮询）使用
func (c *Client) AccessToken(ctx context.Context, acc Account) (string, error) {
	return c.accessToken(ctx, acc)
}

// DeltaInit 对指定文件夹（inbox / junkemail）建立 delta 同步基线：
// 翻完全量但丢弃内容，只返回 deltaLink，之后用 DeltaPull 拿增量。
func (c *Client) DeltaInit(ctx context.Context, tok, folder string) (string, error) {
	q := url.Values{}
	q.Set("$select", deltaSelect)
	u := fmt.Sprintf("%s/me/mailFolders/%s/messages/delta?%s", graphBase, url.PathEscape(folder), q.Encode())
	for {
		next, delta, _, err := c.deltaPage(ctx, tok, u)
		if err != nil {
			return "", err
		}
		if delta != "" {
			return delta, nil
		}
		if next == "" {
			return "", errors.New("delta: 响应缺少 deltaLink")
		}
		u = next
	}
}

// DeltaPull 用 deltaLink 拉增量，返回新增/变化的邮件与下一次用的 deltaLink
func (c *Client) DeltaPull(ctx context.Context, tok, deltaLink string) ([]Message, string, error) {
	u := deltaLink
	var out []Message
	for {
		next, delta, msgs, err := c.deltaPage(ctx, tok, u)
		if err != nil {
			return nil, "", err
		}
		out = append(out, msgs...)
		if delta != "" {
			return out, delta, nil
		}
		if next == "" {
			return nil, "", errors.New("delta: 响应缺少 deltaLink")
		}
		u = next
	}
}

// deltaPage 拉一页 delta 结果。被删除的条目（@removed）没有 from/时间，跳过。
func (c *Client) deltaPage(ctx context.Context, tok, u string) (next, delta string, msgs []Message, err error) {
	resp, err := c.graphGet(ctx, tok, u)
	if err != nil {
		return "", "", nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return "", "", nil, fmt.Errorf("graph delta status=%d", resp.StatusCode)
	}
	var data struct {
		Value     []graphMessage `json:"value"`
		NextLink  string         `json:"@odata.nextLink"`
		DeltaLink string         `json:"@odata.deltaLink"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return "", "", nil, err
	}
	for _, m := range data.Value {
		if m.ID == "" || m.From.EmailAddress.Address == "" {
			continue
		}
		t, _ := time.Parse(time.RFC3339, m.ReceivedDateTime)
		msgs = append(msgs, Message{
			ID:         m.ID,
			From:       m.From.EmailAddress.Address,
			FromName:   m.From.EmailAddress.Name,
			Subject:    m.Subject,
			Preview:    m.BodyPreview,
			ReceivedAt: t,
		})
	}
	return data.NextLink, data.DeltaLink, msgs, nil
}

type graphMessage struct {
	ID               string `json:"id"`
	Subject          string `json:"subject"`
	BodyPreview      string `json:"bodyPreview"`
	ReceivedDateTime string `json:"receivedDateTime"`
	Body             struct {
		ContentType string `json:"contentType"`
		Content     string `json:"content"`
	} `json:"body"`
	From struct {
		EmailAddress struct {
			Address string `json:"address"`
			Name    string `json:"name"`
		} `json:"emailAddress"`
	} `json:"from"`
}

func (c *Client) graphGet(ctx context.Context, tok, u string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+tok)
	req.Header.Set("Accept", "application/json")
	return c.http.Do(req)
}

func (c *Client) accessToken(ctx context.Context, acc Account) (string, error) {
	if acc.ClientID == "" || acc.RefreshToken == "" {
		return "", ErrMissingCreds
	}
	form := url.Values{}
	form.Set("client_id", acc.ClientID)
	form.Set("refresh_token", acc.RefreshToken)
	form.Set("grant_type", "refresh_token")
	form.Set("scope", graphScope)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := c.http.Do(req)
	if err != nil {
		// 网络层面失败（超时/DNS 等），不属于凭据失效
		return "", fmt.Errorf("token 请求网络错误: %v", err)
	}
	defer resp.Body.Close()

	var tr struct {
		AccessToken string `json:"access_token"`
		Error       string `json:"error"`
		ErrorDesc   string `json:"error_description"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&tr); err != nil {
		return "", err
	}
	if tr.Error != "" {
		return "", fmt.Errorf("%w: %s", ErrAuthFailed, tr.Error)
	}
	if tr.AccessToken == "" {
		return "", fmt.Errorf("%w: empty access_token", ErrAuthFailed)
	}
	return tr.AccessToken, nil
}

var (
	htmlTagRe  = regexp.MustCompile(`<[^>]*>`)
	htmlEntity = regexp.MustCompile(`&[a-zA-Z0-9#]+;`)
	wsRe       = regexp.MustCompile(`\s+`)
)

func stripHTML(s string) string {
	s = htmlTagRe.ReplaceAllString(s, " ")
	s = htmlEntity.ReplaceAllString(s, " ")
	return strings.TrimSpace(wsRe.ReplaceAllString(s, " "))
}
