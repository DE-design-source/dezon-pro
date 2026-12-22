/* Thực thi đề xuất Dezbot nhóm Bóc tách (dòng: sửa / thêm / xoá) - đăng ký bằng registerExecutor('boc.<thaoTac>', ...) (xem registry.js).
   Ghi qua đúng hàm giao diện đang dùng: sửa = costActions.applyEditsRec (qsGuard.updateLine: quyền tab / cột / hạng mục, dòng ẩn giá,
   vẽ lạc quan, 1 bước hoàn tác), xoá = qsGuard.deleteLines (bước hoàn tác xoá), thêm = bocActions.addProdObj (gộp số lượng như khi
   kéo sản phẩm vào, bước hoàn tác thêm). Kiểm hết trước khi ghi: lệch 1 dòng so với lúc đề xuất thì không ghi dòng nào. */
import { registerExecutor, sameVal, staleRes, withToasts, withToastErr } from './registry'
import { deleteLines, updateLine } from '../../state/qsGuard'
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

const findProdForBatch = (list, it) => {
  const id = it.recordId == null ? '' : String(it.recordId)
  return (list || []).find(p => (id ? String(p.recordId) === id : !!it.ma && p.ma === it.ma)) || null
}

registerExecutor('boc.themLo', async t => {
  const items = (Array.isArray(t.items) ? t.items : []).filter(it => it && (it.recordId != null && it.recordId !== '' || it.ma))
  if (!items.length) return { ok: false, n: 0, error: 'Lô đề xuất không có dòng sản phẩm nào' }
  const st0 = getState()
  if (st0.syncing) return { ok: false, n: 0, error: 'QS đang đồng bộ dữ liệu, chưa thêm lô được — thử lại sau giây lát' }
  if (!st0.cur || st0.cur.maDA !== t.maDA) return staleRes('Đã đổi dự án kể từ lúc đề xuất nên chưa thêm dòng nào')

  // Tải lại danh mục SP đúng 1 lần nếu thiếu bất kỳ sản phẩm nào trong cache
  if (items.some(it => !findProdForBatch(getState().products, it))) {
    await reloadProducts()
  }

  const xong = []
  const loi = []
  const rowErrors = {}
  let abortedMsg = ''

  // Bọc toàn bộ vòng lặp tuần tự trong 1 withToasts để gom 50 toast thành 1 câu tổng kết
  const { toasts } = await withToasts(async () => {
    for (let i = 0; i < items.length; i++) {
      const it = items[i]
      const tid = it.tid != null ? String(it.tid) : String(i + 1)
      const st = getState()
      if (!st.cur || st.cur.maDA !== t.maDA) {
        abortedMsg = 'Đã đổi dự án giữa chừng nên dừng thêm lô'
        for (let j = i; j < items.length; j++) {
          const jtid = items[j].tid != null ? String(items[j].tid) : String(j + 1)
          loi.push({ tid: jtid, msg: abortedMsg })
          rowErrors[jtid] = abortedMsg
        }
        break
      }
      if (st.syncing) {
        abortedMsg = 'QS đang khoá ghi / tải dữ liệu mới (423) nên dừng thêm lô'
        for (let j = i; j < items.length; j++) {
          const jtid = items[j].tid != null ? String(items[j].tid) : String(j + 1)
          loi.push({ tid: jtid, msg: abortedMsg })
          rowErrors[jtid] = abortedMsg
        }
        break
      }
      const p = findProdForBatch(st.products, it)
      if (!p) {
        const msg = 'Không tìm thấy sản phẩm ' + (it.ten || it.ma || '')
        loi.push({ tid, msg })
        rowErrors[tid] = msg
        continue
      }
      const node = it.nhom || String(spNodeCodeOf_(p) || prodNode_(p, st.node, false) || st.node || '')
      const sl = Number(it.soLuong) > 0 ? Number(it.soLuong) : 1
      const tang = it.tang || ''
      const { r, toasts: rowToasts } = await withToasts(() => addProdObj(p, { sl, floor: tang, node, noMerge: true }))
      if (r && r.lineId) {
        xong.push({ tid, lineId: r.lineId, nhom: node, tang, ten: p.ten || it.ten || '', ma: p.ma || it.ma || '', soLuong: sl })
      } else {
        const msg = withToastErr('Chưa thêm được ' + (p.ten || it.ma || 'sản phẩm'), rowToasts)
        loi.push({ tid, msg })
        rowErrors[tid] = msg
        const lockHit = getState().syncing || rowToasts.some(s => /\b423\b|tải dữ liệu mới|khoá ghi/i.test(String(s || '')))
        if (lockHit) {
          abortedMsg = 'Máy chủ đang khoá ghi (423) nên đã dừng thêm lô'
          for (let j = i + 1; j < items.length; j++) {
            const jtid = items[j].tid != null ? String(items[j].tid) : String(j + 1)
            loi.push({ tid: jtid, msg: abortedMsg })
            rowErrors[jtid] = abortedMsg
          }
          break
        }
      }
    }
  })

  const okTids = xong.map(x => x.tid)
  const failedTids = loi.map(x => x.tid)
  if (!loi.length) {
    return {
      ok: true,
      n: xong.length,
      msg: 'Đã thêm ' + xong.length + ' dòng vào dự án ' + t.maDA,
      meta: { xong, loi },
    }
  }
  const baseErr = abortedMsg
    ? abortedMsg + ' (đã ghi ' + xong.length + '/' + items.length + ' dòng)'
    : 'Đã thêm ' + xong.length + '/' + items.length + ' dòng, ' + loi.length + ' dòng lỗi'
  return {
    ok: false,
    n: xong.length,
    error: withToastErr(baseErr, toasts),
    okTids,
    failedTids,
    rowErrors,
    meta: { xong, loi, abortedMsg },
  }
})

