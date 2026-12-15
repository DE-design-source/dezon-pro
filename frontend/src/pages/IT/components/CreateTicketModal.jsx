import { useEffect, useRef, useState } from 'react'
import { initials } from '../../../data/hrData'
import DatePicker from '../../../components/ui/DatePicker'
import { useWorkSession } from '../../../services/workSession'
import { PRIO_LABEL, PRIO_COLOR, TICKET_CATEGORIES } from '../../../data/itData'
import ItConfirm from './ItConfirm'

const norm = t => t.normalize('NFD').replace(/[̀-ͯ]/g, '').replace(/đ/gi, 'd').toLowerCase()
const PRIOS = ['urgent', 'high', 'medium', 'low']
const DEFAULT_ROLES = [
  { key: 'lead', label: 'Lãnh đạo phê duyệt', hint: 'Duyệt & theo dõi yêu cầu' },
  { key: 'coord', label: 'Điều phối', hint: 'Phân công, đôn đốc tiến độ' },
  { key: 'exec', label: 'Nhân sự thực thi', hint: 'Trực tiếp xử lý' },
]
const AV = ['#2E7DD6', '#0E9F9A', '#8B3FD9', '#D9822B', '#C2185B', '#1E8E5A']
const avatarColor = k => AV[[...String(k || '')].reduce((h, ch) => h + ch.charCodeAt(0), 0) % AV.length]
const deptLabel = e => e.department || (e.it ? 'IT' : 'Khác')
const roleLabel = e => (e.dev ? 'Dev' : e.mod ? 'Mod' : e.role === 'admin' ? 'Admin' : e.role === 'super' ? 'Super Admin' : e.role === 'subadmin' ? 'Admin phụ (cũ)' : e.it ? 'Phòng IT' : 'Nhân viên')

const Avatar = ({ e, size = 22 }) => <span className="it-av" style={{ background: avatarColor(e.username), width: size, height: size, fontSize: size * 0.38, borderWidth: 0 }}>{initials(e.name)}</span>

/* Chọn nhiều người (tìm theo tên, tài khoản, phòng ban); value = mảng username */
function PeoplePick({ people, value, onChange, placeholder }) {
  const personOf = u => people.find(e => e.username === u)
  const [q, setQ] = useState('')
  const [open, setOpen] = useState(false)
  const [hi, setHi] = useState(0)
  const t = norm(q.trim())
  const list = people.filter(e => !value.includes(e.username) && (!t || norm(`${e.name} ${e.username} ${e.department || ''}`).includes(t))).slice(0, 8)
  const add = e => { if (!e) return; onChange([...value, e.username]); setQ(''); setHi(0) }
  return (
    <div className="it-pick">
      {value.map(id => { const e = personOf(id); return e && (
        <span key={id} className="it-pick-chip"><Avatar e={e} size={18} />{e.name}<button type="button" onClick={() => onChange(value.filter(x => x !== id))} title={`Bỏ ${e.name}`} aria-label={`Bỏ ${e.name}`}>✕</button></span>
      ) })}
      <span className="it-pick-in">
        <input value={q} placeholder={value.length ? '+ Thêm…' : placeholder} onFocus={() => setOpen(true)} onBlur={() => setOpen(false)}
          onChange={e => { setQ(e.target.value); setOpen(true); setHi(0) }}
          onKeyDown={e => {
            if (e.key === 'ArrowDown') { e.preventDefault(); setHi(h => Math.min(h + 1, list.length - 1)) }
            else if (e.key === 'ArrowUp') { e.preventDefault(); setHi(h => Math.max(h - 1, 0)) }
            else if (e.key === 'Enter') { e.preventDefault(); add(list[hi]) }
            else if (e.key === 'Backspace' && !q && value.length) onChange(value.slice(0, -1))
          }} />
        {open && (
          <div className="it-pick-list" onMouseDown={e => e.preventDefault()}>
            {list.length === 0 && <div className="it-pick-empty">Không tìm thấy nhân sự</div>}
            {list.map((e, i) => (
              <button type="button" key={e.username} className={i === hi ? 'hi' : ''} onMouseEnter={() => setHi(i)} onClick={() => add(e)}>
                <Avatar e={e} size={24} /><span><b>{e.name}</b><em>{roleLabel(e)} · {deptLabel(e)} · {e.username}</em></span>
              </button>
            ))}
          </div>
        )}
      </span>
    </div>
  )
}

