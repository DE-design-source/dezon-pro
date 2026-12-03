import { useEffect, useLayoutEffect, useRef, useState } from 'react'
import { createPortal } from 'react-dom'
import { DEPTS, DEPT_LABEL, TIME_FILTER_OPTIONS } from '../../../data/kinhDoanhData'
import DatePicker from '../../../components/ui/DatePicker'

/* Bộ lọc phòng ban + mốc thời gian — xuất hiện ở cả tab Tổng quan và tab Pipeline,
   dùng chung một state (bản HTML đồng bộ 2 bộ điều khiển qua setDeptFilter / syncTimeFilterUI) */

const deptBtnStyle = active => ({
  border: 'none', cursor: 'pointer', padding: '7px 12px', fontSize: 12, fontWeight: 600,
  background: active ? 'var(--sales-tint)' : 'none', color: active ? 'var(--sales)' : 'var(--text-muted)', fontFamily: 'inherit',
})
const dateInputStyle = { border: '1px solid var(--border)', borderRadius: 8, padding: '6px 8px', fontSize: 12, background: 'var(--surface)', color: 'var(--text)', fontFamily: 'inherit' }

export function DeptFilter({ dept, onChange }) {
  return (
    <div style={{ display: 'flex', border: '1px solid var(--border)', borderRadius: 8, overflow: 'hidden' }}>
      {[['all', 'Tất cả'], ...DEPTS.map(d => [d, DEPT_LABEL[d]])].map(([key, label]) => (
        <button key={key} className={dept === key ? 'active' : undefined} style={deptBtnStyle(dept === key)} onClick={() => onChange(key)}>{label}</button>
      ))}
    </div>
  )
}

/* pill: kiểu nút + hộp chọn như các bộ lọc sao / nguồn / nhân sự của thanh Pipeline (MarkUp 2026-11-16 18:03) */
export function TimeFilter({ filter, onChange, pill, iconOnly }) {
  if (pill) return <TimePill filter={filter} onChange={onChange} iconOnly={iconOnly} />
  return (
    <>
      <select
        value={filter.time}
        onChange={e => onChange({ ...filter, time: e.target.value })}
        style={{ border: '1px solid var(--border)', borderRadius: 8, padding: '7px 10px', fontSize: 12, fontWeight: 600, background: 'var(--surface)', color: 'var(--text)', fontFamily: 'inherit', cursor: 'pointer' }}
      >
        {TIME_FILTER_OPTIONS.map(([value, label]) => <option key={value} value={value}>{label}</option>)}
      </select>
      <div style={{ display: filter.time === 'custom' ? 'flex' : 'none', alignItems: 'center', gap: 6 }}>
        <input type="date" value={filter.from} onChange={e => onChange({ ...filter, from: e.target.value })} style={dateInputStyle} />
        <span style={{ color: 'var(--text-muted)', fontSize: 12 }}>→</span>
        <input type="date" value={filter.to} onChange={e => onChange({ ...filter, to: e.target.value })} style={dateInputStyle} />
      </div>
    </>
  )
}

const fmtD = iso => (iso ? iso.split('-').reverse().join('/') : '…')
/* iconOnly: chỉ hiện icon, nhãn đưa vào tooltip (MarkUp 2026-11-19).
   Hộp chọn đưa ra .kd-page (MarkUp 2026-12-03): nằm trong thanh navy thì nút / chữ của ô ngày bị ép màu nhạt của thanh */
function TimePill({ filter, onChange, iconOnly }) {
  const [open, setOpen] = useState(false)
  const [pos, setPos] = useState(null)
  const box = useRef(null)
  const btn = useRef(null)
  const pop = useRef(null)
  function place() {
    const el = btn.current
    const b = el && el.getBoundingClientRect()
    if (!b) return
    const z = (el.offsetWidth && b.width / el.offsetWidth) || 1   // vùng bị zoom: px màn hình -> px CSS
    setPos({ left: b.left / z, top: (b.bottom + 6) / z })
  }
  useLayoutEffect(() => { if (open) place() }, [open])
  useEffect(() => {
    if (!open) return undefined
    const out = e => { if (box.current && !box.current.contains(e.target) && !(pop.current && pop.current.contains(e.target))) setOpen(false) }
    document.addEventListener('mousedown', out)
    window.addEventListener('resize', place)
    window.addEventListener('scroll', place, true)
    return () => {
      document.removeEventListener('mousedown', out)
      window.removeEventListener('resize', place)
      window.removeEventListener('scroll', place, true)
    }
  }, [open])
  const cur = TIME_FILTER_OPTIONS.find(o => o[0] === filter.time) || TIME_FILTER_OPTIONS[0]
  const label = filter.time === 'custom' ? fmtD(filter.from) + ' → ' + fmtD(filter.to) : cur[1]
  const pick = v => { onChange({ ...filter, time: v }); if (v !== 'custom') setOpen(false) }
  return (
    <div className="kd-pl-sdd" ref={box}>
      <button type="button" ref={btn} className={'kd-pl-sbtn' + (iconOnly ? ' ic' : '') + (filter.time !== 'all' ? ' on' : '')} onClick={() => setOpen(o => !o)} aria-expanded={open}
        title={'Thời gian: ' + label} aria-label={'Thời gian: ' + label}>
        <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.2" strokeLinecap="round" strokeLinejoin="round"><rect x="3" y="4" width="18" height="18" rx="2" /><path d="M16 2v4M8 2v4M3 10h18" /></svg>
        {!iconOnly && <span>{label}</span>}
        {!iconOnly && <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.4" strokeLinecap="round" strokeLinejoin="round"><polyline points="6 9 12 15 18 9" /></svg>}
      </button>
      {open && (() => {
        const host = box.current && box.current.closest('.kd-page')
        const el = (
        <div ref={pop} className="kd-pl-spop kd-pl-tpop" role="listbox" style={pos ? { left: pos.left, top: pos.top } : { visibility: 'hidden' }}>
          {TIME_FILTER_OPTIONS.map(([v, lb]) => (
            <label key={v} className={filter.time === v ? 'on' : ''}>
              <input type="radio" name="kd-time" checked={filter.time === v} onChange={() => pick(v)} />
              <span className="st nm">{lb.replace('...', '')}</span>
            </label>
          ))}
          {filter.time === 'custom' && (
            /* ô ngày chung của app, mỗi mốc 1 dòng (ô ngày trình duyệt bị ép hẹp, không thấy ngày đã chọn - MarkUp 2026-12-03) */
            <div className="kd-pl-trange">
              <div><span>Từ</span><DatePicker value={filter.from} max={filter.to || undefined} clearable onChange={v => onChange({ ...filter, from: v || '' })} ariaLabel="Từ ngày" /></div>
              <div><span>Đến</span><DatePicker value={filter.to} min={filter.from || undefined} clearable onChange={v => onChange({ ...filter, to: v || '' })} ariaLabel="Đến ngày" /></div>
            </div>
          )}
          <div className="ft">
            <button type="button" onClick={() => { onChange({ ...filter, time: 'all' }); setOpen(false) }} disabled={filter.time === 'all'}>Bỏ lọc</button>
            <button type="button" className="pri" onClick={() => setOpen(false)}>Xong</button>
          </div>
        </div>
        )
        return host ? createPortal(el, host) : el
      })()}
    </div>
  )
}
