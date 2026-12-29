import { useEffect, useLayoutEffect, useRef, useState } from 'react'
import QsIcon from '../../common/QsIcon'
import ProductThumb from '../../common/ProductThumb'
import { mediaUrl } from '../../../api/files'
import { money, ptQty, ptN } from '../../../lib/format.js'
import { ctOf_, ctAn_, ptVal_, ptCanEditF_, ptDaCo_, ctKhoaXoa_, ctKhoaXoaMsg_ } from '../../../lib/phantho.js'
import { fmtDateTime_ } from '../list/spModel'
import { ptLoaiLabel_, ptLoaiNgan_, ptInfo_ } from './ptCore'
import { ptColW_, ptSelKey_, ptCellEditable_, ptCellVal_, ptAnh1Raw_, ptGia_, ptPctVn_, ptMoTa_, ptRowHid_ } from './ptModel'

/* Bảng công tác của Danh sách SP chế độ 3.1 - CÙNG khung bảng sản phẩm (markup / lớp qspl-* của list/SpTable): ô tích chọn,
   3 cột đầu đóng băng, kéo đổi chỗ / kéo giãn cột, sửa nhanh, hàng nút thao tác, thanh kéo ngang.
   Port spPTCols_ / ptNumCell_ / ptEditCell_ / spRowActions_ nhánh Phần thô / spFilter phần vẽ dòng (PUB/sanpham.js:1166-1208, 1488-1498, 1565-1648).
   Props:
     cols (cột đang hiện {k,label,cls,e}), rows (dòng của trang), no0 (STT bắt đầu - 1), w (độ rộng đã lưu), sel, edit, sort ({k, dir}),
     ovr (giá sửa tay), phanTho (bảng khái toán của dự án đang mở, để đánh dấu "đã thêm"), projData, canDuyet, isAdmin,
     on: {move(from, to, before), resize(k, px, done), selAll(on), selToggle(k, on), open(r), fav(r), add(r), duyet(r), editCt(r), del(r),
          nhom(name), save(r, e, raw) -> Promise<bool>, sort(k), colMenu(c, anchor), img(url)} */
const SEL = 38
const SP_FRZ = 3   // số cột dữ liệu đóng băng (như bảng sản phẩm), chưa kể cột chọn
const THUMB_MIN = 112   // như SpTable: ảnh vuông 96px + đệm 2 x 8px, tiêu đề "ẢNH" không bị cắt
const Dash = () => <span className="qspl-muted">—</span>
const FUNNEL = <svg width="11" height="11" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.4" strokeLinecap="round" strokeLinejoin="round"><path d="M3 4h18l-7 8.5V19l-4 2v-8.5z" /></svg>