/* Bảng nhập thông tin yêu cầu hỗ trợ IT */
/* staff: [{username, name, department, role, it}] từ listStaff() (trang IT tải sẵn).
   onCreate(data) trả Promise: xong thì trang đóng bảng; lỗi thì hiện thông báo trong bảng, giữ nguyên nội dung đã nhập.
   data = {issue, desc, images: [{name, url, file}], priority, category, deadline (yyyy-mm-dd | ''), requester, requesterUsername,
   roles: [{label, people: [tên], peopleUsers: [{name, username}]}]} */
export default function CreateTicketModal({ open, onClose, onCreate, staff = [] }) {
  const { me } = useWorkSession()
  const meUser = me?.username || ''
  // tài khoản đang đăng nhập luôn chọn được (kể cả khi chưa có trong danh sách, vd quản trị hệ thống)
  const people = meUser && !staff.some(e => e.username === meUser)
    ? [{ username: meUser, name: me?.hoTen || meUser, department: '', role: me?.role || '' }, ...staff]
    : staff
  const personOf = u => people.find(e => e.username === u)
  const blank = () => ({ title: '', desc: '', images: [], priority: 'medium', category: 'hardware', deadline: '', requester: meUser ? [meUser] : [], roles: DEFAULT_ROLES.map(r => ({ ...r, people: [] })) })
  const [f, setF] = useState(blank)
  const [err, setErr] = useState('')
  const [busy, setBusy] = useState(false)
  const [newRole, setNewRole] = useState(null) // tên vai trò đang thêm
  const [askClose, setAskClose] = useState(false) // đang nhập dở mà đóng: hỏi lại
  const [dropOn, setDropOn] = useState(false)
  const fileRef = useRef(null)
  const set = patch => { setErr(''); setF(x => ({ ...x, ...patch })) }
  const dirty = !!(f.title.trim() || f.desc.trim() || f.images.length || f.deadline || f.roles.some(r => r.people.length))
  const requestClose = () => { if (busy) return; if (dirty) setAskClose(true); else onClose() }
  const closeRef = useRef(requestClose)
  closeRef.current = requestClose

  useEffect(() => { if (open) { setF(blank()); setErr(''); setNewRole(null); setBusy(false); setAskClose(false) } }, [open]) // eslint-disable-line react-hooks/exhaustive-deps
  useEffect(() => {
    if (!open) return
    const onKey = e => { if (e.key === 'Escape') closeRef.current() }
    document.addEventListener('keydown', onKey)
    return () => document.removeEventListener('keydown', onKey)
  }, [open])
  if (!open) return null

  const addFiles = files => {
    const imgs = [...files].filter(x => x.type.startsWith('image/')).map(x => ({ name: x.name || 'anh-dan.png', url: URL.createObjectURL(x), size: x.size, file: x }))
    if (imgs.length) set({ images: [...f.images, ...imgs].slice(0, 8) })
    return imgs.length
  }
  // dán ảnh chụp màn hình (Ctrl/⌘+V) ở bất kỳ đâu trong hộp; chữ thì dán bình thường
  const onPaste = e => { const fs = e.clipboardData?.files; if (fs && fs.length && addFiles(fs)) e.preventDefault() }
  const setRole = (i, patch) => set({ roles: f.roles.map((r, j) => (j === i ? { ...r, ...patch } : r)) })
  const addRole = () => { if (!newRole?.trim()) return; set({ roles: [...f.roles, { key: 'c' + Date.now(), label: newRole.trim(), custom: true, people: [] }] }); setNewRole(null) }
  function submit() {
    if (busy) return
    if (!f.title.trim()) { setErr('Nhập tiêu đề yêu cầu'); return }
    const req = personOf(f.requester[0])
    if (!req) { setErr('Chọn người yêu cầu'); return }
    const roles = f.roles.filter(r => r.people.length).map(r => {
      const users = r.people.map(personOf).filter(Boolean).map(e => ({ name: e.name, username: e.username }))
      return { label: r.label, people: users.map(u => u.name), peopleUsers: users }
    })
    setBusy(true)
    Promise.resolve(onCreate({
      issue: f.title.trim(), desc: f.desc.trim(), images: f.images, priority: f.priority, category: f.category,
      deadline: f.deadline || '', requester: req.name, requesterUsername: req.username, roles,
    })).catch(e => setErr('Không tạo được yêu cầu: ' + ((e && e.message) || 'lỗi không xác định') + '. Nội dung vẫn giữ nguyên, bấm Tạo yêu cầu để thử lại.')).finally(() => setBusy(false))
  }
  const titleErr = err && !f.title.trim()

  return (
    <div className="it-ov it-z" onMouseDown={e => { if (e.target === e.currentTarget) requestClose() }}>
      <div className="it-ct" role="dialog" aria-modal="true" aria-labelledby="it-ct-title" onPaste={onPaste}>
        <div className="it-ct-head">
          <div><h3 id="it-ct-title">Tạo yêu cầu hỗ trợ</h3><p>Gửi tới phòng IT · người được giao nhận thông báo ngay</p></div>
          <button type="button" className="it-x" onClick={requestClose} title="Đóng (Esc)" aria-label="Đóng hộp tạo yêu cầu">
            <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round"><path d="M18 6 6 18M6 6l12 12" /></svg>
          </button>
        </div>

        <div className="it-ct-body">
          <div className="it-ct-col">
            <label className="it-fld">
              <span>Tiêu đề <b>*</b></span>
              <input autoFocus value={f.title} placeholder="VD: Máy in phòng kế toán không in được" maxLength={300} onChange={e => set({ title: e.target.value })} className={titleErr ? 'err' : ''} aria-invalid={titleErr || undefined} />
              {titleErr && <span className="it-fld-err">Nhập tiêu đề để phòng IT biết vấn đề là gì.</span>}
            </label>
            <label className="it-fld">
              <span>Mô tả</span>
              <textarea rows={6} value={f.desc} placeholder="Vấn đề gì, xảy ra lúc nào, ở máy / trang nào, thông báo lỗi hiện ra…" onChange={e => set({ desc: e.target.value })} />
            </label>
            <div className="it-fld">
              <span>Ảnh đính kèm <small>{f.images.length}/8</small></span>
              <div className={`it-drop${dropOn ? ' on' : ''}`} role="button" tabIndex={0} onClick={() => fileRef.current?.click()}
                onKeyDown={e => { if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); fileRef.current?.click() } }}
                onDragOver={e => { e.preventDefault(); setDropOn(true) }} onDragLeave={() => setDropOn(false)}
                onDrop={e => { e.preventDefault(); setDropOn(false); addFiles(e.dataTransfer.files) }}>
                <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><rect x="3" y="3" width="18" height="18" rx="2" /><circle cx="8.5" cy="8.5" r="1.5" /><path d="m21 15-5-5L5 21" /></svg>
                <span>Kéo thả ảnh, <b>chọn ảnh</b>, hoặc Ctrl+V dán ảnh chụp màn hình</span>
                <input ref={fileRef} type="file" accept="image/*" multiple hidden onChange={e => { addFiles(e.target.files); e.target.value = '' }} />
              </div>
              {f.images.length > 0 && (
                <div className="it-thumbs">
                  {f.images.map((im, i) => (
                    <span key={im.url} className="it-thumb" title={im.name}>
                      <img src={im.url} alt={im.name} />
                      <button type="button" onClick={() => set({ images: f.images.filter((_, j) => j !== i) })} title={`Bỏ ảnh ${im.name}`} aria-label={`Bỏ ảnh ${im.name}`}>✕</button>
                    </span>
                  ))}
                </div>
              )}
            </div>
          </div>

          <div className="it-ct-col it-ct-side">
            <div className="it-fld">
              <span>Mức độ</span>
              <div className="it-opts" role="radiogroup" aria-label="Mức độ">
                {PRIOS.map(p => <button type="button" key={p} role="radio" aria-checked={f.priority === p} className={`it-opt${f.priority === p ? ' on' : ''}`} style={{ '--c': PRIO_COLOR[p] }} onClick={() => set({ priority: p })}><i />{PRIO_LABEL[p]}</button>)}
              </div>
            </div>
            <div className="it-fld">
              <span>Hạng mục</span>
              <div className="it-opts" role="radiogroup" aria-label="Hạng mục">
                {TICKET_CATEGORIES.map(([k, l]) => <button type="button" key={k} role="radio" aria-checked={f.category === k} className={`it-opt${f.category === k ? ' on' : ''}`} onClick={() => set({ category: k })}>{l}</button>)}
              </div>
            </div>
            <div className="it-fld">
              <span>Deadline dự kiến</span>
              <DatePicker value={f.deadline} onChange={v => set({ deadline: v || '' })} clearable ariaLabel="Deadline dự kiến" className="it-ct-date" />
            </div>
            <div className="it-fld">
              <span>Người yêu cầu <b>*</b></span>
              <PeoplePick people={people} value={f.requester} onChange={v => set({ requester: v.slice(-1) })} placeholder="Chọn người yêu cầu" />
            </div>
          </div>

          <div className="it-fld it-ct-full">
            <span>Nhân sự liên quan <small>người được chọn nhận thông báo</small></span>
            <div className="it-roles">
              {f.roles.map((r, i) => (
                <div key={r.key} className="it-role">
                  <div className="it-role-n">
                    <b>{r.label}</b>{r.hint && <em>{r.hint}</em>}
                    {r.custom && <button type="button" onClick={() => set({ roles: f.roles.filter((_, j) => j !== i) })} title={`Bỏ vai trò ${r.label}`} aria-label={`Bỏ vai trò ${r.label}`}>✕</button>}
                  </div>
                  <PeoplePick people={people} value={r.people} onChange={v => setRole(i, { people: v })} placeholder="Tìm nhân sự…" />
                </div>
              ))}
              {newRole === null
                ? <button type="button" className="it-addrole" onClick={() => setNewRole('')}>+ Thêm vai trò</button>
                : (
                  <div className="it-role-new it-fld">
                    <input autoFocus value={newRole} placeholder="VD: Người theo dõi, Nhà cung cấp…" onChange={e => setNewRole(e.target.value)}
                      onKeyDown={e => { if (e.key === 'Enter') { e.preventDefault(); addRole() } if (e.key === 'Escape') { e.nativeEvent.stopImmediatePropagation(); setNewRole(null) } }} />
                    <button type="button" className="it-btn primary" disabled={!newRole.trim()} onClick={addRole}>Thêm</button>
                    <button type="button" className="it-btn" onClick={() => setNewRole(null)}>Huỷ</button>
                  </div>
                )}
            </div>
          </div>
        </div>

        <div className="it-foot">
          <span className={`it-foot-msg${err ? ' err' : ''}`} role={err ? 'alert' : undefined}>{err || 'Trường có dấu * là bắt buộc.'}</span>
          <button type="button" className="it-btn" onClick={requestClose} disabled={busy}>Huỷ</button>
          <button type="button" className="it-btn primary" onClick={submit} disabled={busy}>{busy ? 'Đang gửi…' : 'Tạo yêu cầu'}</button>
        </div>
      </div>
      {askClose && (
        <ItConfirm title="Bỏ yêu cầu đang nhập?" okLabel="Bỏ nội dung" cancelLabel="Tiếp tục nhập" danger
          onCancel={() => setAskClose(false)} onOk={() => { setAskClose(false); onClose() }}>
          Tiêu đề, mô tả, ảnh và người đã chọn sẽ mất, yêu cầu chưa được gửi.
        </ItConfirm>
      )}
    </div>
  )
}
