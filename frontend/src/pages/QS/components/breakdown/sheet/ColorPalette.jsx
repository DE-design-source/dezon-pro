import { useEffect, useMemo, useRef, useState } from 'react'
import { MrootPortal } from '../../common/Mroot'
import QsIcon from '../../common/QsIcon'
import StatusView from '../../common/StatusView'
import { useMoreOnScroll } from '../../common/useMoreOnScroll'
import { qbNorm_ } from '../../../lib/format.js'
import { MAU_HO, mauTip, lineMau, swatchBg, coRgb } from '../../../lib/paintColor.js'
import { loadPaintColors, mauBrand } from './mauModel'
import '../../common/common.css'
import './ColorPalette.css'

const PAGE = 240
/* Kiểu xem bảng màu (nhớ theo trình duyệt, chỉ là tuỳ chọn hiển thị): mọi kiểu đều hiện đủ tên / mã, chữ dài thì xuống dòng.
   "Bảng màu" (mặc định): ô tô kín màu, tên + mã in trên ô, chia nhóm theo họ màu */
const VIEWS = [['bang', 'Bảng màu'], ['lon', 'Ô lớn'], ['vua', 'Ô vừa'], ['nho', 'Ô nhỏ'], ['ds', 'Danh sách']]
const VIEW_KEY = 'qs_mau_view2'
const viewDau = () => { try { const v = localStorage.getItem(VIEW_KEY); return VIEWS.some(x => x[0] === v) ? v : 'bang' } catch (e) { return 'bang' } }
/* Ô màu sáng thì chữ tối, ô tối thì chữ trắng (độ sáng cảm nhận theo RGB); màu thiếu RGB vẽ gạch chéo nên chữ tối */
const mauSang = c => !coRgb(c) || (c.r * 299 + c.g * 587 + c.b * 114) / 1000 > 150
/* Ô màu: màu chưa có mã (thiếu RGB / HEX trong bảng màu hãng) vẽ gạch chéo, vẫn chọn được */
const Sw = ({ c, sm }) => { const bg = swatchBg(c); return <span className={`qs-mau-sw${sm ? ' sm' : ''}${bg ? '' : ' none'}`} style={bg ? { background: bg } : undefined} /> }
const HO_TEN = {}
MAU_HO.forEach(h => { HO_TEN[h[0]] = h[1] })
/* Một mã màu có thể có nhiều bản (khác hiệu ứng / tên, vd YY0112 và PEACH POWDER · Thường): so đủ mã + hiệu ứng + tên */
const sameMau = (x, m) => x.code === m.ma && String(x.effect || '') === String(m.hieuUng || '') && String(x.name || '') === String(m.ten || '') && String(x.hex || '') === String(m.hex || '')

/* Ô "Mã màu" / "Màu" của dòng Bóc tách. Ô Màu tô đúng màu đã chọn, rê chuột hiện CMYK · RGB · HEX.
   sua = được đổi màu dòng này -> bấm ô mở bảng màu (onOpen); chưa có màu thì ô có nut hiện nút "Chọn màu". */
export function MauCell({ l, k, sua, nut, onOpen }) {
  const m = lineMau(l)
  const open = sua ? ev => onOpen(ev.currentTarget) : undefined
  if (!m) {
    if (!sua || !nut) return ''
    return <button type="button" className="qs-mau-pick" title="Chọn màu sơn cho dòng này" onClick={open}><QsIcon name="color" size={11} />Chọn màu</button>
  }
  const tip = mauTip(m) + (sua ? '\nBấm để đổi màu' : '')
  if (k === 'mau') {
    const Tag = sua ? 'button' : 'span'
    const bg = swatchBg(m)
    return <Tag type={sua ? 'button' : undefined} className={`qs-mau-cell${sua ? ' sua' : ''}${bg ? '' : ' none'}`} title={tip} aria-label={'Màu ' + (m.ma || '')} style={bg ? { background: bg } : undefined} onClick={open} />
  }
  if (!sua) return <span title={tip}>{m.ma || ''}</span>
  return <button type="button" className="qs-mau-code" title={tip} onClick={open}>{m.ma || ''}</button>
}

/* Bảng màu (kiểu trang Dulux): dải chip họ màu, ô tìm theo mã / tên, lưới ô màu (tên + mã).
   Props: line (dòng đang chọn màu), add (vừa thêm sản phẩm: nút phụ là "Bỏ qua"), onPick(color | null, hang), onClose().
   Bấm 1 ô = chọn, bấm đúp = chọn và đóng. "Bỏ màu" chỉ có khi dòng đã có màu. */
