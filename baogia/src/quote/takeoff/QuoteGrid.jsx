import { useEffect, useLayoutEffect, useMemo, useRef, useState } from 'react'
import { qsConfirm, qsToast } from '../../ui/dialogs'
import { money } from '../../lib/format'
import { useFmtHistory } from './GridFmt'
import GridFilterPop from './GridFilterPop'
import GridHead from './GridHead'
import GridStrip from './GridStrip'
import { GridGroup, GridRow, roman } from './GridRow'
import QuoteToolbar, { Stats } from './QuoteToolbar'
import { rowIn, titleOf } from './nodeModel'
import { rowState } from '../sheetModel'
import { cellText, cleanValue, colWidths, compareRows, copyText, editText, errCols, fieldOf, formatTable, isLocked, norm, normView, numOf, orderCols, parseTable, passes, pinPlan, PRINT_W, printHtml, shownCols } from './gridModel'

const ARROWS = { ArrowUp: [-1, 0], ArrowDown: [1, 0], ArrowLeft: [0, -1], ArrowRight: [0, 1] }
const clean = f => { const o = {}; Object.keys(f).forEach(k => { if (f[k]) o[k] = f[k] }); return Object.keys(o).length ? o : null }

/* Bảng của tab Bảng báo giá, code lại theo bảng Bóc tách của QS: thanh công cụ + bảng tính (chọn ô, gõ sửa, chép / dán với Excel, lọc, sắp xếp).
   Đặt trong khung flex cột có chiều cao; tự vẽ cả QuoteToolbar vì mọi nút cần vùng đang chọn.
   Props: rows, groups [{key, name, rows}], cols (sheetModel.sheetCols), ro (chỉ xem), activeGroup + setActiveGroup(khoá nhóm),
     onEdit(key, field, value), onEditMany([{key, field, value}]), onRemove(keys), onRestore(keys), onAddGroup(tên),
     onAddRow(khoá dòng) (thêm 1 dòng tự nhập: ngay dưới dòng đó, không có khoá thì vào nhóm đang chọn; không truyền = không có nút), onDuplicate(keys),
     onMoveRow(key, {key, before} | {group}), onMoveGroup(key, khoá nhóm đích), node (hạng mục đang xem, '' = tất cả) + kinds (nodeModel) + onAllNodes(), busy (đang gửi),
     dropping (đang kéo 1 sản phẩm từ danh mục) + onDropProduct(khoá nhóm; undefined = nhóm đang chọn), moved ({key tạm: key mới} của dòng vừa lưu), wrong (câu nêu các ô còn sai, '' = không có), canUndo, canRedo, onUndo, onRedo,
     view + setView(bản mới) (GridView.useGridView), onOpenImage(src), onExport() (không truyền = tài khoản không có quyền Xuất, ẩn In và Tải Excel),
     exporting (đang tải Excel), title (tiêu đề bản in), foot (các dòng cộng cuối bản in, sheetModel.footRows) */
/* Cộng tiền các dòng có báo giá của 1 nhóm; '' = chưa có giá */
function groupSum(g) {
  const paid = g.rows.filter(r => !r.excluded && r.amount != null)
  return paid.length ? money(paid.reduce((n, r) => n + r.amount, 0)) : ''
}

