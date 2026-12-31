/* Component dùng chung cho các tab Marketing demo: icon SVG, avatar, nhãn trạng thái, thanh chọn kỳ, ô nhập tiền */
import { useEffect, useRef, useState } from 'react'
import DatePicker from '../../../components/ui/DatePicker'
import { AB, RP, ST, avatarColorVar, dm, fmt, getRange, workdays } from '../lib/mktEngine'

export function PlayIcon({ size = 12 }) {
  return (
    <svg width={size} height={size} viewBox="0 0 12 12" aria-hidden="true">
      <path d="M3 1.5v9l7.5-4.5z" fill="currentColor" />
    </svg>
  )
}

export function PauseIcon({ size = 12 }) {
  return (
    <svg width={size} height={size} viewBox="0 0 12 12" aria-hidden="true">
      <rect x="2.5" y="1.5" width="2.6" height="9" rx=".6" fill="currentColor" />
      <rect x="6.9" y="1.5" width="2.6" height="9" rx=".6" fill="currentColor" />
    </svg>
  )
}

export function BellIcon({ size = 18 }) {
  return (
    <svg width={size} height={size} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" aria-hidden="true">
      <path d="M6 8a6 6 0 1 1 12 0c0 7 3 8 3 8H3s3-1 3-8" />
      <path d="M10 20a2 2 0 0 0 4 0" />
    </svg>
  )
}

export function VideoPlayIcon({ size = 28 }) {
  return (
    <svg width={size} height={size} viewBox="0 0 24 24" fill="currentColor" aria-hidden="true">
      <path d="M8 5v14l11-7z" />
    </svg>
  )
}

export function EyeIcon({ size = 14 }) {
  return (
    <svg width={size} height={size} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" aria-hidden="true">
      <path d="M2 12s4-7 10-7 10 7 10 7-4 7-10 7S2 12 2 12z" />
      <circle cx="12" cy="12" r="3" />
    </svg>
  )
}

export function EyeOffIcon({ size = 14 }) {
  return (
    <svg width={size} height={size} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" aria-hidden="true">
      <path d="M3 3l18 18M10.6 10.6a2 2 0 0 0 2.8 2.8M9.9 5.1A9.8 9.8 0 0 1 12 5c6 0 10 7 10 7a17 17 0 0 1-3.2 3.9M6.6 6.6C3.9 8.3 2 12 2 12s4 7 10 7a9.6 9.6 0 0 0 5.4-1.6" />
    </svg>
  )
}

export function Avatar({ id, staff }) {
  const s = (staff || []).find(x => x.id === id) || { name: '?', c: '' }
  const label = s.ab || AB[id] || String(s.name || '?').split(' ').pop().slice(0, 2)
  return (
    <span className="mk-av" style={{ background: avatarColorVar(s.c) }} title={s.name}>
      {label}
    </span>
  )
}

export function AvatarStack({ ids, staff }) {
  return (
    <span className="mk-avs">
      {(ids || []).map(id => <Avatar key={id} id={id} staff={staff} />)}
    </span>
  )
}

export function StatusPill({ task }) {
  const text = task.type === 'quay' && task.st === 'approved'
    ? 'Đã quay xong'
    : task.type === 'quay' && task.st === 'cancel'
      ? 'Đã hủy'
      : (ST[task.st] || task.st)
  return <span className={`mk-pill mk-s-${task.st}`}>{text}</span>
}

/* range: kỳ đã tính sẵn; không truyền thì theo getRange */
export function RangeBar({ ui, onChangeRange, range }) {
  const R = range || getRange(ui)
  return (
    <div className="mk-row">
      <div className="mk-seg">
        {RP.map(([k, lbl]) => (
          <button
            key={k}
            type="button"
            className={ui.rp === k ? 'on' : undefined}
            onClick={() => onChangeRange({ rp: k, ...(k === 'custom' && !ui.from ? { from: R.from, to: R.to } : {}) })}
          >
            {lbl}
          </button>
        ))}
      </div>
      {ui.rp === 'custom' && (
        <>
          <div className="mk-dp-wrap">
            <DatePicker
              value={R.from}
              ariaLabel="Từ ngày"
              onChange={val => { if (val) onChangeRange({ from: val }) }}
            />
          </div>
          <div className="mk-dp-wrap">
            <DatePicker
              value={R.to}
              ariaLabel="Đến ngày"
              onChange={val => { if (val) onChangeRange({ to: val }) }}
            />
          </div>
        </>
      )}
      <span className="mk-small mk-muted">
        {dm(R.from)} – {dm(R.to)} · {workdays(R)} ngày làm việc
      </span>
    </div>
  )
}

/* Ô nhập tiền định dạng vi-VN, giữ vị trí con trỏ tính từ cuối chuỗi */
export function MoneyInput({ value, onChangeValue, onCommit, className = 'mk-money', placeholder, ...rest }) {
  const [text, setText] = useState(() => (value ? fmt(value) : ''))
  const ref = useRef(null)
  const caretFromEnd = useRef(null)

  useEffect(() => {
    setText(value ? fmt(value) : (value === 0 && rest.showZero ? '0' : ''))
  }, [value, rest.showZero])

  useEffect(() => {
    if (caretFromEnd.current != null && ref.current && document.activeElement === ref.current) {
      const pos = Math.max(0, ref.current.value.length - caretFromEnd.current)
      try { ref.current.setSelectionRange(pos, pos) } catch { /* bỏ qua */ }
      caretFromEnd.current = null
    }
  }, [text])

  const { showZero: _sz, ...inputProps } = rest
  return (
    <input
      {...inputProps}
      ref={ref}
      type="text"
      inputMode="numeric"
      className={className}
      placeholder={placeholder}
      value={text}
      onChange={e => {
        const raw = e.target.value
        caretFromEnd.current = raw.length - (e.target.selectionEnd ?? raw.length)
        const digits = String(raw).replace(/[^\d]/g, '')
        const n = digits ? Number(digits) : 0
        setText(digits ? n.toLocaleString('vi-VN') : '')
        if (onChangeValue) onChangeValue(n)
      }}
      onBlur={() => {
        if (onCommit) {
          const digits = String(text).replace(/[^\d]/g, '')
          onCommit(digits ? Number(digits) : 0)
        }
      }}
      onKeyDown={e => {
        if (e.key === 'Enter' && onCommit) {
          const digits = String(text).replace(/[^\d]/g, '')
          onCommit(digits ? Number(digits) : 0)
          e.currentTarget.blur()
        }
      }}
    />
  )
}
