package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"vue-go-app/backend/internal/mailfetch"
	"vue-go-app/backend/internal/model"
	"vue-go-app/backend/internal/secretbox"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// 导入后异步验证的并发批大小
const verifyBatchSize = 10

type MailboxHandler struct {
	DB    *gorm.DB
	Fetch *mailfetch.Client
	Hub   *statusHub
}

func NewMailboxHandler(db *gorm.DB) *MailboxHandler {
	return &MailboxHandler{DB: db, Fetch: mailfetch.New(), Hub: newStatusHub()}
}

// statusHub 验证结果的进程内发布订阅：verifyOne 写库后发布，StatusStream 订阅并推送
type statusHub struct {
	mu   sync.Mutex
	subs map[chan model.Mailbox]bool
}

func newStatusHub() *statusHub {
	return &statusHub{subs: map[chan model.Mailbox]bool{}}
}

func (s *statusHub) subscribe() chan model.Mailbox {
	ch := make(chan model.Mailbox, 64)
	s.mu.Lock()
	s.subs[ch] = true
	s.mu.Unlock()
	return ch
}

func (s *statusHub) unsubscribe(ch chan model.Mailbox) {
	s.mu.Lock()
	delete(s.subs, ch)
	s.mu.Unlock()
}

func (s *statusHub) publish(mb model.Mailbox) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for ch := range s.subs {
		select {
		case ch <- mb:
		default: // 订阅者积压时丢弃，由兑底对账补齐
		}
	}
}

type importItem struct {
	Email        string `json:"email"`
	Password     string `json:"password"`
	ClientID     string `json:"client_id"`
	RefreshToken string `json:"refresh_token"`
}

type importReq struct {
	Items    []importItem `json:"items"`
	Services []string     `json:"services"` // 应用于本次全部导入邮箱的已注册服务名
}

// importServicesJSON 去重并过滤出存在的服务名，序列化为 Services 列的 JSON 数组文本
func (h *MailboxHandler) importServicesJSON(names []string) string {
	cleaned := make([]string, 0, len(names))
	seen := map[string]bool{}
	for _, n := range names {
		n = strings.TrimSpace(n)
		if n == "" || seen[n] {
			continue
		}
		seen[n] = true
		cleaned = append(cleaned, n)
	}
	if len(cleaned) == 0 {
		return "[]"
	}
	var exist []string
	h.DB.Model(&model.Service{}).Where("name IN ?", cleaned).Pluck("name", &exist)
	existSet := map[string]bool{}
	for _, n := range exist {
		existSet[n] = true
	}
	out := make([]string, 0, len(cleaned))
	for _, n := range cleaned {
		if existSet[n] {
			out = append(out, n)
		}
	}
	if len(out) == 0 {
		return "[]"
	}
	b, _ := json.Marshal(out)
	return string(b)
}

// Import 批量导入邮箱：先插入（状态=验证中）即返回最新插入的一页数据，
// 随后后台每 10 个一批换 token 验证有效性并回写状态（状态变化由 StatusStream 推送）。
func (h *MailboxHandler) Import(c *gin.Context) {
	var req importReq
	if err := c.ShouldBindJSON(&req); err != nil || len(req.Items) == 0 {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "没有可导入的邮箱"))
		return
	}

	imported, skipped, ids := 0, 0, make([]uint, 0, len(req.Items))
	servicesJSON := h.importServicesJSON(req.Services)
	counts := h.cycleActiveCounts()
	for _, it := range req.Items {
		email := strings.TrimSpace(it.Email)
		if email == "" {
			skipped++
			continue
		}
		// email 唯一，已存在则跳过
		var exists int64
		h.DB.Model(&model.Mailbox{}).Where("email = ?", email).Count(&exists)
		if exists > 0 {
			skipped++
			continue
		}
		mb := model.Mailbox{
			Email:        email,
			Password:     secretbox.Encrypt(it.Password),
			ClientID:     secretbox.Encrypt(strings.TrimSpace(it.ClientID)),
			RefreshToken: secretbox.Encrypt(strings.TrimSpace(it.RefreshToken)),
			Status:       model.MailboxValidating,
			Cycle:        pickCycle(&counts),
			Services:     servicesJSON,
		}
		if err := h.DB.Create(&mb).Error; err != nil {
			skipped++
			continue
		}
		imported++
		ids = append(ids, mb.ID)
	}

	// 从最后插入的往前验证
	reverseIDs(ids)
	if len(ids) > 0 {
		go h.verifyBatch(ids)
	}

	// 返回最新插入的一页（10 条），前端直接上屏，无需再查列表
	latest := ids
	if len(latest) > 10 {
		latest = latest[:10]
	}
	items := make([]gin.H, 0, len(latest))
	if len(latest) > 0 {
		var list []model.Mailbox
		h.DB.Where("id IN ?", latest).Order("id desc").Find(&list)
		for _, mb := range list {
			items = append(items, mailboxItem(mb))
		}
	}
	c.JSON(http.StatusOK, model.SuccessResponse(gin.H{"imported": imported, "skipped": skipped, "items": items}))
}

