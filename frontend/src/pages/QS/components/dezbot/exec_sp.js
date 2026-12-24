/* Thực thi đề xuất Dezbot nhóm Sản phẩm (sửa / duyệt / xoá) - đăng ký bằng registerExecutor('sp.<thaoTac>', ...) (xem registry.js).
   Ghi đúng như tab Danh sách sản phẩm (products/list/spActions.js): sửa = PATCH /products/:key như spInlineSave (hoàn tác Ctrl+Z,
   sửa nội dung thì phải duyệt lại), duyệt = setSpDuyet cả nhóm biến thể như spDuyetBulk, xoá = deleteDbProduct như spBulkDelete
   (Admin) hoặc requestDeleteProducts như spBulkRequest. Hộp hỏi lại do khung Dezbot làm (qsConfirm khi nguy hiểm) nên không hỏi lần 2.
   Kiểm hết trước khi ghi: sản phẩm không còn / giá trị đã đổi kể từ lúc đề xuất -> staleRes, không ghi gì. Máy chủ kiểm lại quyền. */
import { registerExecutor, sameVal, staleRes } from './registry'
import * as api from '../../api/qsApi'
import { getState, reloadProducts, refreshNotifCount } from '../../state/store'
import { qsCan } from '../../state/qsAccess'
import { tkNum_ } from '../../lib/format.js'
import { patchProducts, spUndoPush_ } from '../products/list/spActions'
import { spKey_, spEditRaw_, spPatchLocal_, spNhomBienThe_ } from '../products/list/spModel'
import { LY_DO_MAX } from '../admin/adminUtil'

const errMsg = e => String((e && e.message) || e || '')
const spOf = key => (getState().products || []).find(p => spKey_(p) === String(key || '')) || null
async function ensureSpLoaded(keys) {
  if ((keys || []).some(k => !spOf(k))) await reloadProducts()
}
const goneRes = ten => staleRes('Sản phẩm "' + (ten || '?') + '" không còn trong danh mục kể từ lúc đề xuất nên chưa ghi gì')
const noPerm = (action, vn) => (qsCan('sanpham', action) ? '' : 'Bạn chưa được cấp quyền ' + vn + ' ở QS > Danh sách sản phẩm')

/* Giá trị ô như lúc sửa trên bảng: số đọc bằng tkNum_ (khớp qscore.ToNumber ở máy chủ) */
const curVal = (p, f) => (f.num ? tkNum_(spEditRaw_(p, f.col)) : spEditRaw_(p, f.col))
/* Chuỗi gửi máy chủ như spInlineSave: tiền chỉ giữ chữ số */
const sendVal = f => {
  const v = String(f.sau == null ? '' : f.sau).trim()
  return f.money ? v.replace(/[^\d]/g, '') : v
}

registerExecutor('sp.sua', async t => {
  const deny = noPerm('edit', 'Sửa')
  if (deny) return { ok: false, n: 0, error: deny }
  const edits = t.edits || []
  await ensureSpLoaded(edits.map(e => e && e.key))
  for (const e of edits) {
    const p = spOf(e.key)
    if (!p) return goneRes(e.ten)
    if (p.spChung) return { ok: false, n: 0, error: 'Sản phẩm "' + (p.ten || p.ma) + '" thuộc kho chung Dezon, không sửa được' }
    if ((e.fields || []).some(f => !sameVal(curVal(p, f), f.truoc))) return staleRes()
  }
  let n = 0
  const errs = [], undo = [], okTids = [], failedTids = [], rowErrors = {}
  for (const e of edits) {
    const p = spOf(e.key)
    const tid = e.tid != null ? String(e.tid) : ''
    const d = { 'MÃ SẢN PHẨM': p.ma }
    ;(e.fields || []).forEach(f => { d[f.lark] = sendVal(f) })
    try {
      const key = String(p.recordId || p.ma)
      const res = await api.updateDbProductTracked(key, d)
      if (res && res.updated === false) {
        const msg = (p.ten || p.ma) + ': máy chủ báo không có gì thay đổi nên chưa lưu'
        errs.push(msg)
        if (tid) { failedTids.push(tid); rowErrors[tid] = msg }
        continue
      }
      ;(e.fields || []).forEach(f => undo.push({ key, ma: p.ma, lark: f.lark, col: f.col, old: spEditRaw_(p, f.col) }))
      const daDuyetLai = !!(res && res.daDuyet === false && p.daDuyet)   // sửa nội dung -> phải duyệt lại
      patchProducts([spKey_(p)], x => {
        let q = x
        ;(e.fields || []).forEach(f => { q = spPatchLocal_(q, f.lark, f.col, sendVal(f)) })
        if (daDuyetLai) q = { ...q, daDuyet: false, nguoiDuyet: '', ngayDuyet: '' }
        return q
      })
      n++
      if (tid) okTids.push(tid)
    } catch (er) {
      const msg = (p.ten || p.ma) + ': ' + errMsg(er)
      errs.push(msg)
      if (tid) { failedTids.push(tid); rowErrors[tid] = msg }
    }
  }
  spUndoPush_(undo, 'Dezbot sửa ' + n + ' sản phẩm')
  return errs.length
    ? { ok: false, n, error: 'Ghi được ' + n + '/' + edits.length + ' sản phẩm. Lỗi: ' + errs.join(' | '), okTids, failedTids, rowErrors }
    : { ok: true, n }
})