export default function PtTable({ cols, rows, no0, w, sel, edit, sort, ovr, phanTho, projData, canDuyet, isAdmin, on }) {
  const [dragCol, setDragCol] = useState(null)
  const [drop, setDrop] = useState(null)
  const [xs, setXs] = useState(false)
  const [ys, setYs] = useState(false)
  const [wrapW, setWrapW] = useState(0)
  const wrapRef = useRef(null), tblRef = useRef(null), barRef = useRef(null)
  const [fk, setFk] = useState(1)
  const [hbW, setHbW] = useState(0)
  const [hbL, setHbL] = useState(0)
  const [hbDrag, setHbDrag] = useState(false)

  /* độ rộng lưu theo chữ 13px của bản gốc; chữ trong QS nhân --fs nên cột chữ nhân cùng hệ số (như SpTable) */
  const cwK = k => (k === 'thumb' ? 1 : fk)
  const cw = k => (k === 'thumb' ? Math.max(THUMB_MIN, Math.round(ptColW_(w, k))) : Math.round(ptColW_(w, k) * cwK(k)))
  const ts = Math.max(40, Math.min(cw('thumb') - 16, 96))   // cỡ ảnh theo bề rộng cột như SpTable
  const so = sort || { k: '', dir: 'asc' }
  useLayoutEffect(() => {
    const t = tblRef.current; if (!t) return
    const v = Math.round(((parseFloat(getComputedStyle(t).fontSize) || 13) / 13) * 100) / 100
    if (v > 0 && v !== fk) setFk(v)
    const wr = wrapRef.current
    if (wr && wr.clientWidth !== wrapW) setWrapW(wr.clientWidth)
  })

  function hbSync() {
    const wr = wrapRef.current; if (!wr) return
    const sw = wr.scrollWidth, cwd = wr.clientWidth
    if (sw <= cwd + 1) { setHbW(0); return }
    const bw = barRef.current ? barRef.current.clientWidth : wr.offsetWidth
    const tw = Math.max(48, Math.round(bw * cwd / sw))
    const maxLeft = bw - tw, maxScroll = sw - cwd
    setHbW(tw); setHbL(Math.round(maxScroll ? (wr.scrollLeft / maxScroll) * maxLeft : 0))
  }
  useLayoutEffect(hbSync)
  const zOf = el => ((el && el.offsetWidth) ? (el.getBoundingClientRect().width / el.offsetWidth) || 1 : 1)
  function hbThumbDown(e) {
    e.preventDefault(); e.stopPropagation()
    const wr = wrapRef.current, bar = barRef.current; if (!wr || !bar) return
    const z = zOf(bar), sx = e.clientX, sl = wr.scrollLeft
    const maxLeft = bar.clientWidth - e.currentTarget.offsetWidth, maxScroll = wr.scrollWidth - wr.clientWidth
    setHbDrag(true)
    const mv = ev => { wr.scrollLeft = sl + (maxLeft ? ((ev.clientX - sx) / z) * maxScroll / maxLeft : 0) }
    const up = () => { document.removeEventListener('mousemove', mv); document.removeEventListener('mouseup', up); setHbDrag(false) }
    document.addEventListener('mousemove', mv); document.addEventListener('mouseup', up)
  }
  function hbBarDown(e) {
    const wr = wrapRef.current, bar = barRef.current; if (!wr || !bar || !hbW) return
    if (e.target !== bar) return
    const z = zOf(bar), r = bar.getBoundingClientRect(), tw = hbW
    const pos = Math.min(Math.max(0, (e.clientX - r.left) / z - tw / 2), bar.clientWidth - tw)
    const maxScroll = wr.scrollWidth - wr.clientWidth, maxLeft = bar.clientWidth - tw
    wr.scrollLeft = maxLeft ? pos * maxScroll / maxLeft : 0
  }

  let daCot = SEL; cols.forEach(c => { daCot += cw(c.k) })
  const ACT = Math.max(240, (wrapW || 0) - daCot - 2)
  const total = daCot + ACT
  const nFrz = Math.min(SP_FRZ, cols.length)
  const offs = [0]; let left = SEL
  for (let k = 0; k < nFrz; k++) { offs.push(left); left += cw(cols[k].k) }
  const frz = k => (k < nFrz ? { left: offs[k + 1] } : null)
  const frzCls = k => (k < nFrz ? (' qspl-frz' + (k === nFrz - 1 ? ' last' : '')) : '')
  const allOn = rows.length > 0 && rows.every(r => sel[ptSelKey_(r)])
  const ncol = cols.length + 2
  const hasNhom = cols.some(c => c.k === 'nhom')

  function startResize(e, k) {
    e.preventDefault(); e.stopPropagation()
    const sx = e.clientX, sw = ptColW_(w, k)
    const th = e.currentTarget.closest('th')
    const z = (th && th.offsetWidth ? (th.getBoundingClientRect().width / th.offsetWidth) || 1 : 1) * cwK(k)
    const mv = ev => on.resize(k, Math.max(56, Math.round(sw + (ev.clientX - sx) / z)), false)
    const up = ev => {
      document.removeEventListener('mousemove', mv); document.removeEventListener('mouseup', up)
      on.resize(k, Math.max(56, Math.round(sw + (ev.clientX - sx) / z)), true)
    }
    document.addEventListener('mousemove', mv); document.addEventListener('mouseup', up)
  }
  const thCls = c => {
    const cl = c.cls || '', hl = cl.indexOf('sp-hl') >= 0 ? ' sp-hl' : ''
    if (cl.indexOf('num') >= 0) return 'num' + hl; if (cl.indexOf('ct') >= 0) return 'ct' + hl; if (cl.indexOf('thumbcol') >= 0) return 'thumbcol'; return hl.trim()
  }

  return (
    <>
      <div ref={wrapRef} className={`qspl-tblwrap${xs ? ' xscroll' : ''}${ys ? ' yscroll' : ''}`} data-sp-wrap="1"
        onScroll={e => { const t = e.currentTarget; setXs(t.scrollLeft > 0); setYs(t.scrollTop > 0); hbSync() }}>
        <table ref={tblRef} className="qspl-table qsppt-table" style={{ width: total, tableLayout: 'fixed' }}>
          <colgroup>
            <col style={{ width: SEL }} />
            {cols.map(c => <col key={c.k} style={{ width: cw(c.k) }} />)}
            <col style={{ width: ACT }} />
          </colgroup>
          <thead>
            <tr>
              <th className="qspl-selcol qspl-frz" style={{ left: 0 }}>
                <input type="checkbox" className="qspl-ck" checked={allOn} onChange={e => on.selAll(e.target.checked)} />
              </th>
              {cols.map((c, k) => {
                const dcls = drop && drop.k === c.k ? (drop.left ? ' dropL' : ' dropR') : ''
                const sOn = !!so.k && so.k === c.k
                return (
                  <th key={c.k} className={`${thCls(c)} qspl-th${sOn ? ' sortOn' : ''}${dragCol === c.k ? ' dragging' : ''}${dcls}${frzCls(k)}`} style={frz(k)}
                    draggable title="Bấm để sắp xếp · kéo để đổi chỗ cột · kéo mép phải để giãn"
                    onDragStart={e => {
                      if (e.target.closest && e.target.closest('.qspl-thrsz, .qspl-thmenu')) { e.preventDefault(); return }
                      setDragCol(c.k); try { e.dataTransfer.setData('text/plain', c.k) } catch (x) { /* bỏ qua */ }
                    }}
                    onDragEnd={() => { setDragCol(null); setDrop(null) }}
                    onDragOver={e => {
                      if (!dragCol) return
                      e.preventDefault()
                      const r = e.currentTarget.getBoundingClientRect()
                      const l = e.clientX < r.left + r.width / 2
                      if (!drop || drop.k !== c.k || drop.left !== l) setDrop({ k: c.k, left: l })
                    }}
                    onDrop={e => {
                      if (!dragCol) return
                      e.preventDefault()
                      const r = e.currentTarget.getBoundingClientRect()
                      if (c.k !== dragCol) on.move(dragCol, c.k, e.clientX < r.left + r.width / 2)
                      setDragCol(null); setDrop(null)
                    }}>
                    <span className="thl" onClick={() => on.sort(c.k)}>{c.label}{sOn ? (so.dir === 'desc' ? ' ▼' : ' ▲') : ''}</span>
                    <span className="qspl-thmenu" title="Sắp xếp / ẩn cột" draggable={false}
                      onMouseDown={e => e.stopPropagation()} onClick={e => { e.stopPropagation(); on.colMenu(c, e.currentTarget) }}>{FUNNEL}</span>
                    <span className="qspl-thrsz" onMouseDown={e => startResize(e, c.k)} />
                  </th>
                )
              })}
              <th className="qspl-actcol" />
            </tr>
          </thead>
          <tbody>
            {rows.length ? rows.map((r, i) => {
              const key = ptSelKey_(r), isSel = !!sel[key]
              const da = ptDaCo_(r.sec, r.a, phanTho)
              const g = ptGia_(r, ovr)
              return (
                // khoá React theo id công tác: sửa Thứ tự làm dòng đổi chỗ (si/ii đổi) mà ô đang sửa vẫn đi theo đúng công tác
                <tr key={(ctOf_(r.a) && ctOf_(r.a).id) || key} className={`qspl-row qsppt-row${da ? ' da' : ''}${isSel ? ' selrow' : ''}${edit ? ' editrow' : ''}`}
                  onClick={edit || !on.open ? undefined : () => on.open(r)}>
                  <td className="qspl-selcol qspl-frz" style={{ left: 0 }} onClick={e => e.stopPropagation()}>
                    <input type="checkbox" className="qspl-ck" checked={isSel} onChange={e => on.selToggle(key, e.target.checked)} />
                  </td>
                  {cols.map((c, k) => (
                    <td key={c.k} className={`${c.cls}${edit && ptCellEditable_(c, r) ? ' edt' : ''}${frzCls(k)}`} style={frz(k)}>
                      {edit && ptCellEditable_(c, r)
                        ? <PtInp r={r} e={c.e} val={ptCellVal_(r, c.e.f, ovr)} save={on.save} />
                        : <Cell c={c} r={r} i={i} no0={no0} ovr={ovr} g={g} da={da} hasNhom={hasNhom} ts={ts} projData={projData} on={on} />}
                    </td>
                  ))}
                  <td className="qspl-actcol" onClick={e => e.stopPropagation()}>
                    <RowActions r={r} da={da} canDuyet={canDuyet} isAdmin={isAdmin} on={on} />
                  </td>
                </tr>
              )
            }) : (
              <tr><td colSpan={ncol}><div className="qspl-empty">Không có công tác nào khớp bộ lọc.</div></td></tr>
            )}
          </tbody>
        </table>
      </div>
      {hbW > 0 && (
        <div ref={barRef} className="qspl-hbar" onMouseDown={hbBarDown}>
          <div className={`qspl-hthumb${hbDrag ? ' dragging' : ''}`} style={{ width: hbW, left: hbL }} onMouseDown={hbThumbDown} />
        </div>
      )}
    </>
  )
}

