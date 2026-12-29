/* Sản phẩm gửi duyệt của 1 việc: ô soạn bản mới (kéo thả, chọn file, Ctrl+V, link, caption) và các bản đã nộp, mới trước.
   Bản đang soạn chỉ ở màn hình này tới khi nộp; onDirty báo cho ngăn chi tiết biết đang nhập dở để hỏi lại khi đóng. */
import { useEffect, useRef, useState } from 'react'
import { isAbort } from '../../QS/api/http'
import { mediaUrl, uploadRaw } from '../../QS/api/files'
import { safeUrl_ } from '../../QS/lib/format'
import { DOW, ST, dm, hm } from '../lib/mktEngine'
import { fsz, itemKind } from '../lib/taskModel'
import { VideoPlayIcon } from './MktCommon'

const MAX_ITEMS = 20
// đuôi máy chủ nhận ở /upload/file; loại khác: nén zip hoặc dán link
const ACCEPT = '.png,.jpg,.jpeg,.webp,.gif,.mp4,.mov,.m4v,.pdf,.zip,.rar,.7z,.doc,.docx,.xls,.xlsx,.ppt,.pptx'
const isLink = u => /^https?:\/\/[^\s/?#]+[^\s]*$/i.test(u) && u.length <= 2000
const linkName = u => (/canva/i.test(u) ? 'Thiết kế Canva' : /drive\.google|docs\.google/i.test(u) ? 'Link Google Drive' : 'Link')

function Item({ item, onRemove }) {
  const kind = itemKind(item)
  const href = item.url ? (kind === 'link' ? safeUrl_(item.url) : mediaUrl(item.url)) : ''
  const name = item.name || item.url
  const ext = (String(item.name || '').split('.').pop() || 'file').toUpperCase()
  return (
    <div className={`mk-it${kind === 'link' ? ' wide' : ''}`}>
      {kind === 'img' && href && <img src={href} alt={name} loading="lazy" />}
      {kind === 'video' && <div className="mk-ph mk-vd"><VideoPlayIcon /></div>}
      {(kind === 'file' || (kind === 'img' && !href)) && <div className="mk-ph">{ext}</div>}
      <div className="mk-nm">
        {href && kind !== 'link' ? <a href={href} target="_blank" rel="noopener noreferrer" style={{ color: 'inherit', textDecoration: 'none' }}>{name}</a> : name}
        {item.error
          ? <div className="mk-late" role="alert">{item.error}</div>
          : <small>
              {item.busy ? 'Đang tải lên…' : kind !== 'link' ? `${kind === 'video' ? 'Video · ' : ''}${fsz(item.size)}`
                : href ? <a href={href} target="_blank" rel="noopener noreferrer">{item.url}</a> : item.url}
            </small>}
      </div>
      {onRemove && <button type="button" className="mk-btn sm" aria-label={`Bỏ ${name}`} onClick={onRemove}>Bỏ</button>}
    </div>
  )
}

function Draft({ detail, hasCap, onAct, onDirty }) {
  const subs = detail.submissions
  const lastCap = subs.length ? subs[subs.length - 1].caption : ''
  const [cap, setCap] = useState(null)   // null = chưa sửa, theo caption bản trước
  const [items, setItems] = useState([])
  const [link, setLink] = useState('')
  const [note, setNote] = useState('')
  const [err, setErr] = useState('')
  const [need, setNeed] = useState(false)   // bấm gửi khi chưa có gì: ô kéo thả báo đỏ
  const [over, setOver] = useState(false)
  const [sending, setSending] = useState(false)
  const sendRef = useRef(false)
  const ctls = useRef(new Map())
  const queue = useRef(Promise.resolve())
  const keyRef = useRef(0)

  const showCap = hasCap || !!cap   // loại không có caption: ẩn ô, trừ khi đang gõ dở rồi việc bị đổi loại
  const caption = showCap ? cap ?? lastCap : ''
  const dirty = (cap !== null && cap !== lastCap) || items.length > 0 || !!link.trim() || !!note.trim()
  const uploading = items.some(x => x.busy)
  useEffect(() => { onDirty(dirty) }, [dirty])   // eslint-disable-line react-hooks/exhaustive-deps
  useEffect(() => {
    const all = ctls.current
    return () => { all.forEach(c => c.abort()); all.clear(); onDirty(false) }
  }, [])   // eslint-disable-line react-hooks/exhaustive-deps

  const patch = (key, p) => setItems(l => l.map(x => (x.key === key ? { ...x, ...p } : x)))
  const remove = key => {
    ctls.current.get(key)?.abort()
    ctls.current.delete(key)
    setItems(l => l.filter(x => x.key !== key))
  }
  const addFiles = files => {
    const list = [...(files || [])]
    if (!list.length || !detail.canSubmit || sendRef.current) return
    if (items.length + list.length > MAX_ITEMS) { setErr(`Mỗi bản tối đa ${MAX_ITEMS} file, link`); return }
    setErr('')
    setNeed(false)
    const add = list.map(f => ({ key: ++keyRef.current, kind: 'file', name: f.name.slice(-200), size: f.size, url: '', busy: true }))
    setItems(l => [...l, ...add])
    add.forEach((x, i) => {
      const ctl = new AbortController()
      ctls.current.set(x.key, ctl)
      // lần lượt từng file: video lớn không tranh đường truyền của nhau
      queue.current = queue.current.then(() => {
        if (ctl.signal.aborted) return undefined
        return uploadRaw(list[i], ctl.signal).then(
          r => patch(x.key, { url: r.url, busy: false }),
          e => { if (!isAbort(e)) patch(x.key, { busy: false, error: e.message || 'Tải lên lỗi' }) },
        )
      })
    })
  }
  const linkItem = u => ({ key: ++keyRef.current, kind: 'link', name: linkName(u), url: u, size: null })
  const addLink = () => {
    const u = link.trim()
    if (!u) return
    if (!isLink(u)) { setErr('Link phải bắt đầu bằng http:// hoặc https://'); return }
    if (items.length >= MAX_ITEMS) { setErr(`Mỗi bản tối đa ${MAX_ITEMS} file, link`); return }
    setErr('')
    setNeed(false)
    setItems(l => [...l, linkItem(u)])
    setLink('')
  }

  useEffect(() => {
    const onPaste = e => {
      const cd = e.clipboardData
      const fs = [...((cd && cd.files) || [])]
      if (!fs.length) return
      // chép ô Excel / đoạn Word kèm cả ảnh chụp: đang ở ô nhập thì để trình duyệt dán chữ
      const inField = /^(INPUT|TEXTAREA)$/.test(e.target.tagName)
      if (inField && cd.types.includes('text/plain') && cd.types.includes('text/html')) return
      e.preventDefault()
      const t = new Date()
      const stamp = [t.getHours(), t.getMinutes(), t.getSeconds()].map(v => String(v).padStart(2, '0')).join('')
      // ảnh chụp màn hình dán vào luôn tên image.png: đặt tên theo giờ dán
      addFiles(fs.map((f, i) => (/^image\.\w+$/i.test(f.name)
        ? new File([f], `anh-dan-${stamp}${fs.length > 1 ? `-${i + 1}` : ''}.${f.name.split('.').pop()}`, { type: f.type })
        : f)))
    }
    // thả trượt ra ngoài ô: không để trình duyệt mở file thay trang, mất bản đang soạn
    const block = e => e.preventDefault()
    document.addEventListener('paste', onPaste)
    document.addEventListener('dragover', block)
    document.addEventListener('drop', block)
    return () => {
      document.removeEventListener('paste', onPaste)
      document.removeEventListener('dragover', block)
      document.removeEventListener('drop', block)
    }
  })

  const send = () => {
    if (sendRef.current || uploading || !detail.canSubmit) return
    if (items.some(x => x.error)) { setErr('Bỏ các file lỗi rồi nộp lại'); return }
    const u = link.trim()
    if (u && !isLink(u)) { setErr('Link phải bắt đầu bằng http:// hoặc https://'); return }
    const all = u ? [...items, linkItem(u)] : items   // link đã gõ mà chưa bấm Thêm link: nộp luôn
    if (!all.length && !caption.trim()) { setNeed(true); return }
    if (all.length > MAX_ITEMS) { setErr(`Mỗi bản tối đa ${MAX_ITEMS} file, link`); return }
    sendRef.current = true
    setSending(true)
    setErr('')
    onAct('submit', {
      lastVersion: subs.length, caption: caption.trim(), note: note.trim(),
      items: all.map(({ kind, name, url, size }) => ({ kind, name, url, size })),
    }).then(() => { setCap(null); setItems([]); setLink(''); setNote('') }, e => setErr(e.message || 'Không nộp được'))
      .finally(() => { sendRef.current = false; setSending(false) })
  }

  // người khác vừa nộp / việc vừa đổi trạng thái: còn đang soạn dở thì giữ lại cho người dùng, chỉ khoá nút
  if (!detail.canSubmit && !dirty) return null
  return (
    <div className="mk-ver draft">
      <div className="mk-row mk-small">
        <b>{subs.length ? `Bản sửa v${subs.length + 1}` : 'Bản gửi đầu tiên'}</b>
        <span className="mk-muted">chưa gửi · ai trong task cũng thêm được</span>
      </div>
      {showCap && (
        <textarea
          rows={3} maxLength={10000} placeholder="Nội dung bài (caption)…" aria-label="Caption" style={{ width: '100%', marginTop: 8 }}
          value={caption} disabled={sending} onChange={e => { setNeed(false); setCap(e.target.value) }}
        />
      )}
      <div
        className={`mk-drop${over ? ' over' : ''}${need ? ' need' : ''}`} tabIndex={0} aria-label="Vùng kéo thả và dán ảnh"
        onDragOver={e => { e.preventDefault(); setOver(true) }}
        onDragLeave={() => setOver(false)}
        onDrop={e => { e.preventDefault(); setOver(false); addFiles(e.dataTransfer?.files) }}
      >
        <b role={need ? 'alert' : undefined}>{need ? 'Cần kéo thả ảnh, video hoặc dán link trước khi gửi' : 'Kéo thả ảnh, video vào đây'}</b>
        <span>
          hoặc bấm vào ô này rồi nhấn Ctrl+V để dán ảnh ·{' '}
          <label className="mk-pick">
            chọn file từ máy
            <input type="file" multiple accept={ACCEPT} hidden disabled={sending} onChange={e => { addFiles(e.target.files); e.target.value = '' }} />
          </label>
        </span>
      </div>
      {items.length > 0 && <div className="mk-its">{items.map(x => <Item key={x.key} item={x} onRemove={sending ? undefined : () => remove(x.key)} />)}</div>}
      <div className="mk-row" style={{ marginTop: 8 }}>
        <input
          type="text" placeholder="Hoặc dán link Drive, Canva…" aria-label="Link sản phẩm" style={{ flex: '1 1 160px', minHeight: 36 }}
          value={link} disabled={sending} onChange={e => setLink(e.target.value)}
          onKeyDown={e => { if (e.key === 'Enter') { e.preventDefault(); addLink() } }}
        />
        <button type="button" className="mk-btn sm" disabled={sending} onClick={addLink}>Thêm link</button>
      </div>
      <div className="mk-row" style={{ marginTop: 8 }}>
        <input
          type="text" maxLength={1000} placeholder="Ghi chú cho Head MKT (không bắt buộc)" aria-label="Ghi chú cho Head MKT" style={{ flex: '1 1 200px' }}
          value={note} disabled={sending} onChange={e => setNote(e.target.value)}
        />
        <button type="button" className="mk-btn ok" disabled={sending || uploading || !detail.canSubmit} onClick={send}>
          {sending ? 'Đang nộp…' : uploading ? 'Đang tải file…' : '✓ Hoàn thành & gửi duyệt'}
        </button>
      </div>
      {err && <p className="mk-small mk-late" role="alert" style={{ margin: '8px 0 0' }}>{err}</p>}
      {!detail.canSubmit && !sending && (
        <p className="mk-small mk-late" role="status" style={{ margin: '8px 0 0' }}>
          Việc đang ở {ST[detail.status] || detail.status}, chưa nộp thêm được. Nội dung bạn đang soạn vẫn còn ở đây.
        </p>
      )}
    </div>
  )
}

export default function MktSubmit({ detail, onAct, onDirty }) {
  const subs = detail.submissions
  const [dirty, setDirty] = useState(false)
  const report = v => { setDirty(v); onDirty(v) }
  const none = !subs.length && !detail.canSubmit && !dirty
  // Chờ duyệt luôn có khối để Head xem sản phẩm, kể cả khi chưa có bản nộp (kéo thẻ, bấm bước, nhập từ Lark)
  if (none && detail.status !== 'review') return null
  return (
    <div className="mk-box mk-prod">
      <h3>Sản phẩm gửi duyệt{subs.length ? ` · ${subs.length} bản` : ''}</h3>
      {none && <p className="mk-small mk-muted" style={{ margin: 0 }}>Chưa có sản phẩm nộp.</p>}
      <Draft detail={detail} hasCap={['post', 'video'].includes(detail.type)} onAct={onAct} onDirty={report} />
      {subs.slice().reverse().map((v, i) => (
        <div key={v.version} className={`mk-ver${i === 0 ? ' cur' : ''}`}>
          <div className="mk-row mk-small">
            <b>Bản v{v.version}</b>
            {v.review && v.review.decision === 'returned' && <span className="mk-pill mk-s-fix">Bị trả lại</span>}
            {i === 0 && detail.status === 'review' && <span className="mk-pill mk-s-review">{ST.review}</span>}
            {i === 0 && ['approved', 'posted'].includes(detail.status) && v.review && v.review.decision === 'approved' && <span className="mk-pill mk-s-approved">{ST.approved}</span>}
            <span className="mk-muted">{v.by.name} gửi {DOW[new Date(v.at).getDay()]} {dm(new Date(v.at))} {hm(v.at)}</span>
          </div>
          {v.caption && <p className="mk-cap">{v.caption}</p>}
          {v.items.length > 0 && <div className="mk-its">{v.items.map((x, k) => <Item key={k} item={x} />)}</div>}
          {v.note && <p className="mk-small" style={{ margin: '6px 0 0' }}>Ghi chú: {v.note}</p>}
          {v.review && v.review.reason && <p className="mk-small mk-bad-txt mk-ret">Head MKT: {v.review.reason}</p>}
        </div>
      ))}
    </div>
  )
}
