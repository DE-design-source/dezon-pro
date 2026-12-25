/* Ngăn chi tiết task (slide-over): stepper trạng thái, bấm giờ, sản phẩm gửi duyệt (kéo thả/Ctrl+V/link), trao đổi @mention, chi phí phát sinh */
import { useEffect, useRef, useState } from 'react'
import DatePicker from '../../../components/ui/DatePicker'
import {
  DOW, FLEX, FLOW, K, PAGES, PG, ST, TEAMN, TYPES, active, appendLog, appendNotify,
  cOf, dm, dur, fmt, fsz, fullOf, hm, nameOf, openSes, people, pubOf, readDroppedFiles, workMs,
} from '../lib/mktEngine'
import { Avatar, MoneyInput, PauseIcon, PlayIcon, VideoPlayIcon } from './MktCommon'

const COST_LABELS = ['Booking diễn viên', 'Booking quay chụp', 'CTV dựng video', 'Thuê địa điểm', 'Khác']

/* Bỏ dấu tiếng Việt để lọc tên khi gõ @ */
const bdau = v => String(v || '').normalize('NFD').replace(/[\u0300-\u036f]/g, '').replace(/đ/gi, 'd').toLowerCase()

function MentionText({ text }) {
  const parts = String(text || '').split(/(@[\p{L}]+(?: [\p{L}]+)?)/gu)
  return (
    <p>
      {parts.map((part, i) => (
        part.startsWith('@') ? <span key={i} className="mk-at">{part}</span> : <span key={i}>{part}</span>
      ))}
    </p>
  )
}

function ProductItem({ item, index, onRemove }) {
  const safeHref = item.url && /^https?:\/\//.test(item.url) ? item.url : null
  if (item.k === 'img') {
    return (
      <div className="mk-it">
        {item.thumb ? <img src={item.thumb} alt={item.name} /> : <div className="mk-ph">Ảnh</div>}
        <div className="mk-nm">{item.name}<small>{fsz(item.size)}</small></div>
        {onRemove && <button type="button" className="mk-btn sm" onClick={() => onRemove(index)}>Bỏ</button>}
      </div>
    )
  }
  if (item.k === 'video') {
    return (
      <div className="mk-it">
        {item.thumb ? <img src={item.thumb} alt={item.name} /> : <div className="mk-ph mk-vd"><VideoPlayIcon /></div>}
        <div className="mk-nm">{item.name}<small>Video · {fsz(item.size)}</small></div>
        {onRemove && <button type="button" className="mk-btn sm" onClick={() => onRemove(index)}>Bỏ</button>}
      </div>
    )
  }
  if (item.k === 'link') {
    return (
      <div className="mk-it wide">
        <div className="mk-nm">
          {item.name || 'Link'}
          <small>
            {safeHref
              ? <a href={safeHref} target="_blank" rel="noopener noreferrer">{item.url}</a>
              : <span className="mk-muted">{item.url}</span>}
          </small>
        </div>
        {onRemove && <button type="button" className="mk-btn sm" onClick={() => onRemove(index)}>Bỏ</button>}
      </div>
    )
  }
  const ext = (String(item.name || '').split('.').pop() || 'file').toUpperCase()
  return (
    <div className="mk-it">
      <div className="mk-ph">{ext}</div>
      <div className="mk-nm">{item.name}<small>{fsz(item.size)}</small></div>
      {onRemove && <button type="button" className="mk-btn sm" onClick={() => onRemove(index)}>Bỏ</button>}
    </div>
  )
}