// reverseIDs 就地反转，使验证从最后插入的开始
func reverseIDs(ids []uint) {
	for i, j := 0, len(ids)-1; i < j; i, j = i+1, j-1 {
		ids[i], ids[j] = ids[j], ids[i]
	}
}

// verifyBatch 每 10 个一批并发验证给定邮箱，回写 active / expired
func (h *MailboxHandler) verifyBatch(ids []uint) {
	for start := 0; start < len(ids); start += verifyBatchSize {
		end := start + verifyBatchSize
		if end > len(ids) {
			end = len(ids)
		}
		var wg sync.WaitGroup
		for _, id := range ids[start:end] {
			wg.Add(1)
			go func(id uint) {
				defer wg.Done()
				h.verifyOne(id)
			}(id)
		}
		wg.Wait()
	}
}

// verifyOne 换 token 验证单个邮箱并回写状态
func (h *MailboxHandler) verifyOne(id uint) {
	h.VerifyMailbox(id)
}

// VerifyMailbox 换 token 验证单个邮箱、回写状态并推送，返回验证后是否有效。
// 购买时用它同步挑可用邮箱：验活失败的直接标记失效，再换下一个。
func (h *MailboxHandler) VerifyMailbox(id uint) bool {
	var mb model.Mailbox
	if err := h.DB.First(&mb, id).Error; err != nil {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	status := model.MailboxActive
	if err := h.Fetch.Verify(ctx, mailfetch.Account{
		Email: mb.Email, ClientID: mb.PlainClientID(), RefreshToken: mb.PlainRefreshToken(),
	}); err != nil {
		// 只有凭据被明确拒绝才判失效；网络错误（超时/DNS 等）当正常处理，等下轮验活再判
		if errors.Is(err, mailfetch.ErrAuthFailed) {
			status = model.MailboxExpired
		}
	}
	now := time.Now()
	h.DB.Model(&model.Mailbox{}).Where("id = ?", id).
		Updates(map[string]any{"status": status, "last_check_at": now})
	mb.Status = status
	mb.LastCheckAt = &now
	h.Hub.publish(mb)
	return status == model.MailboxActive
}

// List 分页列出邮箱，支持关键词与状态过滤
func (h *MailboxHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}
	keyword := strings.TrimSpace(c.Query("keyword"))
	status := strings.TrimSpace(c.Query("status"))

	q := h.DB.Model(&model.Mailbox{})
	if keyword != "" {
		q = q.Where("email ILIKE ?", "%"+keyword+"%")
	}
	if status != "" {
		q = q.Where("status = ?", status)
	}

	var total int64
	q.Count(&total)
	var list []model.Mailbox
	q.Order("id desc").Offset((page - 1) * pageSize).Limit(pageSize).Find(&list)

	var svcTotal int64
	h.DB.Model(&model.Service{}).Count(&svcTotal)

	items := make([]gin.H, 0, len(list))
	for _, mb := range list {
		items = append(items, mailboxItem(mb))
	}
	c.JSON(http.StatusOK, model.SuccessResponse(gin.H{"items": items, "total": total, "service_total": svcTotal}))
}

// Services 返回某邮箱已购服务的详情（名称/logo/发件邮箱/验证码正则），
// 供收件箱发件人过滤与已购服务弹窗使用
func (h *MailboxHandler) Services(c *gin.Context) {
	var mb model.Mailbox
	if err := h.DB.First(&mb, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, model.ErrorResponse(404, "邮箱不存在"))
		return
	}
	var names []string
	if json.Unmarshal([]byte(mb.Services), &names) != nil || len(names) == 0 {
		c.JSON(http.StatusOK, model.SuccessResponse([]gin.H{}))
		return
	}
	var list []model.Service
	h.DB.Where("name IN ?", names).Find(&list)
	byName := map[string]model.Service{}
	for _, s := range list {
		byName[s.Name] = s
	}
	// 按已购顺序输出；服务已被删除的只返名称
	items := make([]gin.H, 0, len(names))
	for _, name := range names {
		s, ok := byName[name]
		if !ok {
			items = append(items, gin.H{"name": name})
			continue
		}
		items = append(items, gin.H{
			"name":         s.Name,
			"logo":         s.Logo,
			"sender_email": s.SenderEmail,
			"code_regex":   s.CodeRegex,
		})
	}
	c.JSON(http.StatusOK, model.SuccessResponse(items))
}

