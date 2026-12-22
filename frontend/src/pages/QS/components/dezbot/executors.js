/* Chạy 1 thẻ đề xuất Dezbot đã được người dùng xác nhận: tìm hàm thực thi đã đăng ký (registry.js), kiểm thẻ còn đúng dự án
   đang mở, gom kết quả về { ok, n, error, stale }. Hàm thực thi của từng nhóm nạp tại đây (1 chỗ duy nhất).
   tids (thẻ nhiều đối tượng, splitIds khác null): chỉ ghi các đối tượng đã chọn - thucThi lọc theo tid rồi gọi hàm thực thi như cũ. */
import { getExecutor, splitIds, pickThucThi } from './registry'
import './exec_boc'
import './exec_sp'
import './exec_da'
import './exec_mh'

export async function runProposal(p, ctx, tids) {
  const fn = p ? getExecutor(p.nhom, p.thaoTac) : null
  if (!fn) return { ok: false, n: 0, error: 'Giao diện chưa hỗ trợ thực hiện loại đề xuất này' }
  let t = p.thucThi || {}
  const c = ctx || {}
  if (t.maDA && t.maDA !== (c.maDA || '')) {
    return { ok: false, n: 0, stale: true, error: 'Đề xuất thuộc dự án ' + t.maDA + ' nhưng đang mở dự án khác nên chưa ghi gì' }
  }
  if (Array.isArray(tids)) {
    if (!splitIds(p)) return { ok: false, n: 0, error: 'Đề xuất này chỉ xác nhận được cả thẻ' }
    t = pickThucThi(t, tids)
    if (!Object.values(t).some(v => Array.isArray(v) && v.length)) return { ok: false, n: 0, error: 'Đối tượng đã chọn không có gì để ghi' }
  }
  try {
    const r = (await fn(t, { ...c, proposal: Array.isArray(tids) ? { ...p, thucThi: t } : p, full: p })) || {}
    return {
      ok: !!r.ok,
      n: Number(r.n) || 0,
      error: r.ok ? '' : String(r.error || 'Không ghi được'),
      stale: !!r.stale,
      msg: r.ok ? String(r.msg || '') : '',
      meta: r.ok && r.meta ? r.meta : undefined,
      ...(Array.isArray(r.okTids) ? { okTids: r.okTids } : {}),
      ...(Array.isArray(r.failedTids) ? { failedTids: r.failedTids } : {}),
      ...(r.rowErrors ? { rowErrors: r.rowErrors } : {}),
    }
  } catch (e) {
    return { ok: false, n: 0, error: String((e && e.message) || e || 'Không ghi được') }
  }
}
