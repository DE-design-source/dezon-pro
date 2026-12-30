import { useEffect, useMemo, useRef, useState } from 'react'
import ImgViewer from '../ui/ImgViewer'
import { qsAlert, qsAsk, qsToast } from '../ui/dialogs'
import { downloadPost } from '../api/files'
import { isAbort } from '../api/http'
import { money } from '../lib/format'
import { allCols, colOn, exportName, exportSheet, footRows, toggleCol } from './sheetModel'
import { useSheetPrefs } from './useSheetPrefs'
import { ALL_KEY, MAX_ADDED, groupField } from './takeoff/quoteForm'
import { askedFirst, codeOf, typeCodes } from './takeoff/CatalogModel'
import { NO_TYPE, inNode, isTree, nodeNamed, titleOf } from './takeoff/nodeModel'
import { lineKey, productToLine, useSupplierProducts } from './takeoff/useSupplierProducts'
import QuoteBand from './takeoff/QuoteBand'
import QuoteCatalogPane from './takeoff/QuoteCatalogPane'
import QuoteGrid from './takeoff/QuoteGrid'

/* Tab "Bảng báo giá", bố cục như tab Bóc tách: băng navy, danh mục sản phẩm của nhà cung cấp bên trái, thanh công cụ + bảng bên phải.
   Props: d (yêu cầu), q (useQuoteForm), sum (totals), grid ([view, setView] của useGridView), ro (chỉ xem), busy (đang gửi), moved + wrong (xem QuoteGrid), lockNote, notes, acts (nút
   Lưu / Gửi), canExport, onPick(id), onBack() */
