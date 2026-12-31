/* Ô chọn ngày dùng chung, lịch kiểu iOS thay cho lịch của trình duyệt (không đổi được font / màu).
   <DatePicker value="2026-11-04" onChange={iso => ...} min max clearable ariaLabel /> — giá trị dạng YYYY-MM-DD như input type=date.
   Lịch vẽ trong cây DOM của ô (position:fixed) nên ăn font / màu của trang chứa nó.
   Bấm tiêu đề: bảng ngày -> bảng tháng -> bảng 12 năm (chọn năm bất kỳ, ‹ › lùi / tiến 12 năm).
   month: chọn tháng thay vì ngày, giá trị (cả min, max) dạng YYYY-MM như input type=month; mở ra là bảng tháng.
   variant="card": lịch dạng thẻ (số ngày lớn + tháng, biểu tượng lịch, thanh tiến độ trong tháng, ngày chọn ô vuông đỏ). */
import { useEffect, useLayoutEffect, useRef, useState } from 'react'
import Icon from './Icon'
import './DatePicker.css'

const THU = ['T2', 'T3', 'T4', 'T5', 'T6', 'T7', 'CN']
const pad = n => String(n).padStart(2, '0')
const toIso = (y, m, d) => y + '-' + pad(m + 1) + '-' + pad(d)
const parse = s => { const m = /^(\d{4})-(\d{2})-(\d{2})$/.exec(s || ''); return m ? { y: +m[1], m: +m[2] - 1, d: +m[3] } : null }
const today = () => { const n = new Date(); return toIso(n.getFullYear(), n.getMonth(), n.getDate()) }
const POP_W = 312, POP_H = 380

