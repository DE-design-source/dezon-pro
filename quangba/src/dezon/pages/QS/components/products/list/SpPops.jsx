import { useEffect, useMemo, useRef, useState } from 'react'
import QsIcon from '../../common/QsIcon'
import FloatPop from './FloatPop'
import { TREE } from '../../../lib/tree.js'
import { spNorm_ } from '../../../lib/format.js'
import { ctColor } from '../../../lib/catalogFilters.js'
import { csPresetList_, csPresetKeys_, csPresetOn_ } from '../../../lib/columns.js'
import { spOptList_, spSingleVals_, spSpecOpts_, actKeys_, lsJson, lsSet } from './spModel'
import SearchSelect from '../../common/SearchSelect'
import { spHideCol } from './spItems'
import { FChips } from '../../breakdown/FilterSections'

/* Các bảng nổi của tab Danh sách SP (port PUB/sanpham.js): chọn hạng mục spCatToggle (989-998), Bộ lọc spBoLocPop_ (1061-1115, nay là bảng neo trong khung, không qua FloatPop),
   chọn nhanh bộ cột csPresetPop_ (app.js:1747-1782), Sửa hàng loạt spBulkEditPop_ (1724-1741), "⋯" spBulkMorePop_ (1750-1769),
   menu Sao chép spCopyMenu_ (2164-2177). Mỗi bảng đặt trong .qs-mroot qua FloatPop. */

/* Cây hạng mục: "Tất cả hạng mục" + TREE (trừ X), số SP của từng hạng mục. count(code) do người gọi tính (spNodeCount_) */
/* Chọn hạng mục (mọi hạng mục, kể cả Phần thô): danh sách thả xuống dưới nút, mở ra là cuộn tới hạng mục đang chọn */
export function CatPop({ anchor, node, total, count, onPick, onClose }) {
  const box = useRef(null)
  useEffect(() => {
    const pop = box.current && box.current.closest('.qspl-fpop'), on = pop && pop.querySelector('.qspl-tn.on')
    if (on) pop.scrollTop = Math.max(0, on.offsetTop - pop.clientHeight / 2)
  }, [])
  return (
    <FloatPop anchor={anchor} place="below-right" onClose={onClose} className="wb-sp-catpop">
    <div ref={box}>
      <div className={`qspl-tn lvl1${!node ? ' on' : ''}`} onClick={() => onPick('')}>
        <span className="nm">Tất cả hạng mục</span><span className="cn">{total.toLocaleString('vi-VN')}</span><span className="rd" />
      </div>
      {TREE.filter(t => t[0] !== 'X').map(t => (
        <div key={t[0]} className={`qspl-tn lvl${t[2]}${node === t[0] ? ' on' : ''}`} title={t[0] + '.' + t[1]} onClick={() => onPick(t[0])}>
          <span className="nm">{t[0] + '. ' + t[1]}</span><span className="cn">{count(t[0]).toLocaleString('vi-VN')}</span><span className="rd" />
        </div>
      ))}
    </div>
    </FloatPop>
  )
}

/* Nút "⋯" ở đầu trang: các việc ít dùng (hàm null = không có quyền thì không hiện) */
export function ToolPop({ anchor, trungN, edit, panelOn, nLine, duAn, onPanel, onEdit, onTrung, onClose }) {
  const run = fn => () => { onClose(); fn() }
  return (
    <FloatPop anchor={anchor} place="menu-right" onClose={onClose} className="qspl-bbpop qspl-mn wb-sp-tool">
      {onPanel && <button type="button" title={duAn || undefined} onClick={run(onPanel)}><QsIcon name="layers" size={15} /> {panelOn ? 'Ẩn sản phẩm trong dự án' : 'Sản phẩm trong dự án (' + nLine + ')'}</button>}
      {onEdit && <button type="button" onClick={run(onEdit)}><QsIcon name="edit" size={15} /> {edit ? 'Xong sửa nhanh' : 'Sửa nhanh trên bảng'}</button>}
      {trungN > 0 && <button type="button" onClick={run(onTrung)}><QsIcon name="copy" size={15} /> Sản phẩm trùng ({trungN})</button>}
    </FloatPop>
  )
}

/* Bộ lọc: 3 ô chọn (thương hiệu / hạng mục SP / dòng SP), chọn nhiều thương hiệu / NCC (có ô tìm khi > 8),
   công suất · nhiệt độ màu · góc chiếu · CRI, khoảng giá. Phạm vi = SP thuộc hạng mục đang lọc (scope). */