export default function QuoteGrid({
  rows, groups, cols: allCols, ro = false, activeGroup, setActiveGroup, onEdit, onEditMany, onRemove, onRestore, onAddGroup, onAddRow, onDuplicate, onMoveRow, onMoveGroup, node = '', kinds, busy, onAllNodes, dropping = false, onDropProduct, moved, wrong = '',
  canUndo = false, canRedo = false, onUndo, onRedo, view: rawView, setView, onOpenImage, onExport, exporting = false, title = 'Bảng báo giá', foot = [],
}) {
  const view = useMemo(() => normView(rawView), [rawView])
  const viewRef = useRef(view)
  viewRef.current = view
  const put = patch => { viewRef.current = { ...viewRef.current, ...patch }; setView(viewRef.current) }

  const box = useRef(null), root = useRef(null)
  const [size, setSize] = useState({ w: 0, k: 1 })
  const [sel, setSel] = useState(null)   // {a, f}: ô neo, ô cuối; mỗi ô {id: khoá dòng, r: vị trí dòng (dự phòng khi dòng mất), k: khoá cột}
  const [edit, setEdit] = useState(null)   // {id, k, text}
  const [picked, setPicked] = useState(() => new Set())
  const [folded, setFolded] = useState(() => new Set())
  const [panel, setPanel] = useState('')
  const [text, setText] = useState('')   // lọc theo từ khoá
  const [find, setFind] = useState({ q: '', at: 0 })
  const [pop, setPop] = useState(null)   // {col, el}
  const [full, setFull] = useState(false)
  const [showStats, setShowStats] = useState(true)
  const [tint, setTint] = useState({ color: '#E11D48', bg: '#FACC15' })   // màu mở sẵn trong bảng màu, như Bóc tách
  const [flash, setFlash] = useState(null)
  const [drag, setDrag] = useState(null)   // đang kéo dòng: {from, key, before} hoặc {from, group}
  const [dropAt, setDropAt] = useState(null)   // sản phẩm đang kéo ở trên: {g: khoá nhóm, row: khoá dòng}
  const clip = useRef(null), dragging = useRef(false), show = useRef(false), wantNew = useRef(false), fitZoom = useRef(null)

  /* ---- Cột ---- */
  const colSig = allCols.map(c => c.key + '\n' + c.label).join('\t')
  const all = useMemo(() => orderCols(allCols, view.order), [colSig, view.order])   // eslint-disable-line react-hooks/exhaustive-deps
  const cols = useMemo(() => shownCols(allCols, view), [colSig, view.order, view.hide])   // eslint-disable-line react-hooks/exhaustive-deps
  const zoom = view.zoom / 100
  const avail = size.w ? size.w / zoom - 2 : 0
  const wid = useMemo(() => colWidths(cols, view.widths, size.k, avail), [cols, view.widths, size.k, avail])
  const pins = useMemo(() => pinPlan(cols, wid.w, avail, view.frozen), [cols, wid, avail, view.frozen])

  /* Bề rộng khung và cỡ chữ thật (cỡ chữ người dùng x cỡ chọn ở thanh công cụ) */
  useLayoutEffect(() => {
    const el = box.current
    const read = () => { const s = { w: el.clientWidth, k: parseFloat(getComputedStyle(el).fontSize) / (13 * 4 / 3) || 1 }; setSize(o => (o.w === s.w && Math.abs(o.k - s.k) < .01 ? o : s)) }
    const ro = new ResizeObserver(read)
    ro.observe(el)
    read()
    return () => ro.disconnect()
  }, [view.fontSize])
  /* Cột sản phẩm bên trái dùng cùng cỡ chữ với bảng (--qs-tbl-fs), hàng nút cao bằng thanh công cụ (--qs-toolmod-h, đều của QS.css); dải navy của hàng tiêu đề kéo hết bề ngang khung */
  useLayoutEffect(() => {
    const body = root.current.closest('.qs-bd-body'), head = box.current.querySelector('thead')
    if (body) {
      body.style.setProperty('--qs-tbl-fs', view.fontSize + 1 + 'px')
      if (!full) body.style.setProperty('--qs-toolmod-h', root.current.querySelector('.qs-bd-toolmod').offsetHeight + 'px')
    }
    box.current.style.setProperty('--qs-thl-h', head.offsetHeight * zoom + 'px')
  })

  /* ---- Dòng đang hiện ----
     Lọc và thứ tự sắp xếp chỉ tính lúc bấm lọc / sắp xếp, không tính lại khi sửa ô: đang lọc "trống" mà gõ giá thì dòng đó vẫn ở yên */
  const words = useMemo(() => norm(text).split(/\s+/).filter(Boolean), [text])
  const has = rows.length > 0
  const hidden = useMemo(() => new Set(words.length || Object.keys(view.filters).length ? rows.filter(r => !passes(r, all, view.filters, words)).map(r => r.key) : []),
    [view.filters, words, has, all])   // eslint-disable-line react-hooks/exhaustive-deps
  /* Dòng ngoài hạng mục đang xem: cũng chỉ tính lúc chọn hạng mục, sửa ô Loại sản phẩm thì dòng vẫn ở yên. Lưu xong dòng đổi khoá nên tính lại */
  const outside = useMemo(() => new Set(node ? rows.filter(r => !rowIn(r, node, kinds)).map(r => r.key) : []), [node, kinds, has, moved])   // eslint-disable-line react-hooks/exhaustive-deps
  const rank = useMemo(() => {
    const c = view.sort && view.sort.key !== 'stt' && all.find(x => x.key === view.sort.key)
    if (c) return new Map([...rows].sort(compareRows(c, view.sort.dir)).map((r, i) => [r.key, i]))
    return view.sort && view.sort.dir < 0 ? new Map(rows.map((r, i) => [r.key, -i])) : null
  }, [view.sort, has, all])   // eslint-disable-line react-hooks/exhaustive-deps
  const parts = useMemo(() => groups.map((g, i) => {
    const mine = outside.size ? g.rows.filter(r => !outside.has(r.key)) : g.rows
    let list = hidden.size ? mine.filter(r => !hidden.has(r.key)) : mine
    if (rank) list = [...list].sort((a, b) => (rank.get(a.key) ?? 1e9) - (rank.get(b.key) ?? 1e9))
    return { g, no: i + 1, list, open: !folded.has(g.key), sum: groupSum({ rows: mine }), bare: !mine.length }
  /* Theo tầng thì tầng chưa có dòng của hạng mục đang xem vẫn hiện để thả sản phẩm vào */
  }).filter(p => p.list.length || !p.g.rows.length || (p.bare && !!setActiveGroup)), [groups, hidden, outside, rank, folded, !setActiveGroup])   // eslint-disable-line react-hooks/exhaustive-deps
  const items = useMemo(() => parts.flatMap(p => (p.open ? p.list.map(row => ({ row, g: p.g.key })) : [])), [parts])
  const index = useMemo(() => new Map(items.map((x, i) => [x.row.key, i])), [items])

  /* ---- Vùng chọn ---- */
  const maxR = items.length - 1, maxC = cols.length - 1
  const at = (r, c) => { r = Math.max(0, Math.min(maxR, r)); c = Math.max(0, Math.min(maxC, c)); return { id: items[r] && items[r].row.key, r, k: cols[c].key } }
  const posOf = p => ({ r: index.has(p.id) ? index.get(p.id) : Math.max(0, Math.min(maxR, p.r)), c: Math.max(0, cols.findIndex(c => c.key === p.k)) })
  const A = sel && maxR >= 0 ? posOf(sel.a) : null, F = A && posOf(sel.f)
  const range = A && { r0: Math.min(A.r, F.r), r1: Math.max(A.r, F.r), c0: Math.min(A.c, F.c), c1: Math.max(A.c, F.c) }
  const single = !range || (range.r0 === range.r1 && range.c0 === range.c1)
  const selRows = range ? items.slice(range.r0, range.r1 + 1).map(x => x.row) : []
  const selCols = range ? cols.slice(range.c0, range.c1 + 1) : []
  const curRow = A && items[A.r].row, curCol = A && cols[A.c]

  function choose(r, c, extend, scroll) {
    if (maxR < 0) return
    const f = at(r, c)
    show.current = !!scroll
    setSel(s => ({ a: extend && s ? s.a : f, f }))
    const g = items[f.r].g
    if (!ro && !extend && g !== activeGroup && setActiveGroup) setActiveGroup(g)
  }
  const chooseBox = (r0, c0, r1, c1) => { if (maxR >= 0) setSel({ a: at(r0, c0), f: at(r1, c1) }) }
  const focusGrid = () => { if (box.current) box.current.focus({ preventScroll: true }) }

  /* Đưa ô cuối của vùng chọn vào phần nhìn thấy, tính cả đầu bảng, dòng tổng và các cột ghim */
  useLayoutEffect(() => {
    if (!show.current || !F) return
    show.current = false
    const el = box.current, td = el.querySelector('tr[data-row="' + CSS.escape(items[F.r].row.key) + '"] > td[data-c="' + F.c + '"]')
    if (!td) return
    const b = el.getBoundingClientRect(), t = td.getBoundingClientRect(), z = b.width / el.offsetWidth || 1
    const top = b.top + el.querySelector('thead').getBoundingClientRect().height, bot = b.top + el.clientHeight * z - el.querySelector('tfoot').getBoundingClientRect().height
    if (t.top < top || t.height > bot - top) el.scrollTop -= (top - t.top) / z
    else if (t.bottom > bot) el.scrollTop += (t.bottom - bot) / z
    if (getComputedStyle(td).position === 'sticky') return
    const left = b.left + pins.reduce((n, _, i) => n + wid.w[cols[i].key], 0) * zoom * z, right = b.left + el.clientWidth * z
    if (t.left < left || t.width > right - left) el.scrollLeft -= (left - t.left) / z
    else if (t.right > right) el.scrollLeft += (t.right - right) / z
  })
  useEffect(() => {
    const up = () => { dragging.current = false }
    window.addEventListener('mouseup', up)
    return () => window.removeEventListener('mouseup', up)
  }, [])

  /* Dòng vừa thêm (từ cột sản phẩm hoặc nút Dòng): mở nhóm, chọn ô tên, cuộn tới, nháy sáng */
  const known = useRef(null)
  useEffect(() => {
    const old = known.current
    known.current = new Set(rows.map(r => r.key))
    const add = old && rows.filter(r => r.added && r.id == null && !old.has(r.key))
    if (!add || !add.length) return undefined
    const last = add[add.length - 1], g = groups.find(x => x.rows.some(r => r.key === last.key))
    if (g && folded.has(g.key)) toggleFold(g.key)
    const p = { id: last.key, r: index.get(last.key) ?? maxR, k: 'productName' }
    show.current = true
    setSel({ a: p, f: p })
    setFlash(last.key)
    if (wantNew.current) focusGrid()
    wantNew.current = false
    const t = setTimeout(() => setFlash(null), 1600)
    return () => clearTimeout(t)
  }, [rows])   // eslint-disable-line react-hooks/exhaustive-deps
  /* Dòng vừa lưu đổi từ key tạm sang mã thật: ô đang chọn và dòng đang đánh dấu đi theo */
  useLayoutEffect(() => {
    if (!moved) return
    const to = p => (moved[p.id] ? { ...p, id: moved[p.id] } : p)
    setSel(s => s && { a: to(s.a), f: to(s.f) })
    setPicked(s => new Set([...s].map(k => moved[k] || k)))
  }, [moved])
  /* Đổi hạng mục: bỏ vùng chọn và các dòng đánh dấu, nếu không thao tác sau rơi vào dòng khác */
  const keepSel = useRef(false)
  useEffect(() => { setPicked(new Set()); if (!keepSel.current) setSel(null); keepSel.current = false }, [node])
  function toggleFold(k) { setFolded(s => { const n = new Set(s); if (!n.delete(k)) n.add(k); return n }) }

  /* ---- Sửa ô ---- */
  function startEdit(r, c, first) {
    const x = items[r], col = cols[c]
    if (!x || !fieldOf(x.row, col.key, ro)) return false
    const p = at(r, c)
    setSel({ a: p, f: p })
    setEdit({ id: x.row.key, k: col.key, text: first === undefined ? editText(x.row, col.key) : first })
    return true
  }
  /* value null = bỏ; dr / dc null = rời ô bằng chuột, không giành lại tiêu điểm */
  function endEdit(value, dr, dc) {
    if (!edit) return
    const { id, k } = edit, x = items[index.get(id)]
    setEdit(null)
    if (dr !== null) focusGrid()
    const field = x && fieldOf(x.row, k, ro)
    if (value !== null && field) {
      const v = cleanValue(field, value)
      if (v !== editText(x.row, k)) onEdit(id, field, v)
    }
    if (x && (dr || dc)) choose(index.get(id) + dr, cols.findIndex(c => c.key === k) + dc, false, true)
  }
  /* list: [{row, col, text}] -> gửi 1 lần, trả số ô đã đổi và số ô đơn giá không đọc được */
  function writeCells(list) {
    const out = []
    let bad = 0
    list.forEach(({ row, col, text: t }) => {
      const field = fieldOf(row, col.key, ro)
      if (!field) return
      const value = cleanValue(field, t)
      if (field === 'price' && value && /[^\d.]/.test(value)) bad++
      out.push({ key: row.key, field, value })
    })
    if (out.length) onEditMany(out)
    return { n: out.length, bad }
  }
  const clearCells = () => writeCells(selRows.flatMap(row => selCols.map(col => ({ row, col, text: '' }))))

  /* ---- Cắt / chép / dán ---- */
  const matrix = () => selRows.map(r => selCols.map(c => copyText(r, c)))
  function copyBtn(cut) {
    if (!range) { qsToast('Chọn ô cần chép trước'); return }
    clip.current = matrix()
    if (navigator.clipboard) navigator.clipboard.writeText(formatTable(clip.current)).catch(() => {})
    if (cut) clearCells()
    qsToast((cut ? 'Đã cắt ' : 'Đã chép ') + selRows.length * selCols.length + ' ô')
  }
  async function pasteBtn() {
    let t = null
    try { t = await Promise.race([navigator.clipboard.readText(), new Promise(r => { setTimeout(() => r(null), 400) })]) } catch (e) { /* trình duyệt chưa cho đọc: dùng vùng vừa chép trong bảng */ }
    if (t || clip.current) acts.current.pasteMatrix(t ? parseTable(t) : clip.current)
    else qsToast('Trình duyệt chưa cho đọc bộ nhớ tạm, bấm vào ô rồi nhấn Ctrl+V')
  }
  function pasteMatrix(m) {
    if (ro) return
    if (!range) { qsToast('Chọn ô bắt đầu dán trước'); return }
    const fill = m.length === 1 && m[0].length === 1 && !single   // 1 giá trị vào vùng nhiều ô = điền cả vùng
    const h = fill ? selRows.length : m.length, w = fill ? selCols.length : Math.max(...m.map(r => r.length)), list = []
    for (let i = 0; i < h; i++) {
      for (let j = 0; j < w; j++) {
        const x = items[range.r0 + i], col = cols[range.c0 + j], t = fill ? m[0][0] : m[i][j]
        if (x && col && t !== undefined) list.push({ row: x.row, col, text: t })
      }
    }
    const { n, bad } = writeCells(list), extra = Math.max(0, range.r0 + h - items.length)
    chooseBox(range.r0, range.c0, range.r0 + h - 1, range.c0 + w - 1)
    if (!n) qsToast('Các ô này không sửa được')
    else if (n > 1 || bad || extra) qsToast('Đã dán ' + n + ' ô' + (bad ? ', ' + bad + ' đơn giá chưa đúng số tiền' : '') + (extra ? ', ' + extra + ' dòng dư không có chỗ' : ''))
  }
  const onClip = cut => e => {
    if (edit || !range) return
    e.preventDefault()
    clip.current = matrix()
    e.clipboardData.setData('text/plain', formatTable(clip.current))
    if (cut) clearCells()
  }
  const onPaste = e => {
    if (edit) return
    e.preventDefault()
    const t = e.clipboardData.getData('text/plain')
    if (t) pasteMatrix(parseTable(t))
  }

  /* ---- Bỏ dòng, khôi phục ---- */
  async function remove() {
    const target = picked.size ? rows.filter(r => picked.has(r.key)) : selRows
    const mine = target.filter(r => r.added), sent = target.filter(r => !r.added && !r.excluded)
    if (!mine.length && !sent.length) { qsToast(target.length ? 'Các dòng này đã ở trạng thái không báo giá' : 'Chọn dòng cần xoá trước'); return }
    const name = l => (l.length === 1 ? '"' + (l[0].productName || 'dòng ' + l[0].stt) + '"' : l.length + ' dòng')
    const note = [mine.length && 'Xoá ' + name(mine) + ' bạn đã thêm.', sent.length && 'Chuyển ' + name(sent) + ' của bên gửi thành không báo giá, vẫn khôi phục được.'].filter(Boolean).join('\n')
    if (!(await qsConfirm({ title: mine.length ? 'Xoá dòng?' : 'Không báo giá dòng này?', note, ok: mine.length ? 'Xoá' : 'Không báo giá', nguyHiem: true }))) return
    onRemove([...mine, ...sent].map(r => r.key))
    setPicked(new Set())
    focusGrid()
  }
  function insertRow() {
    if (!curRow) { qsToast('Chọn một dòng trước'); return }
    wantNew.current = true
    if (words.length || filterCols.length) clearFilters()
    onAddRow(curRow.key)
  }
  function duplicate() {
    const target = picked.size ? rows.filter(r => picked.has(r.key)) : selRows
    if (!target.length) { qsToast('Chọn dòng cần nhân bản trước'); return }
    wantNew.current = true
    onDuplicate(target.map(r => r.key))
  }
  /* Kéo ô STT để đổi chỗ, như Bóc tách: dòng thì thả lên dòng khác hoặc dòng nhóm (= xuống cuối nhóm đó); dòng nhóm thì cả nhóm đi theo */
  const groupAt = tr => (tr.dataset.group !== undefined ? tr.dataset.group : index.has(tr.dataset.row) ? items[index.get(tr.dataset.row)].g : undefined)
  function dragRow(from, whole, x0, y0) {
    if (busy) return
    let to = null, on = false
    const nth = k => groups.findIndex(g => g.key === k)
    const move = ev => {
      if (!on && Math.abs(ev.clientX - x0) + Math.abs(ev.clientY - y0) < 6) return
      if (!whole && view.sort) { stop(); qsToast('Đang sắp xếp theo cột, bỏ sắp xếp rồi kéo'); return }
      on = true
      const el = box.current, b = el.getBoundingClientRect(), hit = document.elementFromPoint(ev.clientX, ev.clientY)
      if (ev.clientY < b.top + 60) el.scrollTop -= 16; else if (ev.clientY > b.bottom - 60) el.scrollTop += 16
      const tr = hit && el.contains(hit) && hit.closest('tr[data-row], tr[data-group]')
      if (!tr) to = null
      else if (whole) {
        const g = groupAt(tr), p = parts.find(x => x.g.key === g), before = nth(g) < nth(from), last = !before && p && p.open && p.list[p.list.length - 1]
        to = g === undefined || g === from ? null : last ? { into: g, key: last.key, before } : { into: g, group: g, before }
      } else if (tr.dataset.group !== undefined) to = { group: tr.dataset.group }
      else { const t = tr.getBoundingClientRect(); to = { key: tr.dataset.row, before: ev.clientY < t.top + t.height / 2 } }
      setDrag({ from: whole ? null : from, ...to })
    }
    const stop = () => {
      document.removeEventListener('mousemove', move, true)
      document.removeEventListener('mouseup', up, true)
      document.removeEventListener('keydown', esc, true)
      setDrag(null)
    }
    const esc = ev => { if (ev.key === 'Escape') { ev.preventDefault(); ev.stopPropagation(); stop() } }
    const up = () => {
      stop()
      if (on) {   // nhả chuột ngay trên nút thu gọn thì không tính là bấm nút
        const no = ev => { ev.preventDefault(); ev.stopPropagation() }
        document.addEventListener('click', no, true)
        setTimeout(() => document.removeEventListener('click', no, true))
      }
      if (to && whole) onMoveGroup(from, to.into)
      else if (to) { if (folded.has(to.group)) toggleFold(to.group); onMoveRow(from, to) }
    }
    document.addEventListener('mousemove', move, true)
    document.addEventListener('mouseup', up, true)
    document.addEventListener('keydown', esc, true)
  }
  /* Sản phẩm kéo từ danh mục: vào nhóm đang rê tới, rê chỗ trống thì vào nhóm đang chọn; đứng cuối nhóm */
  useEffect(() => { if (!dropping) setDropAt(null) }, [dropping])
  function onDragOver(e) {
    if (!dropping) return
    e.preventDefault()
    e.dataTransfer.dropEffect = 'copy'
    const tr = setActiveGroup && e.target.closest('tr[data-row], tr[data-group]'), g = tr ? groupAt(tr) : undefined, row = g === undefined ? undefined : tr.dataset.row
    if (!dropAt || dropAt.g !== g || dropAt.row !== row) setDropAt({ g, row })
  }
  function onDrop(e) {
    if (!dropping) return
    e.preventDefault()
    const g = dropAt ? dropAt.g : undefined
    setDropAt(null)
    if (folded.has(g)) toggleFold(g)
    onDropProduct(g)
  }
  const dropInto = groups.find(g => g.key === (dropAt && dropAt.g !== undefined ? dropAt.g : activeGroup))
  const dropRow = k => (dropAt && dropAt.row === k ? ' bgt-dropb' : !drag ? '' : k === drag.from ? ' bgt-moving' : k === drag.key ? (drag.before ? ' bgt-dropt' : ' bgt-dropb') : '')

  /* Tới ô sai kế tiếp, kể cả ô đang bị lọc, ở nhóm thu gọn hoặc ở cột đang ẩn */
  const bads = wrong ? groups.flatMap(g => g.rows.flatMap(r => errCols(r).map(k => ({ id: r.key, k, g: g.key })))) : []
  function goWrong() {
    const p = bads[(bads.findIndex(b => curRow && b.id === curRow.key && b.k === curCol.key) + 1) % bads.length], v = viewRef.current
    if (hidden.has(p.id)) clearFilters()
    if (outside.has(p.id)) { keepSel.current = true; onAllNodes() }
    if (folded.has(p.g)) toggleFold(p.g)
    if (v.hide.includes(p.k)) put({ hide: v.hide.filter(k => k !== p.k) })
    if (!allCols.some(c => c.key === p.k)) put({ show: [...(v.show || []), p.k] })
    const at = { id: p.id, r: 0, k: p.k }
    show.current = true
    setSel({ a: at, f: at })
    focusGrid()
  }
  const pickedRows = picked.size ? rows.filter(r => picked.has(r.key)) : []

  /* ---- Định dạng ---- */
  const hist = useFmtHistory({ rows, setFmt: fmt => put({ fmt }), canUndo, canRedo, onUndo, onRedo })
  const fmtOf = (r, c) => (view.fmt[r.key] && view.fmt[r.key][c.key]) || {}
  function setFmt(fn, tag) {
    if (!range) { qsToast('Chọn ô cần định dạng trước'); return }
    const fmt = { ...view.fmt }
    selRows.forEach(r => {
      const line = { ...fmt[r.key] }
      selCols.forEach(c => { const f = clean(fn(line[c.key] || {})); if (f) line[c.key] = f; else delete line[c.key] })
      if (Object.keys(line).length) fmt[r.key] = line; else delete fmt[r.key]
    })
    hist.push(view.fmt, fmt, tag && tag + ':' + [range.r0, range.r1, range.c0, range.c1])
  }
  const toggleFmt = k => { const on = !(selRows.length && selRows.every(r => selCols.every(c => fmtOf(r, c)[k]))); setFmt(f => ({ ...f, [k]: on })) }

  /* ---- Sắp xếp, lọc, tìm ---- */
  const sortBy = (key, dir) => put({ sort: dir && !(key === 'stt' && dir > 0) ? { key, dir } : null })
  function sort(dir) {
    if (!curCol || curCol.key === 'image') { qsToast('Chọn một ô ở cột cần sắp xếp trước'); return }
    sortBy(curCol.key, dir)
  }
  const setFilter = (key, v) => { const f = { ...view.filters }; if (v === undefined) delete f[key]; else f[key] = v; put({ filters: f }) }
  const clearFilters = () => { put({ filters: {} }); setText('') }
  const filterCols = all.filter(c => view.filters[c.key] !== undefined)
  function quickFilter() {
    if (filterCols.length) { put({ filters: {} }); return }
    if (!curCol || ['stt', 'image'].includes(curCol.key)) { qsToast('Chọn ô có giá trị cần lọc trước'); return }
    setFilter(curCol.key, cellText(curRow, curCol))
  }
  const hits = useMemo(() => {
    const q = panel === 'find' ? norm(find.q) : ''
    return q ? items.flatMap(({ row }, r) => cols.flatMap((c, i) => (norm(cellText(row, c)).includes(q) ? [{ r, c: i }] : []))) : []
  }, [panel, find.q, items, cols])
  const hitBy = useMemo(() => { const m = new Map(); hits.forEach(h => m.set(h.r, (m.get(h.r) || ',') + h.c + ',')); return m }, [hits])
  const hit = hits.length ? hits[find.at % hits.length] : null
  function goHit(d) {
    if (!hits.length) return
    const i = (find.at + d + hits.length) % hits.length
    setFind(f => ({ ...f, at: i }))
    choose(hits[i].r, hits[i].c, false, true)
  }
  const togglePanel = p => setPanel(panel === p ? '' : p)

  /* ---- Thống kê, in, thu phóng ---- */
  const stats = useMemo(() => {
    if (single) return null
    const nums = []
    let count = 0
    selRows.forEach(r => selCols.forEach(c => { if (cellText(r, c)) count++; const n = numOf(r, c.key); if (n != null) nums.push(n) }))
    const sum = nums.reduce((a, b) => a + b, 0)
    return { sum: nums.length ? sum : null, avg: nums.length ? sum / nums.length : 0, count }
  }, [single, items, cols, range && range.r0, range && range.r1, range && range.c0, range && range.c1])   // eslint-disable-line react-hooks/exhaustive-deps
  const live = rows.filter(r => !r.excluded), priced = live.filter(r => r.price != null)
  const total = live.some(r => r.amount != null) ? money(live.reduce((n, r) => n + (r.amount || 0), 0)) : '—'
  function print() {
    const w = window.open('', '_blank')
    if (!w) { qsToast('Trình duyệt đang chặn cửa sổ in, hãy cho phép rồi bấm lại'); return }
    /* In đủ mọi dòng như file Excel, kể cả khi bảng đang lọc: dòng cộng luôn là của cả báo giá */
    const head = getComputedStyle(root.current).getPropertyValue('--dash-navy-2')
    const all = groups.map((g, i) => ({ no: roman(i + 1), name: g.name, sum: groupSum(g), list: g.rows })).filter(p => p.list.length)
    const draw = list => {
      w.document.open()
      w.document.write(printHtml({ title, cols: list, parts: all, foot, state: rowState, head }))
      w.document.close()
      return PRINT_W / Math.max(PRINT_W, w.document.querySelector('table').scrollWidth)
    }
    const specs = cols.filter(c => c.spec).length
    let k = draw(cols)
    if (k < .7 && specs) {
      k = draw(cols.filter(c => !c.spec))
      qsToast('Bản in bỏ ' + specs + ' cột thông số cho vừa khổ giấy, tải Excel để có đủ')
    }
    if (k < 1) Object.assign(w.document.body.style, { zoom: k, width: PRINT_W / k + 'px' })
    w.focus()
    w.print()
  }
  const setZoom = z => put({ zoom: z })
  const fitOn = fitZoom.current === view.zoom && view.zoom !== 100
  function fitWidth() {
    const z = fitOn ? 100 : Math.max(30, Math.min(100, Math.floor(size.w / wid.natural * 100)))
    fitZoom.current = z
    setZoom(z)
  }
  useEffect(() => {
    if (!full) return undefined
    const key = e => { if (e.key === 'Escape' && !e.defaultPrevented) setFull(false) }
    document.addEventListener('keydown', key)
    return () => document.removeEventListener('keydown', key)
  }, [full])

  function moveCol(from, to, before) {
    const order = all.map(c => c.key).filter(k => k !== from)
    order.splice(order.indexOf(to) + (before ? 0 : 1), 0, from)
    put({ order })
  }
  const setWidth = (k, w) => { const widths = { ...viewRef.current.widths }; if (w) widths[k] = w; else delete widths[k]; put({ widths }) }

  /* ---- Chuột, bàn phím ---- */
  /* Hoàn tác / làm lại chạy cả khi tiêu điểm ở ngoài bảng (vừa bấm + ở danh mục, nút trên thanh), trừ lúc đang gõ trong ô nhập hoặc có hộp thoại */
  useEffect(() => {
    const key = e => {
      const k = e.key.toLowerCase(), t = e.target
      if (e.defaultPrevented || e.altKey || !(e.ctrlKey || e.metaKey) || (k !== 'z' && k !== 'y')) return
      if (t !== document.body && !t.closest('.bgt-wrap')) return
      if (t.closest('textarea, select, input:not([type="checkbox"])') || document.querySelector('.qsc-ov')) return
      e.preventDefault()
      if (k === 'y' || e.shiftKey) acts.current.redo(); else acts.current.undo()
    }
    document.addEventListener('keydown', key)
    return () => document.removeEventListener('keydown', key)
  }, [])
  const cellAt = e => { const td = e.target.closest('td[data-c]'), tr = td && td.closest('tr[data-row]'); return tr && index.has(tr.dataset.row) ? { r: index.get(tr.dataset.row), c: Number(td.dataset.c) } : null }
  function onDown(e) {
    const top = !e.button && !ro && e.target.closest('tr[data-group] > td.c-stt')
    if (top) { if (edit) focusGrid(); dragRow(top.parentNode.dataset.group, true, e.clientX, e.clientY); return }
    if (e.button || e.target.closest('button, input, textarea, .qsc-thumb.click')) return
    const p = cellAt(e)
    if (edit) focusGrid()   // ghi ô đang sửa trước khi đổi ô chọn
    if (!p) return
    const grip = !ro && !e.shiftKey && e.target.closest('td.c-stt')
    dragging.current = !grip
    choose(p.r, p.c, e.shiftKey)
    if (grip) { e.preventDefault(); focusGrid(); dragRow(items[p.r].row.key, false, e.clientX, e.clientY) }
  }
  function onOver(e) {
    if (!dragging.current || e.buttons !== 1) return
    const p = cellAt(e)
    if (p && (!F || p.r !== F.r || p.c !== F.c)) choose(p.r, p.c, true)
  }
  function onDouble(e) { const p = !e.target.closest('button, input, textarea') && cellAt(e); if (p) startEdit(p.r, p.c) }
  function onKey(e) {
    if (edit || e.target !== box.current) return
    const k = e.key, go = (fn, ...a) => { e.preventDefault(); fn(...a) }
    if (e.ctrlKey || e.metaKey) {
      if (e.altKey) return
      const map = { z: () => (e.shiftKey ? hist.redo() : hist.undo()), y: hist.redo, b: () => toggleFmt('b'), i: () => toggleFmt('i'), u: () => toggleFmt('u'), a: () => chooseBox(0, 0, maxR, maxC), f: () => setPanel('find') }
      if (map[k.toLowerCase()]) go(map[k.toLowerCase()])
      return
    }
    if (!A) { if (ARROWS[k] && maxR >= 0) go(choose, 0, 0, false, true); return }
    if (ARROWS[k]) { const [r, c] = ARROWS[k], from = e.shiftKey ? F : A; go(choose, from.r + r, from.c + c, e.shiftKey, true) }
    else if (k === 'Tab') {   // hết hàng thì sang hàng sau; ở hai đầu bảng thì cho rời bảng
      let c = A.c + (e.shiftKey ? -1 : 1), r = A.r
      if (c < 0) { c = maxC; r-- } else if (c > maxC) { c = 0; r++ }
      if (r >= 0 && r <= maxR) go(choose, r, c, false, true)
    } else if (k === 'Home' || k === 'End') go(choose, A.r, k === 'Home' ? 0 : maxC, e.shiftKey, true)
    else if (k === 'Enter' || k === 'F2') { e.preventDefault(); if (!startEdit(A.r, A.c) && k === 'Enter') choose(A.r + 1, A.c, false, true) }
    else if (k === 'Delete' || k === 'Backspace') { if (!ro) go(clearCells) }
    else if (k === ' ' && curCol.key === 'stt' && !ro) go(acts.current.pick, curRow.key)
    else if (k.length === 1 && !e.altKey && startEdit(A.r, A.c, k)) e.preventDefault()
  }

  const acts = useRef(null)
  acts.current = {
    endEdit, pasteMatrix, undo: hist.undo, redo: hist.redo, restore: keys => onRestore(keys), openImage: src => onOpenImage && onOpenImage(src),
    pick: k => setPicked(s => { const n = new Set(s); if (!n.delete(k)) n.add(k); return n }),
  }
  const target = groups.find(g => g.key === activeGroup)
  const s = {
    ro, canUndo: hist.canUndo, canRedo: hist.canRedo, fontSize: view.fontSize, zoom: view.zoom, fmt: curRow ? fmtOf(curRow, curCol) : {}, color: tint.color, bg: tint.bg, compact: view.compact, frozen: view.frozen,
    quick: filterCols.length > 0, stats, showStats, panel, filterOn: words.length > 0, fitOn, full, canRemove: !ro, canExport: !!onExport, exporting,
    names: groups.map(g => g.name), canAddGroup: !ro && !!onAddGroup, canAddRow: !ro && !!onAddRow, target: target && target.name,
  }
  const a = {
    undo: hist.undo, redo: hist.redo, cut: () => copyBtn(true), copy: () => copyBtn(false), paste: pasteBtn, font: d => put({ fontSize: Math.max(9, Math.min(20, view.fontSize + d)) }), toggleFmt,
    setColor: (k, v) => { setTint(t => ({ ...t, [k]: v })); setFmt(f => ({ ...f, [k]: v }), k) }, align: v => setFmt(f => ({ ...f, align: f.align === v ? '' : v })), clearFmt: () => setFmt(() => ({})),
    toggleStats: () => setShowStats(v => !v), togglePanel, remove, sort, quickFilter, setZoom, fitWidth, print, download: onExport, toggleFull: () => setFull(v => !v), addGroup: onAddGroup,
    addRow: () => { wantNew.current = true; if (words.length || filterCols.length) clearFilters(); onAddRow() }, insertRow, duplicate, toggleCompact: () => put({ compact: !view.compact }), toggleFrozen: () => put({ frozen: !view.frozen }),
  }
  const inNode = outside.size ? rows.filter(r => !outside.has(r.key)) : rows, shownRows = hidden.size ? inNode.filter(r => !hidden.has(r.key)) : inNode
  const marks = new Set([...filterCols.map(c => c.key), ...(view.sort ? [view.sort.key] : [])])

  return (
    <div className={'qs-bd-right bgt-main' + (full ? ' full' : '')} ref={root}>
      <div className="qs-card qs-bd-toolmod" onMouseDown={() => { if (edit) focusGrid() }}><QuoteToolbar s={s} a={a} /></div>
      <section className={'qs-card qs-bd-sheet bgt-sheet' + (dropping ? ' drop-active' : '')} aria-label="Bảng báo giá" onDragOver={onDragOver} onDrop={onDrop}
        onDragLeave={e => { if (dropAt && !e.currentTarget.contains(e.relatedTarget)) setDropAt(null) }}>
        <GridStrip panel={panel} onClose={() => { setPanel(''); focusGrid() }} find={find} setFind={setFind} hits={hits.length} goHit={goHit} text={text} setText={setText}
          shown={shownRows.length} total={inNode.length} filters={filterCols.map(c => [c, view.filters[c.key]])} setFilter={setFilter} clearFilters={clearFilters}
          picked={pickedRows} onRemove={remove} onRestore={() => { onRestore(pickedRows.filter(r => r.excluded).map(r => r.key)); setPicked(new Set()) }} onUnpick={() => setPicked(new Set())}
          wrong={wrong} onWrong={bads.length ? goWrong : null} />
        <div ref={box} className={'qs-bd-grid plain bgt-grid' + (view.compact ? ' compact' : '')} style={{ fontSize: `calc(${view.fontSize + 1}px * var(--fs, 1))` }} tabIndex={0} role="group" aria-label="Bảng báo giá, dùng phím mũi tên để chọn ô, Enter để sửa"
          onMouseDown={onDown} onMouseOver={onOver} onDoubleClick={onDouble} onKeyDown={onKey} onCopy={onClip(false)} onCut={onClip(!ro)} onPaste={onPaste}>
          <table className="bgt-tbl" style={{ width: wid.total, zoom: zoom === 1 ? undefined : zoom, '--bgt-ws': pins.length ? wid.w.stt + 'px' : '0px' }}>
            <colgroup>{cols.map(c => <col key={c.key} style={{ width: wid.w[c.key] }} />)}</colgroup>
            <GridHead cols={cols} pins={pins} w={wid.w} marks={marks} sort={view.sort} onFilter={(col, el) => setPop({ col, el })} onWidth={setWidth} onMove={moveCol}
              onSelect={(i, e) => { if (e.shiftKey && A) setSel({ a: at(0, A.c), f: at(maxR, i) }); else chooseBox(0, i, maxR, i) }} />
            <tbody>
              {parts.map(p => [
                <GridGroup key={'g:' + p.g.key} g={p.g} no={p.no} cols={cols} pins={pins} open={p.open} active={p.g.key === activeGroup} sum={p.sum} canMove={!ro && groups.length > 1}
                  drop={drag && drag.group === p.g.key ? (drag.before ? ' bgt-dropt' : ' bgt-dropb') : dropAt && dropAt.g === p.g.key && !dropAt.row ? ' bgt-dropb' : ''}
                  onToggle={() => toggleFold(p.g.key)} onTarget={!ro && setActiveGroup ? () => setActiveGroup(p.g.key) : null} />,
                ...(p.open ? p.list : []).map(x => {
                  const r = index.get(x.key), on = range && r >= range.r0 && r <= range.r1
                  return (
                    <GridRow key={x.key} x={x} stt={x.stt} cols={cols} pins={pins} fmt={view.fmt[x.key]} c0={on ? range.c0 : -1} c1={on ? range.c1 : -1} multi={!!on && !single} anchor={A && A.r === r ? A.c : -1}
                      edit={edit && edit.id === x.key ? edit.text : null} editAt={edit && edit.id === x.key ? cols.findIndex(c => c.key === edit.k) : -1} hits={hitBy.get(r) || ''} hitAt={hit && hit.r === r ? hit.c : -1} picked={picked.has(x.key)} compact={view.compact} ro={ro} flash={flash === x.key} drop={dropRow(x.key)} acts={acts} />
                  )
                }),
              ])}
              {!items.length && !parts.some(p => p.list.length) && (
                <tr className="bgt-none"><td colSpan={cols.length}><div style={{ width: size.w / zoom }}>
                  {node && !inNode.length ? <>{'Chưa có dòng ' + titleOf(node) + '.' + (ro ? '' : ' Bấm dấu cộng hoặc kéo sản phẩm từ cột bên trái vào đây.')} <button type="button" className="qsc-btn" onClick={onAllNodes}>Tất cả hạng mục</button></> : has ? <>Không có dòng nào khớp bộ lọc. <button type="button" className="qsc-btn" onClick={clearFilters}>Bỏ lọc</button></> : ro ? 'Yêu cầu này không có dòng sản phẩm nào.' : 'Chưa có sản phẩm nào. Bấm dấu cộng hoặc kéo sản phẩm từ cột bên trái vào đây.'}</div></td></tr>
              )}
            </tbody>
            {/* Thanh công cụ hết chỗ thì thống kê vùng chọn hiện ở đây (takeoff-grid.css); tổng của báo giá ở băng navy như Bóc tách */}
            <tfoot className={showStats && stats ? 'on' : ''}>
              <tr className="qs-bd-row qs-bd-total"><td colSpan={cols.length}>{showStats && stats && <small className="bgt-selstats">Vùng chọn <Stats stats={stats} /></small>}</td></tr>
            </tfoot>
          </table>
        </div>
        {dropping && <div className="qs-bd-drop-hint">{'Thả để thêm vào ' + (setActiveGroup && dropInto ? dropInto.name : 'bảng')}</div>}
      </section>
      {pop && <GridFilterPop anchor={pop.el} col={pop.col} rows={rows} value={view.filters[pop.col.key]} sorted={!!view.sort && view.sort.key === pop.col.key} onSort={d => sortBy(pop.col.key, d)} onFilter={v => setFilter(pop.col.key, v)}
        onHide={isLocked(pop.col) ? null : () => put({ hide: [...view.hide, pop.col.key] })} onClose={() => setPop(null)} />}
    </div>
  )
}
