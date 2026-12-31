import { useRef, useState } from 'react'
import './ColumnSplitHandle.css'

/* Kéo tay chia 2 cột của layout grid (trái | tay kéo | phải); tỉ lệ trái tính theo % bề rộng container.
   Dùng chung cho chi tiết Báo lỗi (bgr) và tab Yêu cầu trang IT (it-rq). Kéo chuột/cảm ứng hoặc mũi tên trái/phải, nhấp đúp trả mặc định. */
export const SPLIT_HANDLE_W = 8
export function useColumnSplit(initial = 56.5, minLeft = 280, minRight = 280) {
  const ref = useRef(null)
  const [ratio, setRatio] = useState(initial)
  const onPointerDown = e => {
    if (e.button !== 0 || !ref.current) return
    const box = ref.current.getBoundingClientRect()
    if (box.width <= 0) return
    e.preventDefault()
    const el = e.currentTarget
    const pid = e.pointerId
    try { el.setPointerCapture(pid) } catch { /* bỏ qua */ }
    document.body.classList.add('split-dragging')
    const min = Math.min(60, (minLeft / box.width) * 100)
    const max = Math.max(40, (1 - (minRight + SPLIT_HANDLE_W) / box.width) * 100)
    const move = ev => {
      const raw = ((ev.clientX - box.left - SPLIT_HANDLE_W / 2) / box.width) * 100
      setRatio(Math.min(max, Math.max(min, raw)))
    }
    const up = () => {
      try { el.releasePointerCapture(pid) } catch { /* bỏ qua */ }
      document.body.classList.remove('split-dragging')
      window.removeEventListener('pointermove', move)
      window.removeEventListener('pointerup', up)
      window.removeEventListener('pointercancel', up)
    }
    window.addEventListener('pointermove', move)
    window.addEventListener('pointerup', up)
    window.addEventListener('pointercancel', up)
  }
  const onKeyDown = e => {
    const step = e.key === 'ArrowLeft' ? -2 : e.key === 'ArrowRight' ? 2 : 0
    if (!step) return
    e.preventDefault()
    setRatio(r => Math.min(85, Math.max(15, r + step)))
  }
  const onDoubleClick = () => setRatio(initial)
  return {
    ref,
    style: { '--split-cols': `${ratio}% ${SPLIT_HANDLE_W}px minmax(0, 1fr)` },
    handleProps: {
      role: 'separator',
      'aria-orientation': 'vertical',
      'aria-label': 'Kéo để đổi cỡ hai cột',
      title: 'Kéo để đổi cỡ hai cột (nhấp đúp khôi phục)',
      tabIndex: 0,
      onPointerDown,
      onKeyDown,
      onDoubleClick,
    },
  }
}

export function SplitHandle({ split, className = '' }) {
  return <div className={('col-split-h ' + className).trim()} {...split.handleProps} />
}