/* Bảng neo bên phải panel "Sản phẩm trong dự án", đè lên phần đầu bảng (như bảng Bộ lọc / Chọn nhanh cột của Bóc tách, .qs-bd-pop):
   khung + tiêu đề + nút đóng, thân cuộn, chân (foot). ProductList đặt nó trong .qspl-main (cột trái, dính khi cuộn: product.css).
   Bấm ra ngoài (trừ nút mở và popup trong .qs-mroot) hoặc Esc thì đóng; pinned = chỉ đóng bằng nút mở, nút ✕ / Xong hoặc Esc. */
function DockPanel({ title, anchor, onClose, foot, children, className = '', keep, headBtns, pinned }) {
  const ref = useRef(null)
  const closeRef = useRef(onClose)
  closeRef.current = onClose
  useEffect(() => {
    const down = e => {
      if (pinned) return
      const t = e.target
      if (ref.current && ref.current.contains(t)) return
      if (anchor && anchor.contains && anchor.contains(t)) return
      if (t && t.closest && t.closest('.qs-mroot')) return
      if (keep && t && t.closest && t.closest(keep)) return     // vùng đi kèm (vd. dải chip cột của bảng Chọn nhanh cột)
      if (closeRef.current) closeRef.current()
    }
    const key = e => { if (e.key === 'Escape' && closeRef.current) closeRef.current() }
    document.addEventListener('mousedown', down)
    document.addEventListener('keydown', key)
    return () => { document.removeEventListener('mousedown', down); document.removeEventListener('keydown', key) }
  }, [anchor, pinned])
  return (
    <div className={'qspl-fdock ' + className} ref={ref}>
      <div className="qspl-fdock-head"><span>{title}</span>{headBtns}<button type="button" className="qspl-fdock-x" title="Đóng" onClick={onClose}><QsIcon name="close" size={18} /></button></div>
      <div className="qspl-fdock-body">{children}</div>
      {foot && <div className="qspl-fdock-foot">{foot}</div>}
    </div>
  )
}

/* Bộ lọc (DockPanel), cùng giao diện bảng Bộ lọc của Bóc tách (FilterSections / FltChips / ModHead; lớp .qs-bd-mod / .qs-bd-fsec /
   .qs-bd-fchip của QS.css): các module khung trắng trên nền xám, đầu module có tay nắm ⋮⋮ (kéo đổi thứ tự) + nút ⌃ thu gọn;
   module "Khối hiển thị" bật / tắt từng khối lọc; tiêu đề khối "Công suất · 30", bấm để thu / mở; lựa chọn là lưới ô đều.
   Nhớ theo máy: thứ tự module (qs_spflt_order), khối đang hiện (qs_spflt_show), module thu gọn (qs_spflt_modfold) */
const FLT_SHOW = [['brands', 'Thương hiệu'], ['nccs', 'Nhà cung cấp'], ['price', 'Khoảng giá'], ['watt', 'Công suất'], ['kelvin', 'Nhiệt độ màu'], ['angle', 'Góc chiếu sáng'], ['cri', 'CRI']]
const FLT_MODS = ['show', 'tags', 'scope', 'brand', 'spec']
const CHEV = <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true"><path d="M18 15l-6-6-6 6" /></svg>
const GRIP = <svg width="10" height="14" viewBox="0 0 10 14" fill="currentColor" aria-hidden="true"><circle cx="2.5" cy="2.5" r="1.3" /><circle cx="7.5" cy="2.5" r="1.3" /><circle cx="2.5" cy="7" r="1.3" /><circle cx="7.5" cy="7" r="1.3" /><circle cx="2.5" cy="11.5" r="1.3" /><circle cx="7.5" cy="11.5" r="1.3" /></svg>

/* Khối lọc theo cột không được xem thì không có (mục nhỏ của quyền) */
const FLT_COL = { brands: 'thuong_hieu', nccs: 'nha_cung_cap', price: 'giaDaiLy', watt: 'cong_suat_w', kelvin: 'nhiet_do_mau_k', angle: 'goc_chieu_deg', cri: 'cri', hangMuc: 'hang_muc', dong: 'dong_sp', brand: 'thuong_hieu' }
const fltHide = k => spHideCol(FLT_COL[k])

