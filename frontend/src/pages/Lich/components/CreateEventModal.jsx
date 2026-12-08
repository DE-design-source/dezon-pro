import { useEffect, useMemo, useRef, useState } from 'react'
import { EVENT_COLORS } from '../../../data/lichData'
import DatePicker from '../../../components/ui/DatePicker'
import { useWorkSession } from '../../../services/workSession'
import { busy as fetchBusy } from '../api'
import { uploadRaw, mediaUrl, DOC_MAX_MB } from '../../QS/api/files'
import { usePeople } from '../usePeople'
import { todayISO, hmToMin, minToHM } from '../lib/lichDate'
import GuestSchedulePanel, { busyBlocks } from './GuestSchedulePanel'
import Avatar, { EXTERNAL_COLOR, personColor } from './Avatar'

const EyeIcon = () => (
  <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z" /><circle cx="12" cy="12" r="3" /></svg>
)
const FileIcon = () => (
  <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z" /><polyline points="14 2 14 8 20 8" /></svg>
)
const CloseIcon = () => (
  <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.2" strokeLinecap="round" strokeLinejoin="round"><line x1="18" y1="6" x2="6" y2="18" /><line x1="6" y1="6" x2="18" y2="18" /></svg>
)
const ATT_MAX = 20 // = giới hạn tệp đính kèm / sự kiện của máy chủ (module calendar)
const ATT_ACCEPT = '.pdf,.png,.jpg,.jpeg,.webp,.gif,.dwg,.dxf,.skp,.zip,.rar,.7z,.doc,.docx,.xls,.xlsx,.ppt,.pptx,.mp4,.mov,.m4v' // = docExt của /upload/file
const fmtSize = n => (!(n > 0) ? '' : n < 1048576 ? Math.max(1, Math.round(n / 1024)) + ' KB' : (Math.round(n / 104857.6) / 10).toLocaleString('vi-VN') + ' MB')
const attOf = a => ({ name: String(a.name || ''), url: String(a.url || ''), size: Number(a.size) || 0 })
export const CAL_OPTIONS = [['me', 'Lịch của tôi'], ['qs', 'Lịch QS'], ['finance', 'Lịch Tài chính'], ['project', 'Lịch Dự án'], ['hr', 'Lịch nhân sự']]
const PERM_OPTIONS = [['invite', 'Mời người khác'], ['see_guests', 'Xem danh sách khách'], ['view_only', 'Chỉ xem sự kiện']]
const RECUR_OPTIONS = [['none', 'Không lặp lại'], ['daily', 'Hằng ngày'], ['weekly', 'Hằng tuần'], ['monthly', 'Hằng tháng']]
const EMAIL_RE = /^[^\s@]+@[^\s@]+\.[^\s@]+$/
export const MEET_URL_RE = /^https?:\/\/[^\s/?#]+\S*$/ // khớp reMeetURL của máy chủ (calendar/model.go)
/* So tên không phân biệt hoa thường và dấu tiếng Việt ("kien" khớp "Kiên") */
export const fold = s => String(s || '').trim().toLowerCase().normalize('NFD').replace(/[̀-ͯ]/g, '').replace(/đ/g, 'd')
const sameName = (a, b) => fold(a) === fold(b)
export const guestKey = g => (g.userId ? 'u:' + g.userId : 'x:' + fold(g.email || g.name))
/* Khách từ danh bạ (usePeople) / khách bên ngoài -> dạng dùng trong form */
export const fromPerson = p => ({ userId: String(p.id), name: p.name, email: p.email || '', color: personColor(String(p.id)) })
export function fromTyped(text) {
  const t = text.trim()
  return { name: t, email: EMAIL_RE.test(t) ? t : '', external: true, color: EXTERNAL_COLOR }
}
/* Khách gửi lên máy chủ: tài khoản trong công ty {userId}, khách ngoài {name, email} */
export const guestBody = g => (g.userId ? { userId: g.userId } : { name: g.name, email: g.email || '' })

/*
 * Modal "Tạo sự kiện" — luôn được mount để giữ các ô không bị mất khi lỡ bấm ra ngoài.
 * preset = { title, date, start, end, guests, calendar } (mở từ hộp tạo nhanh "Tùy chọn khác").
 * onCreate(body) trả Promise; lỗi máy chủ hiện ngay trong form, form không đóng.
 */
export default function CreateEventModal({ open, onClose, onCreate, onUpdate, editEvent = null, preset = null, defaultDate }) {
  const { me } = useWorkSession()
  const { people, loading: peopleLoading, error: peopleError } = usePeople()
  const [title, setTitle] = useState('')
  const [color, setColor] = useState('')
  const [guestPerm, setGuestPerm] = useState('invite')
  const [date, setDate] = useState(() => defaultDate || todayISO())
  const [start, setStart] = useState('09:00')
  const [end, setEnd] = useState('10:00')
  const [cal, setCal] = useState('me')
  const [allDay, setAllDay] = useState(false)
  const [recur, setRecur] = useState('none')
  const [meet, setMeet] = useState('none')
  const [meetUrl, setMeetUrl] = useState('') // link họp người dùng dán (máy chủ không tự sinh)
  const linkBad = meet !== 'none' && meetUrl.trim() !== '' && !MEET_URL_RE.test(meetUrl.trim())
  const [desc, setDesc] = useState('')
  const [guestQuery, setGuestQuery] = useState('')
  const [guests, setGuests] = useState([]) // [{userId?, name, email, external?, color}]
  const [room, setRoom] = useState('') // phòng / địa điểm họp, nhập tay
  const [newGuest, setNewGuest] = useState(null) // ô "Thêm khách mới" trong danh sách thả xuống: {name, email} | null
  const [suggestOpen, setSuggestOpen] = useState(false)
  const [attachments, setAttachments] = useState([]) // [{name, url, size}] đã tải lên kho tệp máy chủ
  const [uploading, setUploading] = useState(0) // số tệp đang tải lên
  const [attErrs, setAttErrs] = useState([]) // lỗi từng tệp
  const [photos, setPhotos] = useState({}) // ảnh tự chọn cho từng người (chỉ giữ trong phiên): { khoá: đường dẫn ảnh }
  const [saving, setSaving] = useState(false)
  const [err, setErr] = useState('')
  const [busyState, setBusyState] = useState({ date: '', byUser: null, loading: false, error: false })
  const [busySeq, setBusySeq] = useState(0)
  const photoInput = useRef(null)
  const photoFor = useRef(null)
  const attInput = useRef(null)
  const guestBox = useRef(null)
  const attCtl = useRef(new AbortController()) // huỷ các lượt tải lên dở khi xoá form (Hủy / lưu xong / mở sửa sự kiện khác)

  const meId = me && me.id != null ? String(me.id) : ''
  const meName = (people.find(p => String(p.id) === meId) || {}).name || (me && (me.hoTen || me.username)) || 'Tôi'

  /* Mỗi lần mở: có preset (từ tạo nhanh) thì điền sẵn; không thì lấy ngày đang xem trên lịch */
  useEffect(() => {
    if (!open) return
    setErr('')
    setSuggestOpen(false)
    if (editEvent) {
      const ev = editEvent
      setTitle(ev.title || '')
      setColor(ev.color || '')
      setGuestPerm(ev.guestPerm || 'invite')
      setDate(ev.occurrence || ev.date) // sự kiện lặp lại: dời ngày của lần này thì cả chuỗi dời theo (useCalendar.update)
      setAllDay(!!ev.allDay)
      setStart(ev.start || '09:00')
      setEnd(!ev.end ? '10:00' : ev.end === '24:00' ? '23:59' : ev.end)
      setCal(ev.calendar || 'me')
      setRecur(ev.recur || 'none')
      setMeet(ev.meet && ev.meet !== 'none' ? 'google' : 'none') // Lark Meeting đã bỏ: sự kiện cũ có link thì vẫn giữ link
      setMeetUrl(ev.meetUrl || '')
      setDesc(ev.description || '')
      setRoom(ev.room || '')
      setGuests((ev.guests || []).map(g => ({ userId: g.userId ? String(g.userId) : undefined, name: g.name, email: g.email || '', external: !!g.external, color: g.external ? EXTERNAL_COLOR : personColor(String(g.userId || g.name)) })))
      setGuestQuery('')
      stopUploads()
      setAttachments((ev.attachments || []).map(attOf))
      return
    }
    if (preset) {
      setTitle(preset.title || '')
      if (preset.date) setDate(preset.date)
      if (preset.start) setStart(preset.start)
      if (preset.end) setEnd(preset.end === '24:00' ? '23:59' : preset.end) // ô giờ không nhận 24:00
      setAllDay(false)
      setGuests(preset.guests || [])
      setCal(preset.calendar || 'me')
      setDesc(preset.description || '')
      setMeet(preset.meet || 'none')
      setMeetUrl(preset.meetUrl || '')
      setRoom(preset.room || '')
      stopUploads(); setAttachments([]) // sự kiện mới từ tạo nhanh: không mang tệp của bản nháp cũ
    } else if (defaultDate) {
      setDate(defaultDate)
    }
  }, [open, preset, editEvent]) // eslint-disable-line react-hooks/exhaustive-deps

  /* Lịch bận của mình + khách mời trong ngày đang chọn (busy chỉ trả khung giờ) */
  const busyIds = useMemo(() => [meId, ...guests.filter(g => g.userId).map(g => g.userId)].filter(Boolean), [meId, guests])
  const busyKey = busyIds.join(',')
  useEffect(() => {
    if (!open || !date || !busyIds.length) { setBusyState({ date: '', byUser: null, loading: false, error: false }); return undefined }
    const ctl = new AbortController()
    setBusyState(s => ({ ...s, loading: true, error: false }))
    fetchBusy(date, date, busyIds, ctl.signal).then(r => {
      if (ctl.signal.aborted) return
      const byUser = {}
      ;((r && r.busy) || []).forEach(b => { if (b.date === date) (byUser[String(b.userId)] = byUser[String(b.userId)] || []).push(b) })
      setBusyState({ date, byUser, loading: false, error: false })
    }).catch(() => {
      if (!ctl.signal.aborted) setBusyState({ date: '', byUser: null, loading: false, error: true })
    })
    return () => ctl.abort()
  }, [open, date, busyKey, busySeq]) // eslint-disable-line react-hooks/exhaustive-deps

  /* Chỉ dùng lịch bận của đúng ngày đang chọn (đổi ngày mà chưa tải xong thì chưa hiện, tránh cảnh báo sai) */
  const busyByUser = busyState.date === date ? busyState.byUser : null
  const startMin = allDay ? 0 : hmToMin(start)
  const endMin = allDay ? 24 * 60 : hmToMin(end)

  /* Cảnh báo trùng lịch với khách mời */
  const conflicts = useMemo(() => {
    if (!busyByUser) return []
    const list = []
    guests.forEach(g => {
      if (!g.userId) return
      busyBlocks(busyByUser[g.userId]).forEach(b => {
        if (startMin < b.end && b.start < endMin) {
          list.push(g.name + (b.start <= 0 && b.end >= 24 * 60 ? ' bận cả ngày' : ' đang bận ' + minToHM(b.start) + '–' + minToHM(b.end)))
        }
      })
    })
    return list
  }, [busyByUser, guests, startMin, endMin])

  function resetForm() {
    setTitle('')
    setGuests([])
    setGuestQuery('')
    setAllDay(false)
    setMeet('none'); setMeetUrl('')
    setDesc('')
    setRoom(''); setNewGuest(null)
    setSuggestOpen(false)
    stopUploads(); setAttachments([])
    setColor('')
    setErr('')
    setRecur('none'); setCal('me'); setGuestPerm('invite')
    setStart('09:00'); setEnd('10:00')
  }
  /* Hủy: bỏ dữ liệu đang nhập. Bấm ra ngoài: chỉ đóng, giữ nguyên để mở lại nhập tiếp */
  function cancel() { if (saving) return; resetForm(); onClose() }
  function dismiss() { if (saving) return; if (editEvent) resetForm(); onClose() } // đang sửa: bấm ra ngoài là bỏ thay đổi, không giữ sang lần tạo mới

  function addGuest(g) {
    setGuests(prev => (prev.some(x => guestKey(x) === guestKey(g)) ? prev : [...prev, g]))
    setGuestQuery('') // danh sách vẫn mở để chọn tiếp nhiều người
  }

  /* Ô "Khách mời": gợi ý từ danh bạ công ty theo chữ đang gõ (bỏ dấu, tìm cả email); bấm vào ô khi chưa gõ thì gợi ý những người đầu danh bạ.
     Enter mời người gợi ý đầu tiên, không khớp ai thì mời đúng tên / email vừa gõ như một khách bên ngoài */
  const query = guestQuery.trim()
  const others = people.filter(p => String(p.id) !== meId)
  const invited = new Set(guests.map(guestKey))
  const suggestions = others
    .filter(p => !invited.has('u:' + p.id) && (!query || fold(p.name).includes(fold(query)) || fold(p.email).includes(fold(query))))
    .map(fromPerson)
  const canInviteTyped = query !== '' && !sameName(query, meName)
    && !others.some(p => sameName(p.name, query) || sameName(p.email, query)) && !invited.has(guestKey(fromTyped(query)))
  const showSuggest = suggestOpen
  /* "Thêm khách mới": người ngoài danh bạ công ty, nhập tên + email (email không bắt buộc, có thì phải đúng dạng) */
  const ngName = newGuest ? newGuest.name.trim() : ''
  const ngEmail = newGuest ? newGuest.email.trim() : ''
  const ngErr = !newGuest ? '' : !ngName ? 'Nhập tên khách' : ngEmail && !EMAIL_RE.test(ngEmail) ? 'Email chưa đúng dạng' : ''
  function addNewGuest() {
    if (ngErr) return
    addGuest({ name: ngName, email: ngEmail, external: true, color: EXTERNAL_COLOR })
    setNewGuest(null)
  }
  function inviteTyped() {
    if (suggestions.length) addGuest(suggestions[0])
    else if (canInviteTyped) addGuest(fromTyped(query))
  }
  /* Danh sách gợi ý đóng khi bấm ra ngoài ô Khách mời hoặc dời focus (Tab) ra ngoài */
  useEffect(() => {
    if (!suggestOpen) return undefined
    const onDown = e => { if (guestBox.current && !guestBox.current.contains(e.target)) { setSuggestOpen(false); setNewGuest(null) } }
    document.addEventListener('mousedown', onDown)
    document.addEventListener('focusin', onDown)
    return () => { document.removeEventListener('mousedown', onDown); document.removeEventListener('focusin', onDown) }
  }, [suggestOpen])

  /* Tài liệu đính kèm: tải từng tệp lên kho tệp máy chủ (/upload/file, tối đa DOC_MAX_MB / tệp), lỗi tệp nào báo tệp đó */
  function stopUploads() {
    attCtl.current.abort()
    attCtl.current = new AbortController()
    setUploading(0)
    setAttErrs([])
  }
  async function addFiles(fileList) {
    const files = Array.from(fileList || [])
    if (!files.length) return
    const room = Math.max(0, ATT_MAX - attachments.length - uploading)
    const take = files.slice(0, room)
    const errs = files.length > room ? ['Mỗi sự kiện đính kèm tối đa ' + ATT_MAX + ' tệp: bỏ qua ' + files.slice(room).map(f => f.name).join(', ') + '.'] : []
    setAttErrs(errs)
    if (!take.length) return
    const ctl = attCtl.current
    setUploading(n => n + take.length)
    for (const f of take) {
      try {
        const r = await uploadRaw(f, ctl.signal)
        if (ctl.signal.aborted) return
        if (r && r.url) setAttachments(prev => [...prev, attOf({ name: f.name, url: r.url, size: f.size })])
        else setAttErrs(prev => [...prev, 'Không tải được "' + f.name + '".'])
      } catch (e) {
        if (ctl.signal.aborted) return
        setAttErrs(prev => [...prev, 'Không tải được "' + f.name + '": ' + ((e && e.message) || 'lỗi không rõ') + '.'])
      } finally {
        if (!ctl.signal.aborted) setUploading(n => Math.max(0, n - 1))
      }
    }
  }
  const removeAttachment = i => setAttachments(prev => prev.filter((_, j) => j !== i))

  /* Bấm avatar ở danh sách khách để chọn ảnh từ máy (chỉ giữ trong phiên làm việc) */
  const withPhoto = p => ({ ...p, avatar: photos[guestKey(p)] || p.avatar })
  function pickPhoto(p) {
    photoFor.current = guestKey(p)
    photoInput.current.click()
  }
  function onPhoto(e) {
    const file = e.target.files[0]
    e.target.value = ''
    if (!file) return
    const k = photoFor.current
    setPhotos(prev => {
      if (prev[k]) URL.revokeObjectURL(prev[k])
      return { ...prev, [k]: URL.createObjectURL(file) }
    })
  }

  async function submit() {
    if (saving) return
    if (uploading > 0) { setErr('Đang tải tệp đính kèm lên, chờ xong rồi lưu.'); return }
    const t = title.trim()
    if (!t) { setErr('Nhập tiêu đề sự kiện.'); return }
    if (!date) { setErr('Chọn ngày diễn ra sự kiện.'); return }
    if (!allDay && (!start || !end)) { setErr('Nhập giờ bắt đầu và giờ kết thúc.'); return }
    if (!allDay && endMin <= startMin) { setErr('Giờ kết thúc phải sau giờ bắt đầu.'); return }
    const link = meet === 'none' ? '' : meetUrl.trim()
    if (link && !MEET_URL_RE.test(link)) { setErr('Link họp phải bắt đầu bằng http:// hoặc https://'); return }
    const body = {
      title: t, description: desc.trim(), date,
      start: allDay ? '' : start, end: allDay ? '' : end, allDay,
      color, calendar: cal, recur, meet, meetUrl: link, room: room.trim(), guestPerm,
      guests: guests.map(guestBody),
      attachments: attachments.map(attOf),
    }
    setSaving(true); setErr('')
    try {
      if (editEvent) {
        const patch = { ...body }
        if (JSON.stringify(body.attachments) === JSON.stringify((editEvent.attachments || []).map(attOf))) delete patch.attachments // PATCH chỉ gửi khi đổi danh sách tệp
        await onUpdate(editEvent, patch)
      } else {
        await onCreate(body)
      }
      resetForm()
      onClose()
    } catch (e2) {
      setErr((e2 && e2.message) || (editEvent ? 'Không lưu được thay đổi. Thử lại sau.' : 'Không tạo được sự kiện. Thử lại sau.'))
    } finally {
      setSaving(false)
    }
  }

  const host = withPhoto({ userId: meId, name: meName, color: 'var(--primary)' })
  const shownGuests = guests.map(withPhoto)

  return (
    <div className={`lc-cal-modal-overlay${open ? ' open' : ''}`} onClick={e => { if (e.target === e.currentTarget) dismiss() }}>
      <div className="lc-cal-modal-box" role="dialog" aria-label={editEvent ? 'Sửa sự kiện' : 'Tạo sự kiện'}>
        <h3 style={{ fontSize: 13, fontWeight: 700, color: 'var(--text-muted)', marginBottom: 14, textTransform: 'uppercase', letterSpacing: '.04em' }}>{editEvent ? 'Sửa sự kiện' : 'Tạo sự kiện'}</h3>
        <div className="lc-cal-modal-field" style={{ marginBottom: 10 }}>
          <input type="text" placeholder="Thêm tiêu đề" value={title} onChange={e => setTitle(e.target.value)} style={{ border: 'none', background: 'transparent', padding: '4px 0', fontSize: 21, fontWeight: 700, fontFamily: "var(--app-font, 'Montserrat'), ui-sans-serif, system-ui, -apple-system, 'Segoe UI', Roboto, Helvetica, Arial, sans-serif", color: 'var(--text)' }} />
        </div>
        <div className="lc-cal-modal-field" style={{ marginBottom: 18 }}>
          <label>Màu sự kiện</label>
          <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap' }}>
            {EVENT_COLORS.map(c => (
              <div key={c.color} className={`lc-ev-color-dot${color === c.color ? ' active' : ''}`} data-color={c.color} style={{ '--dot-c': c.dot || c.color }} title={c.title} onClick={() => setColor(c.color)} />
            ))}
          </div>
        </div>
        <div className="lc-cal-modal-cols">
          <div className="lc-cal-modal-col">
            <div className="lc-cal-modal-field">
              <label>Quyền của khách</label>
              <select value={guestPerm} onChange={e => setGuestPerm(e.target.value)}>
                {PERM_OPTIONS.map(([v, l]) => <option key={v} value={v}>{l}</option>)}
              </select>
            </div>
            <div className="lc-cal-modal-field">
              <label style={{ display: 'flex', alignItems: 'center', gap: 6 }}><svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><circle cx="12" cy="12" r="10" /><polyline points="12 6 12 12 16 14" /></svg>Ngày</label>
              <DatePicker className="lc-cal-dp" value={date} onChange={setDate} ariaLabel="Ngày diễn ra" />
            </div>
            <div className="lc-cal-modal-row">
              <div className="lc-cal-modal-field">
                <label>Bắt đầu</label>
                <input type="time" value={start} onChange={e => setStart(e.target.value)} disabled={allDay} />
              </div>
              <div className="lc-cal-modal-field">
                <label>Kết thúc</label>
                <input type="time" value={end} onChange={e => setEnd(e.target.value)} disabled={allDay} />
              </div>
            </div>
            <div className="lc-cal-modal-field">
              <label>Lịch</label>
              <select value={cal} onChange={e => setCal(e.target.value)}>
                {CAL_OPTIONS.map(([v, l]) => <option key={v} value={v}>{l}</option>)}
              </select>
            </div>
            <div className="lc-cal-modal-row" style={{ alignItems: 'center', marginBottom: 14 }}>
              <label style={{ display: 'flex', alignItems: 'center', gap: 7, fontSize: 12.5, color: 'var(--text)', cursor: 'pointer' }}>
                <input type="checkbox" checked={allDay} onChange={e => setAllDay(e.target.checked)} /> Cả ngày
              </label>
              <span style={{ fontSize: 12.5, color: 'var(--text-muted)', fontWeight: 600 }}>GMT+7</span>
              <select value={recur} onChange={e => setRecur(e.target.value)} style={{ flex: 1 }} aria-label="Lặp lại">
                {RECUR_OPTIONS.map(([v, l]) => <option key={v} value={v}>{l}</option>)}
              </select>
            </div>
            <div className="lc-cal-modal-field">
              <label>Cuộc họp video</label>
              <div className="lc-meet-provider-row">
                {[['none', 'Không có link họp'], ['google', 'Google Meet']].map(([k, l]) => (
                  <button key={k} type="button" className={`lc-meet-provider-btn${meet === k ? ' selected' : ''}`} onClick={() => setMeet(k)}>{l}</button>
                ))}
              </div>
              {meet !== 'none' && (
                <>
                  <div className={`lc-meet-link-input${linkBad ? ' bad' : ''}`}>
                    <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" style={{ flex: 'none' }}><path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71" /><path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71" /></svg>
                    <input type="text" inputMode="url" maxLength={1000} placeholder="Dán link họp, vd https://meet.google.com/abc-defg-hij" aria-label="Link họp"
                      aria-invalid={linkBad || undefined} value={meetUrl} onChange={e => setMeetUrl(e.target.value)} />
                  </div>
                  {linkBad && <div className="lc-meet-link-err" role="alert">Link họp phải bắt đầu bằng http:// hoặc https:// (vd https://meet.google.com/abc-defg-hij)</div>}
                </>
              )}
            </div>
            <div className="lc-cal-modal-field">
              <label>Mô tả</label>
              <textarea className="lc-cal-modal-desc" rows={3} maxLength={5000} placeholder="Nội dung, chuẩn bị trước buổi họp..." value={desc} onChange={e => setDesc(e.target.value)} />
            </div>
          </div>
          <div className="lc-cal-modal-col">
            <div className="lc-cal-modal-field">
              <label>Khách mời</label>
              <div className="lc-ev-guest-search" ref={guestBox}>
                <div className="lc-ev-guest-inrow">
                  <input
                    type="text" placeholder="Tìm người trong công ty hoặc nhập email" value={guestQuery}
                    role="combobox" aria-expanded={showSuggest} aria-autocomplete="list"
                    onChange={e => { setGuestQuery(e.target.value); setSuggestOpen(true) }}
                    onKeyDown={e => {
                      if (e.key === 'Enter' && query) { e.preventDefault(); inviteTyped() }
                      else if (e.key === 'ArrowDown' && !suggestOpen) { e.preventDefault(); setSuggestOpen(true) }
                      else if (e.key === 'Escape' && suggestOpen) { e.preventDefault(); e.stopPropagation(); setSuggestOpen(false); setNewGuest(null) }
                    }}
                  />
                  <button type="button" className={`lc-ev-guest-toggle${suggestOpen ? ' on' : ''}`} title={suggestOpen ? 'Đóng danh sách' : 'Mở danh sách để chọn khách'}
                    aria-label={suggestOpen ? 'Đóng danh sách khách' : 'Mở danh sách để chọn khách'} aria-expanded={suggestOpen}
                    onClick={() => { setSuggestOpen(o => !o); setNewGuest(null) }}>
                    <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><polyline points="6 9 12 15 18 9" /></svg>
                  </button>
                </div>
                {showSuggest && (
                  <div className="lc-ev-guest-suggest" role="listbox">
                    {suggestions.map(p => (
                      <button key={p.userId} type="button" role="option" aria-selected={false} onClick={() => addGuest(p)}>
                        <Avatar person={withPhoto(p)} /><span className="lc-name">{p.name}</span>{p.email && <span className="lc-ev-guest-mail">{p.email}</span>}
                      </button>
                    ))}
                    {!suggestions.length && !canInviteTyped && (
                      <div className="lc-ev-guest-none">{peopleLoading ? 'Đang tải danh bạ…' : query ? 'Không thấy ai khớp "' + query + '"' : 'Đã mời hết người trong công ty'}</div>
                    )}
                    {canInviteTyped && (
                      <button type="button" role="option" aria-selected={false} onClick={() => addGuest(fromTyped(query))}>
                        <span className="lc-avatar" style={{ background: EXTERNAL_COLOR }}>+</span><span className="lc-name">Mời “{query}”</span><span className="lc-ext-tag">Bên ngoài</span>
                      </button>
                    )}
                    <div className="lc-ev-guest-new">
                      {!newGuest ? (
                        <button type="button" className="lc-ev-guest-newbtn" onClick={() => setNewGuest({ name: query && !EMAIL_RE.test(query) ? query : '', email: EMAIL_RE.test(query) ? query : '' })}>
                          <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><line x1="12" y1="5" x2="12" y2="19" /><line x1="5" y1="12" x2="19" y2="12" /></svg>
                          Thêm khách mới
                        </button>
                      ) : (
                        <div className="lc-ev-guest-newform">
                          <input type="text" placeholder="Tên khách" value={newGuest.name} maxLength={200} autoFocus
                            onChange={e => setNewGuest(g => ({ ...g, name: e.target.value }))}
                            onKeyDown={e => { if (e.key === 'Enter') { e.preventDefault(); addNewGuest() } }} />
                          <input type="email" placeholder="Email (không bắt buộc)" value={newGuest.email} maxLength={200}
                            onChange={e => setNewGuest(g => ({ ...g, email: e.target.value }))}
                            onKeyDown={e => { if (e.key === 'Enter') { e.preventDefault(); addNewGuest() } }} />
                          {ngErr && (ngName || ngEmail) ? <div className="lc-ev-guest-newerr">{ngErr}</div> : null}
                          <div className="lc-ev-guest-newacts">
                            <button type="button" className="lc-cal-modal-btn cancel" onClick={() => setNewGuest(null)}>Hủy</button>
                            <button type="button" className="lc-cal-modal-btn submit" disabled={!!ngErr} onClick={addNewGuest}>Thêm</button>
                          </div>
                        </div>
                      )}
                    </div>
                  </div>
                )}
              </div>
              <div style={{ fontSize: 11.5, fontWeight: 600, color: 'var(--text-muted)', margin: '6px 0 4px' }}>Khách ({1 + guests.length})</div>
              <div style={{ display: 'flex', flexDirection: 'column', gap: 4, marginBottom: 10 }}>
                <input ref={photoInput} type="file" accept="image/*" onChange={onPhoto} style={{ display: 'none' }} />
                {/* Người tạo sự kiện luôn có sẵn trong danh sách, đánh dấu tích xanh để phân biệt với khách mời */}
                <div className="lc-ev-guest-row" style={{ '--row-c': host.color, '--row-tint': 'var(--primary-tint)' }}>
                  <Avatar person={host} className="lc-avatar pick" title="Bấm để chọn ảnh" onClick={() => pickPhoto(host)}><span className="lc-ok">✓</span></Avatar><span className="lc-name">{host.name}</span>
                  <span className="lc-icon-btn-sm static" title="Người tổ chức"><svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><path d="M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2" /><circle cx="9" cy="7" r="4" /><polyline points="16 11 18 13 22 9" /></svg></span>
                  <span className="lc-icon-btn-sm static" title="Hiện trên lịch"><EyeIcon /></span>
                </div>
                {shownGuests.map(g => (
                  <div key={guestKey(g)} className="lc-ev-guest-row" style={{ '--row-c': g.color, '--row-tint': g.color + '1c' }}>
                    <Avatar person={g} className="lc-avatar pick" title="Bấm để chọn ảnh" onClick={() => pickPhoto(g)} /><span className="lc-name" title={g.email || g.name}>{g.name}</span>{g.external && <span className="lc-ext-tag">Bên ngoài</span>}
                    <button type="button" className="lc-icon-btn-sm" title={'Bỏ mời ' + g.name} aria-label={'Bỏ mời ' + g.name} onClick={() => setGuests(prev => prev.filter(x => guestKey(x) !== guestKey(g)))}><CloseIcon /></button>
                  </div>
                ))}
              </div>
              {peopleError ? (
                <div className="lc-ev-people-note">Không tải được danh bạ công ty. Vẫn mời được khách bằng email.</div>
              ) : peopleLoading ? (
                <div className="lc-ev-people-note">Đang tải danh bạ…</div>
              ) : null}
            </div>
            <div className={`lc-ev-conflict-warning${conflicts.length ? ' show' : ''}`}>
              {conflicts.length > 0 && <>
                <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><path d="M12 9v4" /><path d="M10.29 3.86 1.82 18a2 2 0 0 0 1.71 3h16.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0Z" /><path d="M12 17h.01" /></svg>
                <div><strong>Trùng lịch với khách mời:</strong>{conflicts.map(c => <span key={c}><br />{c}</span>)}</div>
              </>}
            </div>
            <div className="lc-cal-modal-field">
              <label htmlFor="lc-ev-room">Phòng / địa điểm họp</label>
              <input id="lc-ev-room" type="text" maxLength={200} placeholder="Nhập phòng họp hoặc địa điểm (không bắt buộc)" value={room} onChange={e => setRoom(e.target.value)} />
            </div>
            <div className="lc-cal-modal-field">
              <label>Tài liệu đính kèm{attachments.length ? ' (' + attachments.length + ')' : ''}</label>
              {attachments.length > 0 && (
                <div className="lc-att-list">
                  {attachments.map((a, i) => (
                    <div key={a.url + i} className="lc-att-item">
                      <span className="lc-att-icon"><FileIcon /></span>
                      <a className="lc-att-name" href={mediaUrl(a.url)} target="_blank" rel="noopener noreferrer" title={'Mở ' + a.name}>{a.name}</a>
                      {a.size > 0 && <span className="lc-att-size">{fmtSize(a.size)}</span>}
                      <button type="button" className="lc-att-del" title={'Bỏ tệp ' + a.name} aria-label={'Bỏ tệp ' + a.name} onClick={() => removeAttachment(i)}><CloseIcon /></button>
                    </div>
                  ))}
                </div>
              )}
              <input ref={attInput} type="file" multiple accept={ATT_ACCEPT} style={{ display: 'none' }} onChange={e => { addFiles(e.target.files); e.target.value = '' }} />
              <button type="button" className="lc-att-add" onClick={() => attInput.current && attInput.current.click()} disabled={attachments.length + uploading >= ATT_MAX}>
                <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><path d="M21.44 11.05l-9.19 9.19a6 6 0 0 1-8.49-8.49l9.19-9.19a4 4 0 0 1 5.66 5.66l-9.2 9.19a2 2 0 0 1-2.83-2.83l8.49-8.48" /></svg>
                {uploading > 0 ? 'Đang tải lên ' + uploading + ' tệp…' : 'Đính kèm tài liệu'}
              </button>
              <div className="lc-att-hint">PDF, ảnh, Word, Excel, PowerPoint, DWG, SKP, ZIP, video · tối đa {DOC_MAX_MB}MB / tệp, {ATT_MAX} tệp / sự kiện</div>
              {attErrs.map((m, i) => <div key={i} className="lc-att-err" role="alert">{m}</div>)}
            </div>
          </div>
        </div>
        {err && <div className="lc-cal-modal-err" role="alert">{err}</div>}
        <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 8, marginTop: 6 }}>
          <button type="button" className="lc-cal-modal-btn cancel" onClick={cancel} disabled={saving}>Hủy</button>
          <button type="button" className="lc-cal-modal-btn submit" onClick={submit} disabled={saving || uploading > 0} title={uploading > 0 ? 'Chờ tải xong tệp đính kèm' : undefined}>{saving ? 'Đang lưu…' : editEvent ? 'Lưu thay đổi' : 'Tạo sự kiện'}</button>
        </div>
      </div>
      {/* Bảng so lịch luôn hiện cạnh form (cột của mình trước, mời thêm khách thì thêm cột) để khung không nhảy khi thêm người */}
      <GuestSchedulePanel
        date={date} onDate={setDate}
        host={host} guests={shownGuests} busyByUser={busyByUser}
        startMin={allDay ? 8 * 60 : startMin} endMin={allDay ? 22 * 60 : endMin}
        conflict={conflicts.length > 0}
        loading={busyState.loading} error={busyState.error} onRetry={() => setBusySeq(n => n + 1)}
      />
    </div>
  )
}
