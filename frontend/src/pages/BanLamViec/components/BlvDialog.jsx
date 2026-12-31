/* Hộp thoại của trang Bàn làm việc (trang không có ModalHost của QS): giữ trong cây DOM để dùng biến màu của .blv-page,
   khoá Tab trong hộp, Esc / bấm nền để đóng, trả focus về nút đã mở. */
import { useEffect, useRef } from 'react'
import Icon from '../../../components/ui/Icon'

export default function BlvDialog({ title, subtitle, icon, tone, variant = '', onRequestClose, busy = false, wide = false, children, footer }) {
  const boxRef = useRef(null)
  const prevFocus = useRef(null)

  useEffect(() => {
    prevFocus.current = document.activeElement
    const el = boxRef.current
    if (!el) return undefined
    const list = () => Array.from(el.querySelectorAll('button:not([disabled]), [href], input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])'))
    const field = el.querySelector('.blv-dlg-body input:not([disabled]), .blv-dlg-body textarea:not([disabled]), .blv-dlg-body select:not([disabled])')
    const first = field || list()[0]
    if (first) first.focus()
    else { el.setAttribute('tabindex', '-1'); el.focus() }
    return () => {
      const p = prevFocus.current
      if (p && typeof p.focus === 'function') {
        try { p.focus() } catch (e) { /* phần tử cũ đã rời trang */ }
      }
    }
  }, [])

  useEffect(() => {
    const onKey = e => {
      if (e.key === 'Escape') {
        // Picker đang mở: để Escape đóng danh sách chọn người trước, không đóng cả hộp thoại.
        const picker = e.target && e.target.closest ? e.target.closest('.blv-people') : null
        if (picker && picker.querySelector('.blv-people-list')) return
        e.stopPropagation()
        if (!busy) onRequestClose()
        return
      }
      if (e.key !== 'Tab') return
      const el = boxRef.current
      if (!el) return
      const list = Array.from(el.querySelectorAll('button:not([disabled]), [href], input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])'))
      if (!list.length) { e.preventDefault(); return }
      const first = list[0], last = list[list.length - 1]
      if (e.shiftKey && document.activeElement === first) { e.preventDefault(); last.focus() }
      else if (!e.shiftKey && document.activeElement === last) { e.preventDefault(); first.focus() }
    }
    document.addEventListener('keydown', onKey, true)
    return () => document.removeEventListener('keydown', onKey, true)
  }, [busy, onRequestClose])

  return (
    <div className={`blv-dlg-ov${variant ? ` variant-${variant}` : ''}`} onMouseDown={e => { if (e.target === e.currentTarget && !busy) onRequestClose() }}>
      <div ref={boxRef} className={`blv-dlg${wide ? ' wide' : ''}${variant ? ` ${variant}` : ''}`} role="dialog" aria-modal="true" aria-labelledby="blv-dlg-title">
        <div className={`blv-dlg-head${icon ? ' rich' : ''}${tone ? ` tone-${tone}` : ''}`}>
          {icon ? <span className="blv-dlg-ico" aria-hidden="true"><Icon name={icon} size={16} stroke={1.9} /></span> : null}
          <div className="blv-dlg-title-wrap">
            <h2 id="blv-dlg-title">{title}</h2>
            {subtitle ? <div className="blv-dlg-sub">{subtitle}</div> : null}
          </div>
          <button type="button" className="blv-icon-btn" aria-label="Đóng hộp thoại" title="Đóng" disabled={busy} onClick={onRequestClose}>
            <Icon name="x" size={16} />
          </button>
        </div>
        <div className="blv-dlg-body">{children}</div>
        {footer ? <div className="blv-dlg-foot">{footer}</div> : null}
      </div>
    </div>
  )
}