export function FilterPop({ anchor, scope, f, onSel, onSpec, onNhieuXoa, onMap, onPrice, onReset, onClose }) {
  // thứ tự đã lưu từ trước khi có module "Đang lọc": chèn 'tags' ngay sau 'show'
  const [order, setOrderSt] = useState(() => {
    let o = lsJson('qs_spflt_order', null)
    if (Array.isArray(o) && !o.includes('tags') && o.includes('show')) { o = o.slice(); o.splice(o.indexOf('show') + 1, 0, 'tags') }
    return Array.isArray(o) && FLT_MODS.every(k => o.includes(k)) ? o : FLT_MODS
  })
  const [show, setShowSt] = useState(() => ({ brands: 1, nccs: 1, price: 1, watt: 1, kelvin: 1, angle: 1, cri: 1, ...lsJson('qs_spflt_show', {}) }))
  const [modFold, setModFoldSt] = useState(() => lsJson('qs_spflt_modfold', { scope: true }))
  const [secFold, setSecFold] = useState({})
  const [drag, setDrag] = useState(null)
  const [over, setOver] = useState(null)     // {k, after}
  const setOrder = v => { setOrderSt(v); lsSet('qs_spflt_order', JSON.stringify(v)) }
  const togShow = k => setShowSt(s0 => { const n = { ...s0, [k]: s0[k] ? 0 : 1 }; lsSet('qs_spflt_show', JSON.stringify(n)); return n })
  const togMod = k => setModFoldSt(s0 => { const n = { ...s0, [k]: !s0[k] }; lsSet('qs_spflt_modfold', JSON.stringify(n)); return n })
  const togSec = k => setSecFold(s0 => ({ ...s0, [k]: !s0[k] }))

  function sec(k, title, cnt, nOn, body, extra) {
    const open = !secFold[k]
    return (
      <div key={k} className={`qs-bd-fsec${open ? '' : ' closed'}`}>
        <button type="button" className="qs-bd-fsec-head" onClick={() => togSec(k)}>
          <span>{title}{cnt ? <em className="qs-bdc-fn">· {cnt}</em> : null}{nOn ? <em className="qs-bdc-fnn" title={nOn + ' đang chọn'}>{nOn}</em> : null}</span>
          <span className={`qs-bd-fsec-tg${open ? '' : ' closed'}`} aria-hidden="true">{CHEV}</span>
        </button>
        {open && extra}
        {body}
      </div>
    )
  }
  // Hạng mục / Dòng SP chỉ liệt kê giá trị của thương hiệu đang lọc; Dòng SP thêm theo hạng mục đang chọn
  const bk = actKeys_(f.brands)
  const theoTH = scope.filter(p => (!f.brand || spNorm_(p.thuongHieu) === spNorm_(f.brand)) && (!bk.length || bk.indexOf(String(p.thuongHieu || '')) >= 0))
  function fsel(key, lb, field, ph) {
    const sc = key === 'dong' && f.hangMuc ? theoTH.filter(p => spNorm_(p.hangMuc) === spNorm_(f.hangMuc)) : theoTH
    const opts = spOptList_(sc, field), cur = f[key] || ''
    const v = opts.filter(o => spNorm_(o) === spNorm_(cur))[0] || ''
    return (
      <label className="qspl-fcol2" key={key}><span>{lb}</span>
        <SearchSelect className="sm" inline value={v} options={opts} allLabel={ph} onChange={x => onSel(key, x)} />
      </label>
    )
  }
  /* Thương hiệu chọn nhiều (gõ để tìm, đánh dấu nhiều thương hiệu), ghi vào f.brands (cùng bộ với chip Thương hiệu);
     ô chọn 1 cũ (f.brand) được bỏ khi chọn ở đây để 2 kiểu lọc không chồng nhau */
  function brandMulti() {
    const m = spSingleVals_(scope, 'thuongHieu')
    const opts = Object.keys(m).sort((a, b) => a.localeCompare(b, 'vi')).map(k => [k, k + ' (' + m[k] + ')'])
    const sel = Object.keys(f.brands || {}).filter(k => f.brands[k])
    return (
      <label className="qspl-fcol2" key="brands"><span>Thương hiệu (chọn nhiều)</span>
        <SearchSelect className="sm" inline multi value={sel} options={opts} allLabel="Tất cả thương hiệu"
          onChange={arr => { const o = {}; arr.forEach(k => { o[k] = 1 }); onMap('brands', o); if (f.brand) onSel('brand', '') }} />
      </label>
    )
  }
  function multi(title, field, fkey, opt) {
    if (!show[fkey] || fltHide(fkey)) return null
    opt = opt || {}
    const m = spSpecOpts_(scope, field), keys = Object.keys(m)
    if (!keys.length) return null
    keys.sort((x, y) => { const na = parseFloat(x), nb = parseFloat(y); if (!isNaN(na) && !isNaN(nb) && na !== nb) return na - nb; return x.localeCompare(y) })
    const o = f[fkey] || {}
    /* dải chip chung với Bóc tách (FChips): từ 12 giá trị có ô gõ để tìm, chip đang chọn luôn hiện */
    return sec(fkey, title, keys.length, keys.filter(k => o[k]).length, (
      <FChips items={keys.map(k => ({ k, on: !!o[k] }))} render={({ k }) => (
        <button type="button" key={k} title={k} className={`qs-bd-fchip${o[k] ? ' on' : ''}`} onClick={() => onSpec(fkey, k)}>
          {opt.dot && <span className="qs-bdc-dot" style={{ background: opt.dot(k) }} />}{k}
        </button>
      )} />
    ))
  }
  function nhieu(title, field, fkey, ph) {
    if (!show[fkey] || fltHide(fkey)) return null
    const m = spSingleVals_(scope, field), keys = Object.keys(m)
    if (!keys.length) return null
    keys.sort((x, y) => x.localeCompare(y, 'vi'))
    const o = f[fkey] || {}, daChon = keys.filter(k => o[k]).length
    const extra = daChon > 0 && <button type="button" className="qspl-fgt-x qspl-fclear" onClick={() => onNhieuXoa(fkey)}>Bỏ chọn {daChon}</button>
    return sec(fkey, title, keys.length, daChon, (
      <FChips cls="qspl-fwide" items={keys.map(k => ({ k, on: !!o[k] }))} render={({ k }) => (
        <button type="button" key={k} title={k} className={`qs-bd-fchip${o[k] ? ' on' : ''}`} onClick={() => onSpec(fkey, k)}>
          <span className="qspl-fcl">{k}</span><small>{m[k]}</small>
        </button>
      )} />
    ), extra)
  }
  /* Module "Đang lọc" như Bóc tách: mỗi lựa chọn đang bật 1 thẻ (nhãn khối + giá trị + ✕ bỏ riêng), "Xoá hết" = Xoá lọc */
  const tags = []
  ;[['brand', 'Thương hiệu'], ['hangMuc', 'Hạng mục SP'], ['dong', 'Dòng SP']].forEach(([k, lb]) => { if (f[k]) tags.push({ id: k, lb, val: f[k], clear: () => onSel(k, '') }) })
  ;[['brands', 'Thương hiệu'], ['nccs', 'Nhà cung cấp'], ['watt', 'Công suất'], ['kelvin', 'Nhiệt độ màu'], ['angle', 'Góc chiếu'], ['cri', 'CRI']].forEach(([k, lb]) => {
    Object.keys(f[k] || {}).filter(v => f[k][v]).forEach(v => tags.push({ id: k + ':' + v, lb, val: v, clear: () => onSpec(k, v) }))
  })
  if (f.min || f.max) tags.push({ id: 'price', lb: 'Giá', val: (f.min || 0) + ' – ' + (f.max || '…'), clear: () => { onPrice('min', ''); onPrice('max', '') } })
  const ds = FLT_SHOW.filter(x => !fltHide(x[0]))
  const onN = ds.filter(x => show[x[0]]).length
  const MODS = {
    show: {
      title: <>Khối hiển thị <b className="qs-bd-mod-n">{onN}/{ds.length}</b></>, cls: 'qs-bd-mod-chips',
      body: [(
        <div key="c" className="qs-bd-pop-chips" role="group" aria-label="Bật / tắt khối lọc">
          {ds.map(x => {
            const on = !!show[x[0]]
            return (
              <button key={x[0]} type="button" className={`qs-bd-pop-chip${on ? ' on' : ''}`} aria-pressed={on} onClick={() => togShow(x[0])}>
                <span className="qs-fc-tick" aria-hidden="true">{on && <QsIcon name="check" size={10} stroke={3.2} />}</span>
                <span className="qs-fc-lb">{x[1]}</span>
              </button>
            )
          })}
        </div>
      )],
    },
    tags: {
      title: <>Đang lọc <b className="qs-bd-mod-n">{tags.length}</b></>, cls: 'qs-bd-mod-tags',
      body: [tags.length ? (
        <div key="t" className="qs-bdc-tags">
          {tags.map(t => <span key={t.id} className="qs-bdc-tag" title={t.lb}><i>{t.lb}</i>{t.val}<b onClick={t.clear} title="Bỏ lọc này">✕</b></span>)}
          <button type="button" className="qs-bdc-tags-x" onClick={onReset}>Xoá hết</button>
        </div>
      ) : null],
    },
    scope: {
      title: 'Phạm vi sản phẩm', cls: 'qs-bd-mod-scope',
      body: [(fltHide('brand') && fltHide('hangMuc') && fltHide('dong')) ? null : (
        <div key="s" className="qspl-fsel3">
          {!fltHide('brand') && brandMulti()}
          {!fltHide('hangMuc') && fsel('hangMuc', 'Hạng mục sản phẩm', 'hangMuc', 'Tất cả hạng mục SP')}
          {!fltHide('dong') && fsel('dong', 'Dòng sản phẩm', 'dongSanPham', 'Tất cả dòng SP')}
        </div>
      )],
    },
    brand: {
      title: 'Thương hiệu & giá',
      body: [
        nhieu('Thương hiệu', 'thuongHieu', 'brands', 'Gõ tên thương hiệu…'),
        nhieu('Nhà cung cấp / nhà phân phối', 'ncc', 'nccs', 'Gõ tên nhà cung cấp…'),
        show.price && !fltHide('price') ? sec('price', 'Khoảng giá', 0, (f.min || f.max) ? 1 : 0, (
          <div className="qs-bd-fprice">
            <span>Giá từ</span>
            <input type="number" value={f.min || ''} onChange={e => onPrice('min', e.target.value)} />
            <span>Tới</span>
            <input type="number" value={f.max || ''} onChange={e => onPrice('max', e.target.value)} />
          </div>
        )) : null,
      ],
    },
    spec: {
      title: 'Thông số kỹ thuật',
      body: [
        multi('Công suất', 'congSuat', 'watt'),
        multi('Nhiệt độ màu', 'nhietDo', 'kelvin', { dot: ctColor }),
        multi('Góc chiếu sáng', 'gocChieu', 'angle'),
        multi('CRI', 'cri', 'cri'),
      ],
    },
  }
  function move(from, to, after) {
    if (from === to) return
    const o = order.filter(k => k !== from)
    o.splice(o.indexOf(to) + (after ? 1 : 0), 0, from)
    setOrder(o)
  }
  const endDrag = () => { setDrag(null); setOver(null) }
  return (
    <DockPanel title="Bộ lọc" anchor={anchor} onClose={onClose} className="qspl-fdock-flt" pinned foot={<>
      <button type="button" className="qsc-btn" onClick={onReset}>Xoá lọc</button>
      <button type="button" className="qsc-btn blue" onClick={onClose}>Xong</button>
    </>}>
      <div className="qs-bd-pop-filters">
        {order.map(id => {
          const m = MODS[id], body = m.body.filter(Boolean)
          if (!body.length) return null
          const closed = !!modFold[id]
          const drop = over && over.k === id ? (over.after ? ' drop-after' : ' drop-before') : ''
          return (
            <div key={id} className={`qs-bd-mod${m.cls ? ' ' + m.cls : ''}${closed ? ' folded' : ''}${drag === id ? ' dragging' : ''}${drop}`}
              onDragOver={e => {
                if (!drag || drag === id) return
                e.preventDefault()
                const r = e.currentTarget.getBoundingClientRect()
                const after = e.clientY > r.top + r.height / 2
                if (!over || over.k !== id || over.after !== after) setOver({ k: id, after })
              }}
              onDrop={e => { e.preventDefault(); if (drag && over) move(drag, over.k, over.after); endDrag() }}>
              <div className="qs-bd-mod-h">
                <span className="qs-bd-fsec-grip" draggable title="Kéo lên / xuống để đổi vị trí module"
                  onDragStart={e => {
                    setDrag(id)
                    e.dataTransfer.effectAllowed = 'move'
                    try { e.dataTransfer.setData('text/plain', id) } catch (err) { /* bỏ qua */ }
                    const box = e.currentTarget.closest('.qs-bd-mod')
                    if (box) e.dataTransfer.setDragImage(box, 16, 16)
                  }}
                  onDragEnd={endDrag}>{GRIP}</span>
                <button type="button" className="qs-bd-mod-tg" aria-expanded={!closed} title={closed ? 'Mở rộng' : 'Thu gọn'} onClick={() => togMod(id)}>
                  <span>{m.title}</span>
                  <span className={`qs-bd-mod-chev${closed ? ' closed' : ''}`} aria-hidden="true">{CHEV}</span>
                </button>
              </div>
              {body}
            </div>
          )
        })}
      </div>
    </DockPanel>
  )
}

