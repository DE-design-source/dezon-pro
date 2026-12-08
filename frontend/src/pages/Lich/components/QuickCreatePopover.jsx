import { useEffect, useLayoutEffect, useRef, useState } from 'react'
import { GRID_HEIGHT } from '../../../data/lichData'
import DatePicker from '../../../components/ui/DatePicker'
import { useWorkSession } from '../../../services/workSession'
import { usePeople } from '../usePeople'
import { minToHM, minToTop, topToMin } from '../lib/lichDate'
import { CAL_OPTIONS, fold, guestKey, fromPerson, fromTyped, guestBody, MEET_URL_RE } from './CreateEventModal'
import Avatar from './Avatar'

const ic = { width: 16, height: 16, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', strokeWidth: 2, strokeLinecap: 'round', strokeLinejoin: 'round' }
const SLOT_MIN = 30
const DAY_MIN = 24 * 60
const TIMES = Array.from({ length: DAY_MIN / SLOT_MIN + 1 }, (_, i) => i * SLOT_MIN) // 00:00 ... 24:00
/* Danh sách giờ luôn chứa giá trị đang chọn (khối kéo trên lưới có thể lệch mốc 30 phút) */
const withValue = (list, v) => (list.includes(v) ? list : [...list, v].sort((a, b) => a - b))

/*
 * Hộp tạo nhanh khi bấm / kéo vào khoảng trống của lưới Tuần / Ngày.
 * slot = { date, top, height, rect, title } (rect: vị trí khối "Sự kiện mới" trên màn hình để đặt hộp bên cạnh).
 * onChange(patch) cập nhật khối trên lưới khi đổi ngày / giờ / tiêu đề; onSave(body) trả Promise;
 * onMore mở form đầy đủ với dữ liệu đang nhập.
 */
export default function QuickCreatePopover({ slot, onChange, onClose, onSave, onMore }) {
  const { me } = useWorkSession()
  const { people } = usePeople()
  const popRef = useRef(null)
  const titleRef = useRef(null)
  const [pos, setPos] = useState({ left: -9999, top: 0 })
  const [title, setTitle] = useState(slot.title || '')
  const [guests, setGuests] = useState([]) // [{userId?, name, email, external?, color}]
  const [gq, setGq] = useState('')
  const [meet, setMeet] = useState('none')
  const [meetUrl, setMeetUrl] = useState('')
  const [room, setRoom] = useState('')
  const [desc, setDesc] = useState('')
  const [cal, setCal] = useState('me')
  const [saving, setSaving] = useState(false)
  const [err, setErr] = useState('')

  const startMin = Math.round(topToMin(slot.top))
  const endMin = Math.min(DAY_MIN, Math.round(topToMin(slot.top + slot.height)))

  useLayoutEffect(() => {
    const pop = popRef.current
    const r = slot.rect
    const pw = pop.offsetWidth, ph = pop.offsetHeight
    let left = r.right + 10
    if (left + pw > window.innerWidth - 10) left = Math.max(10, r.left - pw - 10)
    const top = Math.min(Math.max(10, r.top - 40), window.innerHeight - ph - 10)
    setPos({ left, top })
  }, [slot.rect])

  useEffect(() => { titleRef.current && titleRef.current.focus() }, [])

  /* Esc hoặc bấm ra ngoài (không phải khối "Sự kiện mới") thì đóng; đang lưu thì giữ */
  useEffect(() => {
    if (saving) return undefined
    const down = e => { if (popRef.current && !popRef.current.contains(e.target) && !e.target.closest('.lc-draft')) onClose() }
    const esc = e => { if (e.key === 'Escape' && !document.querySelector('.dp-pop')) onClose() }
    document.addEventListener('mousedown', down)
    document.addEventListener('keydown', esc)
    return () => { document.removeEventListener('mousedown', down); document.removeEventListener('keydown', esc) }
  }, [onClose, saving])

  function setStart(m) {
    const dur = Math.max(SLOT_MIN, endMin - startMin)
    const s = Math.min(m, DAY_MIN - SLOT_MIN)
    const e = Math.min(DAY_MIN, s + dur)
    onChange({ top: minToTop(s), height: Math.min(GRID_HEIGHT, minToTop(e)) - minToTop(s) })
  }
  function setEnd(m) {
    if (m <= startMin) return
    onChange({ height: minToTop(m) - slot.top })
  }

  const meId = me && me.id != null ? String(me.id) : ''
  const q = gq.trim()
  const invited = new Set(guests.map(guestKey))
  const suggest = q
    ? people.filter(p => String(p.id) !== meId && !invited.has('u:' + p.id) && (fold(p.name).includes(fold(q)) || fold(p.email).includes(fold(q)))).slice(0, 5).map(fromPerson)
    : []
  const addGuest = g => { if (!invited.has(guestKey(g))) setGuests(prev => [...prev, g]); setGq('') }
  /* Enter: mời người gợi ý đầu tiên; không khớp ai mà gõ email thì mời như khách bên ngoài */
  function onGuestKey(e) {
    if (e.key !== 'Enter' || !q) return
    e.preventDefault()
    if (suggest.length) addGuest(suggest[0])
    else if (fromTyped(q).email) addGuest(fromTyped(q))
  }

  const start = minToHM(startMin), end = minToHM(endMin)
  const link = meet === 'none' ? '' : meetUrl.trim()
  const preset = () => ({ title: title.trim(), date: slot.date, start, end, guests, calendar: cal, description: desc, meet, meetUrl: link, room })
  async function save() {
    if (saving) return
    if (!(endMin > startMin)) { setErr('Giờ kết thúc phải sau giờ bắt đầu.'); return }
    if (link && !MEET_URL_RE.test(link)) { setErr('Link họp phải bắt đầu bằng http:// hoặc https://'); return }
    setSaving(true); setErr('')
    try {
      await onSave({
        title: title.trim() || 'Sự kiện mới', description: desc.trim(), date: slot.date, start, end, allDay: false,
        color: '', calendar: cal, recur: 'none', meet, meetUrl: link, room: room.trim(), guestPerm: 'invite', guests: guests.map(guestBody),
      })
      onClose()
    } catch (e) {
      setErr((e && e.message) || 'Không lưu được sự kiện. Thử lại sau.')
      setSaving(false)
    }
  }

  return (
    <div ref={popRef} className="lc-qc" role="dialog" aria-label="Tạo nhanh sự kiện" style={{ left: pos.left + 'px', top: pos.top + 'px' }}>
      <button type="button" className="lc-qc-expand" title="Mở form đầy đủ" aria-label="Mở form đầy đủ" onClick={() => onMore(preset())}>
        <svg {...ic} width="14" height="14"><polyline points="15 3 21 3 21 9" /><polyline points="9 21 3 21 3 15" /><line x1="21" y1="3" x2="14" y2="10" /><line x1="3" y1="21" x2="10" y2="14" /></svg>
      </button>
      <input ref={titleRef} className="lc-qc-title" placeholder="Thêm tiêu đề" value={title} maxLength={300}
        onChange={e => { setTitle(e.target.value); onChange({ title: e.target.value }) }}
        onKeyDown={e => { if (e.key === 'Enter') { e.preventDefault(); save() } }} />

      <div className="lc-qc-row">
        <svg {...ic}><path d="M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2" /><circle cx="9" cy="7" r="4" /><path d="M22 21v-2a4 4 0 0 0-3-3.87" /><path d="M16 3.13a4 4 0 0 1 0 7.75" /></svg>
        <div className="lc-qc-guests">
          {guests.map(g => (
            <span key={guestKey(g)} className="lc-qc-chip" title={g.email || g.name}><Avatar person={g} />{g.name}
              <button type="button" title={'Bỏ mời ' + g.name} aria-label={'Bỏ mời ' + g.name} onClick={() => setGuests(prev => prev.filter(x => guestKey(x) !== guestKey(g)))}>×</button>
            </span>
          ))}
          <input placeholder={guests.length ? '' : 'Thêm người trong công ty hoặc email'} value={gq} onChange={e => setGq(e.target.value)} onKeyDown={onGuestKey} />
          {suggest.length > 0 && (
            <div className="lc-qc-suggest">
              {suggest.map(p => <button key={p.userId} type="button" onClick={() => addGuest(p)}><Avatar person={p} />{p.name}</button>)}
            </div>
          )}
        </div>
      </div>

      <div className="lc-qc-row">
        <svg {...ic}><circle cx="12" cy="12" r="10" /><polyline points="12 6 12 12 16 14" /></svg>
        <div className="lc-qc-time">
          <DatePicker className="lc-qc-dp" value={slot.date} onChange={iso => onChange({ date: iso })} ariaLabel="Ngày" />
          <select value={startMin} onChange={e => setStart(parseInt(e.target.value, 10))} aria-label="Giờ bắt đầu">
            {withValue(TIMES.slice(0, -1), startMin).map(m => <option key={m} value={m}>{minToHM(m)}</option>)}
          </select>
          <span>–</span>
          <select value={endMin} onChange={e => setEnd(parseInt(e.target.value, 10))} aria-label="Giờ kết thúc">
            {withValue(TIMES, endMin).filter(m => m > startMin).map(m => <option key={m} value={m}>{minToHM(m)}</option>)}
          </select>
        </div>
      </div>

      <div className="lc-qc-row">
        <svg {...ic}><polygon points="23 7 16 12 23 17 23 7" /><rect x="1" y="5" width="15" height="14" rx="2" ry="2" /></svg>
        <select className="lc-qc-plain" value={meet} onChange={e => setMeet(e.target.value)} aria-label="Cuộc họp video">
          <option value="none">Không có link họp</option>
          <option value="google">Google Meet</option>
        </select>
      </div>
      {meet !== 'none' && (
        <div className="lc-qc-row">
          <svg {...ic}><path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71" /><path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71" /></svg>
          <input className="lc-qc-plain" type="url" maxLength={1000} placeholder="Dán link họp (https://...)" aria-label="Link họp" value={meetUrl} onChange={e => setMeetUrl(e.target.value)} />
        </div>
      )}

      <div className="lc-qc-row">
        <svg {...ic}><path d="M3 21h18" /><path d="M5 21V7l8-4v18" /><path d="M19 21V11l-6-4" /></svg>
        <input className="lc-qc-plain" placeholder="Thêm phòng / địa điểm" value={room} maxLength={200} onChange={e => setRoom(e.target.value)} aria-label="Phòng / địa điểm họp" />
      </div>

      <div className="lc-qc-row">
        <svg {...ic}><line x1="17" y1="10" x2="3" y2="10" /><line x1="21" y1="6" x2="3" y2="6" /><line x1="21" y1="14" x2="3" y2="14" /><line x1="17" y1="18" x2="3" y2="18" /></svg>
        <input className="lc-qc-plain" placeholder="Thêm mô tả" value={desc} maxLength={5000} onChange={e => setDesc(e.target.value)} />
      </div>

      <div className="lc-qc-row">
        <svg {...ic}><rect x="3" y="4" width="18" height="18" rx="2" ry="2" /><line x1="16" y1="2" x2="16" y2="6" /><line x1="8" y1="2" x2="8" y2="6" /><line x1="3" y1="10" x2="21" y2="10" /></svg>
        <select className="lc-qc-plain" value={cal} onChange={e => setCal(e.target.value)} aria-label="Lịch">
          {CAL_OPTIONS.map(([v, l]) => <option key={v} value={v}>{l}</option>)}
        </select>
      </div>

      {err && <div className="lc-qc-err" role="alert">{err}</div>}
      <div className="lc-qc-foot">
        <button type="button" className="lc-qc-more" onClick={() => onMore(preset())} disabled={saving}>Tùy chọn khác</button>
        <span className="lc-qc-sp" />
        <button type="button" className="lc-cal-modal-btn cancel" onClick={onClose} disabled={saving}>Hủy</button>
        <button type="button" className="lc-cal-modal-btn submit" onClick={save} disabled={saving}>{saving ? 'Đang lưu…' : 'Lưu'}</button>
      </div>
    </div>
  )
}