export default function QuoteSheet({ d, q, sum, grid, ro, busy, moved, wrong, lockNote, notes, acts, canExport, onPick, onBack }) {
  const [view, setView] = grid
  const [pref, setPref] = useSheetPrefs()
  const [picked, setPicked] = useState(null)   // nhóm người dùng chọn để thêm sản phẩm vào; null = chưa chọn
  const [image, setImage] = useState('')
  const [saving, setSaving] = useState(false)
  const [want, setWant] = useState(null)   // {sel, block}: chỗ cần cuộn tới sau khi bảng vẽ lại
  const [node, setNode] = useState('')   // hạng mục đang xem (nodeModel), '' = tất cả
  const [held, setHeld] = useState(null)   // sản phẩm đang kéo từ danh mục
  const dl = useRef(null), body = useRef(null)
  useEffect(() => () => { if (dl.current) dl.current.abort() }, [])
  const cat = useSupplierProducts()

  const { form, sheet } = q, { rows, groups } = sheet
  const cols = useMemo(() => allCols(d), [d])
  const isOn = c => colOn(c, view)
  const gridCols = useMemo(() => cols.filter(c => c.sent || (view.show || []).includes(c.key)), [cols, view.show])

  /* Theo tầng thì luôn có nơi nhận (nhóm đầu); theo loại thì sản phẩm vào đúng loại của nó, không chọn nơi nhận */
  const byType = groupField(form.rows, form.groups) === 'productType'
  const active = byType ? null : groups.some(g => g.key === picked) ? picked : groups.length ? groups[0].key : null
  const goGroup = key => { setPicked(key); setWant({ sel: '[data-group="' + CSS.escape(key) + '"]', block: 'center' }) }
  useEffect(() => {
    const el = want && body.current && body.current.querySelector(want.sel)
    if (el) el.scrollIntoView({ block: want.block, inline: 'nearest' })
  }, [want])

  const catalog = useMemo(() => askedFirst(cat.products, d.items), [cat.products, d.items])
  const kinds = useMemo(() => typeCodes(cat.products), [cat.products])
  const listed = useMemo(() => (isTree(node) ? catalog.filter(p => inNode(codeOf(p), node)) : catalog), [catalog, node])
  const used = useMemo(() => {
    const m = new Map()
    rows.forEach(r => { if (!r.excluded) { const k = lineKey(r); m.set(k, (m.get(k) || 0) + 1) } })
    return m
  }, [rows])

  const full = () => { if (!busy) qsAlert({ title: 'Chưa thêm được', note: 'Mỗi báo giá thêm tối đa ' + MAX_ADDED + ' dòng ngoài yêu cầu.' }) }
  /* Hạng mục tự thêm, hoặc dòng chưa có loại: ghi theo hạng mục đang xem */
  const typed = line => (node && node !== NO_TYPE && (!line.productType || !isTree(node)) ? { ...line, productType: titleOf(node) } : line)
  function addTo(raw, join, after, into = active) {
    const line = typed(raw), r = q.add(line, into, join, after)
    if (!r.key) { full(); return }
    const g = groups.find(x => (after ? x.rows.some(y => y.key === after) : x.key === into))
    qsToast(r.merged ? 'Đã cộng số lượng ' + line.productName : 'Đã thêm ' + line.productName + (g && g.key && g.key !== ALL_KEY ? ' vào ' + g.name : ''))
    if (r.merged) setWant({ sel: '[data-row="' + CSS.escape(r.key) + '"]', block: 'center' })   // dòng mới thì bảng tự cuộn tới
  }
  const onDropProduct = g => { const p = held; setHeld(null); if (p) addTo({ ...productToLine(p), quantity: 1 }, true, undefined, g === undefined ? active : g) }
  const onAdd = (p, qty) => addTo({ ...productToLine(p), quantity: qty || 1 }, true)
  async function onAddManual(after) {
    const at = typeof after === 'string' ? rows.find(r => r.key === after) : null
    const name = await qsAsk({ title: at ? 'Chèn dòng dưới dòng ' + at.stt : 'Thêm dòng tự nhập', label: 'Tên sản phẩm', placeholder: 'VD: Đèn âm trần 10W', note: 'Các ô khác sửa ngay trên bảng.', confirmText: 'Thêm dòng', check: v => (String(v || '').trim() ? '' : 'Nhập tên sản phẩm') })
    if (name && name.trim()) addTo({ productName: name.trim(), quantity: 1 }, false, at ? at.key : undefined)
  }
  function onDuplicate(keys) {
    const n = q.copy(keys)
    if (n) qsToast('Đã nhân bản ' + n + ' dòng'); else full()
  }
  const onMoveRow = (key, to) => { const err = q.move(key, to); if (err) qsToast(err) }
  const onMoveGroup = (key, to) => { const err = q.moveGroup(key, to); if (err) qsToast(err) }
  async function onAddNode() {
    const name = await qsAsk({ title: 'Thêm hạng mục', label: 'Tên hạng mục', placeholder: 'VD: Cây xanh', note: 'Hạng mục mới được lưu cùng báo giá khi đã có dòng sản phẩm.', confirmText: 'Thêm', check: v => { const n = String(v || '').trim(); return !n ? 'Nhập tên hạng mục' : n.length > 200 ? 'Tối đa 200 ký tự' : '' } })
    if (name && name.trim()) setNode(nodeNamed(name, rows, kinds))
  }
  const onAddGroup = name => { const key = q.addGroup(name); if (key) goGroup(key) }

  /* Bảng đã hỏi trước khi gọi. Dòng tự thêm xoá thật, dòng của bên gửi chuyển thành không báo giá; cả hai hoàn tác được */
  function onRemove(keys) {
    const on = new Set(keys), hit = rows.filter(r => on.has(r.key) && !r.excluded), own = hit.filter(r => r.added).length
    if (!hit.length) return
    q.remove(keys)
    qsToast([hit.length > own && (hit.length - own) + ' dòng không báo giá', own && 'đã xoá ' + own + ' dòng'].filter(Boolean).join(', ').replace(/^./, c => c.toUpperCase()) + '. Bấm Hoàn tác để lấy lại')
  }

  async function exportXlsx() {
    if (dl.current) return
    const ac = new AbortController()
    dl.current = ac
    setSaving(true)
    try {
      await downloadPost('/export/bang', exportSheet(d, groups, sum, cols.filter(c => c.sent || isOn(c))), exportName(d), ac.signal)
    } catch (e) {
      if (!isAbort(e)) qsAlert({ title: 'Chưa tải được Excel', note: e.message })
    } finally {
      dl.current = null
      if (!ac.signal.aborted) setSaving(false)
    }
  }

  return (
    <div className="qs-pd bgn-detail bgt-wrap">
      <QuoteBand d={d} form={form} sum={sum} rows={rows} node={node} kinds={kinds} onNode={setNode} onAddNode={ro ? undefined : onAddNode} ro={ro} lockNote={lockNote} notes={notes} pref={pref} setPref={setPref}
        dense={view.compact} setDense={v => setView(w => ({ ...w, compact: v }))} cols={cols} isOn={isOn} onToggleCol={c => setView(v => toggleCol(c, v))}
        onResetCols={() => setView(v => ({ ...v, hide: [], show: [] }))} set={q.setField} acts={acts} onPick={onPick} onBack={onBack} />
      <fieldset className="bgt-fs" disabled={busy}>
        <div className="qs-bd-body bgt-body" ref={body}>
          <QuoteCatalogPane products={listed} node={isTree(node) ? titleOf(node) : ''} onAllNodes={() => setNode('')} onDrag={setHeld} busy={busy} loading={cat.loading} error={cat.error} onRetry={cat.retry} used={used} ro={ro} onAdd={onAdd} onAddManual={onAddManual}
            collapsed={!pref.cat} setCollapsed={v => setPref({ cat: !v })} onOpenImage={setImage} />
          <QuoteGrid rows={rows} groups={groups} cols={gridCols} ro={ro} activeGroup={active} setActiveGroup={byType ? null : setPicked} moved={moved} wrong={wrong} onEdit={q.edit} onEditMany={q.editMany}
            onRemove={onRemove} onRestore={q.restore} onAddGroup={onAddGroup} onAddRow={onAddManual} onDuplicate={onDuplicate} onMoveRow={onMoveRow} onMoveGroup={onMoveGroup} node={node} kinds={kinds} busy={busy} onAllNodes={() => setNode('')} dropping={!!held} onDropProduct={onDropProduct} canUndo={q.canUndo} canRedo={q.canRedo} onUndo={q.undo} onRedo={q.redo}
            view={view} setView={setView} onOpenImage={setImage} onExport={canExport ? exportXlsx : null} exporting={saving} title={'Bảng báo giá' + (d.projectName ? ' - ' + d.projectName : '')}
            foot={footRows(sum).map(([name, v]) => [name, v === '' ? '' : money(v)])} />
        </div>
      </fieldset>
      {image && <ImgViewer src={image} onClose={() => setImage('')} />}
    </div>
  )
}