/* Chọn nhanh cột (như khung "Chọn nhanh cột" của Bóc tách, breakdown/sheet/ColsTools PresetDock; lớp .qs-tk-bgti / .qs-tk-quicktag):
   "Của tôi" (bộ theo tài khoản) · các bộ dựng sẵn · bộ tự đặt tên (customs, lưu trong máy); thẻ "Mặc định của tôi" trên bộ trùng
   bộ của tôi. Bấm 1 bộ để áp, khung không đóng. Nút bút chì = chế độ sửa: lưu cột đang hiện thành bộ mới / làm mặc định,
   mỗi dòng có nút đặt mặc định · xoá (bộ tự đặt tên, bộ của tôi). */
const sameKeys = (a, b) => a.length === b.length && a.every(k => b.includes(k))
export function PresetPop({ anchor, tab, on, mine, mineOn, username, customs, cur, onPreset, onMine, onCustom, onSaveMine, onSetDefault, onClearMine, onNewCustom, onDelCustom, onEditCols, quick, onQuick, onClose }) {
  const [editing, setEditing] = useState(false)
  const dem = tab.keys().filter(k => !!on[k]).length
  // bỏ bộ "Hiện tất cả cột": đã có nút Hiện tất cả ở dải chip
  const presets = csPresetList_(tab).filter(ps => ps[0] !== 'all')
  const customOn = c => tab.keys().every(k => !!on[k] === (c.keys.includes(k) || k === tab.luon))
  /* Nhiều bộ có thể trùng cột (vd. Của tôi = Mặc định): chỉ đánh dấu 1 bộ - bộ vừa bấm (cur) nếu còn khớp, không thì bộ khớp đầu tiên */
  const khop = [...(mine ? [['mine', mineOn]] : []), ...presets.map(ps => [ps[0], csPresetOn_(tab, ps, on)]), ...(customs || []).map(c => ['u:' + c.name, customOn(c)])]
  const onId = (khop.find(x => x[0] === cur && x[1]) || khop.find(x => x[1]) || [])[0]
  const act = (icon, title, fn, cls = '') => (
    <button type="button" className={`qs-tk-bgact${cls}`} title={title} onClick={e => { e.stopPropagation(); fn() }}><QsIcon name={icon} size={13} /></button>
  )
  const defTag = <span className="qs-tk-quicktag def" title="Bộ mặc định của tôi (tự áp khi đăng nhập)"><QsIcon name="check" size={11} /> Mặc định của tôi</span>
  const row = (key, cls, isOn, name, nKeys, click, keys, del, editCols) => {
    const isDef = !!mine && sameKeys(mine, keys)
    return (
      <div key={key} className={`qs-tk-bgti${cls}${isOn ? ' on' : ''}`} onClick={click}>
        <span className="nm">{name}{isDef && key !== 'mine' && defTag}
          {(quick || []).map((q, i) => (q === key ? <span key={i} className="qs-tk-quicktag" title={'Gán vào nút nhanh ' + (i + 1) + ' trên băng'}><QsIcon name="sliders" size={11} /> Nút nhanh {i + 1}</span> : null))}
        </span>
        {editing && (
          <span className="qs-tk-bgacts">
            {editCols && act('edit', 'Sửa các cột của bộ này (mở dải chip)', editCols)}
            {[0, 1].map(i => {
              const on = (quick || [])[i] === key
              return (
                <button type="button" key={'q' + i} className={`qs-tk-bgact qspl-qslot${on ? ' on' : ''}`} title={on ? 'Bỏ gán khỏi nút nhanh ' + (i + 1) : 'Gán vào nút nhanh ' + (i + 1) + ' trên băng'}
                  onClick={e => { e.stopPropagation(); onQuick(i, on ? null : key) }}>{i + 1}</button>
              )
            })}
            {key !== 'mine' && act('check', isDef ? 'Đang là mặc định của tôi' : 'Đặt làm mặc định của tôi', () => { if (!isDef) onSetDefault(keys) }, isDef ? ' on' : '')}
            {del && act('close', 'Xoá bộ cột này', del, ' del')}
          </span>
        )}
        <span className="cn">{nKeys} cột</span><span className={`rd${isOn ? ' on' : ''}`} />
      </div>
    )
  }
  return (
    <DockPanel title={editing ? 'Sửa bộ cột' : 'Chọn nhanh cột'} anchor={anchor} onClose={onClose} keep=".qspl-colbox, .qspl-colbtn" className={'qspl-coldock' + (editing ? ' editing' : '')}
      headBtns={<button type="button" className={`qspl-fdock-x qspl-dockedit${editing ? ' on' : ''}`} title={editing ? 'Xong sửa' : 'Sửa: lưu bộ mới, đặt mặc định, xoá bộ'} onClick={() => { if (!editing) onEditCols(null); setEditing(e => !e) }}><QsIcon name="edit" size={14} /></button>}
      foot={editing ? (
        <div className="qspl-mine-f">
          <button type="button" className="qsc-btn blue" onClick={onNewCustom}><QsIcon name="plus" size={13} /> Lưu {dem} cột đang hiện thành bộ mới…</button>
          <button type="button" className="qsc-btn" disabled={mineOn} title={mineOn ? 'Bộ cột đang hiện đã là bộ của bạn' : undefined} onClick={onSaveMine}><QsIcon name="check" size={13} /> Làm mặc định của tôi</button>
          <button type="button" className="qsc-btn" onClick={() => setEditing(false)}>Xong</button>
          <div className="qspl-mine-n">Bộ "Của tôi" lưu theo tài khoản (đăng nhập máy khác vẫn có); bộ tự đặt tên và nút nhanh lưu trên máy này, riêng cho từng hạng mục.</div>
        </div>
      ) : null}>
      <div className="qs-tk-bgtb">
        {mine && row('mine', ' tkmine', onId === 'mine', <><QsIcon name="check" size={13} /> Của tôi <i className="qs-tk-mineu">{username}</i></>, mine.length, onMine, mine, editing ? onClearMine : null)}
        {presets.map(ps => {
          const keys = csPresetKeys_(tab, ps)
          return row(ps[0], '', onId === ps[0], ps[1], keys.length, () => onPreset(ps), keys, null)
        })}
        {(customs || []).map(c => (
          row('u:' + c.name, ' tkuser', onId === 'u:' + c.name, c.name, c.keys.length, () => onCustom(c), c.keys, editing ? () => onDelCustom(c.name) : null, () => { onCustom(c); onEditCols(c.name) })
        ))}
      </div>
    </DockPanel>
  )
}

