import { useEffect, useRef, useState } from 'react'
import QsIcon from '../../common/QsIcon'
import FloatPop from '../list/FloatPop'
import { PT_LOAI } from '../../../lib/phantho.js'
import SearchSelect from '../../common/SearchSelect'
import { FChips } from '../../breakdown/FilterSections'
import { ptHide } from '../list/spItems'

const CHEV = <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true"><path d="M18 15l-6-6-6 6" /></svg>

/* Khung neo trái .qspl-main như DockPanel của list/SpPops (cùng lớp qspl-fdock): bấm ra ngoài / Esc là đóng */
function PtDock({ title, anchor, onClose, foot, className = '', children }) {
  const ref = useRef(null)
  const closeRef = useRef(onClose)
  closeRef.current = onClose
  useEffect(() => {
    const down = e => {
      const t = e.target
      if (ref.current && ref.current.contains(t)) return
      if (anchor && anchor.contains && anchor.contains(t)) return
      if (t && t.closest && t.closest('.qs-mroot')) return
      if (closeRef.current) closeRef.current()
    }
    const key = e => { if (e.key === 'Escape' && closeRef.current) closeRef.current() }
    document.addEventListener('mousedown', down)
    document.addEventListener('keydown', key)
    return () => { document.removeEventListener('mousedown', down); document.removeEventListener('keydown', key) }
  }, [anchor])
  return (
    <div className={'qspl-fdock ' + className} ref={ref}>
      <div className="qspl-fdock-head"><span>{title}</span><button type="button" className="qspl-fdock-x" title="Đóng" onClick={onClose}><QsIcon name="close" size={18} /></button></div>
      <div className="qspl-fdock-body">{children}</div>
      {foot && <div className="qspl-fdock-foot">{foot}</div>}
    </div>
  )
}

/* Bộ lọc công tác (ptFltPop_, PUB/sanpham.js:1256-1292): loại báo giá, dòng sản phẩm, đơn vị tính, khoảng đơn giá,
   trạng thái (đã có trong bảng / chưa thêm / đã sửa giá). Cùng khung với Bộ lọc của Danh sách SP (DockPanel + module .qs-bd-mod).
   Props: anchor, all (mọi công tác của thư viện), f (bộ lọc chung), onSet(key, val), onReset(), onClose() */
