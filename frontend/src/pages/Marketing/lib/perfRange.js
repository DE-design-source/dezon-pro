/* Kỳ xem của tab Hiệu suất: như getRange (mktEngine) nhưng "hôm nay" là ngày hiện tại theo giờ VN, không phải ngày lúc mở trang */
import { addD, monday, parseDate, ymd } from './mktEngine'

export const todayVN = () => new Date().toLocaleDateString('en-CA', { timeZone: 'Asia/Ho_Chi_Minh' })

export function perfRange(ui, today) {
  const t = parseDate(today), y = t.getFullYear(), m = t.getMonth()
  const out = (f, e) => ({ from: ymd(f), to: ymd(e) })
  if (ui.rp === 'today') return out(t, t)
  if (ui.rp === 'week') return out(monday(t), t)
  if (ui.rp === 'lweek') return out(addD(monday(t), -7), addD(monday(t), -1))
  if (ui.rp === 'lmonth') return out(new Date(y, m - 1, 1), new Date(y, m, 0))
  if (ui.rp === '30') return out(addD(t, -29), t)
  if (ui.rp === 'custom' && ui.from && ui.to) return ui.to < ui.from ? { from: ui.to, to: ui.from } : { from: ui.from, to: ui.to }
  return out(new Date(y, m, 1), t)
}
