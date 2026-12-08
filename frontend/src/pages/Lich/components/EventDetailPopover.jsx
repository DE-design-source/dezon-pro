import { forwardRef, useLayoutEffect, useRef, useState, useImperativeHandle } from 'react'
import { useNavigate } from 'react-router-dom'
import { CAL_COLOR_VARS } from '../../../data/lichData'
import { safeUrl_ } from '../../QS/lib/format'
import { mediaUrl } from '../../QS/api/files'
import { parseISO, fmtDayMonth } from '../lib/lichDate'
import { evKey } from '../useCalendar'
import { CAL_OPTIONS } from './CreateEventModal'
import Avatar, { EXTERNAL_COLOR } from './Avatar'

const ic = { width: 15, height: 15, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', strokeWidth: 2, strokeLinecap: 'round', strokeLinejoin: 'round' }
const ic16 = { ...ic, width: 16, height: 16 }
const SALES_STATUS = { planned: 'Đã lên lịch', done: 'Đã xong', cancelled: 'Đã huỷ' }
const DOW_LONG = ['Chủ nhật', 'Thứ Hai', 'Thứ Ba', 'Thứ Tư', 'Thứ Năm', 'Thứ Sáu', 'Thứ Bảy']
const RECUR_LABEL = { daily: 'Lặp lại hằng ngày', weekly: 'Lặp lại hằng tuần', monthly: 'Lặp lại hằng tháng' }
const CAL_LABEL = { ...Object.fromEntries(CAL_OPTIONS), sales: 'Lịch hẹn Kinh doanh' }
const RESP_LABEL = { yes: 'Có', no: 'Không', maybe: 'Có thể', pending: 'Đang đợi' }
/* Số avatar khách hiện ở hàng thu gọn, phần còn lại gộp vào ô "+N" */
const STACK_MAX = 5

function GuestAvatar({ g }) {
  const person = { userId: g.userId, name: g.name, color: g.external ? EXTERNAL_COLOR : undefined }
  return <Avatar person={person} className="lc-evd-avatar" title={g.name + ' · ' + (RESP_LABEL[g.response] || RESP_LABEL.pending)}>{g.response === 'yes' && <span className="lc-ok">✓</span>}</Avatar>
}

/* Màu của sự kiện: màu tự chọn, không có thì theo lịch */
export function eventColor(ev) {
  if (ev.color) return ev.color
  const c = CAL_COLOR_VARS[ev.calendar]
  if (c) return c[0]
  return ev.source === 'sales' ? 'var(--finance)' : 'var(--primary)'
}

function metaOf(ev) {
  const iso = ev.occurrence || ev.date
  const day = iso ? DOW_LONG[parseISO(iso).getDay()] + ', ' + fmtDayMonth(iso) + '/' + iso.slice(0, 4) : ''
  const time = ev.allDay || !ev.start ? 'Cả ngày' : ev.start + (ev.end ? ' – ' + ev.end : '') + ' (GMT+7)'
  return [day, time, RECUR_LABEL[ev.recur]].filter(Boolean).join(' · ')
}

/*
 * Popover chi tiết sự kiện (bấm vào 1 sự kiện trên lưới).
 * detail = { ev, rect }: ev là object sự kiện của máy chủ (source "calendar" | "sales").
 * onDelete(ev) / onRespond(ev, response) trả Promise; lỗi hiện ngay trong popover.
 */
const EventDetailPopover = forwardRef(function EventDetailPopover({ detail, onClose, onDelete, onRespond, onEdit, canEdit = true }, ref) {
  const navigate = useNavigate()
  const popRef = useRef(null)
  const [pos, setPos] = useState({ left: 0, top: 0 })
  const [rsvp, setRsvp] = useState('')
  const [guestsOpen, setGuestsOpen] = useState(false)
  const [askDelete, setAskDelete] = useState(false)
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState('')
  const [copied, setCopied] = useState(false)
  useImperativeHandle(ref, () => popRef.current)

  const ev = detail ? detail.ev : null

  /* Mỗi lần mở (sự kiện khác / bấm lại): lấy trả lời hiện tại của mình, bỏ trạng thái của lần mở trước.
     Danh sách sự kiện tải lại (detail mới, cùng rect) thì giữ nguyên câu lỗi, hộp hỏi xoá... */
  const openRect = detail ? detail.rect : null
  const openId = ev ? ev.id + '|' + (ev.occurrence || ev.date) : ''
  useLayoutEffect(() => {
    if (!ev) return
    setRsvp(ev.myResponse || '')
    setGuestsOpen(false)
    setAskDelete(false); setBusy(false); setErr(''); setCopied(false)
  }, [openRect, openId]) // eslint-disable-line react-hooks/exhaustive-deps

  /* Đổi nội dung (danh sách khách, hỏi xoá, câu lỗi) làm đổi chiều cao nên phải canh lại vị trí */
  /* Đặt hộp ngay cạnh khối sự kiện đang hiện (tìm lại theo data-evkey), đi theo khi cuộn lưới / đổi cỡ cửa sổ */
  const evk = ev ? evKey(ev) : ''
  useLayoutEffect(() => {
    if (!detail) return undefined
    function place() {
      const pop = popRef.current
      if (!pop) return
      const el = evk && document.querySelector('[data-evkey="' + (window.CSS && CSS.escape ? CSS.escape(evk) : evk) + '"]')
      const r = el ? el.getBoundingClientRect() : detail.rect
      const pw = pop.offsetWidth, ph = pop.offsetHeight
      let left = r.right + 8
      if (left + pw > window.innerWidth - 10) left = Math.max(10, r.left - pw - 8)
      const top = Math.min(Math.max(10, r.top), window.innerHeight - ph - 10)
      setPos(p => (p.left === left && p.top === top ? p : { left, top }))
    }
    place()
    let raf = 0
    const onMove = () => { cancelAnimationFrame(raf); raf = requestAnimationFrame(place) }
    window.addEventListener('scroll', onMove, true)
    window.addEventListener('resize', onMove)
    return () => { cancelAnimationFrame(raf); window.removeEventListener('scroll', onMove, true); window.removeEventListener('resize', onMove) }
  }, [detail, evk, guestsOpen, askDelete, err])

  if (!ev) return <div ref={popRef} className="lc-evd-popover" />

  const isSales = ev.source === 'sales'
  const color = eventColor(ev)
  const guests = ev.guests || []
  const files = (ev.attachments || []).map(f => ({ ...f, href: safeUrl_(mediaUrl(f.url)) })).filter(f => f.href && f.href !== '#')
  const canSeeGuests = ev.mine || ev.guestPerm !== 'view_only'
  const count = k => guests.filter(g => (g.response || 'pending') === k).length
  const summary = ['yes', 'no', 'maybe', 'pending'].filter(k => count(k)).map(k => count(k) + ' ' + RESP_LABEL[k].toLowerCase()).join(', ')
  const meetHref = ev.meetUrl ? safeUrl_(/^https?:/i.test(ev.meetUrl) ? ev.meetUrl : 'https://' + ev.meetUrl) : ''
  const canDelete = !!onDelete && !isSales && !!ev.mine // chỉ người tạo xoá được (máy chủ kiểm lại)
  const canEditEv = !!onEdit && canEdit && !isSales && !!ev.mine && ev.canEdit !== false // chỉ người tạo sửa được
  const isGuest = !isSales && !ev.mine && ev.myResponse !== '' && ev.myResponse != null

  async function doDelete() {
    setBusy(true); setErr('')
    try {
      await onDelete(ev)
      onClose()
    } catch (e) {
      setErr((e && e.message) || 'Không xoá được sự kiện. Thử lại sau.')
      setBusy(false)
    }
  }
  async function respond(k) {
    if (busy || k === rsvp) return
    const prev = rsvp
    setRsvp(k); setBusy(true); setErr('')
    try {
      await onRespond(ev, k)
    } catch (e) {
      setRsvp(prev)
      setErr((e && e.message) || 'Không gửi được trả lời. Thử lại sau.')
    } finally {
      setBusy(false)
    }
  }
  function copyLink() {
    if (!navigator.clipboard) return
    navigator.clipboard.writeText(ev.meetUrl).then(() => setCopied(true)).catch(() => {})
  }
  function openLead() {
    onClose()
    navigate('/kinh-doanh?lead=' + encodeURIComponent(ev.leadId))
  }

  return (
    <div ref={popRef} className="lc-evd-popover open" role="dialog" aria-label={'Chi tiết sự kiện ' + ev.title} style={{ left: pos.left + 'px', top: pos.top + 'px', '--ev-c': color }}>
      <div className="lc-evd-top">
        <div className="lc-evd-head-icons">
          {canEditEv && <button type="button" className="lc-evd-icon-btn" title={'Sửa sự kiện ' + ev.title} aria-label={'Sửa sự kiện ' + ev.title} disabled={busy} onClick={() => onEdit(ev)}><svg {...ic}><path d="M17 3a2.85 2.83 0 1 1 4 4L7.5 20.5 2 22l1.5-5.5Z" /></svg></button>}
          {canDelete && <button type="button" className="lc-evd-icon-btn" title={'Xóa sự kiện ' + ev.title} aria-label={'Xóa sự kiện ' + ev.title} disabled={busy} onClick={() => setAskDelete(true)}><svg {...ic}><polyline points="3 6 5 6 21 6" /><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2" /></svg></button>}
          <button type="button" className="lc-evd-icon-btn" title="Đóng" aria-label="Đóng" onClick={onClose}><svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.2" strokeLinecap="round" strokeLinejoin="round"><line x1="18" y1="6" x2="6" y2="18" /><line x1="6" y1="6" x2="18" y2="18" /></svg></button>
        </div>
        <div className="lc-evd-title-row">
          <span className="lc-evd-color-dot" style={{ background: color }} />
          <span className="lc-evd-title">{ev.title}</span>
        </div>
        <div className="lc-evd-meta">{metaOf(ev)}</div>
        {askDelete && (
          <div className="lc-evd-confirm" role="alertdialog" aria-label="Xác nhận xóa">
            <div>Xóa sự kiện <b>{ev.title}</b>{ev.recur && ev.recur !== 'none' ? ' (cả chuỗi lặp lại)' : ''}? Khách mời sẽ không còn thấy sự kiện này.</div>
            <div className="lc-evd-confirm-acts">
              <button type="button" className="lc-cal-modal-btn cancel" disabled={busy} onClick={() => setAskDelete(false)}>Hủy</button>
              <button type="button" className="lc-cal-modal-btn danger" disabled={busy} onClick={doDelete}>{busy ? 'Đang xóa…' : 'Xóa'}</button>
            </div>
          </div>
        )}
      </div>
      <div className="lc-evd-body">
        {isSales && (
          <div className="lc-evd-row">
            <span className="lc-ic"><svg {...ic16}><path d="M20 7H4a2 2 0 0 0-2 2v10a2 2 0 0 0 2 2h16a2 2 0 0 0 2-2V9a2 2 0 0 0-2-2z" /><path d="M16 21V5a2 2 0 0 0-2-2h-4a2 2 0 0 0-2 2v16" /></svg></span>
            <div style={{ flex: 1, minWidth: 0 }}>
              <div className="lc-evd-lead">{ev.leadName || 'Khách hàng'}{ev.status && <span className="lc-evd-status">{SALES_STATUS[ev.status] || ev.status}</span>}</div>
              {ev.leadId != null && ev.leadId !== '' && <button type="button" className="lc-evd-video-btn" style={{ marginTop: 6 }} onClick={openLead}>Mở khách hàng</button>}
            </div>
          </div>
        )}
        {meetHref && (
          <div className="lc-evd-row">
            <span className="lc-ic"><svg {...ic16}><path d="M23 7l-7 5 7 5V7z" /><rect x="1" y="5" width="15" height="14" rx="2" ry="2" /></svg></span>
            <div style={{ flex: 1, minWidth: 0 }}>
              <a className="lc-evd-video-btn" href={meetHref} target="_blank" rel="noopener noreferrer">Bắt đầu cuộc họp video</a>
              <div className="lc-evd-link" title={ev.meetUrl}>{copied ? 'Đã sao chép link' : ev.meetUrl}</div>
            </div>
            <button type="button" className="lc-evd-copy-btn" title="Sao chép link họp" aria-label="Sao chép link họp" onClick={copyLink}>
              <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><rect x="9" y="9" width="13" height="13" rx="2" /><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1" /></svg>
            </button>
          </div>
        )}
        {(ev.room || ev.place) && (
          <div className="lc-evd-row center">
            <span className="lc-ic"><svg {...ic16}><path d="M21 10c0 7-9 13-9 13s-9-6-9-13a9 9 0 0 1 18 0z" /><circle cx="12" cy="10" r="3" /></svg></span>
            <span>{[ev.room, ev.place].filter(Boolean).join(' · ')}</span>
          </div>
        )}
        {ev.description && (
          <div className="lc-evd-row">
            <span className="lc-ic"><svg {...ic16}><line x1="17" y1="10" x2="3" y2="10" /><line x1="21" y1="6" x2="3" y2="6" /><line x1="21" y1="14" x2="3" y2="14" /><line x1="17" y1="18" x2="3" y2="18" /></svg></span>
            <div className="lc-evd-desc">{ev.description}</div>
          </div>
        )}
        {files.length > 0 && (
          <div className="lc-evd-row">
            <span className="lc-ic"><svg {...ic16}><path d="M21.44 11.05l-9.19 9.19a6 6 0 0 1-8.49-8.49l9.19-9.19a4 4 0 0 1 5.66 5.66l-9.2 9.19a2 2 0 0 1-2.83-2.83l8.49-8.48" /></svg></span>
            <div style={{ flex: 1, minWidth: 0 }}>
              <div className="lc-evd-att-head">Tài liệu ({files.length})</div>
              <div className="lc-evd-att-list">
                {files.map((f, i) => (
                  <a key={f.url + i} className="lc-evd-att" href={f.href} target="_blank" rel="noopener noreferrer" title={'Mở ' + f.name}>
                    <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z" /><polyline points="14 2 14 8 20 8" /></svg>
                    <span className="lc-evd-att-name">{f.name}</span>
                  </a>
                ))}
              </div>
            </div>
          </div>
        )}
        {ev.createdByName && (
          <div className="lc-evd-row center">
            <span className="lc-ic"><svg {...ic16}><path d="M20 21v-2a4 4 0 0 0-4-4H8a4 4 0 0 0-4 4v2" /><circle cx="12" cy="7" r="4" /></svg></span>
            <div style={{ flex: 1, display: 'flex', alignItems: 'center', gap: 10, minWidth: 0 }}>
              <Avatar person={{ userId: ev.createdBy, name: ev.createdByName }} className="lc-evd-avatar"><span className="lc-ok">✓</span></Avatar>
              <span>{ev.createdByName}{ev.mine && ' (bạn)'}<span className="lc-evd-organizer-tag">{isSales ? 'Người tạo lịch hẹn' : 'Người tổ chức'}</span></span>
            </div>
          </div>
        )}
        {guests.length > 0 && canSeeGuests && (
          <div className="lc-evd-row">
            <span className="lc-ic"><svg {...ic16}><path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2" /><circle cx="9" cy="7" r="4" /><path d="M23 21v-2a4 4 0 0 0-3-3.87" /><path d="M16 3.13a4 4 0 0 1 0 7.75" /></svg></span>
            <div style={{ flex: 1, minWidth: 0 }}>
              {/* Bấm để mở / thu gọn danh sách tên khách */}
              <button type="button" className={`lc-evd-guest-head${guestsOpen ? ' open' : ''}`} aria-expanded={guestsOpen} onClick={() => setGuestsOpen(o => !o)}>
                <span>{guests.length + ' khách'}</span>
                <svg {...ic16}><polyline points="6 9 12 15 18 9" /></svg>
              </button>
              <div className="lc-evd-guest-summary">{summary}</div>
              {guestsOpen ? (
                <div className="lc-evd-guest-list">
                  {guests.map((g, i) => (
                    <div key={(g.userId || g.email || g.name) + i} className="lc-evd-guest-row">
                      <GuestAvatar g={g} />
                      <span className="lc-name" title={g.email || g.name}>{g.name}{g.external && <span className="lc-ext-tag">Bên ngoài</span>}</span>
                      <span className={`lc-evd-resp ${g.response || 'pending'}`}>{RESP_LABEL[g.response] || RESP_LABEL.pending}</span>
                    </div>
                  ))}
                </div>
              ) : (
                <div className="lc-evd-guest-stack">
                  {guests.slice(0, STACK_MAX).map((g, i) => <GuestAvatar key={(g.userId || g.email || g.name) + i} g={g} />)}
                  {guests.length > STACK_MAX && <span className="lc-evd-avatar more">+{guests.length - STACK_MAX}</span>}
                </div>
              )}
            </div>
          </div>
        )}
        <div className="lc-evd-row center">
          <span className="lc-ic"><svg {...ic16}><rect x="3" y="4" width="18" height="18" rx="2" ry="2" /><line x1="16" y1="2" x2="16" y2="6" /><line x1="8" y1="2" x2="8" y2="6" /><line x1="3" y1="10" x2="21" y2="10" /></svg></span>
          <span>{CAL_LABEL[ev.calendar] || 'Lịch của tôi'}</span>
        </div>
        {err && <div className="lc-evd-err" role="alert">{err}</div>}
        {isGuest && onRespond && (
          <div className="lc-evd-rsvp-row" role="group" aria-label="Trả lời lời mời">
            {[['yes', 'Có'], ['no', 'Không'], ['maybe', 'Có thể']].map(([k, l]) => (
              <button key={k} type="button" className={`lc-evd-rsvp-btn ${k}${rsvp === k ? ' active' : ''}`} disabled={busy} aria-pressed={rsvp === k} onClick={() => respond(k)}>{l}</button>
            ))}
          </div>
        )}
      </div>
    </div>
  )
})

export default EventDetailPopover