export function PtFilterPop({ anchor, all, f, onSet, onReset, onClose }) {
  const [fold, setFold] = useState({})
  const tog = k => setFold(o => ({ ...o, [k]: !o[k] }))
  const dem = key => { const m = {}; all.forEach(r => { const v = r[key]; if (v) m[v] = (m[v] || 0) + 1 }); return m }
  const loaiN = dem('loai'), dvtN = dem('dvt'), nhomN = dem('nhom')
  const dvtKeys = Object.keys(dvtN).sort((a, b) => dvtN[b] - dvtN[a])
  const chip = (key, val, lbl, n) => (
    <button type="button" key={key + ':' + val} title={lbl} className={`qs-bd-fchip${f[key] === val ? ' on' : ''}`} onClick={() => onSet(key, f[key] === val ? '' : val)}>
      <span className="qspl-fcl">{lbl}</span>{n != null && <small>{n}</small>}
    </button>
  )
  const sec = (k, title, nOn, body) => (
    <div key={k} className={`qs-bd-fsec${fold[k] ? ' closed' : ''}`}>
      <button type="button" className="qs-bd-fsec-head" onClick={() => tog(k)}>
        <span>{title}{nOn ? <em className="qs-bdc-fnn" title="Đang chọn">{nOn}</em> : null}</span>
        <span className={`qs-bd-fsec-tg${fold[k] ? ' closed' : ''}`} aria-hidden="true">{CHEV}</span>
      </button>
      {!fold[k] && body}
    </div>
  )
  const mod = (k, title, body) => (
    <div key={k} className={`qs-bd-mod${fold['m:' + k] ? ' folded' : ''}`}>
      <div className="qs-bd-mod-h">
        <button type="button" className="qs-bd-mod-tg" aria-expanded={!fold['m:' + k]} title={fold['m:' + k] ? 'Mở rộng' : 'Thu gọn'} onClick={() => tog('m:' + k)}>
          <span>{title}</span><span className={`qs-bd-mod-chev${fold['m:' + k] ? ' closed' : ''}`} aria-hidden="true">{CHEV}</span>
        </button>
      </div>
      {body}
    </div>
  )
  return (
    <PtDock title="Bộ lọc" anchor={anchor} onClose={onClose} className="qspl-fdock-flt" foot={<>
      <button type="button" className="qsc-btn" onClick={onReset}>Xoá lọc</button>
      <button type="button" className="qsc-btn blue" onClick={onClose}>Xong</button>
    </>}>
      <div className="qs-bd-pop-filters">
        {mod('scope', 'Phạm vi công tác', <>
          {sec('ptLoai', 'Loại báo giá', f.ptLoai ? 1 : 0, (
            <div className="qs-bd-fchips qspl-fwide">{PT_LOAI.filter(x => loaiN[x[0]] || f.ptLoai === x[0]).map(x => chip('ptLoai', x[0], x[1], loaiN[x[0]]))}</div>
          ))}
          <label className="qspl-fcol2 qsppt-fnhom"><span>Dòng sản phẩm</span>
            <SearchSelect className="sm" inline value={f.ptNhom || ''} options={Object.keys(nhomN)} allLabel="Tất cả dòng sản phẩm" onChange={v => onSet('ptNhom', v)} />
          </label>
        </>)}
        {mod('dvt', 'Đơn vị tính & giá', <>
          {dvtKeys.length > 0 && sec('ptDvt', 'Đơn vị tính', f.ptDvt ? 1 : 0, (
            <FChips cls="qspl-fwide" items={dvtKeys.map(k => ({ k, on: f.ptDvt === k }))} render={({ k }) => chip('ptDvt', k, k, dvtN[k])} />
          ))}
          {!ptHide('dg') && sec('price', 'Khoảng đơn giá', (f.min || f.max) ? 1 : 0, (
            <div className="qs-bd-fprice">
              <span>Từ</span>
              <input type="number" value={f.min || ''} onChange={e => onSet('min', Number(e.target.value) || 0)} />
              <span>Tới</span>
              <input type="number" value={f.max || ''} onChange={e => onSet('max', Number(e.target.value) || 0)} />
            </div>
          ))}
        </>)}
        {mod('st', 'Trạng thái', (
          <div className="qs-bd-fchips qspl-fwide qsppt-fst">
            {chip('ptDa', '1', 'Đã có trong bảng')}
            {chip('ptDa', '0', 'Chưa thêm')}
            {chip('ptSua', '1', 'Đã sửa giá')}
          </div>
        ))}
      </div>
    </PtDock>
  )
}

/* "⋯" của thanh chọn nhiều ở Phần thô (spBulkMorePop_ nhánh PT): Tải Excel n dòng · Bỏ duyệt · Bỏ yêu thích · Xoá công tác */
export function PtMorePop({ anchor, n, canDuyet, onXlsx, onUnduyet, onUnfav, onDelete, onClose }) {
  const run = fn => () => { onClose(); fn() }
  return (
    <FloatPop anchor={anchor} place="above-center" onClose={onClose} className="qspl-bbpop qspl-mn">
      <button type="button" onClick={run(onXlsx)}><QsIcon name="download" size={15} /> Tải Excel {n} dòng</button>
      {canDuyet && <button type="button" onClick={run(onUnduyet)}><QsIcon name="close" size={15} /> Bỏ duyệt</button>}
      <button type="button" onClick={run(onUnfav)}><QsIcon name="star" size={15} /> Bỏ yêu thích</button>
      <div className="qspl-mn-sep" />
      <button type="button" className="danger" onClick={run(onDelete)}><QsIcon name="trash" size={15} /> Xoá công tác</button>
    </FloatPop>
  )
}
