import { useEffect, useRef, useState, useSyncExternalStore } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import * as chatApi from '../../Chat/api/chatApi'
import * as L from '../../Chat/state/chatLogic'
import { getState, retry as retryChat, subscribeChat, unreadFor } from '../../Chat/state/chatStore'
import { colorFor, initials } from '../../Chat/components/shared'
import { safeUrl_ } from '../../QS/lib/format'

/* Tab Chat của thanh bên trang Lịch: 8 hội thoại gần nhất của tài khoản chat đang đăng nhập trong trình duyệt.
   Trạng thái đăng nhập lấy từ store Chat (theo dõi thụ động như huy hiệu ở Sidebar: không mở WebSocket, không ghi token);
   danh sách gọi REST /chat/conversations một lần khi tab được mở và mỗi lần bấm làm mới. */
const MAX_ROWS = 8
const authSnap = () => getState().auth
const meIdSnap = () => { const me = getState().me; return me && me.id != null ? me.id : null }
const errorSnap = () => getState().error || ''
const recentAt = c => Date.parse(c.last_message_at || c.created_at) || 0

function ConvAvatar({ c }) {
  const [broken, setBroken] = useState('')
  const direct = c.type === 'direct'
  const peer = c.peer || {}
  const name = direct ? peer.display_name || c.name : c.name
  const a = !direct ? c.avatar : null
  const src = a ? a.thumb_url || a.url || '' : ''
  return (
    <span className={'lc-avatar' + (direct ? '' : ' lc-side-chat-group')} style={{ background: colorFor(direct ? peer.id || c.id : c.id) }}>
      {src && broken !== src
        ? <img className="lc-avatar-img" src={safeUrl_(src)} alt="" onError={() => setBroken(src)} />
        : initials(name)}
    </span>
  )
}

const RefreshIcon = () => (
  <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><path d="M21 12a9 9 0 1 1-2.64-6.36" /><path d="M21 3v6h-6" /></svg>
)

export default function LichChatPane({ active }) {
  const navigate = useNavigate()
  const auth = useSyncExternalStore(subscribeChat, authSnap)
  const meId = useSyncExternalStore(subscribeChat, meIdSnap)
  const authError = useSyncExternalStore(subscribeChat, errorSnap)
  const ready = auth === 'ready' && meId != null
  const [st, setSt] = useState({ uid: null, loading: false, error: '', list: null })
  const [nonce, setNonce] = useState(0)
  const loadedKey = useRef('')
  const seq = useRef(0)

  useEffect(() => () => { seq.current += 1; loadedKey.current = '' }, [])

  useEffect(() => {
    if (!active || !ready) return
    const key = meId + ':' + nonce
    if (loadedKey.current === key) return
    loadedKey.current = key
    const my = ++seq.current
    setSt(s => ({ uid: meId, loading: true, error: '', list: s.uid === meId ? s.list : null }))
    chatApi.conversations({ limit: MAX_ROWS }).then(r => {
      if (seq.current !== my) return
      const rows = ((r && r.conversations) || []).filter(c => c && !c.left).sort((a, b) => recentAt(b) - recentAt(a)).slice(0, MAX_ROWS)
      setSt({ uid: meId, loading: false, error: '', list: rows })
    }, e => {
      if (seq.current !== my) return
      loadedKey.current = '' // lỗi: lần mở tab sau tự tải lại
      setSt(s => ({ ...s, loading: false, error: (e && e.message) || 'Không tải được danh sách hội thoại' }))
    })
  }, [active, ready, meId, nonce])

  const reload = () => setNonce(n => n + 1)
  const openChat = cid => navigate(cid ? '/chat#c' + cid : '/chat')
  const list = ready && st.uid === meId ? st.list : null
  const now = Date.now()
  const chat = getState()

  let body
  if (auth === 'unconfigured') {
    body = <div className="lc-side-chat-msg">Chưa cấu hình máy chủ chat.</div>
  } else if (auth === 'checking') {
    body = <div className="lc-side-chat-msg">Đang kết nối Chat…</div>
  } else if (auth === 'unreachable') {
    body = (
      <div className="lc-side-chat-msg err">
        <span>{authError || 'Không kết nối được máy chủ chat.'}</span>
        <button type="button" className="lc-cal-status-btn" onClick={() => retryChat()}>Thử lại</button>
      </div>
    )
  } else if (auth === 'denied') {
    body = <div className="lc-side-chat-msg">{authError || 'Tài khoản chưa được cấp quyền Chat.'}</div>
  } else if (!ready) {
    body = (
      <div className="lc-side-chat-msg">
        <span>Chưa đăng nhập Chat trong trình duyệt này.</span>
        <button type="button" className="lc-cal-status-btn" onClick={() => openChat(null)}>Mở Chat</button>
      </div>
    )
  } else if (st.error && !list) {
    body = (
      <div className="lc-side-chat-msg err">
        <span>{st.error}</span>
        <button type="button" className="lc-cal-status-btn" onClick={reload}>Thử lại</button>
      </div>
    )
  } else if (!list) {
    body = <div className="lc-side-chat-msg">Đang tải hội thoại…</div>
  } else if (!list.length) {
    body = <div className="lc-side-chat-msg">Chưa có cuộc trò chuyện nào. Mở Chat để nhắn tin mới.</div>
  } else {
    body = list.map(c => {
      const title = L.convTitle(c)
      const unread = unreadFor(chat, c)
      const muted = L.isMuted(c.muted_until, now)
      const preview = c.last_message ? L.previewText(c.last_message, meId, c.type) : 'Chưa có tin nhắn'
      return (
        <button key={c.id} type="button" className="lc-mini-chat-row lc-side-chat-row" title={'Mở hội thoại ' + title} onClick={() => openChat(c.id)}>
          <ConvAvatar c={c} />
          <span className="lc-txt">
            <span className="lc-name">{title}</span>
            <span className="lc-preview">{preview}</span>
          </span>
          <span className="lc-side-chat-end">
            <span className="lc-side-chat-time">{L.listTimeLabel(c.last_message_at || c.created_at, now)}</span>
            {unread > 0 && (
              <span className={'lc-side-chat-badge' + (muted ? ' muted' : '')} title={muted ? 'Đã tắt thông báo' : unread + ' tin chưa đọc'}>
                {unread > 99 ? '99+' : unread}
              </span>
            )}
          </span>
        </button>
      )
    })
  }

  return (
    <>
      <div className="lc-side-card lc-side-chat">
        <div className="lc-side-chat-head">
          <span>Trò chuyện gần đây</span>
          {ready && (
            <button type="button" className="lc-side-chat-refresh" title="Làm mới danh sách hội thoại" aria-label="Làm mới danh sách hội thoại"
              disabled={st.loading} onClick={reload}>
              <RefreshIcon />
            </button>
          )}
        </div>
        {ready && st.error && list && (
          <div className="lc-side-chat-msg err">
            <span>{st.error}</span>
            <button type="button" className="lc-cal-status-btn" onClick={reload}>Thử lại</button>
          </div>
        )}
        {body}
      </div>
      <div className="lc-side-chat-note">Mở đầy đủ tại <Link to="/chat">Chat</Link>.</div>
    </>
  )
}
