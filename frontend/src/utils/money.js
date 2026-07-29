/* 金额纠正：保留两位小数（舍弃多余位），非法或负数归零 */
export function trimMoney(v) {
  const n = Number(v)
  if (!Number.isFinite(n) || n < 0) return 0
  return Math.floor(n * 100) / 100
}

/* 金额输入监听：超过两位小数、或两位小数仍小于 0.01（如 0.00）时回退最后一位 */
export function moneyInput(e) {
  let v = e.target.value
  while (/\.\d{3,}$/.test(v)) v = v.slice(0, -1)
  while (/\.\d{2}$/.test(v) && Number(v) < 0.01) v = v.slice(0, -1)
  if (v !== e.target.value) e.target.value = v
  return v === '' ? null : Number(v)
}
