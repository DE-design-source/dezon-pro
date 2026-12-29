import { useEffect, useRef } from 'react'
import { getDialogs, qsConfirm } from '../common/dialogs'

/* Đóng hộp thoại của tab bằng nút, bấm ra ngoài hoặc Esc. Đang gửi (busy) thì không đóng; dirty() trả true thì hỏi lại trước.
   Esc bỏ qua khi đang có hộp xác nhận / hộp nhập ở trên hoặc lịch chọn ngày đang mở (Esc đó đóng chúng trước). */
export function useDlgClose({ busy, dirty, title, note, onClose }) {
  const asking = useRef(false)
  const close = async () => {
    if (busy || asking.current) return
    if (dirty()) {
      asking.current = true
      const ok = await qsConfirm({ title, note, ok: 'Bỏ', huy: 'Tiếp tục nhập', nguyHiem: true })
      asking.current = false
      if (!ok) return
    }
    onClose()
  }
  const ref = useRef(close)
  ref.current = close
  useEffect(() => {
    const esc = e => {
      if (e.key !== 'Escape') return
      const d = getDialogs()
      if (d.confirm || d.asks.length || document.querySelector('.dp-pop')) return
      ref.current()
    }
    document.addEventListener('keydown', esc)
    return () => document.removeEventListener('keydown', esc)
  }, [])
  return close
}