/* "Lưu đè…" của dải chip cột (như Bóc tách): ghi các cột đang bật đè lên bộ "Của tôi" hoặc 1 bộ tự đặt tên */
export function OverPop({ anchor, customs, onPick, onClose }) {
  const pick = name => () => { onClose(); onPick(name) }
  return (
    <FloatPop anchor={anchor} place="below-left" onClose={onClose} className="qspl-overpop">
      <div className="qspl-overpop-h">Lưu đè lên bộ</div>
      <div className="qs-tk-bgtb">
        <div className="qs-tk-bgti tkmine" onClick={pick(null)}><span className="nm"><QsIcon name="check" size={13} /> Của tôi</span><span className="cn">mặc định</span></div>
        {(customs || []).map(c => (
          <div key={c.name} className="qs-tk-bgti" onClick={pick(c.name)}><span className="nm">{c.name}</span><span className="cn">{c.keys.length} cột</span></div>
        ))}
        {!(customs || []).length && <div className="qs-tk-overnote">Chưa có bộ tự đặt — dùng "Tạo mới". Bộ dựng sẵn (Mặc định, Hiện tất cả cột) không ghi đè được.</div>}
      </div>
    </FloatPop>
  )
}

/* Sửa hàng loạt: tìm trường (gõ chữ, không dấu cũng được) + chọn trường (xếp theo chữ cái) + giá trị mới, Enter = Áp dụng */
const boDau_ = v => String(v || '').normalize('NFD').replace(/[\u0300-\u036f]/g, '').replace(/đ/g, 'd').replace(/Đ/g, 'D').toLowerCase().trim()
export function BulkEditPop({ anchor, fields, n, valsOf, onApply, onClose, toast }) {
  const xep = useMemo(() => fields.slice().sort((a, b) => String(a[1]).localeCompare(String(b[1]), 'vi')), [fields])
  const [q, setQ] = useState('')
  const loc = useMemo(() => { const k = boDau_(q); return k ? xep.filter(f => boDau_(f[1]).indexOf(k) >= 0) : xep }, [xep, q])
  const [fld, setFld] = useState(xep.length ? xep[0][0] : '')
  const [val, setVal] = useState('')
  // giá trị cũ: '*' = mọi giá trị (sửa cả nhóm đã chọn); khác = chỉ sửa SP đang có đúng giá trị này
  const [cu, setCu] = useState('*')
  const cuDs = useMemo(() => (valsOf && fld ? valsOf(fld) : []), [valsOf, fld])
  useEffect(() => { setCu('*') }, [fld])
  const inp = useRef(null)
  // đang gõ tìm mà trường đang chọn không còn trong kết quả -> chọn kết quả đầu
  useEffect(() => { if (loc.length && !loc.some(f => f[0] === fld)) setFld(loc[0][0]) }, [loc, fld])
  const qRef = useRef(null)
  useEffect(() => { const t = setTimeout(() => { if (qRef.current) qRef.current.focus() }, 0); return () => clearTimeout(t) }, [])
  function apply() {
    if (String(val).trim() === '') { toast('Chưa nhập giá trị mới'); if (inp.current) inp.current.focus(); return }
    const f = fields.filter(x => x[0] === fld)[0]
    onClose()
    const o = cu === '*' ? null : (cuDs.find(x => x.k === cu) || {}).v
    onApply(fld, val, f ? f[1] : fld, o == null ? null : o)
  }
  return (
    <FloatPop anchor={anchor} place="above-center" onClose={onClose} className="qspl-bbpop">
      <div className="qspl-bbpop-h">Sửa hàng loạt <span>{n} dòng</span></div>
      <div className="qspl-bbpop-b">
        <label>Trường cần đổi <i>({loc.length}/{xep.length})</i></label>
        <input ref={qRef} className="qspl-bb-q" placeholder="Tìm trường… (vd: chiết khấu, màu)" value={q} onChange={e => setQ(e.target.value)}
          onKeyDown={e => { if (e.key === 'Enter' && loc.length) { e.preventDefault(); if (inp.current) inp.current.focus() } }} />
        <select value={fld} onChange={e => setFld(e.target.value)} size={Math.min(8, Math.max(3, loc.length))}>
          {loc.map(f => <option key={f[0]} value={f[0]}>{f[1]}</option>)}
        </select>
        {!loc.length && <div className="qspl-bb-none">Không có trường nào khớp "{q}"</div>}
        <label>Giá trị cũ <i>(chỉ sửa sản phẩm đang có giá trị này)</i></label>
        <select value={cu} onChange={e => setCu(e.target.value)}>
          <option value="*">— Mọi giá trị (sửa cả {n} dòng) —</option>
          {cuDs.map(x => <option key={x.k} value={x.k}>{(String(x.v).trim() || '(trống)') + ' — ' + x.n + ' SP'}</option>)}
        </select>
        <label>Giá trị mới</label>
        <input ref={inp} placeholder="Nhập giá trị…" value={val} onChange={e => setVal(e.target.value)} onKeyDown={e => { if (e.key === 'Enter') apply() }} />
      </div>
      <div className="qspl-bbpop-f">
        <button type="button" className="qsc-btn" onClick={onClose}>Huỷ</button>
        <button type="button" className="qsc-btn blue" onClick={apply}><QsIcon name="check" size={14} /> Áp dụng</button>
      </div>
    </FloatPop>
  )
}