registerExecutor('sp.duyet', async (t, c) => {
  const items = t.items || [], approve = t.approve !== false
  await ensureSpLoaded(items.map(it => it && it.key))
  const all = getState().products || []
  /* xác nhận từng phần: biến thể cùng nhóm nằm ở dòng KHÁC chưa chọn của thẻ thì không duyệt kèm (người dùng đã bỏ chọn) */
  const chon = new Set(items.map(it => String(it.key)))
  const boQua = new Set(((((c && c.full) || {}).thucThi || {}).items || []).map(it => String(it && it.key)).filter(k => !chon.has(k)))
  const nhom = [], da = {}, itemKeys = []
  for (const it of items) {
    const p = spOf(it.key)
    if (!p) return goneRes(it.ten)
    if (it.truoc && !sameVal(!!p.daDuyet, !!it.truoc.daDuyet)) return staleRes()
    const keys = []
    spNhomBienThe_(all, p).forEach(x => { const k = spKey_(x); if (k && !x.spChung && !boQua.has(k)) { keys.push(k); if (!da[k]) { da[k] = 1; nhom.push(x) } } })
    itemKeys.push(keys.length ? keys : [String(it.key)])
  }
  if (!nhom.length) return { ok: false, n: 0, error: 'Sản phẩm kho chung Dezon, không đổi được trạng thái duyệt' }
  const r = await api.setSpDuyet(nhom.map(p => String(p.recordId || p.ma)), approve)
  const errs = (r && r.errors) || []
  if (errs.length) {
    await reloadProducts()
    const errMap = new Map()
    errs.forEach(e => { if (e && e.key != null) errMap.set(String(e.key), String(e.error || 'Lỗi')) })
    const sentCount = nhom.length
    const okCount = Number(r && r.ok) || 0
    const daDungCount = Number(r && r.daDung) || 0
    const doneCount = okCount + daDungCount
    const failedCount = Math.max(errs.length, sentCount - doneCount)
    const errsComplete = doneCount + errs.length >= sentCount
    const omittedMsg = 'Không đổi được trạng thái duyệt (máy chủ chỉ trả chi tiết ' + errs.length + ' lỗi đầu)'
    const okTids = [], failedTids = [], rowErrors = {}
    items.forEach((it, idx) => {
      const tid = it.tid != null ? String(it.tid) : ''
      if (!tid) return
      const keys = itemKeys[idx] || [String(it.key)]
      const hitKey = keys.find(k => errMap.has(String(k))) || (errMap.has(String(it.key)) ? String(it.key) : null)
      if (hitKey !== null) {
        failedTids.push(tid)
        rowErrors[tid] = errMap.get(String(hitKey))
      } else if (doneCount <= 0) {
        failedTids.push(tid)
        rowErrors[tid] = omittedMsg
      } else if (errsComplete) {
        okTids.push(tid)
      } else {
        const allOk = keys.every(k => { const fp = spOf(k); return fp && !!fp.daDuyet === approve })
        if (allOk) okTids.push(tid)
        else { failedTids.push(tid); rowErrors[tid] = omittedMsg }
      }
    })
    const extra = failedCount > errs.length ? ' (và ' + (failedCount - errs.length) + ' lỗi khác)' : ''
    return { ok: false, n: okCount, error: failedCount + ' sản phẩm không đổi được trạng thái: ' + errs.map(e => e.key + ': ' + e.error).join(' | ') + extra, okTids, failedTids, rowErrors }
  }
  patchProducts(nhom.map(spKey_), x => ({ ...x, daDuyet: approve }))
  await reloadProducts()
  return { ok: true, n: items.length }
})

registerExecutor('sp.xoa', async t => {
  const deny = noPerm('delete', 'Xoá')
  if (deny) return { ok: false, n: 0, error: deny }
  const items = t.items || []
  await ensureSpLoaded(items.map(it => it && it.key))
  const prods = []
  for (const it of items) {
    const p = spOf(it.key)
    if (!p) return goneRes(it.ten)
    if (p.spChung) return { ok: false, n: 0, error: 'Sản phẩm "' + (p.ten || p.ma) + '" thuộc kho chung Dezon, không xoá được' }
    prods.push({ p, tid: it.tid != null ? String(it.tid) : '' })
  }
  if (t.mode === 'yeuCau') {
    const lyDo = [...String(t.lyDo || '')].slice(0, LY_DO_MAX).join('')
    const r = await api.requestDeleteProducts(prods.map(({ p }) => ({ maSP: p.ma || spKey_(p), id: p.recordId || '', ten: p.ten || '' })), lyDo)
    refreshNotifCount()
    return { ok: true, n: (r && r.count) != null ? Number(r.count) : prods.length }
  }
  let n = 0
  const errs = [], okTids = [], failedTids = [], rowErrors = {}
  for (const { p, tid } of prods) {
    try {
      await api.deleteDbProduct(String(p.recordId || p.ma))
      n++
      if (tid) okTids.push(tid)
    } catch (e) {
      const msg = (p.ten || p.ma) + ': ' + errMsg(e)
      errs.push(msg)
      if (tid) { failedTids.push(tid); rowErrors[tid] = msg }
    }
  }
  await reloadProducts()
  return errs.length
    ? { ok: false, n, error: 'Đã xoá ' + n + '/' + prods.length + ' sản phẩm. Lỗi: ' + errs.join(' | '), okTids, failedTids, rowErrors }
    : { ok: true, n }
})