export default function MktTaskDrawer({
  state, task, isHead, onClose, onUpdateTask, onUpdateState, onQuickStart, onQuickPause,
  onAskCancel, onAskDelete, onSetStar,
}) {
  const { ui, staff, settings } = state
  const m = ui.me
  const [linkInput, setLinkInput] = useState('')
  const [draftNote, setDraftNote] = useState('')
  const [pubLink, setPubLink] = useState('')
  const [cmText, setCmText] = useState('')
  const [cmHint, setCmHint] = useState('Nhắn trong task, gõ @Tên để gọi…')
  const [atQ, setAtQ] = useState(null)
  const [atIdx, setAtIdx] = useState(0)
  const [costLbl, setCostLbl] = useState(COST_LABELS[0])
  const [costAmt, setCostAmt] = useState(0)
  const [dragOver, setDragOver] = useState(false)
  const [dropNeed, setDropNeed] = useState(false)

  const cmRef = useRef(null)
  const plinkRef = useRef(null)
  const fileRef = useRef(null)

  useEffect(() => {
    setLinkInput('')
    setDraftNote('')
    setPubLink('')
    setCmText('')
    setCmHint('Nhắn trong task, gõ @Tên để gọi…')
    setAtQ(null)
    setCostAmt(0)
    setDropNeed(false)
  }, [task?.id])

  const handleFiles = async files => {
    if (!task || !files || !files.length) return
    const items = await readDroppedFiles(files)
    setDropNeed(false)
    onUpdateTask(task.id, t => {
      const next = { ...t, draft: [...(t.draft || []), ...items] }
      appendLog(next, m, `tải lên ${items.length} file sản phẩm`)
      return next
    })
  }

  useEffect(() => {
    if (!task || task.type === 'quay') return undefined
    const onPaste = e => {
      const cd = e.clipboardData
      if (!cd) return
      let fs = [...(cd.items || [])].filter(i => i.kind === 'file').map(i => i.getAsFile()).filter(Boolean)
      if (!fs.length) fs = [...(cd.files || [])]
      if (!fs.length) return
      e.preventDefault()
      const now = new Date()
      const stamp = `${String(now.getHours()).padStart(2, '0')}${String(now.getMinutes()).padStart(2, '0')}${String(now.getSeconds()).padStart(2, '0')}`
      const renamed = fs.map((f, i) => (
        /^image\.(png|jpe?g|gif|webp)$/i.test(f.name) || !f.name
          ? new File([f], `anh-dan-${stamp}${fs.length > 1 ? `-${i + 1}` : ''}.${(f.type.split('/')[1] || 'png').replace('jpeg', 'jpg')}`, { type: f.type })
          : f
      ))
      handleFiles(renamed)
    }
    document.addEventListener('paste', onPaste)
    return () => document.removeEventListener('paste', onPaste)
  })

  if (!task) return <aside className="mk-dr" aria-label="Chi tiết task" />

  const mine = people(task).includes(m)
  const c = cOf(task)
  const open = openSes(task, m)
  const ed = isHead || task.by === m
  const flow = task.type === 'quay' ? ['todo', 'doing', 'approved'] : FLOW
  const ci = flow.indexOf(task.st === 'fix' ? 'doing' : task.st)
  const myMs = task.ses.filter(x => x.by === m)
  const canSend = (mine || task.by === m) && !['approved', 'posted', 'review', 'cancel'].includes(task.st)
  const hasCap = task.type === 'post' || task.type === 'video'
  const pr = task.prod || []
  const dr = task.draft || []
  const last = pr[pr.length - 1]
  const draftCap = task.draftCap != null ? task.draftCap : (task.caption || last?.cap || '')

  const addLink = () => {
    const l = linkInput.trim()
    if (!l) return
    const nm = /canva/i.test(l) ? 'Thiết kế Canva' : /drive|docs\.google/i.test(l) ? 'Link Google Drive' : 'Link'
    onUpdateTask(task.id, t => {
      const next = { ...t, draft: [...(t.draft || []), { k: 'link', name: nm, url: l }] }
      appendLog(next, m, 'thêm link sản phẩm')
      return next
    })
    setLinkInput('')
    setDropNeed(false)
  }

  const sendProduct = () => {
    const cp = String(draftCap || '').trim()
    if (!dr.length && !cp) {
      setDropNeed(true)
      return
    }
    const now = Date.now()
    onUpdateState(prev => {
      const target = prev.tasks.find(x => x.id === task.id)
      if (!target) return prev
      const nextProd = [...(target.prod || []), { v: (target.prod || []).length + 1, by: m, at: now, items: dr, cap: cp, note: draftNote }]
      const updated = {
        ...target,
        draftCap: cp,
        prod: nextProd,
        draft: [],
        ses: target.ses.map(x => (!x.e ? { ...x, e: now } : x)),
        st: 'review',
        doneAt: now,
      }
      appendLog(updated, m, `bấm Hoàn thành, gửi duyệt bản v${nextProd.length}`)
      return {
        ...prev,
        tasks: prev.tasks.map(x => (x.id === task.id ? updated : x)),
        notes: appendNotify(prev.notes, m, prev.staff, 'hang', `gửi duyệt "${target.title}"`, target.id),
      }
    })
    setDraftNote('')
  }

  /* Gõ @ trong ô trao đổi: hiện danh sách người để chọn (lọc theo chữ gõ sau @, bỏ dấu) */
  const atList = atQ ? staff.filter(s => s.id !== m && bdau(s.name).includes(bdau(atQ.q))).slice(0, 8) : []
  const readAt = (text, caret) => {
    const hit = /(^|\s)@([^\s@]{0,20})$/.exec(text.slice(0, caret))
    setAtQ(hit ? { start: caret - hit[2].length - 1, end: caret, q: hit[2] } : null)
    setAtIdx(0)
  }
  const pickAt = s => {
    if (!atQ) return
    const next = `${cmText.slice(0, atQ.start)}@${s.name} ${cmText.slice(atQ.end)}`
    const pos = atQ.start + s.name.length + 2
    setCmText(next)
    setAtQ(null)
    requestAnimationFrame(() => { const el = cmRef.current; if (el) { el.focus(); el.setSelectionRange(pos, pos) } })
  }
  const onCmKey = e => {
    if (!atList.length) return
    if (e.key === 'ArrowDown') { e.preventDefault(); setAtIdx(i => (i + 1) % atList.length) }
    else if (e.key === 'ArrowUp') { e.preventDefault(); setAtIdx(i => (i - 1 + atList.length) % atList.length) }
    else if (e.key === 'Enter' || e.key === 'Tab') { e.preventDefault(); pickAt(atList[Math.min(atIdx, atList.length - 1)]) }
    else if (e.key === 'Escape') { e.preventDefault(); e.stopPropagation(); setAtQ(null) }
  }

  const sendComment = () => {
    const tx = cmText.trim()
    if (!tx) return
    onUpdateState(prev => {
      const target = prev.tasks.find(x => x.id === task.id)
      if (!target) return prev
      let notes = prev.notes
      const tagged = new Set()
      prev.staff.forEach(s => {
        if (tx.includes('@' + s.name)) {
          tagged.add(s.id)
          notes = appendNotify(notes, m, prev.staff, s.id, `nhắc bạn trong "${target.title}": ${tx}`, target.id)
        }
      })
      people(target).concat(target.by).forEach(w => {
        if (!tagged.has(w)) notes = appendNotify(notes, m, prev.staff, w, `trao đổi trong "${target.title}"`, target.id)
      })
      return {
        ...prev,
        tasks: prev.tasks.map(x => (x.id === task.id ? { ...x, cm: [...x.cm, { by: m, at: Date.now(), txt: tx }] } : x)),
        notes,
      }
    })
    setCmText('')
  }

  const handleReturn = () => {
    const tx = cmText.trim()
    if (!tx) {
      setCmHint('Ghi lý do cần sửa vào đây rồi bấm Trả lại sửa')
      cmRef.current?.focus()
      return
    }
    onUpdateState(prev => {
      const target = prev.tasks.find(x => x.id === task.id)
      if (!target) return prev
      const nextProd = (target.prod || []).map((v, i, arr) => (i === arr.length - 1 ? { ...v, ret: tx } : v))
      const updated = {
        ...target,
        cm: [...target.cm, { by: m, at: Date.now(), txt: tx }],
        prod: nextProd,
        st: 'fix',
        returns: (target.returns || 0) + 1,
        doneAt: null,
      }
      appendLog(updated, m, 'trả lại để sửa')
      let notes = prev.notes
      people(updated).forEach(w => { notes = appendNotify(notes, m, prev.staff, w, `trả lại sửa "${updated.title}": ${tx}`, updated.id) })
      return { ...prev, tasks: prev.tasks.map(x => (x.id === task.id ? updated : x)), notes }
    })
    setCmText('')
  }

  const handleApprove = () => {
    const stars = ui.star || 4
    onUpdateState(prev => {
      const target = prev.tasks.find(x => x.id === task.id)
      if (!target) return prev
      const updated = { ...target, st: 'approved', stars }
      appendLog(updated, m, `đã duyệt ${stars} sao`)
      let notes = prev.notes
      people(updated).forEach(w => { notes = appendNotify(notes, m, prev.staff, w, `đã duyệt "${updated.title}"`, updated.id) })
      return { ...prev, tasks: prev.tasks.map(x => (x.id === task.id ? updated : x)), notes }
    })
  }

  const handlePost = () => {
    const l = pubLink.trim()
    if (!l) { plinkRef.current?.focus(); return }
    onUpdateTask(task.id, t => {
      const next = { ...t, st: 'posted', res: { link: l, date: new Date().toISOString().slice(0, 10), reach: 0, eng: 0 } }
      appendLog(next, m, 'đánh dấu Đã đăng')
      return next
    })
  }

  const handleShotDone = () => {
    const now = Date.now()
    onUpdateState(prev => {
      const target = prev.tasks.find(x => x.id === task.id)
      if (!target) return prev
      const updated = {
        ...target,
        ses: target.ses.map(x => (!x.e ? { ...x, e: now } : x)),
        st: 'approved',
        doneAt: now,
      }
      appendLog(updated, m, 'bấm Đã quay xong')
      return {
        ...prev,
        tasks: prev.tasks.map(x => (x.id === task.id ? updated : x)),
        notes: appendNotify(prev.notes, m, prev.staff, 'hang', `đã quay xong "${updated.title}"`, updated.id),
      }
    })
  }

  const handleRestore = () => {
    onUpdateState(prev => {
      const target = prev.tasks.find(x => x.id === task.id)
      if (!target) return prev
      const updated = { ...target, st: target.ses.length ? 'doing' : 'todo' }
      delete updated.cancel
      appendLog(updated, m, 'khôi phục lịch quay')
      let notes = prev.notes
      people(updated).forEach(w => { notes = appendNotify(notes, m, prev.staff, w, `khôi phục lịch quay "${updated.title}"`, updated.id) })
      return { ...prev, tasks: prev.tasks.map(x => (x.id === task.id ? updated : x)), notes }
    })
  }

  const handleContentDone = () => {
    const now = Date.now()
    onUpdateState(prev => {
      const target = prev.tasks.find(x => x.id === task.id)
      if (!target) return prev
      const updated = { ...target, ses: target.ses.map(x => (x.by === m && !x.e ? { ...x, e: now } : x)) }
      appendLog(updated, m, 'xong phần content')
      let notes = prev.notes
      updated.who.forEach(w => { notes = appendNotify(notes, m, prev.staff, w, `đã xong content cho "${updated.title}"`, updated.id) })
      return { ...prev, tasks: prev.tasks.map(x => (x.id === task.id ? updated : x)), notes }
    })
  }

  const verBadge = (v, i) => {
    if (v.ret) return <span className="mk-pill mk-s-fix">Bị trả lại</span>
    if (i === pr.length - 1) {
      if (task.st === 'review') return <span className="mk-pill mk-s-review">Chờ duyệt</span>
      if (['approved', 'posted'].includes(task.st)) return <span className="mk-pill mk-s-approved">Đã duyệt</span>
    }
    return null
  }

  const pub = pubOf(task)

  return (
    <aside className="mk-dr on" aria-label="Chi tiết task">
      <div className="mk-row">
        <span className="mk-small mk-muted">{TEAMN[task.team]} · {task.id}</span>
        <span className="mk-sp" />
        {ed && <button type="button" className="mk-btn sm bad" onClick={() => onAskDelete(task)}>Xóa task</button>}
        <button type="button" className="mk-btn sm" onClick={onClose}>Đóng</button>
      </div>

      <input
        className="mk-ti"
        type="text"
        aria-label="Tên task"
        disabled={!ed}
        value={task.title}
        onChange={e => onUpdateTask(task.id, t => ({ ...t, title: e.target.value }))}
        onBlur={() => onUpdateTask(task.id, t => { const n = { ...t }; appendLog(n, m, 'đổi tên task'); return n })}
      />

      {task.st === 'cancel' ? (
        <div className="mk-box mk-box-cancel">
          <b className="mk-bad-txt">Buổi quay đã hủy</b>
          <p className="mk-small" style={{ margin: '4px 0 0' }}>Lý do: {task.cancel?.reason}</p>
          <p className="mk-small mk-muted" style={{ margin: '2px 0 0' }}>
            {nameOf(task.cancel?.by, staff)} hủy lúc {task.cancel ? `${dm(task.cancel.at)} ${hm(task.cancel.at)}` : ''}
          </p>
        </div>
      ) : (
        <div className="mk-steps">
          {flow.map((s, i) => {
            const cls = task.st === 'fix' && s === 'doing' ? 'x' : i < ci ? 'd' : i === ci ? 'c' : ''
            const lbl = task.st === 'fix' && s === 'doing'
              ? 'Cần sửa'
              : task.type === 'quay'
                ? ({ todo: 'Sắp quay', doing: 'Đang quay', approved: 'Đã quay xong' })[s]
                : ST[s]
            return <span key={s} className={cls}>{lbl}</span>
          })}
        </div>
      )}

      <div className="mk-row" style={{ marginBottom: 10 }}>
        {mine && !['approved', 'posted', 'cancel'].includes(task.st) && !(task.st === 'review' && m !== c) && (
          <>
            {open
              ? <button type="button" className="mk-btn" onClick={() => onQuickPause(task.id)}><PauseIcon /> Tạm dừng</button>
              : <button type="button" className="mk-btn pri" onClick={() => onQuickStart(task.id)}><PlayIcon /> {task.ses.some(x => x.by === m) ? 'Tiếp tục' : 'Bắt đầu làm'}</button>}
            {m === c && !task.who.includes(m) && (
              <button type="button" className="mk-btn ok" disabled={!task.ses.some(x => x.by === m)} onClick={handleContentDone}>
                Xong phần content
              </button>
            )}
          </>
        )}
        {task.type === 'quay' && mine && ['todo', 'doing', 'fix', 'review'].includes(task.st) && (
          <button type="button" className="mk-btn ok" onClick={handleShotDone}>Đã quay xong</button>
        )}
        {task.type === 'quay' && !['approved', 'cancel'].includes(task.st) && (mine || isHead || task.by === m) && (
          <button type="button" className="mk-btn bad" onClick={() => onAskCancel(task)}>Hủy buổi quay</button>
        )}
        {task.st === 'cancel' && (isHead || task.by === m) && (
          <button type="button" className="mk-btn" onClick={handleRestore}>Khôi phục lịch quay</button>
        )}
        {isHead && task.st === 'review' && (
          <>
            <span className="mk-stars">
              {[1, 2, 3, 4, 5].map(i => (
                <button
                  key={i} type="button" className={i <= (ui.star || 4) ? 'on' : undefined}
                  aria-label={`${i} sao`} onClick={() => onSetStar(i)}
                >
                  ★
                </button>
              ))}
            </span>
            <button type="button" className="mk-btn ok" onClick={handleApprove}>Duyệt</button>
            <button type="button" className="mk-btn bad" onClick={handleReturn}>Trả lại sửa</button>
          </>
        )}
        {task.st === 'approved' && task.type !== 'quay' && (mine || isHead) && (
          <>
            <input
              ref={plinkRef} type="text" placeholder="Dán link bài đã đăng" style={{ flex: '1 1 200px' }}
              value={pubLink} onChange={e => setPubLink(e.target.value)}
            />
            <button type="button" className="mk-btn ok" onClick={handlePost}>Đã đăng</button>
          </>
        )}
      </div>

      <div className="mk-dr-cols">
        <div className="mk-dr-col">
          {task.type !== 'quay' && (pr.length > 0 || canSend) && (
            <div className="mk-box mk-prod">
              <h3>Sản phẩm gửi duyệt{last ? ` · ${pr.length} bản` : ''}</h3>
              {canSend && (
                <div className="mk-ver draft">
                  <div className="mk-row mk-small">
                    <b>{pr.length ? `Bản sửa v${pr.length + 1}` : 'Bản gửi đầu tiên'}</b>
                    <span className="mk-muted">chưa gửi · ai trong task cũng thêm được</span>
                  </div>
                  {hasCap && (
                    <textarea
                      rows={3} placeholder="Nội dung bài (caption)…" style={{ width: '100%', marginTop: 8 }}
                      value={draftCap}
                      onChange={e => onUpdateTask(task.id, t => ({ ...t, draftCap: e.target.value }))}
                    />
                  )}
                  <div
                    className={`mk-drop${dragOver ? ' over' : ''}${dropNeed ? ' need' : ''}`}
                    tabIndex={0}
                    aria-label="Vùng kéo thả và dán ảnh"
                    onDragOver={e => { e.preventDefault(); setDragOver(true) }}
                    onDragLeave={() => setDragOver(false)}
                    onDrop={e => { e.preventDefault(); setDragOver(false); handleFiles(e.dataTransfer?.files) }}
                  >
                    <b>{dropNeed ? 'Cần kéo thả ảnh, video hoặc dán link trước khi gửi' : 'Kéo thả ảnh, video vào đây'}</b>
                    <span>
                      hoặc bấm vào ô này rồi nhấn Ctrl+V để dán ảnh ·{' '}
                      <label htmlFor="mk-fUp" className="mk-pick">chọn file từ máy</label>
                    </span>
                  </div>
                  <input
                    ref={fileRef} id="mk-fUp" type="file" multiple accept="image/*,video/*,.pdf,.psd,.ai,.zip" hidden
                    onChange={e => { handleFiles(e.target.files); e.target.value = '' }}
                  />
                  {dr.length > 0 && (
                    <div className="mk-its">
                      {dr.map((it, i) => (
                        <ProductItem
                          key={`${it.name}-${i}`} item={it} index={i}
                          onRemove={idx => onUpdateTask(task.id, t => ({ ...t, draft: (t.draft || []).filter((_, j) => j !== idx) }))}
                        />
                      ))}
                    </div>
                  )}
                  <div className="mk-row" style={{ marginTop: 8 }}>
                    <input
                      type="text" placeholder="Hoặc dán link Drive, Canva…" style={{ flex: '1 1 160px', minHeight: 36 }}
                      value={linkInput} onChange={e => setLinkInput(e.target.value)}
                    />
                    <button type="button" className="mk-btn sm" onClick={addLink}>Thêm link</button>
                  </div>
                  <div className="mk-row" style={{ marginTop: 8 }}>
                    <input
                      type="text" placeholder="Ghi chú cho Head MKT (không bắt buộc)" style={{ flex: '1 1 200px' }}
                      value={draftNote} onChange={e => setDraftNote(e.target.value)}
                    />
                    <button type="button" className="mk-btn ok" onClick={sendProduct}>✓ Hoàn thành &amp; gửi duyệt</button>
                  </div>
                </div>
              )}

              {pr.slice().reverse().map((v, j) => {
                const i = pr.length - 1 - j
                return (
                  <div key={v.v} className={`mk-ver${i === pr.length - 1 ? ' cur' : ''}`}>
                    <div className="mk-row mk-small">
                      <b>Bản v{v.v}</b>
                      {verBadge(v, i)}
                      <span className="mk-muted">{nameOf(v.by, staff)} gửi {DOW[new Date(v.at).getDay()]} {dm(v.at)} {hm(v.at)}</span>
                    </div>
                    {v.cap && <p className="mk-cap">{v.cap}</p>}
                    {v.items?.length > 0 && (
                      <div className="mk-its">{v.items.map((x, idx) => <ProductItem key={idx} item={x} />)}</div>
                    )}
                    {v.note && <p className="mk-small" style={{ margin: '6px 0 0' }}>Ghi chú: {v.note}</p>}
                    {v.ret && <p className="mk-small mk-bad-txt" style={{ margin: '6px 0 0' }}>Head MKT: {v.ret}</p>}
                  </div>
                )
              })}
            </div>
          )}
          {task.type === 'quay' && task.shoot && (
            <div className="mk-box">
              <h3>Buổi quay</h3>
              <div className="mk-meta" style={{ margin: 0 }}>
                <span>Giờ</span>
                <input type="time" disabled={!ed} value={task.shoot.time || ''} onChange={e => onUpdateTask(task.id, t => ({ ...t, shoot: { ...t.shoot, time: e.target.value } }))} />
                <span>Địa điểm</span>
                <input type="text" disabled={!ed} value={task.shoot.place || ''} onChange={e => onUpdateTask(task.id, t => ({ ...t, shoot: { ...t.shoot, place: e.target.value } }))} />
                <span>Thiết bị mang theo</span>
                <div className="mk-chips">
                  {settings.equip.filter(e => e.shoot).map(eq => (
                    <label key={eq.id}>
                      <input
                        type="checkbox" disabled={!ed && !mine} checked={(task.shoot.equip || []).includes(eq.id)}
                        onChange={e => onUpdateTask(task.id, t => ({
                          ...t,
                          shoot: {
                            ...t.shoot,
                            equip: e.target.checked ? [...(t.shoot.equip || []), eq.id] : (t.shoot.equip || []).filter(x => x !== eq.id),
                          },
                        }))}
                      />
                      {eq.name}{(eq.qty || 1) > 1 ? ` ×${eq.qty}` : ''}
                    </label>
                  ))}
                </div>
              </div>
              <p className="mk-small mk-muted" style={{ margin: '8px 0 0' }}>Khấu hao thiết bị được tính cho page theo các buổi quay đã chọn thiết bị.</p>
            </div>
          )}
          {task.res && (
            <div className="mk-box">
              <h3>Kết quả bài</h3>
              <div className="mk-kpis" style={{ margin: 0 }}>
                <div><small>Reach</small><b>{task.res.reach == null ? '—' : fmt(task.res.reach)}</b></div>
                <div><small>Tương tác</small><b>{task.res.eng == null ? '—' : fmt(task.res.eng)}</b></div>
                <div><small>Duyệt</small><b>{'★'.repeat(task.stars || 0)}</b><span>{task.returns ? `sửa ${task.returns} lần` : 'duyệt lần đầu'}</span></div>
              </div>
              <p className="mk-small mk-muted" style={{ margin: '8px 0 0' }}>
                Đăng {dm(task.res.date)}{task.res.link ? ` · ${task.res.link}` : task.src === 'lark' ? ' · task lấy từ Lark, chưa có link bài' : ''}. Reach và tương tác IT lấy tự động qua Meta API từ link. Lead tính theo page ở tab Hiệu suất và Chi phí, không tách theo bài.
              </p>
            </div>
          )}
          <div className="mk-box">
            <h3>Trao đổi</h3>
            {task.cm.length ? task.cm.map((x, i) => (
              <div key={i} className="mk-cm">
                <Avatar id={x.by} staff={staff} />
                <div>
                  <b>{nameOf(x.by, staff)}</b>{' '}
                  <span className="mk-small mk-muted">{dm(x.at)} {hm(x.at)}</span>
                  <MentionText text={x.txt} />
                </div>
              </div>
            )) : <p className="mk-small mk-muted">Chưa có trao đổi. Gõ @tên để gọi người khác.</p>}
            <div className="mk-row">
              <div className="mk-cmw">
                <textarea
                  ref={cmRef} rows={2} placeholder={cmHint}
                  value={cmText}
                  onChange={e => { setCmText(e.target.value); readAt(e.target.value, e.target.selectionStart) }}
                  onKeyDown={onCmKey}
                  onClick={e => readAt(e.target.value, e.target.selectionStart)}
                  onBlur={() => setTimeout(() => setAtQ(null), 150)}
                />
                {atList.length > 0 && (
                  <div className="mk-atl" role="listbox" aria-label="Chọn người để gọi">
                    {atList.map((s, i) => (
                      <button
                        key={s.id} type="button" role="option" aria-selected={i === atIdx}
                        className={`mk-atl-it${i === atIdx ? ' on' : ''}`}
                        onMouseDown={e => { e.preventDefault(); pickAt(s) }}
                        onMouseEnter={() => setAtIdx(i)}
                      >
                        <Avatar id={s.id} staff={staff} /> <b>{s.name}</b>
                      </button>
                    ))}
                  </div>
                )}
              </div>
              <button type="button" className="mk-btn pri" onClick={sendComment}>Gửi</button>
            </div>
          </div>
        </div>
        <div className="mk-dr-col">
          <div className="mk-meta">
            <span>Page</span>
            <select
              disabled={!ed} value={task.page}
              onChange={e => onUpdateTask(task.id, t => {
                const np = e.target.value
                const next = { ...t, page: np, team: PG[np].team }
                appendLog(next, m, `đổi page sang ${PG[np].name}`)
                return next
              })}
            >
              {PAGES.map(p => <option key={p.id} value={p.id}>{p.name}</option>)}
            </select>

            <span>Loại</span>
            <select
              disabled={!ed} value={task.type}
              onChange={e => onUpdateTask(task.id, t => {
                const nt = e.target.value
                const next = { ...t, type: nt, ...(nt === 'quay' && !t.shoot ? { shoot: { time: '09:00', place: '', equip: [] } } : {}) }
                appendLog(next, m, `đổi loại sang ${TYPES[nt]}`)
                return next
              })}
            >
              {Object.entries(TYPES).map(([k, v]) => <option key={k} value={k}>{v} · {K(state, k)} điểm</option>)}
            </select>

            <span>Người thực hiện</span>
            <div className="mk-chips">
              {staff.filter(s => (
                (s.real || s.role === 'prod' || s.role === 'ctv' || (FLEX.includes(task.page) && s.role === 'content')) &&
                (FLEX.includes(task.page) || s.team === task.team || s.team === 'ALL') &&
                (active(s) || task.who.includes(s.id))
              )).map(s => (
                <label key={s.id}>
                  <input
                    type="checkbox" disabled={!ed} checked={task.who.includes(s.id)}
                    onChange={e => onUpdateState(prev => {
                      const target = prev.tasks.find(x => x.id === task.id)
                      if (!target) return prev
                      const who = e.target.checked ? [...target.who, s.id] : target.who.filter(w => w !== s.id)
                      const next = { ...target, who }
                      appendLog(next, m, 'cập nhật người thực hiện')
                      const notes = e.target.checked ? appendNotify(prev.notes, m, prev.staff, s.id, `giao cho bạn "${target.title}"`, target.id) : prev.notes
                      return { ...prev, tasks: prev.tasks.map(x => (x.id === task.id ? next : x)), notes }
                    })}
                  />
                  {s.name}
                </label>
              ))}
            </div>

            <span>Content</span>
            <div>
              {FLEX.includes(task.page) ? (
                <>
                  <select
                    disabled={!ed} aria-label="Content" value={c || ''}
                    onChange={e => onUpdateState(prev => {
                      const target = prev.tasks.find(x => x.id === task.id)
                      if (!target) return prev
                      const val = e.target.value || null
                      const next = { ...target, contentBy: val }
                      appendLog(next, m, `đổi content: ${val ? nameOf(val, prev.staff) : 'không cần'}`)
                      const notes = val ? appendNotify(prev.notes, m, prev.staff, val, `gắn bạn làm content "${target.title}"`, target.id) : prev.notes
                      return { ...prev, tasks: prev.tasks.map(x => (x.id === task.id ? next : x)), notes }
                    })}
                  >
                    {staff.filter(s => s.role === 'content' && (active(s) || s.id === c)).map(s => (
                      <option key={s.id} value={s.id}>{fullOf(s)}</option>
                    ))}
                    <option value="">Không cần content</option>
                  </select>{' '}
                  <span className="mk-small mk-muted">page Dezon chọn linh hoạt</span>
                </>
              ) : c ? (
                <><Avatar id={c} staff={staff} /> {nameOf(c, staff)} <span className="mk-small mk-muted">tự gắn vào mọi task {TEAMN[task.team]}</span></>
              ) : '—'}
            </div>

            <span>{task.type === 'quay' ? 'Ngày quay' : 'Deadline gửi duyệt'}</span>
            {ed ? (
              <DatePicker
                value={task.dl}
                ariaLabel={task.type === 'quay' ? 'Ngày quay' : 'Deadline gửi duyệt'}
                onChange={val => {
                  if (!val) return
                  onUpdateTask(task.id, t => {
                    const next = { ...t, dl: val }
                    appendLog(next, m, `đổi deadline ${dm(val)}`)
                    return next
                  })
                }}
              />
            ) : (
              <span>{task.dl ? dm(task.dl) : '—'}</span>
            )}

            {task.type !== 'quay' && pub && (
              <>
                <span>Lịch đăng</span>
                <div className="mk-row">
                  {ed ? (
                    <div className="mk-dp-wrap">
                      <DatePicker
                        ariaLabel="Ngày đăng"
                        value={pub.d}
                        onChange={val => {
                          if (!val) return
                          onUpdateTask(task.id, t => {
                            const next = { ...t, pub: { ...pubOf(t), d: val } }
                            appendLog(next, m, `đổi lịch đăng ${dm(val)}`)
                            return next
                          })
                        }}
                      />
                    </div>
                  ) : (
                    <span>{pub.d ? dm(pub.d) : '—'}</span>
                  )}
                  <input
                    type="time" disabled={!ed} aria-label="Giờ đăng" value={pub.time || ''}
                    onChange={e => onUpdateTask(task.id, t => {
                      const next = { ...t, pub: { ...pubOf(t), time: e.target.value } }
                      appendLog(next, m, `đổi giờ đăng ${e.target.value}`)
                      return next
                    })}
                  />
                </div>
              </>
            )}

            <span>Người giao</span>
            <div className="mk-row" style={{ gap: 6 }}><Avatar id={task.by} staff={staff} /> {nameOf(task.by, staff)}</div>

            <span>Mô tả</span>
            <textarea
              rows={3} disabled={!ed && m !== c} value={task.desc || ''}
              onChange={e => onUpdateTask(task.id, t => ({ ...t, desc: e.target.value }))}
              onBlur={() => onUpdateTask(task.id, t => { const n = { ...t }; appendLog(n, m, 'sửa mô tả'); return n })}
            />
          </div>
          <div className="mk-box">
            <h3>Bấm giờ · tổng {dur(workMs(task))}{myMs.length ? ` · của tôi ${dur(workMs(task, m))}` : ''}</h3>
            {task.ses.length ? (
              <table className="mk-tbl">
                <tbody>
                  {task.ses.slice().reverse().map((x, i) => (
                    <tr key={i}>
                      <td><Avatar id={x.by} staff={staff} /> {nameOf(x.by, staff)}</td>
                      <td>{DOW[new Date(x.s).getDay()]} {dm(x.s)}</td>
                      <td>{hm(x.s)} – {x.e ? hm(x.e) : <span className="mk-run">đang chạy</span>}</td>
                      <td className="n">{dur((x.e || Date.now()) - x.s)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            ) : <p className="mk-small mk-muted" style={{ margin: 0 }}>Chưa ai bấm Bắt đầu.</p>}
          </div>
          <div className="mk-box">
            <h3>Chi phí phát sinh</h3>
            {task.costs.length ? (
              <table className="mk-tbl">
                <tbody>
                  {task.costs.map((co, i) => (
                    <tr key={i}>
                      <td>{co.label}</td>
                      <td className="n">{fmt(co.amt)} đ</td>
                      <td className="n">
                        {ed && (
                          <button
                            type="button" className="mk-btn sm"
                            onClick={() => onUpdateTask(task.id, t => {
                              const next = { ...t, costs: t.costs.filter((_, j) => j !== i) }
                              appendLog(next, m, 'xóa một khoản phát sinh')
                              return next
                            })}
                          >
                            Xóa
                          </button>
                        )}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            ) : <p className="mk-small mk-muted" style={{ margin: '0 0 8px' }}>Chưa có.</p>}
            {(ed || mine) && (
              <div className="mk-row" style={{ marginTop: 8 }}>
                <select value={costLbl} onChange={e => setCostLbl(e.target.value)}>
                  {COST_LABELS.map(l => <option key={l} value={l}>{l}</option>)}
                </select>
                <MoneyInput placeholder="Số tiền" value={costAmt} onChangeValue={setCostAmt} />
                <button
                  type="button" className="mk-btn sm"
                  onClick={() => {
                    if (!costAmt) return
                    onUpdateTask(task.id, t => {
                      const next = { ...t, costs: [...t.costs, { label: costLbl, amt: costAmt }] }
                      appendLog(next, m, `thêm phát sinh ${costLbl} ${fmt(costAmt)} đ`)
                      return next
                    })
                    setCostAmt(0)
                  }}
                >
                  Thêm
                </button>
              </div>
            )}
          </div>
          <details className="mk-box">
            <summary><b>Lịch sử hoạt động</b></summary>
            {task.log.slice().reverse().map((l, i) => (
              <div key={i} className="mk-small" style={{ marginTop: 6 }}>
                {dm(l.at)} {hm(l.at)} · <b>{nameOf(l.by, staff)}</b> {l.txt}
              </div>
            ))}
          </details>
        </div>
      </div>
    </aside>
  )
}
