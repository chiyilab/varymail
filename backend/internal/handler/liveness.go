package handler

import (
	"log"
	"time"

	"vue-go-app/backend/internal/model"
)

// 半小时验活：邮箱按周期 1~6 均衡分组，每 5 分钟轮到一个周期，
// 周期 1 在 :00/:30 验活，周期 2 在 :05/:35……周期 6 在 :25/:55，
// 即每个邮箱每 30 分钟被验一次。
const livenessCycles = 6

// cycleActiveCounts 各周期当前 active 邮箱数（下标 1~livenessCycles），供均衡分配
func (h *MailboxHandler) cycleActiveCounts() [livenessCycles + 1]int64 {
	var counts [livenessCycles + 1]int64
	var rows []struct {
		Cycle int
		N     int64
	}
	h.DB.Model(&model.Mailbox{}).Select("cycle, count(*) as n").
		Where("status = ? AND cycle BETWEEN 1 AND ?", model.MailboxActive, livenessCycles).
		Group("cycle").Scan(&rows)
	for _, r := range rows {
		counts[r.Cycle] = r.N
	}
	return counts
}

// pickCycle 挑当前数量最少的周期并计入，使同批分配也保持均衡
func pickCycle(counts *[livenessCycles + 1]int64) int {
	best := 1
	for i := 2; i <= livenessCycles; i++ {
		if counts[i] < counts[best] {
			best = i
		}
	}
	counts[best]++
	return best
}

// StartLiveness 启动半小时验活：先给存量未分配周期的邮箱补周期，
// 然后对齐到 5 分钟边界，每 5 分钟验活轮到的周期
func (h *MailboxHandler) StartLiveness() {
	go func() {
		h.assignMissingCycles()
		h.resumeValidating()
		for {
			now := time.Now()
			next := now.Truncate(5 * time.Minute).Add(5 * time.Minute)
			time.Sleep(next.Sub(now))
			cycle := (next.Minute()%30)/5 + 1
			go h.livenessCheck(cycle)
		}
	}()
}

// assignMissingCycles 给周期缺失的存量邮箱按均衡原则补周期
func (h *MailboxHandler) assignMissingCycles() {
	var ids []uint
	h.DB.Model(&model.Mailbox{}).
		Where("cycle < 1 OR cycle > ?", livenessCycles).
		Order("id").Pluck("id", &ids)
	if len(ids) == 0 {
		return
	}
	counts := h.cycleActiveCounts()
	for _, id := range ids {
		h.DB.Model(&model.Mailbox{}).Where("id = ?", id).Update("cycle", pickCycle(&counts))
	}
	log.Printf("🔄 验活周期补分配 %d 个邮箱", len(ids))
}

// resumeValidating 进程重启后，把卡在“验证中”的邮箱重新验活，避免永久停留在 validating
func (h *MailboxHandler) resumeValidating() {
	var ids []uint
	h.DB.Model(&model.Mailbox{}).
		Where("status = ?", model.MailboxValidating).
		Order("id").Pluck("id", &ids)
	if len(ids) == 0 {
		return
	}
	log.Printf("🔁 恢复 %d 个验证中断的邮箱重新验活", len(ids))
	h.verifyBatch(ids)
}

// livenessCheck 验活指定周期内 active 的邮箱：不置验证中，
// 验证失败直接改失效，结果照常经 statusHub 推送
func (h *MailboxHandler) livenessCheck(cycle int) {
	var ids []uint
	h.DB.Model(&model.Mailbox{}).
		Where("cycle = ? AND status = ?", cycle, model.MailboxActive).
		Order("id").Pluck("id", &ids)
	if len(ids) == 0 {
		return
	}
	log.Printf("💓 验活周期 %d：%d 个邮箱", cycle, len(ids))
	h.verifyBatch(ids)
}
