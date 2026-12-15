import { useEffect, useState } from 'react'
import * as L from '../state/chatLogic'
import { createGroup, searchByContact, startColleague, startDirect } from '../state/chatStore'
import { colleagues as fetchColleagues } from '../api/chatApi'
import { colorFor, errText, initials } from './shared'

const RELATION_TEXT = { friend: 'Bạn bè', outgoing: 'Đã gửi lời mời kết bạn', incoming: 'Đã gửi lời mời cho bạn', none: 'Chưa kết bạn', self: 'Bạn', blocked: 'Đã chặn' }

/* Hộp "Tin nhắn mới": nhắn 1-1 (chọn đồng nghiệp cùng công ty, bạn bè khác, hoặc tìm theo số điện thoại / email) /
   tạo nhóm (tên + chọn đồng nghiệp / bạn bè; máy chủ chỉ cho thêm người đã là bạn, đồng nghiệp được kết bạn sẵn).
   Đồng nghiệp = nhân viên đang hoạt động cùng công ty Dezon Pro (GET /chat/colleagues); ai chưa vào Chat lần nào
   vẫn nhắn được (POST /chat/colleagues/:qs_user_id/direct tạo sẵn tài khoản chat cho họ).
   Bạn bè khác cũng lấy từ đó: chỉ người còn tài khoản Dezon Pro (không hiện tài khoản chỉ có số điện thoại / email hay tài khoản đã xoá).
   onOpened(id) -> Chat.jsx mở hội thoại vừa tạo / vừa tìm thấy. */