export default function DatePicker({ value, onChange, min, max, clearable, ariaLabel, className, placeholder = 'dd/mm/yyyy', variant, month }) {
  const [open, setOpen] = useState(false)
  const [view, setView] = useState(null)    // {y, m}: tháng đang xem
  const [mode, setMode] = useState('day')   // 'day' | 'month' (bảng tháng) | 'year' (bảng 12 năm)
  const [pos, setPos] = useState(null)
  const btnRef = useRef(null)
  const popRef = useRef(null)
  const v = parse(month && value ? value + '-01' : value)
  const now = month ? today().slice(0, 7) : today()

  function place() {
    const el = btnRef.current
    const b = el && el.getBoundingClientRect()
    if (!b) return
    /* Ô nằm trong vùng bị zoom (Kích thước chuẩn trên <html>, vùng QS...): toạ độ đo được là px màn hình,
       còn left / top của lịch tính theo px của vùng -> đổi bằng tỉ lệ z = bề rộng thấy / bề rộng CSS */
    const z = (el.offsetWidth && b.width / el.offsetWidth) || 1
    const W = POP_W * z, H = POP_H * z
    const left = Math.max(8, Math.min(b.left, window.innerWidth - W - 8))
    const top = b.bottom + 6 + H > window.innerHeight && b.top - 6 - H > 0 ? b.top - 6 - H : b.bottom + 6
    setPos({ left: left / z, top: top / z })
  }
  function show() {
    const base = v || parse(today())
    setView({ y: base.y, m: base.m }); setMode(month ? 'month' : 'day'); setOpen(true)
  }
  useLayoutEffect(() => { if (open) place() }, [open])
  useEffect(() => {
    if (!open) return
    const down = e => { if (!popRef.current.contains(e.target) && !btnRef.current.contains(e.target)) setOpen(false) }
    const key = e => { if (e.key === 'Escape') { setOpen(false); btnRef.current.focus() } }
    document.addEventListener('mousedown', down)
    document.addEventListener('keydown', key)
    window.addEventListener('resize', place)
    window.addEventListener('scroll', place, true)
    return () => {
      document.removeEventListener('mousedown', down)
      document.removeEventListener('keydown', key)
      window.removeEventListener('resize', place)
      window.removeEventListener('scroll', place, true)
    }
  }, [open])

  const off = iso => (min && iso < min) || (max && iso > max)
  function pick(iso) { if (off(iso)) return; onChange(iso); setOpen(false) }
  const shift = n => setView(w => { const d = new Date(w.y, w.m + n, 1); return { y: d.getFullYear(), m: d.getMonth() } })
  /* bấm tiêu đề: ngày -> bảng tháng -> bảng năm -> bảng tháng; mũi tên: tháng / năm / 12 năm */
  const nextMode = m => (m === 'day' ? 'month' : m === 'month' ? 'year' : 'month')
  const step = { day: 1, month: 12, year: 144 }
  const stepTitle = { day: ['Tháng trước', 'Tháng sau'], month: ['Năm trước', 'Năm sau'], year: ['12 năm trước', '12 năm sau'] }
  const y0 = view ? view.y - 4 : 0   // bảng năm: 4 năm trước -> 7 năm sau năm đang xem

  let body = null
  if (open && view) {
    if (mode === 'day') {
      const lead = (new Date(view.y, view.m, 1).getDay() + 6) % 7   // ô trống trước ngày 1 (tuần bắt đầu thứ Hai)
      const n = new Date(view.y, view.m + 1, 0).getDate()
      const t = today()
      const cells = []
      for (let i = 0; i < lead; i++) cells.push(<span key={'e' + i} />)
      for (let d = 1; d <= n; d++) {
        const iso = toIso(view.y, view.m, d)
        const cls = ['dp-day', iso === value ? 'on' : '', iso === t ? 'today' : '', off(iso) ? 'off' : ''].filter(Boolean).join(' ')
        cells.push(<button type="button" key={iso} className={cls} disabled={off(iso)} onClick={() => pick(iso)}>{d}</button>)
      }
      body = (
        <>
          <div className="dp-week">{THU.map(x => <span key={x}>{x}</span>)}</div>
          <div className="dp-grid">{cells}</div>
        </>
      )
    } else if (mode === 'year') {
      const ty = new Date().getFullYear()
      body = (
        <div className="dp-months">
          {Array.from({ length: 12 }, (_, i) => y0 + i).map(y => (
            <button type="button" key={y} className={(y === view.y ? 'on' : '') + (y === ty ? ' dp-cur' : '')} onClick={() => { setView({ ...view, y }); setMode('month') }}>{y}</button>
          ))}
        </div>
      )
    } else {
      body = (
        <div className="dp-months">
          {Array.from({ length: 12 }, (_, i) => {
            if (!month) return <button type="button" key={i} className={i === view.m ? 'on' : ''} onClick={() => { setView({ ...view, m: i }); setMode('day') }}>Th {i + 1}</button>
            const ym = view.y + '-' + pad(i + 1)
            return <button type="button" key={i} className={(ym === value ? 'on' : '') + (ym === now ? ' dp-cur' : '')} disabled={off(ym)} aria-pressed={ym === value} onClick={() => pick(ym)}>Th {i + 1}</button>
          })}
        </div>
      )
    }
  }

  return (
    <span className={'dp' + (className ? ' ' + className : '')}>
      <button type="button" ref={btnRef} className={'dp-trigger' + (open ? ' open' : '')} aria-label={ariaLabel} aria-haspopup="dialog" aria-expanded={open}
        onClick={() => (open ? setOpen(false) : show())}>
        <span className={v ? '' : 'dp-ph'}>{v ? (month ? 'Tháng ' : pad(v.d) + '/') + pad(v.m + 1) + '/' + v.y : placeholder}</span>
        <Icon name="calendar" size={15} />
      </button>
      {open && view && (
        <div ref={popRef} className={'dp-pop' + (variant === 'card' ? ' dp-card' : '')} role="dialog" aria-label={ariaLabel || 'Chọn ngày'} style={pos ? { left: pos.left, top: pos.top } : { visibility: 'hidden' }}>
          {variant === 'card' ? (() => {
            const t = parse(today())
            const inView = x => x && x.y === view.y && x.m === view.m
            const day = inView(v) ? v.d : inView(t) ? t.d : null
            const n = new Date(view.y, view.m + 1, 0).getDate()
            return (
              <>
                <div className="dp-card-head">
                  <div className="dp-card-date">
                    <b>{day || '–'}</b>
                    <span>
                      <button type="button" className="dp-card-month" onClick={() => setMode(nextMode)} title="Chọn tháng / năm">
                        {mode === 'day' ? 'Tháng ' + (view.m + 1) + ', ' + view.y : mode === 'month' ? 'Năm ' + view.y : y0 + ' - ' + (y0 + 11)}
                      </button>
                      <button type="button" className="dp-card-nav" title={stepTitle[mode][0]} onClick={() => shift(-step[mode])}><Icon name="chevron" size={14} stroke={2.5} /></button>
                      <button type="button" className="dp-card-nav nx" title={stepTitle[mode][1]} onClick={() => shift(step[mode])}><Icon name="chevron" size={14} stroke={2.5} /></button>
                    </span>
                  </div>
                  <button type="button" className={'dp-card-ic' + (mode !== 'day' ? ' on' : '')} onClick={() => setMode(m => (m === 'day' ? 'month' : 'day'))} title="Chọn tháng / năm">
                    <i /><em>{Array.from({ length: 12 }, (_, k) => <s key={k} />)}</em>
                  </button>
                </div>
                <div className="dp-card-bar" aria-hidden="true"><i style={{ width: (day ? Math.round((day / n) * 100) : 0) + '%' }} /></div>
              </>
            )
          })() : (
          <div className="dp-head">
            <button type="button" className={'dp-title' + (mode !== 'day' ? ' on' : '')} title={mode === 'month' ? 'Chọn năm' : 'Chọn tháng / năm'} onClick={() => setMode(nextMode)}>
              {mode === 'day' ? 'Tháng ' + (view.m + 1) + ' ' + view.y : mode === 'month' ? view.y : y0 + ' - ' + (y0 + 11)}<Icon name="chevron" size={15} stroke={2.5} />
            </button>
            <span className="dp-nav">
              <button type="button" title={stepTitle[mode][0]} onClick={() => shift(-step[mode])}><Icon name="chevron" size={18} stroke={2.5} /></button>
              <button type="button" title={stepTitle[mode][1]} onClick={() => shift(step[mode])}><Icon name="chevron" size={18} stroke={2.5} /></button>
            </span>
          </div>
          )}
          {body}
          <div className="dp-foot">
            <button type="button" disabled={off(now)} onClick={() => pick(now)}>{month ? 'Tháng này' : 'Hôm nay'}</button>
            {clearable && value ? <button type="button" onClick={() => { onChange(''); setOpen(false) }}>Xoá</button> : null}
          </div>
        </div>
      )}
    </span>
  )
}
