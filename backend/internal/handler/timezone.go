package handler

import "time"

// cstZone 统一按东八区（中国时间）展示时间；服务器缺 tzdata 时回退固定偏移。
var cstZone = func() *time.Location {
	if loc, err := time.LoadLocation("Asia/Shanghai"); err == nil {
		return loc
	}
	return time.FixedZone("CST", 8*3600)
}()

// 时间展示布局：后台一律到秒，前台充值相关到分。
const (
	layoutSecond = "2006-01-02 15:04:05"
	layoutMinute = "2006-01-02 15:04"
)

// fmtCST 将时间转换为东八区后按给定布局格式化。
func fmtCST(t time.Time, layout string) string {
	return t.In(cstZone).Format(layout)
}