/* ô số: trường không dùng ở kiểu hạng mục này hoặc rỗng -> ô gạch ngang (ptNumCell_) */
function NumCell({ r, f, isMoney, ovr }) {
  if (!ptCanEditF_(r.sec, f)) return <Dash />
  const v = ptVal_(r.sec, r.a, f, ovr)
  if (!v) return <Dash />
  return isMoney ? money(v) : ptQty(v)
}

/* Ô ảnh như cột Ảnh của bảng sản phẩm (ProductThumb vừa khít cột, có ảnh thì bấm xem ảnh lớn); sửa ảnh ở "Cập nhật công tác" */
function PtImg({ ten, src, ts, onView }) {
  return (
    <ProductThumb product={{ ten }} size={ts} src={src} className="qspl-th" title={src ? 'Bấm để xem ảnh lớn' : undefined}
      onClick={src && onView ? e => { e.stopPropagation(); onView(src) } : undefined} />
  )
}

/* ô phần trăm (CK nhà thầu, CK khách): trường không dùng ở kiểu hạng mục này hoặc 0 -> gạch ngang */
function PctCell({ r, f, ovr }) {
  if (!ptCanEditF_(r.sec, f)) return <Dash />
  const v = ptN(ptVal_(r.sec, r.a, f, ovr))
  return v ? ptPctVn_(v) : <Dash />
}
/* lợi nhuận: lãi màu xanh, lỗ màu đỏ; chưa tính được (thiếu Giá đại lý / Đơn giá) -> gạch ngang */
function LnCell({ v, pct }) {
  if (v == null) return <Dash />
  return <span className={v < 0 ? 'qsppt-lo' : 'qsppt-lai'}>{pct ? ptPctVn_(v) : money(v)}</span>
}
const SuaTag = () => <span className="qsppt-sua" title="Đơn giá / thông số đã được sửa lại">Đã sửa</span>