export default function ColorPalette({ line, add = false, onPick, onClose }) {
  const cur = lineMau(line)
  const [brand, setBrand] = useState(() => (cur && cur.hang) || mauBrand(line))
  const [st, setSt] = useState({ kind: 'loading' })
  const [ho, setHo] = useState('')
  const [q, setQ] = useState('')
  const [sel, setSel] = useState(null)
  const [lim, setLim] = useState(PAGE)
  const [view, setView] = useState(viewDau)
  const doiView = v => { setView(v); try { localStorage.setItem(VIEW_KEY, v) } catch (e) { /* bỏ qua */ } }
  const [n, setN] = useState(0)   // đổi = tải lại (nút Thử lại)
  const bodyRef = useRef(null)
  const moreRef = useRef(null)
  const jump = useRef(false)

  useEffect(() => {
    let alive = true
    setSt({ kind: 'loading' })
    loadPaintColors(brand).then(d => {
      if (!alive) return
      /* hãng ghi khác hoa / thường với bảng màu: chuyển sang đúng tên hãng có màu */
      const same = !d.colors.length && d.brands.find(b => b.toLowerCase() === String(brand).toLowerCase() && b !== brand)
      if (same) { setBrand(same); return }
      setSt({ kind: 'ok', d })
      if (cur && cur.ma) {
        const c = d.colors.find(x => sameMau(x, cur)) || d.colors.find(x => x.code === cur.ma)
        if (c) { setSel(c); setHo(c.ho); jump.current = true }
      }
    }).catch(e => { if (alive) setSt({ kind: 'error', msg: (e && e.message) || String(e) }) })
    return () => { alive = false }
  }, [brand, n])   // eslint-disable-line react-hooks/exhaustive-deps

  useEffect(() => {
    const k = e => { if (e.key === 'Escape') onClose() }
    document.addEventListener('keydown', k)
    return () => document.removeEventListener('keydown', k)
  }, [onClose])

  const all = st.kind === 'ok' ? st.d.colors : []
  /* mỗi họ: số màu + màu đại diện (màu ở giữa theo độ sáng) cho chấm trên chip */
  const hoInfo = useMemo(() => {
    const g = {}
    all.forEach(c => { (g[c.ho] = g[c.ho] || []).push(c) })
    const o = {}
    MAU_HO.forEach(([k]) => { const a = g[k] || []; o[k] = { n: a.length, mau: a.length ? a[Math.floor(a.length / 2)] : null } })
    return o
  }, [all])
  const qn = qbNorm_(q.trim())
  const shown = useMemo(() => all.filter(c => (!ho || c.ho === ho) && (!qn || c.q.indexOf(qn) >= 0)), [all, ho, qn])
  useEffect(() => { setLim(PAGE); if (bodyRef.current) bodyRef.current.scrollTop = 0 }, [ho, qn, brand])
  useMoreOnScroll(moreRef, () => setLim(v => v + PAGE), [lim, shown.length > lim, st.kind])
  /* Mở lại dòng đã có màu: hiện đủ tới ô đang chọn rồi cuộn tới ô đó */
  useEffect(() => {
    if (!jump.current || !sel) return
    const i = shown.indexOf(sel)
    if (i < 0) return
    if (i >= lim) { setLim(Math.ceil((i + 1) / PAGE) * PAGE); return }
    jump.current = false
    const el = bodyRef.current && bodyRef.current.querySelector('.qs-mau-tile.on, .qs-mau-bt.on')
    if (el) el.scrollIntoView({ block: 'center' })
  }, [shown, lim, sel])

  const tieuDe = ho ? 'Họ màu ' + HO_TEN[ho].toLowerCase() + ' (' + shown.length + ')' : 'Hiển thị tất cả màu sắc [' + shown.length + ']'
  const pick = c => { onPick(c, brand); onClose() }
  const brands = st.kind === 'ok' ? st.d.brands : []

  /* Ô kiểu "Bảng màu": tô kín màu, tên + mã in trên ô */
  const tileBang = (c, i) => {
    const bg = swatchBg(c)
    return (
      <button type="button" key={c.code + '|' + (c.effect || '') + '|' + i} className={`qs-mau-bt${mauSang(c) ? ' sang' : ''}${bg ? '' : ' none'}${sel === c ? ' on' : ''}`}
        style={bg ? { background: bg } : undefined} title={mauTip({ ...c, ma: c.code, ten: c.name })} onClick={() => setSel(c)} onDoubleClick={() => pick(c)}>
        <span className="qs-mau-btn">{c.name || c.code}</span>
        <span className="qs-mau-btc">{c.code}{c.effect ? ' · ' + c.effect : ''}</span>
      </button>
    )
  }
  let body
  if (st.kind === 'loading') body = <StatusView kind="loading" message={'Đang tải bảng màu ' + brand + '…'} />
  else if (st.kind === 'error') body = <StatusView kind="error" title="Không tải được bảng màu" message={st.msg} onRetry={() => setN(v => v + 1)} />
  else if (!all.length) body = <StatusView kind="empty" icon="color" title={'Hãng ' + brand + ' chưa có bảng màu'} message={brands.length ? 'Chọn hãng khác ở ô Hãng phía trên.' : 'Bảng màu chưa được nạp lên máy chủ.'} />
  else if (!shown.length) body = <StatusView kind="empty" icon="search" title="Không tìm thấy màu" message={'Không có màu khớp "' + q.trim() + '"' + (ho ? ' trong họ màu ' + HO_TEN[ho].toLowerCase() : '') + '.'} />
  else if (view === 'bang' && !ho && !qn) {
    /* Tổng quan (như trang bảng màu của hãng): mỗi họ màu 1 khối 3 cột, 12 màu rải đều từ sáng tới đậm; bấm "Xem cả họ" để lọc */
    const g = {}
    shown.forEach(c => { (g[c.ho] = g[c.ho] || []).push(c) })
    const khoi = MAU_HO.filter(([k]) => g[k]).map(([k]) => [k, g[k]]).concat(g[''] ? [['', g['']]] : [])
    body = (
      <div className="qs-mau-ov">
        {khoi.map(([k, ds]) => {
          const m = k ? Math.min(12, ds.length) : ds.length   // màu chưa có mã: không lọc riêng được nên hiện hết
          const mau = Array.from({ length: m }, (x, i) => ds[m > 1 ? Math.round(i * (ds.length - 1) / (m - 1)) : 0])
          return (
            <div key={k || 'none'} className="qs-mau-ovk">
              <div className="qs-mau-ovh">
                <b>{HO_TEN[k] || 'Chưa có mã màu'} <i>{ds.length}</i></b>
                {k && <button type="button" onClick={() => setHo(k)}>Xem cả họ</button>}
              </div>
              <div className="qs-mau-ovg">{mau.map((c, i) => tileBang(c, i))}</div>
            </div>
          )
        })}
      </div>
    )
  } else if (view === 'bang') {
    const o = []
    let hoTruoc = null
    shown.slice(0, lim).forEach((c, i) => {
      if (!ho && c.ho !== hoTruoc) { hoTruoc = c.ho; o.push(<div key={'h|' + c.ho + '|' + i} className="qs-mau-bh">{HO_TEN[c.ho] || 'Chưa có mã màu'}</div>) }
      o.push(tileBang(c, i))
    })
    body = (
      <>
        <div className="qs-mau-bang">{o}</div>
        {shown.length > lim && <div ref={moreRef} className="qs-mau-more">Đang hiện {lim} / {shown.length} màu, kéo xuống để xem thêm</div>}
      </>
    )
  } else {
    body = (
      <>
        <div className={`qs-mau-grid v-${view}`}>
          {shown.slice(0, lim).map((c, i) => (
            <button type="button" key={c.code + '|' + (c.effect || '') + '|' + i} className={`qs-mau-tile${sel === c ? ' on' : ''}`} title={mauTip({ ...c, ma: c.code, ten: c.name })}
              onClick={() => setSel(c)} onDoubleClick={() => pick(c)}>
              <Sw c={c} />
              <span className="qs-mau-tx">
                <span className="qs-mau-tn">{c.name || c.code}</span>
                <span className="qs-mau-tc">{c.code}{c.effect ? ' · ' + c.effect : ''}</span>
                {view === 'ds' && <span className="qs-mau-tm">{mauTip({ ...c, ma: '', ten: '' })}</span>}
              </span>
            </button>
          ))}
        </div>
        {shown.length > lim && <div ref={moreRef} className="qs-mau-more">Đang hiện {lim} / {shown.length} màu, kéo xuống để xem thêm</div>}
      </>
    )
  }

  return (
    <MrootPortal>
      <div className="qsc-ov" onClick={e => { if (e.target === e.currentTarget) onClose() }}>
        <div className="qsc-dlg qs-mau-dlg" role="dialog" aria-modal="true" aria-label="Chọn màu sơn">
          <div className="qs-mau-h">
            <div className="qs-mau-ht">
              <h3>Chọn màu sơn</h3>
              <span className="qs-mau-sub">{(line && line.ten) || ''}</span>
            </div>
            <label className="qs-mau-brand">
              <span>Hãng</span>
              <select value={brand} onChange={e => { setHo(''); setSel(null); setBrand(e.target.value) }}>
                {(brands.indexOf(brand) >= 0 ? brands : [brand].concat(brands)).map(b => <option key={b} value={b}>{b}</option>)}
              </select>
            </label>
            <button type="button" className="qsc-x" title="Đóng" onClick={onClose}>✕</button>
          </div>
          <div className="qs-mau-tools">
            <div className="qs-mau-row">
            <div className="qs-mau-q">
              <QsIcon name="search" size={14} />
              <input autoFocus value={q} placeholder="Tìm theo mã màu hoặc tên màu" onChange={e => setQ(e.target.value)} />
              {q && <button type="button" title="Xoá ô tìm" onClick={() => setQ('')}><QsIcon name="x" size={12} /></button>}
            </div>
            <div className="qs-bd-seg qs-mau-seg" role="group" aria-label="Kiểu xem bảng màu">
              {VIEWS.map(([k, t]) => <button type="button" key={k} className={view === k ? 'on' : ''} aria-pressed={view === k} onClick={() => doiView(k)}>{t}</button>)}
            </div>
            </div>
            <div className="qs-mau-hos">
              <button type="button" className={`qs-mau-ho${!ho ? ' on' : ''}`} onClick={() => setHo('')}>Tất cả <i>{all.length}</i></button>
              {MAU_HO.map(([k, t]) => (
                <button type="button" key={k} className={`qs-mau-ho${ho === k ? ' on' : ''}`} disabled={!hoInfo[k].n} onClick={() => setHo(ho === k ? '' : k)}>
                  {hoInfo[k].mau && swatchBg(hoInfo[k].mau) && <span className="qs-mau-dot" style={{ background: swatchBg(hoInfo[k].mau) }} />}{t} <i>{hoInfo[k].n}</i>
                </button>
              ))}
            </div>
          </div>
          {st.kind === 'ok' && all.length > 0 && <div className="qs-mau-title">{tieuDe}</div>}
          <div className="qs-mau-body" ref={bodyRef}>{body}</div>
          <div className="qs-mau-f">
            {sel ? (
              <div className="qs-mau-selv" title={mauTip({ ...sel, ma: sel.code, ten: sel.name })}>
                <Sw c={sel} sm />
                <span><b>{sel.code}</b>{sel.name ? ' · ' + sel.name : ''}{sel.effect ? ' · ' + sel.effect : ''}<em>{mauTip({ ...sel, ma: '', ten: '' })}</em></span>
              </div>
            ) : <div className="qs-mau-selv none">{add ? 'Chọn 1 màu cho dòng vừa thêm, hoặc bấm Bỏ qua để chọn sau.' : 'Chưa chọn màu.'}</div>}
            {cur && <button type="button" className="qsc-btn red" title="Bỏ màu đã chọn của dòng này" onClick={() => pick(null)}><QsIcon name="trash" size={13} />Bỏ màu</button>}
            <button type="button" className="qsc-btn" onClick={onClose}>{add ? 'Bỏ qua' : 'Huỷ'}</button>
            <button type="button" className="qsc-btn blue" disabled={!sel} onClick={() => sel && pick(sel)}><QsIcon name="check" size={13} />Chọn màu</button>
          </div>
        </div>
      </div>
    </MrootPortal>
  )
}