/* "⋯" của thanh chọn nhiều: tải Excel các dòng chọn, bỏ duyệt, bỏ yêu thích, xoá (Admin) / gửi yêu cầu xoá (nhân viên) */
export function MorePop({ anchor, n, canDuyet, isAdmin, onXlsx, onUnduyet, onUnfav, onDelete, onClose }) {
  const run = fn => () => { onClose(); fn() }
  return (
    <FloatPop anchor={anchor} place="above-center" onClose={onClose} className="qspl-bbpop qspl-mn">
      {onXlsx && <button type="button" onClick={run(onXlsx)}><QsIcon name="download" size={15} /> Tải Excel {n} dòng</button>}
      {canDuyet && <button type="button" onClick={run(onUnduyet)}><QsIcon name="close" size={15} /> Bỏ duyệt</button>}
      <button type="button" onClick={run(onUnfav)}><QsIcon name="star" size={15} /> Bỏ yêu thích</button>
      <div className="qspl-mn-sep" />
      {onDelete && <button type="button" className="danger" onClick={run(onDelete)}><QsIcon name="trash" size={15} /> {isAdmin ? 'Xoá sản phẩm' : 'Gửi yêu cầu xoá'}</button>}
    </FloatPop>
  )
}

/* Nút sao chép trên dòng: SP mới / biến thể cùng mã / tạo nhanh nhiều biến thể */
export function CopyMenu({ anchor, p, onCopy, onVariant, onQuick, onClose }) {
  const mi = (ic, t, sub, fn) => (
    <div className="qspl-cmi" onClick={() => { onClose(); fn() }}><QsIcon name={ic} size={15} /><span><b>{t}</b><i>{sub}</i></span></div>
  )
  return (
    <FloatPop anchor={anchor} place="menu-right" onClose={onClose} className="qspl-ctx">
      {mi('copy', 'Sao chép thành sản phẩm mới', 'Chép toàn bộ thông tin, ảnh, tài liệu — đổi mã & tên', onCopy)}
      {onVariant && mi('plus', 'Tạo biến thể', 'Giữ mã ' + (p.ma || '') + ', đổi màu / kích thước / công suất…', onVariant)}
      {onQuick && mi('layers', 'Tạo nhanh biến thể', 'Nhiều mã / màu / bề mặt một lần, giá riêng', onQuick)}
    </FloatPop>
  )
}

