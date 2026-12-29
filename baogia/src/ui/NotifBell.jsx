import { useEffect, useRef, useState } from 'react'
import { notifRead, quoteNotifs } from '../api/notifications'
import { isAbort } from '../api/http'
import { qsAlert } from './dialogs'

/* Chuông thông báo: chỉ hiện và chỉ đếm thông báo yêu cầu báo giá. Hỏi lại mỗi 30 giây và mỗi lần mở.
   Bấm thông báo -> đánh dấu đã đọc rồi gọi onOpen(n) (n = {id, kind, title, body, refId, read, at}) */
const POLL_MS = 30000

const fmtAt = v => {
  const d = new Date(v)
  if (isNaN(d)) return ''
  const p = n => String(n).padStart(2, '0')
  return `${p(d.getHours())}:${p(d.getMinutes())} ${p(d.getDate())}/${p(d.getMonth() + 1)}/${d.getFullYear()}`
}

export default function NotifBell({ onOpen }) {
  const [items, setItems] = useState(null)   // null = chưa tải được lần nào
  const [err, setErr] = useState('')
  const [open, setOpen] = useState(false)
  const [seq, setSeq] = useState(0)
  const box = useRef(null)

  useEffect(() => {
    const ac = new AbortController()
    const load = () => quoteNotifs(ac.signal).then(
      ns => { if (!ac.signal.aborted) { setItems(ns); setErr('') } },
      e => { if (!ac.signal.aborted && !isAbort(e)) setErr(e.message) })
    load()
    const t = setInterval(load, POLL_MS)
    return () => { ac.abort(); clearInterval(t) }
  }, [open, seq])

  useEffect(() => {
    if (!open) return undefined
    const out = e => { if (box.current && !box.current.contains(e.target)) setOpen(false) }
    document.addEventListener('mousedown', out)
    return () => document.removeEventListener('mousedown', out)
  }, [open])

  const unread = (items || []).filter(n => !n.read)
  const reload = () => setSeq(s => s + 1)

  function click(n) {
    setOpen(false)
    if (!n.read) notifRead(n.id).then(reload, () => {})
    onOpen(n)
  }
  /* Không dùng read-all của máy chủ: nó đánh dấu cả thông báo khác của Dezon Pro mà chuông này không hiện */
  function markAll() {
    Promise.all(unread.map(n => notifRead(n.id))).then(reload, e => { reload(); qsAlert({ title: 'Chưa đánh dấu được', note: e.message }) })
  }

  return (
    <div className="nb" ref={box}>
      <button type="button" className="nb-btn" title="Thông báo" aria-label="Thông báo" aria-expanded={open} onClick={() => setOpen(o => !o)}>
        <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><path d="M6 8a6 6 0 0 1 12 0c0 7 3 9 3 9H3s3-2 3-9" /><path d="M10.3 21a1.94 1.94 0 0 0 3.4 0" /></svg>
        {unread.length > 0 && <span className="nb-badge">{unread.length > 99 ? '99+' : unread.length}</span>}
      </button>
      {open && (
        <div className="nb-dd">
          <div className="nb-hd"><b>Thông báo</b><button type="button" disabled={!unread.length} onClick={markAll}>Đánh dấu đã đọc</button></div>
          <div className="nb-list">
            {err ? <div className="nb-empty">Lỗi: {err}</div>
              : !items ? <div className="nb-empty">Đang tải…</div>
                : !items.length ? <div className="nb-empty">Chưa có thông báo</div>
                  : items.map(n => (
                    <button type="button" key={n.id} className={'nb-item' + (n.read ? '' : ' unread')} onClick={() => click(n)}>
                      <b>{n.title || ''}</b>
                      {n.body ? <span>{n.body}</span> : null}
                      <i>{fmtAt(n.at)}</i>
                    </button>
                  ))}
          </div>
        </div>
      )}
    </div>
  )
}