// mailboxItem 列表/导入返回的统一行格式
func mailboxItem(mb model.Mailbox) gin.H {
	var svcs []string
	if json.Unmarshal([]byte(mb.Services), &svcs) != nil {
		svcs = []string{}
	}
	return gin.H{
		"id":            mb.ID,
		"email":         mb.Email,
		"status":        mb.Status,
		"cycle":         mb.Cycle,
		"services":      svcs,
		"last_check_at": mb.LastCheckAt,
		"created_at":    mb.CreatedAt.Format("2006-01-02 15:04"),
	}
}

// StatusStream SSE 监听指定邮箱的验证状态：ids 为逗号分隔的邮箱 ID。
// 订阅发布机制：验证协程每完成一个即发布，这里订阅到就立即推送一条（event: mailbox），
// 全部出结果后推 done 并关闭；另有低频兑底对账，覆盖订阅前已出结果/邮箱被删的情况。
func (h *MailboxHandler) StatusStream(c *gin.Context) {
	pending := map[uint]bool{}
	for _, s := range strings.Split(c.Query("ids"), ",") {
		if n, err := strconv.ParseUint(strings.TrimSpace(s), 10, 64); err == nil {
			pending[uint(n)] = true
		}
		if len(pending) >= 100 {
			break
		}
	}
	if len(pending) == 0 {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "缺少 ids 参数"))
		return
	}

	sub := h.Hub.subscribe()
	defer h.Hub.unsubscribe(sub)

	w := c.Writer
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, "event: ready\ndata: {}\n\n")
	w.Flush()

	push := func(mb model.Mailbox) {
		delete(pending, mb.ID)
		if b, err := json.Marshal(mailboxItem(mb)); err == nil {
			fmt.Fprintf(w, "event: mailbox\ndata: %s\n\n", b)
		}
	}
	done := func() bool {
		if len(pending) > 0 {
			return false
		}
		fmt.Fprint(w, "event: done\ndata: {}\n\n")
		w.Flush()
		return true
	}

	// 订阅前已出结果的先补推一次
	reconcile := func() bool {
		ids := make([]uint, 0, len(pending))
		for id := range pending {
			ids = append(ids, id)
		}
		var list []model.Mailbox
		h.DB.Where("id IN ?", ids).Find(&list)
		found := map[uint]bool{}
		for _, mb := range list {
			found[mb.ID] = true
			if mb.Status != model.MailboxValidating {
				push(mb)
			}
		}
		for id := range pending {
			if !found[id] { // 已被删除的邮箱不再等待
				delete(pending, id)
			}
		}
		return done()
	}
	if reconcile() {
		return
	}
	w.Flush()

	ctx := c.Request.Context()
	ticker := time.NewTicker(15 * time.Second) // 兑底对账 + 心跳
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case mb := <-sub:
			if !pending[mb.ID] {
				continue
			}
			push(mb)
			if done() {
				return
			}
			w.Flush()
		case <-ticker.C:
			if reconcile() {
				return
			}
			fmt.Fprint(w, ": ping\n\n")
			w.Flush()
		}
	}
}

type idsReq struct {
	IDs []uint `json:"ids"`
}

// Delete 删除单个邮箱
func (h *MailboxHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := h.DB.Delete(&model.Mailbox{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, "删除失败"))
		return
	}
	c.JSON(http.StatusOK, model.SuccessResponse(nil))
}

// BatchDelete 批量删除
func (h *MailboxHandler) BatchDelete(c *gin.Context) {
	var req idsReq
	if err := c.ShouldBindJSON(&req); err != nil || len(req.IDs) == 0 {
		c.JSON(http.StatusBadRequest, model.ErrorResponse(400, "请选择要删除的邮箱"))
		return
	}
	if err := h.DB.Delete(&model.Mailbox{}, req.IDs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, model.ErrorResponse(500, "删除失败"))
		return
	}
	c.JSON(http.StatusOK, model.SuccessResponse(gin.H{"deleted": len(req.IDs)}))
}

