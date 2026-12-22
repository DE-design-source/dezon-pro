/* Thực thi đề xuất Dezbot nhóm Bóc tách (dòng: sửa / thêm / xoá) - đăng ký bằng registerExecutor('boc.<thaoTac>', ...) (xem registry.js).
   Ghi qua đúng hàm giao diện đang dùng: sửa = costActions.applyEditsRec (qsGuard.updateLine: quyền tab / cột / hạng mục, dòng ẩn giá,
   vẽ lạc quan, 1 bước hoàn tác), xoá = qsGuard.deleteLines (bước hoàn tác xoá), thêm = bocActions.addProdObj (gộp số lượng như khi
   kéo sản phẩm vào, bước hoàn tác thêm). Kiểm hết trước khi ghi: lệch 1 dòng so với lúc đề xuất thì không ghi dòng nào. */
import { registerExecutor, sameVal, staleRes, withToasts, withToastErr } from './registry'
import { deleteLines } from '../../state/qsGuard'
import { getState, lineOf_, reloadProducts } from '../../state/store'
import { applyEditsRec } from '../cost/costActions'
import { addProdObj } from '../breakdown/sheet/bocActions'
import { prodNode_ } from '../../lib/calc.js'
import { spNodeCodeOf_ } from '../../lib/tree.js'

const MSG_XOA = 'Có dòng đã bị xoá kể từ lúc đề xuất nên chưa ghi gì'
const MSG_TAM = 'Có dòng vừa thêm đang lưu nên chưa ghi gì, thử lại sau 1-2 giây'
const daDoi = (l, truoc) => Object.keys(truoc || {}).some(k => !sameVal(l[k], truoc[k]))
const loiN = (n, tong, toasts) => ({ ok: false, n, error: withToastErr('Ghi được ' + n + '/' + tong + ' dòng', toasts) })

registerExecutor('boc.sua', async t => {
  const edits = (t.edits || []).filter(e => e && e.lineId && e.fields)
  if (!edits.length) return { ok: false, n: 0, error: 'Đề xuất không có dòng nào để sửa' }
  for (const e of edits) {
    const l = lineOf_(e.lineId)
    if (!l) return staleRes(MSG_XOA)
    if (l._pending) return staleRes(MSG_TAM)
    if (daDoi(l, e.truoc)) return staleRes()
  }
  const { r: n, toasts } = await withToasts(() => applyEditsRec(edits.map(e => ({ id: e.lineId, fields: e.fields })), 'Dezbot đã sửa', 'Dezbot: sửa ' + edits.length + ' dòng'))
  return n === edits.length ? { ok: true, n } : loiN(n, edits.length, toasts)
})

registerExecutor('boc.xoa', async t => {
  const ls = (t.lines || []).filter(x => x && x.lineId)
  if (!ls.length) return { ok: false, n: 0, error: 'Đề xuất không có dòng nào để xoá' }
  for (const x of ls) {
    const l = lineOf_(x.lineId)
    if (!l) return staleRes(MSG_XOA)
    if (l._pending) return staleRes(MSG_TAM)
    if (!sameVal(l.ten, x.ten) || !sameVal(l.soLuong, x.soLuong)) return staleRes()
    if (x.donGiaBan !== undefined && !sameVal(l.donGiaBan, x.donGiaBan)) return staleRes()
    if (x.tang !== undefined && !sameVal(l.tang, x.tang)) return staleRes()
    if (x.khuVuc !== undefined && !sameVal(l.khuVuc, x.khuVuc)) return staleRes()
  }
  const { r: n, toasts } = await withToasts(() => deleteLines(ls.map(x => x.lineId), { confirm: false }))
  return n === ls.length ? { ok: true, n } : loiN(n, ls.length, toasts)
})

registerExecutor('boc.them', async t => {
  const id = t.recordId == null ? '' : String(t.recordId)
  const find = () => (getState().products || []).find(p => (id ? String(p.recordId) === id : !!t.ma && p.ma === t.ma))
  let p = find()
  if (!p) { await reloadProducts(); p = find() }
  if (!p) return staleRes('Không còn thấy sản phẩm ' + (t.ten || t.ma || '') + ' trong danh mục nên chưa thêm gì')
  if (t.ten && !sameVal(p.ten, t.ten)) return staleRes()
  const st = getState()
  const node = t.nhom || String(spNodeCodeOf_(p) || prodNode_(p, st.node, false) || st.node || '')
  const { r, toasts } = await withToasts(() => addProdObj(p, { sl: Number(t.soLuong) || 1, floor: t.tang || '', node }))
  return r ? { ok: true, n: 1, meta: { lineId: r.lineId, nhom: node, tang: t.tang || '', merged: !!r.merged } } : { ok: false, n: 0, error: withToastErr('Chưa thêm được ' + (p.ten || 'sản phẩm'), toasts) }
})