function Cell({ c, r, i, no0, ovr, g, da, hasNhom, ts, projData, on }) {
  // ẩn theo người tạo (giá, mã, NCC, đơn vị, mô tả...): ô trống
  if (ptRowHid_(r, c.k) || ctAn_(ctOf_(r.a), c.k === 'moTa' ? 'thongSo' : c.k)) return null
  switch (c.k) {
    case 'stt': return <span className="qspl-stt">{no0 + i + 1}</span>
    case 'thumb': {
      const im = ptAnh1Raw_(r, ctOf_(r.a) ? null : ptInfo_(r.ten, projData))
      return <PtImg ten={r.ten} src={im ? mediaUrl(im) : ''} ts={ts} onView={on.img} />
    }
    case 'duyet': {
      const ct = ctOf_(r.a)
      if (!ct) return <span className="qspl-duyet qsppt-mau" title="Công tác mẫu dựng sẵn trong ứng dụng — nạp vào cơ sở dữ liệu để duyệt / sửa ảnh">Thư viện mẫu</span>
      return (
        <span className={`qspl-duyet${ct.daDuyet ? ' on' : ''}`} title={ct.daDuyet ? ('Duyệt bởi ' + (ct.nguoiDuyet || '?') + (ct.ngayDuyet ? ' · ' + fmtDateTime_(ct.ngayDuyet) : '')) : 'Chưa được duyệt'}>
          {ct.daDuyet ? 'Đã duyệt' : 'Chưa duyệt'}
        </span>
      )
    }
    case 'ten': return (
      <>
        <b>{r.ten}</b>{da && <span className="qsppt-da" title="Đã có trong bảng khái toán của dự án đang chọn">✓ đã thêm</span>}
        {/* cột Dòng sản phẩm đang ẩn thì ghi hạng mục dưới tên */}
        {hasNhom ? (r.daSua && <SuaTag />) : <span className="qspl-code qsppt-code">{(r.r ? r.r + '. ' : '') + r.nhom}{r.daSua && <SuaTag />}</span>}
      </>
    )
    case 'maSP': case 'ncc': {
      const v = ctOf_(r.a) ? String(ptVal_(r.sec, r.a, c.k, ovr) || '') : ''
      return v ? <span className="qsppt-txt">{v}</span> : <Dash />
    }
    case 'moTa': {
      const ct = ctOf_(r.a), t = ptMoTa_(ct ? ct.thongSo : ptInfo_(r.ten, projData).ts)
      return t ? <span className="qsppt-mota" title={t}>{t}</span> : <Dash />
    }
    case 'giaNCC': return <NumCell r={r} f="giaNCC" isMoney ovr={ovr} />
    case 'ckNT': case 'ckKH': return <PctCell r={r} f={c.k} ovr={ovr} />
    case 'mkPct': return g.mk == null ? <Dash /> : <span className={g.mk < 0 ? 'qsppt-lo' : ''}>{ptPctVn_(g.mk)}</span>
    case 'dgCK': return g.dgCK ? money(g.dgCK) : <Dash />
    case 'markup': return <LnCell v={g.markup} pct />
    case 'margin': return <LnCell v={g.margin} pct />
    case 'lnvnd': return <LnCell v={g.ln} />
    case 'soHM': return r.r ? String(r.r) : <Dash />
    case 'phamVi': {
      const ct = ctOf_(r.a), t = String((ct ? ct.phamVi : ptInfo_(r.ten, projData).pv) || '').trim()
      return t ? <span className="qsppt-gc qsppt-clamp" title={t}>{t}</span> : <Dash />
    }
    case 'loai': return <span className={'qsppt-tag ' + r.loai} title={ptLoaiLabel_(r.loai)}>{ptLoaiNgan_(r.loai)}</span>
    case 'nhom': return <span className="qsppt-nhom" title="Bấm để chỉ xem dòng sản phẩm này" onClick={e => { e.stopPropagation(); on.nhom(r.nhom) }}>{r.nhom}</span>
    case 'dvt': { const v = ptVal_(r.sec, r.a, 'dvt', ovr); return v ? v : <Dash /> }
    case 'kl': case 'dt': case 'hs': return <NumCell r={r} f={c.k} ovr={ovr} />
    case 'dgnt': return <NumCell r={r} f="dgnt" isMoney ovr={ovr} />
    case 'dg':
      if (r.sec.mode === 'area') return <span title="Đơn giá chung của cả hạng mục">{money(r.dg)}</span>
      return <NumCell r={r} f="dg" isMoney ovr={ovr} />
    case 'gc': return <span className="qsppt-gc">{ptVal_(r.sec, r.a, 'gc', ovr)}</span>
    case 'thuTu': { const ct = ctOf_(r.a); return ct ? String(Number(ct.thuTu) || 0) : <Dash /> }
    default: return null
  }
}