/* Menu của 1 cột (nút phễu ở tiêu đề cột, như bảng Bóc tách): sắp xếp tăng / giảm, bỏ sắp xếp, ẩn cột */
export function ColMenu({ anchor, col, sort, canHide, onSort, onHide, onClose }) {
  const run = fn => () => { onClose(); fn() }
  const on = sort.k === col.k
  return (
    <FloatPop anchor={anchor} place="menu-right" onClose={onClose} className="qspl-bbpop qspl-mn">
      <button type="button" className={on && sort.dir === 'asc' ? 'on' : ''} onClick={run(() => onSort({ k: col.k, dir: 'asc' }))}><QsIcon name="up" size={15} /> Sắp xếp tăng dần</button>
      <button type="button" className={on && sort.dir === 'desc' ? 'on' : ''} onClick={run(() => onSort({ k: col.k, dir: 'desc' }))}><QsIcon name="down" size={15} /> Sắp xếp giảm dần</button>
      {on && <button type="button" onClick={run(() => onSort({ k: '', dir: 'asc' }))}><QsIcon name="close" size={15} /> Bỏ sắp xếp</button>}
      {canHide && <><div className="qspl-mn-sep" /><button type="button" onClick={run(onHide)}><QsIcon name="eye" size={15} /> Ẩn cột "{col.label}"</button></>}
    </FloatPop>
  )
}