registerExecutor('boc.thayThe', async t => {
  const items = (Array.isArray(t.items) ? t.items : []).filter(it => it && it.lineId)
  const moi = (t.moi && typeof t.moi === 'object') ? t.moi : null
  if (!items.length || !moi) return { ok: false, n: 0, error: 'Đề xuất thay thế thiếu thông tin dòng cũ hoặc sản phẩm mới' }
  const st0 = getState()
  if (st0.syncing) return { ok: false, n: 0, error: 'QS đang đồng bộ dữ liệu, chưa thay thế được — thử lại sau giây lát' }
  if (!st0.cur || st0.cur.maDA !== t.maDA) return staleRes('Đã đổi dự án kể từ lúc đề xuất nên chưa thay thế gì')

  // Kiểm stale TOÀN BỘ dòng cũ trước khi ghi bất kỳ dòng nào
  for (const it of items) {
    const l = lineOf_(it.lineId)
    if (!l) return staleRes(MSG_XOA)
    if (l._pending) return staleRes(MSG_TAM)
    if (it.tenCu && !sameVal(l.ten, it.tenCu)) return staleRes()
    if (it.soLuongCu !== undefined && !sameVal(l.soLuong, it.soLuongCu)) return staleRes()
    if (it.tang !== undefined && !sameVal(l.tang, it.tang)) return staleRes()
  }

  let prodB = findProdForBatch(getState().products, moi)
  if (!prodB) {
    await reloadProducts()
    prodB = findProdForBatch(getState().products, moi)
  }
  if (!prodB) return staleRes('Không còn thấy sản phẩm thay thế ' + (moi.ten || moi.ma || '') + ' trong danh mục')

  const xong = []
  const loi = []
  const rowErrors = {}
  const { toasts } = await withToasts(async () => {
    for (let i = 0; i < items.length; i++) {
      const it = items[i]
      const tid = it.tid != null ? String(it.tid) : String(i + 1)
      const st = getState()
      if (!st.cur || st.cur.maDA !== t.maDA) {
        const msg = 'Đã đổi dự án giữa chừng nên dừng thay thế'
        loi.push({ tid, msg })
        rowErrors[tid] = msg
        break
      }
      const node = it.nhomMoi || moi.nhom || String(spNodeCodeOf_(prodB) || prodNode_(prodB, st.node, false) || it.nhomCu || st.node || '')
      const sl = Number(it.soLuongMoi) > 0 ? Number(it.soLuongMoi) : (Number(it.soLuongCu) > 0 ? Number(it.soLuongCu) : 1)
      const tang = it.tang || ''
      // Bước 1: THÊM SP B trước (an toàn: lỗi thì không xoá dòng A cũ)
      const { r: added, toasts: addToasts } = await withToasts(() => addProdObj(prodB, { sl, floor: tang, node, noMerge: true }))
      if (!added || !added.lineId) {
        const msg = withToastErr('Chưa thêm được sản phẩm thay thế ' + (prodB.ten || moi.ten || ''), addToasts)
        loi.push({ tid, msg })
        rowErrors[tid] = msg
        continue
      }
      // Bước 2: Chép Phòng / Ghi chú từ dòng cũ (best-effort)
      const patch = {}
      if (it.khuVuc) patch.khuVuc = it.khuVuc
      if (it.ghiChu) patch.ghiChu = it.ghiChu
      if (Object.keys(patch).length > 0) {
        await updateLine(added.lineId, patch)
      }
      // Bước 3: XOÁ dòng A cũ sau khi đã thêm thành công B
      const delN = await deleteLines([it.lineId], { confirm: false })
      if (!delN) {
        const msg = 'Đã thêm dòng mới nhưng chưa xoá được dòng cũ ' + (it.tenCu || '') + ', hãy xoá thủ công dòng cũ'
        loi.push({ tid, msg })
        rowErrors[tid] = msg
        continue
      }
      xong.push({
        tid,
        lineId: added.lineId,
        oldLineId: it.lineId,
        nhom: node,
        tang,
        ten: prodB.ten || moi.ten || '',
        ma: prodB.ma || moi.ma || '',
        soLuong: sl,
      })
    }
  })

  const okTids = xong.map(x => x.tid)
  const failedTids = loi.map(x => x.tid)
  if (!loi.length) {
    return {
      ok: true,
      n: xong.length,
      msg: xong.length === 1
        ? 'Đã thay thế bằng ' + (prodB.ten || moi.ten || 'sản phẩm mới')
        : 'Đã thay thế ' + xong.length + ' dòng bằng ' + (prodB.ten || moi.ten || 'sản phẩm mới'),
      meta: { xong, loi },
    }
  }
  return {
    ok: false,
    n: xong.length,
    error: withToastErr('Thay thế được ' + xong.length + '/' + items.length + ' dòng', toasts),
    okTids,
    failedTids,
    rowErrors,
    meta: { xong, loi },
  }
})