// Messages 取件：拉某邮箱邮件头部，支持分页（page/pageSize）与按发件人过滤（sender）。
func (h *MailboxHandler) Messages(c *gin.Context) {
	var mb model.Mailbox
	if err := h.DB.First(&mb, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, model.ErrorResponse(404, "邮箱不存在"))
		return
	}
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 50 {
		pageSize = 20
	}
	sender := strings.TrimSpace(c.Query("sender"))

	ctx, cancel := context.WithTimeout(c.Request.Context(), 25*time.Second)
	defer cancel()
	msgs, hasMore, err := h.Fetch.ListMessages(ctx, mailfetch.Account{
		Email: mb.Email, ClientID: mb.PlainClientID(), RefreshToken: mb.PlainRefreshToken(),
	}, pageSize, (page-1)*pageSize, sender)
	if err != nil {
		// 仅凭据失效才回写状态；网络错误只提示，不杀邮箱
		if errors.Is(err, mailfetch.ErrAuthFailed) {
			h.DB.Model(&model.Mailbox{}).Where("id = ?", mb.ID).Update("status", model.MailboxExpired)
			c.JSON(http.StatusBadGateway, model.ErrorResponse(502, "取件失败，邮箱可能已失效"))
			return
		}
		c.JSON(http.StatusBadGateway, model.ErrorResponse(502, "网络错误，请稍后重试"))
		return
	}
	c.JSON(http.StatusOK, model.SuccessResponse(gin.H{"items": msgs, "has_more": hasMore, "page": page}))
}

// Stream SSE 实时推送新邮件：inbox + junkemail 双 delta 流，每 3 秒增量拉取，
// 可选 sender 参数按发件人过滤。delta 状态只存在本次连接内存中，断开即弃，
// 重连重新建立基线，不会有脏数据。
func (h *MailboxHandler) Stream(c *gin.Context) {
	var mb model.Mailbox
	if err := h.DB.First(&mb, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, model.ErrorResponse(404, "邮箱不存在"))
		return
	}
	acc := mailfetch.Account{Email: mb.Email, ClientID: mb.PlainClientID(), RefreshToken: mb.PlainRefreshToken()}
	streamMail(c, h.Fetch, acc, strings.TrimSpace(c.Query("sender")))
}

// streamMail 建立 inbox/junkemail 双 delta 流，按 sender 过滤实时推送新邮件，
// 供后台邮箱取件与用户端购买取件复用（发件人由调用方决定）。
func streamMail(c *gin.Context, fetch *mailfetch.Client, acc mailfetch.Account, sender string) {
	ctx := c.Request.Context()
	tok, err := fetch.AccessToken(ctx, acc)
	if err != nil {
		c.JSON(http.StatusBadGateway, model.ErrorResponse(502, "取件失败，邮箱可能已失效"))
		return
	}

	// 建立两个文件夹的 delta 基线，允许单个失败（如账号无 junkemail 权限）
	links := map[string]string{}
	for _, folder := range []string{"inbox", "junkemail"} {
		initCtx, cancel := context.WithTimeout(ctx, 25*time.Second)
		link, err := fetch.DeltaInit(initCtx, tok, folder)
		cancel()
		if err == nil {
			links[folder] = link
		}
	}
	if len(links) == 0 {
		c.JSON(http.StatusBadGateway, model.ErrorResponse(502, "建立邮件监听失败"))
		return
	}

	w := c.Writer
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, "event: ready\ndata: {}\n\n")
	w.Flush()

	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			var batch []mailfetch.Message
			for folder, link := range links {
				pullCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
				msgs, newLink, err := fetch.DeltaPull(pullCtx, tok, link)
				cancel()
				if err != nil {
					// 多为 access_token 过期，重换一次，下个周期继续用旧 deltaLink
					if t2, e2 := fetch.AccessToken(ctx, acc); e2 == nil {
						tok = t2
					}
					continue
				}
				links[folder] = newLink
				batch = append(batch, msgs...)
			}
			if sender != "" {
				filtered := batch[:0]
				for _, m := range batch {
					if strings.EqualFold(m.From, sender) {
						filtered = append(filtered, m)
					}
				}
				batch = filtered
			}
			sort.Slice(batch, func(i, j int) bool { return batch[i].ReceivedAt.Before(batch[j].ReceivedAt) })
			for _, m := range batch {
				b, err := json.Marshal(m)
				if err != nil {
					continue
				}
				fmt.Fprintf(w, "event: mail\ndata: %s\n\n", b)
			}
			fmt.Fprint(w, ": ping\n\n")
			w.Flush()
		}
	}
}

// MessageDetail 取单封邮件完整正文
func (h *MailboxHandler) MessageDetail(c *gin.Context) {
	var mb model.Mailbox
	if err := h.DB.First(&mb, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, model.ErrorResponse(404, "邮箱不存在"))
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 25*time.Second)
	defer cancel()
	msg, err := h.Fetch.GetMessage(ctx, mailfetch.Account{
		Email: mb.Email, ClientID: mb.PlainClientID(), RefreshToken: mb.PlainRefreshToken(),
	}, c.Param("msgId"))
	if err != nil {
		c.JSON(http.StatusBadGateway, model.ErrorResponse(502, "读取邮件失败"))
		return
	}
	c.JSON(http.StatusOK, model.SuccessResponse(msg))
}