/* Hỏi chọn màu sau khi thêm dòng Sơn test: hộp giữa màn hình, nền mờ. Chọn màu = mở bảng màu; Để sau / Esc / bấm ra ngoài = để trống.
   Enter = Chọn màu (nút được focus sẵn). */
export function MauAskPop({ ten, onPick, onClose }) {
  const okRef = useRef(null)
  const closeRef = useRef(onClose)
  closeRef.current = onClose
  useEffect(() => {
    if (okRef.current) okRef.current.focus()
    const key = e => { if (e.key === 'Escape') closeRef.current() }
    document.addEventListener("keydown", key)
    return () => document.removeEventListener("keydown", key)
  }, [])
  return (
    <MrootPortal>
      <div className="qsc-ov qs-mau-ask-ov" onClick={e => { if (e.target === e.currentTarget) onClose() }}>
        <div className="qsc-dlg qs-mau-ask" role="alertdialog" aria-modal="true" aria-label="Chọn màu sơn cho dòng vừa thêm">
          <div className="qs-mau-ask-h"><span className="qs-mau-ask-ic"><QsIcon name="color" size={18} /></span><b>Chọn màu sơn cho dòng vừa thêm?</b></div>
          <div className="qs-mau-ask-b">{ten ? <div className="qs-mau-ask-ten">{ten}</div> : null}Có thể chọn sau ở ô "Chọn màu" của dòng.</div>
          <div className="qs-mau-ask-f">
            <button type="button" className="qsc-btn" onClick={onClose}>Để sau</button>
            <button type="button" ref={okRef} className="qsc-btn blue" onClick={onPick}>Chọn màu</button>
          </div>
        </div>
      </div>
    </MrootPortal>
  )
}
