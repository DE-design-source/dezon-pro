import { useEffect, useRef, useState } from 'react'
import { createPortal } from 'react-dom'
import { listComments, addComment, fileToDataUrl } from '../api'
import { mediaUrl } from '../../QS/api/files'
import { ageText, initials, avColor } from './ticketView'
import { DescText, TicketImg, TicketImageViewer } from './TicketPane'

const MAX = 4000
const MAX_IMG = 8
const MAX_BYTES = 8 << 20
const errMsg = e => (e && e.message) || 'Lỗi không xác định'
const fullTime = iso => { const d = new Date(iso); return isNaN(d) ? '' : d.toLocaleString('vi-VN', { hour: '2-digit', minute: '2-digit', day: '2-digit', month: '2-digit', year: 'numeric' }) }

/* Bình luận trong khung chi tiết yêu cầu IT: người gửi, người được giao, phòng IT trao đổi; Ctrl/⌘ + Enter để gửi.
   Đính kèm tối đa 8 ảnh (nút ảnh, hoặc dán Ctrl + V vào ô viết); bấm ảnh để xem lớn.
   Tải khi mở yêu cầu và mỗi lần nhận thông báo (rev đổi); gửi lỗi giữ nguyên chữ đang gõ. */
export default function TicketComments({ ticketId, rev, footerEl = null }) {
  const [list, setList] = useState(null) // null = đang tải
  const [err, setErr] = useState('')
  const [text, setText] = useState('')
  const [busy, setBusy] = useState(false)
  const [sendErr, setSendErr] = useState('')
  const [reload, setReload] = useState(0)
  const scrollRef = useRef(null)
  const fileRef = useRef(null)
  const [files, setFiles] = useState([]) // [{file, url}] ảnh chờ gửi
  const [view, setView] = useState(null) // {images, i}

  const addFiles = list => {
    const imgs = [...list].filter(f => /^image\//.test(f.type))
    if (!imgs.length) return
    const big = imgs.filter(f => f.size > MAX_BYTES)
    const ok = imgs.filter(f => f.size <= MAX_BYTES)
    setSendErr(big.length ? `Ảnh ${big.map(f => f.name).join(', ')} lớn quá 8 MB, đã bỏ qua` : '')
    setFiles(cur => {
      const room = Math.max(0, MAX_IMG - cur.length)
      if (ok.length > room) setSendErr(`Tối đa ${MAX_IMG} ảnh mỗi bình luận`)
      return [...cur, ...ok.slice(0, room).map(file => ({ file, url: URL.createObjectURL(file) }))]
    })
  }
  const dropFile = i => setFiles(cur => { URL.revokeObjectURL(cur[i].url); return cur.filter((_, k) => k !== i) })
  useEffect(() => () => files.forEach(f => URL.revokeObjectURL(f.url)), []) // eslint-disable-line react-hooks/exhaustive-deps

  const scrollEnd = (smooth, deep = false) => requestAnimationFrame(() => requestAnimationFrame(() => {
    let el = scrollRef.current
    if (!el) return
    if (deep && el.scrollHeight <= el.clientHeight + 1) {
      let p = el.parentElement
      while (p && p !== document.body) {
        const st = getComputedStyle(p)
        if (/(auto|scroll)/.test(st.overflowY) && p.scrollHeight > p.clientHeight + 1) { el = p; break }
        p = p.parentElement
      }
    }
    const reduce = typeof window !== 'undefined' && window.matchMedia?.('(prefers-reduced-motion: reduce)').matches
    el.scrollTo({ top: el.scrollHeight, behavior: smooth && !reduce ? 'smooth' : 'auto' })
  }))

  useEffect(() => {
    const ac = new AbortController()
    setErr('')
    listComments(ticketId, ac.signal).then(l => { setList(l); scrollEnd(false) }).catch(e => { if (!ac.signal.aborted) setErr(errMsg(e)) })
    return () => ac.abort()
  }, [ticketId, rev, reload]) // eslint-disable-line react-hooks/exhaustive-deps

  async function send() {
    const body = text.trim()
    if ((!body && !files.length) || busy) return
    setBusy(true)
    setSendErr('')
    try {
      const images = await Promise.all(files.map(async f => ({ name: f.file.name || 'anh.png', data: await fileToDataUrl(f.file) })))
      const c = await addComment(ticketId, body, images)
      setList(l => [...(l || []), c])
      setText('')
      files.forEach(f => URL.revokeObjectURL(f.url))
      setFiles([])
      scrollEnd(true, true)
    } catch (e) {
      setSendErr('Không gửi được bình luận: ' + errMsg(e))
    } finally {
      setBusy(false)
    }
  }

  const attachBtn = (
    <button type="button" className="it-btn it-cm-att" disabled={files.length >= MAX_IMG} title="Đính kèm ảnh (hoặc dán Ctrl + V vào ô viết)" aria-label="Đính kèm ảnh vào bình luận" onClick={() => fileRef.current?.click()}>
      <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><rect x="3" y="3" width="18" height="18" rx="2" /><circle cx="9" cy="9" r="2" /><path d="m21 15-5-5L5 21" /></svg>Ảnh
    </button>
  )
  const textarea = (
    <textarea value={text} maxLength={MAX} rows={footerEl ? 1 : 2} placeholder={footerEl ? 'Viết bình luận, Ctrl+V để dán ảnh (Ctrl+Enter để gửi)' : 'Viết bình luận, dán ảnh bằng Ctrl + V… (Ctrl + Enter để gửi)'} aria-label="Viết bình luận"
      onChange={e => setText(e.target.value)}
      onKeyDown={e => { if (e.key === 'Enter' && (e.ctrlKey || e.metaKey)) { e.preventDefault(); send() } }}
      onPaste={e => { if (e.clipboardData?.files?.length) { e.preventDefault(); addFiles(e.clipboardData.files) } }} />
  )
  const pend = files.length > 0 && (
    <div className="it-cm-pend">
      {files.map((f, i) => (
        <span key={f.url}>
          <img src={f.url} alt={f.file.name} />
          <button type="button" title={`Bỏ ảnh ${f.file.name}`} aria-label={`Bỏ ảnh ${f.file.name}`} onClick={() => dropFile(i)}>✕</button>
        </span>
      ))}
    </div>
  )
  const composer = footerEl ? (
    <div className="it-cm-new it-cm-new-pinned">
      {pend}
      {sendErr && <div className="it-cm-err">{sendErr}</div>}
      <div className="it-cm-bar">
        <input ref={fileRef} type="file" accept="image/*" multiple hidden onChange={e => { addFiles(e.target.files); e.target.value = '' }} />
        {attachBtn}
        {textarea}
        <button type="button" className="it-btn primary it-cm-send" disabled={(!text.trim() && !files.length) || busy} onClick={send}>{busy ? 'Đang gửi…' : 'Gửi'}</button>
      </div>
    </div>
  ) : (
    <div className="it-cm-new">
      {textarea}
      {pend}
      {sendErr && <div className="it-cm-err">{sendErr}</div>}
      <div className="it-cm-ft">
        <input ref={fileRef} type="file" accept="image/*" multiple hidden onChange={e => { addFiles(e.target.files); e.target.value = '' }} />
        {attachBtn}
        {text.length > MAX - 200 && <small>{text.length}/{MAX}</small>}
        <button type="button" className="it-btn primary" disabled={(!text.trim() && !files.length) || busy} onClick={send}>{busy ? 'Đang gửi…' : 'Gửi bình luận'}</button>
      </div>
    </div>
  )

  return (
    <>
      <section className={`it-td-sec it-cm${footerEl ? ' it-cm-portal' : ''}`}>
        <h4>Bình luận <small>{list?.length || ''}</small></h4>
        <div className="it-cm-scroll" ref={scrollRef}>
          {err ? (
            <div className="it-cm-err">Không tải được bình luận: {err}. <button type="button" className="it-btn" onClick={() => setReload(n => n + 1)}>Thử lại</button></div>
          ) : list === null ? (
            <div className="it-td-nil">Đang tải bình luận…</div>
          ) : !list.length ? (
            <div className="it-td-nil">Chưa có bình luận. Viết bên dưới để trao đổi với người gửi và phòng IT.</div>
          ) : (
            <ul className="it-cm-list">
              {list.map(c => (
                <li key={c.id} className={c.mine ? 'mine' : ''}>
                  <i className="it-av" style={{ background: avColor(c.author || c.username) }}>{initials(c.author || c.username)}</i>
                  <div>
                    <div className="it-cm-h"><b>{c.author || c.username}</b><span title={fullTime(c.at)}>{ageText(c.at) || fullTime(c.at)}</span></div>
                    {c.body && <DescText className="it-cm-body" text={c.body} />}
                    {c.images?.length > 0 && (
                      <div className={`it-cm-imgs${c.images.length === 1 ? ' one' : ''}`}>
                        {c.images.map((im, i) => (
                          <button type="button" key={im.url + i} className="it-td-img" title={`Xem ảnh ${im.name || i + 1}`} onClick={() => setView({ images: c.images, i })}>
                            <TicketImg src={mediaUrl(im.url)} alt={im.name || ''} lazy />
                          </button>
                        ))}
                      </div>
                    )}
                  </div>
                </li>
              ))}
            </ul>
          )}
        </div>
        {!footerEl && composer}
      </section>
      {footerEl && createPortal(composer, footerEl)}
      {view && <TicketImageViewer images={view.images} index={view.i} onIndex={i => setView(v => ({ ...v, i }))} onClose={() => setView(null)} />}
    </>
  )
}
