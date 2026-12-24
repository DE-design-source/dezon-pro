/* Thực thi đề xuất Dezbot nhóm Mua hàng (đề xuất mua, trạng thái đơn đặt hàng) - đăng ký bằng registerExecutor('mh.<thaoTac>', ...) (xem registry.js).
   Ghi qua ĐÚNG đường của tab Mua hàng (PurchaseTab.jsx):
   - mh.sua: % đề xuất giảm (extra.dxGiam), % giảm giá NCC (giamGiaNcc), ngày cần đặt / tiến độ hàng (extra.ngayCanDat / extra.tienDo)
     của dòng -> qsGuard.updateLine (quyền cột, lịch sử, vẽ lạc quan, đồng bộ lại khi lỗi) như setDx / setDisc / setMh.
     Không gửi phiếu / đơn cho nhà cung cấp (gửi = thẻ Lark): người dùng tự bấm Gửi ở tab Mua hàng.
   - mh.doiTrangThai: chuyển bước đơn đã gửi -> qsApi.setPurchaseStatus như donBuoc (máy chủ kiểm lại trạng thái trước + quyền).
   Kiểm hết trước khi ghi: lệch 1 dòng / 1 đơn so với lúc đề xuất thì không ghi gì (staleRes). */
import { registerExecutor, sameVal, staleRes, withToasts, withToastErr } from './registry'
import { updateLine } from '../../state/qsGuard'
import { lineOf_, setState } from '../../state/store'
import { qsCan, qsTabOf } from '../../state/qsAccess'
import { mhPctIn_, mhAn_ } from '../../lib/purchase'
import * as api from '../../api/qsApi'

const TAB = 'muahang'
const NO_EDIT = 'Bạn chưa được cấp quyền Sửa ở QS > Mua hàng'
// Trường sửa được trên dòng -> nằm trong extra hay không; pct = số % (nhóm giá: dòng bị ẩn giá theo người tạo không sửa)
const FIELDS = { dxGiam: { extra: true, pct: true }, giamGiaNcc: { pct: true }, ngayCanDat: { extra: true }, tienDo: { extra: true } }
// Bước chuyển hợp lệ của đơn (nút ở khối Đơn đã gửi): trạng thái mới -> trạng thái phải đang có
const BUOC = { 'Đã đặt hàng': 'Đã duyệt', 'Đã nhận hàng': 'Đã đặt hàng' }
const fail = error => ({ ok: false, n: 0, error })

registerExecutor('mh.sua', async (t, c) => {
  if (qsTabOf((c && c.tab) || '') !== TAB) return fail('Mở tab Mua hàng rồi bấm Xác nhận (đề xuất này ghi như các ô của tab Mua hàng)')
  if (!qsCan(TAB, 'edit')) return fail(NO_EDIT)
  const edits = t.edits || []
  if (!edits.length) return fail('Đề xuất không có dòng nào để ghi')
  for (const e of edits) {
    const ks = Object.keys(e.set || {})
    if (!ks.length || ks.some(k => !FIELDS[k])) return fail('Đề xuất có trường giao diện không hỗ trợ nên chưa ghi gì')
    const l = lineOf_(e.lineId)
    if (!l) return staleRes('Dòng đã bị xoá kể từ lúc đề xuất nên chưa ghi gì')
    if (l._pending) return staleRes('Có dòng vừa thêm đang lưu nên chưa ghi gì, thử lại sau 1-2 giây')
    const ex = l.extra || {}
    if (Object.keys(e.truoc || {}).some(k => !FIELDS[k] || !sameVal(FIELDS[k].extra ? ex[k] : l[k], e.truoc[k]))) return staleRes()
    if (mhAn_(l) && ks.some(k => FIELDS[k].pct)) return fail('Dòng ' + (l.ten || '') + ' bị ẩn giá theo người tạo nên không sửa được % (chưa ghi gì)')
  }
  let n = 0
  const okTids = [], failedTids = []
  const { toasts } = await withToasts(async () => {
    for (const e of edits) {
      const l = lineOf_(e.lineId)
      const tid = e.tid != null ? String(e.tid) : ''
      if (!l) { if (tid) failedTids.push(tid); continue }
      const set = e.set, fields = {}
      let ex = null
      Object.keys(set).forEach(k => {
        const v = FIELDS[k].pct ? mhPctIn_(set[k]) : String(set[k] == null ? '' : set[k]).trim()
        if (!FIELDS[k].extra) { fields[k] = v; return }
        if (!ex) ex = { ...(l.extra || {}) }
        if (v) ex[k] = v; else delete ex[k]   // 0 / rỗng = bỏ khoá (như mhDxExtra_ / setMh)
      })
      if (ex) fields.extra = ex
      if (await updateLine(e.lineId, fields)) { n++; if (tid) okTids.push(tid) } else if (tid) failedTids.push(tid)
    }
  })
  return n === edits.length
    ? { ok: true, n }
    : { ok: false, n, error: withToastErr('Ghi được ' + n + '/' + edits.length + ' dòng', toasts), okTids, failedTids }
})

registerExecutor('mh.doiTrangThai', async t => {
  if (!qsCan(TAB, 'edit')) return fail(NO_EDIT)
  const orders = t.orders || []
  if (!orders.length) return fail('Đề xuất không có đơn nào để chuyển')
  if (orders.some(o => !o || !o.maDon || BUOC[o.sau] !== o.truoc)) return fail('Đơn chỉ chuyển được Đã duyệt -> Đã đặt hàng -> Đã nhận hàng, mỗi lần 1 bước')
  const list = (await api.getPurchaseOrders(t.maDA)) || []
  for (const o of orders) {
    const d = list.find(x => x && x.maDon === o.maDon)
    if (!d) return staleRes('Không còn thấy đơn ' + o.maDon + ' nên chưa ghi gì')
    if (d.trangThai !== o.truoc) return staleRes('Đơn ' + o.maDon + ' đã ở "' + (d.trangThai || '') + '" kể từ lúc đề xuất nên chưa ghi gì')
  }
  let n = 0
  const okTids = [], failedTids = [], rowErrors = {}
  const bump = () => { if (n) setState(s => ({ poSeq: (s.poSeq || 0) + 1 })) }
  for (let i = 0; i < orders.length; i++) {
    const o = orders[i]
    const tid = o.tid != null ? String(o.tid) : ''
    try {
      await api.setPurchaseStatus(o.maDon, o.sau)
      n++
      if (tid) okTids.push(tid)
    } catch (e) {
      const msg = 'Đơn ' + o.maDon + ': ' + ((e && e.message) || 'không chuyển được')
      if (tid) { failedTids.push(tid); rowErrors[tid] = msg }
      for (let j = i + 1; j < orders.length; j++) {
        const jt = orders[j] && orders[j].tid != null ? String(orders[j].tid) : ''
        if (jt) failedTids.push(jt)
      }
      bump()
      return { ok: false, n, error: (n ? 'Đã chuyển ' + n + '/' + orders.length + ' đơn. ' : '') + msg, okTids, failedTids, rowErrors }
    }
  }
  bump()
  return { ok: true, n }
})