/* Ô nhập ở chế độ Edit (ptEditCell_ + ptOvrSave): rời ô / Enter là lưu; tiền hiện 930.000. Lỗi -> trả giá trị cũ. */
function PtInp({ r, e, val, save }) {
  const shownOf = v => (e.money ? (v ? money(v) : '') : (e.num ? ((v || v === 0) ? String(v) : '') : String(v == null ? '' : v)))
  const init = shownOf(val)
  const [v, setV] = useState(init)
  const [st, setSt] = useState('')
  const old = useRef(init)
  const focus = useRef(false)
  useEffect(() => {
    if (focus.current) return
    const s = shownOf(val); old.current = s; setV(s)
  // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [val])
  useEffect(() => {
    if (st !== 'ok') return undefined
    const t = setTimeout(() => setSt(''), 1300)
    return () => clearTimeout(t)
  }, [st])
  async function commit(raw) {
    if (raw === old.current) return
    setSt('saving')
    const ok = await save(r, e, raw)
    if (ok) { old.current = raw; setSt('ok') } else { setSt('err'); setV(old.current) }
  }
  return (
    <span className={`qspl-spin-wrap${e.num ? '' : ' tx'}`} onClick={ev => ev.stopPropagation()}>
      <input className={`qspl-spin${e.num ? '' : ' tx'}${st ? ' ' + st : ''}`} value={v} title={v}
        onChange={ev => setV(ev.target.value)}
        onFocus={() => { focus.current = true }}
        onBlur={ev => { focus.current = false; commit(ev.target.value) }}
        onKeyDown={ev => { if (ev.key === 'Enter') ev.currentTarget.blur() }} />
    </span>
  )
}

/* ★ yêu thích · ⊕ thêm vào bảng khái toán · ✓ duyệt · ✎ sửa · 👁 xem · 🗑 xoá (spRowActions_ nhánh Phần thô) */
function RowActions({ r, da, canDuyet, isAdmin, on }) {
  const c = ctOf_(r.a)
  return (
    <>
      {c && <button type="button" className={`qspl-act fav${c.yeuThich ? ' on' : ''}`} title={c.yeuThich ? 'Bỏ khỏi công tác yêu thích' : 'Thêm vào công tác yêu thích'} onClick={() => on.fav(r)}><QsIcon name="star" size={16} /></button>}
      <button type="button" className="qspl-act add" title={da ? 'Đã có trong bảng — bấm để thêm 1 dòng nữa' : 'Thêm vào bảng khái toán của dự án đang chọn'} onClick={() => on.add(r)}><QsIcon name="pluscircle" size={18} /></button>
      {c && canDuyet && <button type="button" className={`qspl-act ${c.daDuyet ? 'undo' : 'ok'}`} title={c.daDuyet ? 'Bỏ duyệt' : 'Duyệt công tác này'} onClick={() => on.duyet(r)}><QsIcon name="check" size={16} /></button>}
      {c && <button type="button" className="qspl-act edit" title="Cập nhật công tác" onClick={() => on.editCt(r)}><QsIcon name="edit" size={16} /></button>}
      {on.open && <button type="button" className="qspl-act" title="Xem chi tiết" onClick={() => on.open(r)}><QsIcon name="eye" size={16} /></button>}
      {c && isAdmin && (ctKhoaXoa_(c)   // quyền theo người tạo: công tác có "_an" / "_khoa" định danh không xoá được
        ? <button type="button" className="qspl-act off" aria-disabled="true" title={ctKhoaXoaMsg_(c)} aria-label={ctKhoaXoaMsg_(c)} onClick={() => on.del(r)}><QsIcon name="trash" size={16} /></button>
        : <button type="button" className="qspl-act del" title="Xoá công tác" onClick={() => on.del(r)}><QsIcon name="trash" size={16} /></button>)}
    </>
  )
}