export default function NewChatDialog({ initialTab = 'direct', onClose, onOpened }) {
  const [tab, setTab] = useState(initialTab)
  const [q, setQ] = useState('')
  const [found, setFound] = useState(undefined) // undefined: chưa tìm; null: không thấy; User
  const [name, setName] = useState('')
  const [picked, setPicked] = useState(() => new Set())
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState('')

  // undefined: đang tải; null: lỗi; {list, notJoined, friends}
  const [mates, setMates] = useState(undefined)
  const [mateErr, setMateErr] = useState('')
  const [tryN, setTryN] = useState(0)            // bấm Thử lại -> tải lại đồng nghiệp

  useEffect(() => {
    let live = true
    setMates(undefined)
    fetchColleagues()
      .then(r => { if (live) setMates({ list: (r && r.colleagues) || [], notJoined: (r && r.not_joined) || [], friends: (r && r.friends) || [] }) })
      .catch(e => { if (live) { setMates(null); setMateErr(errText(e)) } })
    return () => { live = false }
  }, [tryN])
  useEffect(() => {
    const onKey = e => { if (e.key === 'Escape') onClose() }
    document.addEventListener('keydown', onKey)
    return () => document.removeEventListener('keydown', onKey)
  }, [onClose])

  const t = q.trim().toLowerCase()
  const hit = f => !t || f.display_name.toLowerCase().includes(t) || (f.phone && (f.phone.includes(t) || L.formatPhone(f.phone).replace(/\s/g, '').includes(t.replace(/\s/g, ''))))
    || (f.email && String(f.email).toLowerCase().includes(t)) || (f.department && f.department.toLowerCase().includes(t))
  const mateIds = new Set(mates ? mates.list.map(m => m.id) : [])
  const fid = found ? found.id : null           // người vừa tìm thấy đã hiện ở trên: không hiện lại trong danh sách
  const colleagues = mates ? mates.list.filter(m => m.id !== fid && hit(m)) : []
  const notJoined = mates ? mates.notJoined.filter(m => !t || m.name.toLowerCase().includes(t) || (m.department && m.department.toLowerCase().includes(t))) : []
  const friendsOut = mates ? mates.friends : []
  const others = friendsOut.filter(f => !mateIds.has(f.id) && f.id !== fid && hit(f))
  // tạo nhóm: chỉ người đã là bạn (đồng nghiệp trước, rồi bạn bè khác)
  const pickable = (mates ? mates.list.filter(hit) : []).filter(m => m.relation === 'friend').concat(friendsOut.filter(f => !mateIds.has(f.id) && hit(f)))
  const loading = mates === undefined
  const nameColor = n => colorFor(Array.from(String(n)).reduce((h, c) => (h * 31 + c.charCodeAt(0)) | 0, 7))
  const mateText = m => (m.relation === 'blocked' ? RELATION_TEXT.blocked : m.department || 'Đồng nghiệp')
  const isEmail = L.looksLikeEmail(q)
  const target = isEmail ? L.normalizeEmail(q) : L.normalizePhone(q) // '' khi sai định dạng

  async function open(userId) {
    if (busy) return
    setBusy(true); setErr('')
    try { onOpened(await startDirect(userId)) } catch (e) { setErr(errText(e)); setBusy(false) }
  }

  // đồng nghiệp chưa vào Chat: máy chủ tạo sẵn tài khoản chat cho họ rồi mở hội thoại 1-1
  async function openMate(qsUserId) {
    if (busy) return
    setBusy(true); setErr('')
    try { onOpened(await startColleague(qsUserId)) } catch (e) { setErr(errText(e)); setBusy(false) }
  }

  async function search(e) {
    if (e) e.preventDefault()
    if (busy || !target) return
    setBusy(true); setErr('')
    try { setFound(await searchByContact(q)) } catch (x) { setErr(errText(x)) }
    setBusy(false)
  }

  async function create(e) {
    e.preventDefault()
    if (busy) return
    const n = name.trim()
    if (!n || n.length > L.MAX_GROUP_NAME) { setErr('Tên nhóm từ 1 đến 100 ký tự'); return }
    if (!picked.size) { setErr('Chọn ít nhất một người bạn'); return }
    setBusy(true); setErr('')
    try { onOpened(await createGroup(n, Array.from(picked))) } catch (x) { setErr(errText(x)); setBusy(false) }
  }

  const toggle = id => setPicked(s => { const n = new Set(s); if (n.has(id)) n.delete(id); else n.add(id); return n })

  const userRow = (u, onClick, right, sub) => (
    <div key={u.id} className={'ch-ct-row' + (onClick ? '' : ' off')} onClick={onClick}>
      <span className="ch-ct-av" style={{ width: 36, height: 36, background: colorFor(u.id), fontSize: 12 }}>{initials(u.display_name)}</span>
      <div className="ch-ct-main"><b>{u.display_name}</b><span>{sub || L.contactText(u) || RELATION_TEXT[u.relation] || ''}</span></div>
      {right}
    </div>
  )
  const msgBtn = <button className="ch-ct-msg" disabled={busy}>Nhắn tin</button>

  return (
    <div className="ch-ct-modal" onMouseDown={e => { if (e.target === e.currentTarget) onClose() }}>
      <div className="ch-ct-modal-box ch-dialog">
        <div className="ch-ct-modal-head">
          <h3>Tin nhắn mới</h3>
          <button className="ch-ct-x" onClick={onClose} aria-label="Đóng"><svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round"><path d="M18 6 6 18M6 6l12 12" /></svg></button>
        </div>
        <div className="ch-conv-tabs">
          <button className={tab === 'direct' ? 'active' : undefined} onClick={() => { setTab('direct'); setErr('') }}>Nhắn tin 1-1</button>
          <button className={tab === 'group' ? 'active' : undefined} onClick={() => { setTab('group'); setErr('') }}>Tạo nhóm</button>
        </div>
        {err && <div className="ch-ct-error" role="alert">{err}</div>}

        {tab === 'direct' ? (
          <>
            <form className="ch-dialog-search" onSubmit={search}>
              <label className="ch-ct-field" style={{ flex: 1 }}>
                <span>Tìm đồng nghiệp, bạn bè hoặc nhập số điện thoại / email</span>
                <input autoFocus value={q} onChange={e => { setQ(e.target.value); setFound(undefined) }} placeholder="Tên đồng nghiệp / 0901 234 567 / ten@congty.vn" />
              </label>
              <button className="ch-ct-btn" disabled={busy || !target}>Tìm</button>
            </form>
            <div className="ch-dialog-list">
              {found === null && <div className="ch-ct-empty">{isEmail ? `Không tìm thấy ai dùng email ${target} trên Dezon Chat.` : `Không tìm thấy ai dùng số ${L.formatPhone(target)} trên Dezon Chat.`}</div>}
              {found && found.relation !== 'self' && userRow(found, () => open(found.id), msgBtn)}
              {found && found.relation === 'self' && <div className="ch-ct-empty">Đây là tài khoản của bạn.</div>}
              {mates === undefined && <div className="ch-ct-empty">Đang tải đồng nghiệp…</div>}
              {mates === null && (
                <div className="ch-ct-empty" role="alert">
                  Không tải được danh sách đồng nghiệp{mateErr ? ' (' + mateErr + ')' : ''}.{' '}
                  <button type="button" className="ch-ct-msg" onClick={() => setTryN(n => n + 1)}>Thử lại</button>
                </div>
              )}
              {mates && !colleagues.length && !notJoined.length && (t || !others.length) && !found && <div className="ch-ct-empty">{t ? 'Không có đồng nghiệp trùng tên. Nhập đủ số điện thoại hoặc email rồi bấm "Tìm".' : 'Công ty chưa có nhân viên nào khác. Nhập số điện thoại hoặc email để tìm người dùng Dezon Chat.'}</div>}
              {colleagues.length > 0 && <div className="ch-ct-group-title">Đồng nghiệp ({colleagues.length})</div>}
              {colleagues.map(m => userRow(m, m.relation === 'blocked' ? undefined : () => open(m.id), m.relation === 'blocked' ? null : msgBtn, mateText(m)))}
              {notJoined.length > 0 && <div className="ch-ct-group-title">Chưa vào Chat ({notJoined.length})</div>}
              {notJoined.map(m => (
                <div key={'nj' + m.qs_user_id} className="ch-ct-row" onClick={() => openMate(m.qs_user_id)}>
                  <span className="ch-ct-av" style={{ width: 36, height: 36, background: nameColor(m.name), fontSize: 12 }}>{initials(m.name)}</span>
                  <div className="ch-ct-main"><b>{m.name}</b><span>{(m.department ? m.department + ' · ' : '') + 'Chưa vào Chat'}</span></div>
                  {msgBtn}
                </div>
              ))}
              {others.length > 0 && <div className="ch-ct-group-title">Bạn bè khác ({others.length})</div>}
              {others.map(f => userRow(f, () => open(f.id), msgBtn))}
            </div>
          </>
        ) : (
          <form onSubmit={create} className="ch-dialog-form">
            <label className="ch-ct-field"><span>Tên nhóm *</span><input autoFocus maxLength={L.MAX_GROUP_NAME} value={name} onChange={e => setName(e.target.value)} placeholder="Vd. Dự án Riverside" /></label>
            <label className="ch-ct-field"><span>Thêm đồng nghiệp / bạn bè ({picked.size} đã chọn)</span><input value={q} onChange={e => setQ(e.target.value)} placeholder="Tìm theo tên, phòng ban" /></label>
            <div className="ch-dialog-list ch-pick-list">
              {loading && <div className="ch-ct-empty">Đang tải đồng nghiệp…</div>}
              {!loading && !pickable.length && <div className="ch-ct-empty">{t ? 'Không có ai trùng tên.' : 'Chỉ thêm được đồng nghiệp hoặc bạn bè vào nhóm. Kết bạn ở mục Danh bạ ▸ Thêm bạn.'}</div>}
              {!loading && pickable.map(f => (
                <label key={f.id} className="ch-pick-row">
                  <input type="checkbox" checked={picked.has(f.id)} onChange={() => toggle(f.id)} />
                  <span className="ch-m-avatar" style={{ background: colorFor(f.id) }}>{initials(f.display_name)}</span>
                  <span className="ch-pick-name">{f.display_name}</span>
                </label>
              ))}
            </div>
            <div className="ch-ct-modal-foot">
              <button type="button" className="ch-ct-btn ghost" onClick={onClose}>Huỷ</button>
              <button className="ch-ct-btn solid" disabled={busy || !name.trim() || !picked.size}>{busy ? 'Đang tạo…' : 'Tạo nhóm'}</button>
            </div>
          </form>
        )}
      </div>
    </div>
  )
}
