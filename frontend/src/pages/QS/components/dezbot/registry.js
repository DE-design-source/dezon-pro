/* Sổ đăng ký thực thi đề xuất của Dezbot (N54). Máy chủ chỉ trả THẺ đề xuất (khoá "proposals" của /assistant/qs/chat);
   chỉ khi người dùng bấm Xác nhận trên thẻ, giao diện mới ghi qua ĐÚNG hàm ghi QS đang dùng (state/qsGuard.js, state/store.js,
   api/qsApi.js...): quyền, kiểm phiên bản 409, lịch sử hoàn tác, cập nhật store giữ nguyên như khi người dùng tự sửa.
   Mỗi nhóm đăng ký trong file riêng (exec_boc.js, exec_sp.js, exec_da.js, exec_mh.js):
     registerExecutor('boc.sua', async (thucThi, ctx) => ({ ok, n, error, stale }))
   khoá = nhom + '.' + thaoTac (nhom: boc | sp | da | mh; thaoTac: sua | them | xoa | duyet | doiTrangThai).
   ctx = { maDA (dự án đang mở), tab (tab QS đang mở), proposal (thẻ, thucThi đã lọc theo đối tượng chọn), full (thẻ gốc chưa lọc) }.
   Trả: ok = đã ghi xong; n = số đối tượng đã ghi; error = câu lỗi tiếng Việt nguyên văn; stale = dữ liệu đã đổi kể từ lúc đề xuất
   (khác phiên bản / khác giá trị truoc): KHÔNG ghi gì, trả staleRes(). Ném lỗi = { ok: false, error: e.message }. */
import { getDialogs, subscribeDialogs } from '../common/dialogs'

const REG = {}

export function registerExecutor(key, fn) {
  REG[key] = fn
}

export const getExecutor = (nhom, thaoTac) => REG[nhom + '.' + thaoTac] || null

/* Thẻ nhiều đối tượng xác nhận được từng phần (hợp đồng tid): >= 2 doiTuong, mỗi cái có id riêng, và MỌI phần tử của MỌI mảng trong
   thucThi là object mang tid khớp 1 id. Thiếu 1 điều kiện (máy chủ cũ, mảng giá trị trơn...) -> null: thẻ chỉ xác nhận cả thẻ như cũ,
   tránh ghi lặp phần dùng chung khi tách. Trả danh sách id theo thứ tự doiTuong. */
export function splitIds(p) {
  const dt = (p && p.doiTuong) || []
  if (dt.length < 2) return null
  const ids = dt.map(d => (d && d.id != null ? String(d.id) : ''))
  if (ids.some(x => !x) || new Set(ids).size !== ids.length) return null
  let n = 0
  for (const v of Object.values((p && p.thucThi) || {})) {
    if (!Array.isArray(v)) continue
    for (const x of v) {
      if (!x || typeof x !== 'object' || !ids.includes(String(x.tid == null ? '' : x.tid))) return null
      n++
    }
  }
  return n ? ids : null
}

/* thucThi chỉ còn phần của các đối tượng đã chọn: mọi mảng lọc theo tid, khoá khác (maDA, approve, mode...) giữ nguyên */
export function pickThucThi(t, tids) {
  const keep = new Set((tids || []).map(String))
  const out = { ...(t || {}) }
  Object.keys(out).forEach(k => {
    if (Array.isArray(out[k])) out[k] = out[k].filter(x => x && keep.has(String(x.tid == null ? '' : x.tid)))
  })
  return out
}

/* Cùng giá trị (số so theo số, chữ so theo chuỗi, null / undefined = ''): dùng so "truoc" của thẻ với dữ liệu hiện tại */
export function sameVal(a, b) {
  if (typeof a === 'number' || typeof b === 'number') {
    const na = a == null || a === '' ? 0 : Number(a)
    const nb = b == null || b === '' ? 0 : Number(b)
    if (Number.isFinite(na) && Number.isFinite(nb)) return na === nb
  }
  return String(a == null ? '' : a) === String(b == null ? '' : b)
}

export const STALE_MSG = 'Dữ liệu đã đổi kể từ lúc đề xuất nên chưa ghi gì. Hãy hỏi lại Dezbot để đề xuất theo số mới.'
export const staleRes = msg => ({ ok: false, n: 0, stale: true, error: msg || STALE_MSG })

/* Chạy fn, gom các câu báo nhanh (qsToast) phát ra trong lúc đó. Hàm ghi của store (updateLine, deleteLines, addLine) báo lỗi máy chủ
   bằng toast rồi trả null / 0, câu tổng kết sau đó đè mất câu lỗi: lấy lại để thẻ + tin action có lỗi nguyên văn (vd 409) */
export async function withToasts(fn) {
  const seen = []
  let lastId = (getDialogs().toast || {}).id
  const off = subscribeDialogs(() => {
    const t = getDialogs().toast
    if (t && t.on && t.id !== lastId) { lastId = t.id; seen.push(t.text) }
  })
  try { return { r: await fn(), toasts: seen } } finally { off() }
}

/* Câu lỗi trong các toast đã gom (bỏ câu báo thành công / tổng kết), nối sau câu chính */
export function withToastErr(msg, toasts) {
  const loi = [...new Set((toasts || []).filter(s => s && !/^(Đã |Dezbot |\+)/.test(s)))]
  return loi.length ? msg + ' - ' + loi.join(' | ') : msg
}
