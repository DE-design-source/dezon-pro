import { useEffect, useRef, useState } from 'react'
import { withBase } from '../../../services/companyPath'
import NewsIcon from './NewsIcon'
import cover from '../assets/interior-after.svg'

export function NewsProfileMenu({ person, onOpen, onLogout }) {
  const [open, setOpen] = useState(false)
  const menu = useRef(null)
  const trigger = useRef(null)

  useEffect(() => {
    if (!open) return
    function dismiss(event) {
      if (!menu.current?.contains(event.target)) setOpen(false)
    }
    function escape(event) {
      if (event.key === 'Escape') {
        setOpen(false)
        trigger.current?.focus()
      }
    }
    document.addEventListener('pointerdown', dismiss)
    document.addEventListener('keydown', escape)
    return () => {
      document.removeEventListener('pointerdown', dismiss)
      document.removeEventListener('keydown', escape)
    }
  }, [open])

  return (
    <div className="db-profile-menu" ref={menu}>
      <button type="button" className="db-me" ref={trigger} title={person.name} aria-label="Menu hồ sơ"
        aria-expanded={open} onClick={() => setOpen(!open)}>{person.initials}</button>
      {open && <div className="db-profile-popover">
        <button type="button" className="db-profile-card-link" disabled={!onOpen} onClick={() => { setOpen(false); onOpen?.() }}>
          <span className="db-social-avatar" aria-hidden="true">{person.initials}</span>
          <span><strong>{person.name}</strong><small>Xem hồ sơ của bạn</small></span>
        </button>
        <a href={withBase('/cai-dat?tab=account')} onClick={() => setOpen(false)}><NewsIcon name="user" /> Cài đặt tài khoản</a>
        {onLogout && <button type="button" onClick={() => { setOpen(false); onLogout() }}><NewsIcon name="logout" /> Đăng xuất</button>}
      </div>}
    </div>
  )
}

const views = [
  { key: 'timeline', label: 'Dòng thời gian' },
  { key: 'following', label: 'Đang theo dõi' },
  { key: 'photos', label: 'Ảnh' },
]

export default function NewsProfile({ person, profile, view, onView, own = true, friendStatus, onFriend, onFriendChange }) {
  return (
    <section className="db-profile" aria-labelledby="db-profile-name">
      <img className="db-profile-cover" src={cover} alt="" />
      <div className="db-profile-identity">
        <div className="db-social-avatar" aria-hidden="true">{person.initials}</div>
        <div className="db-profile-name">
          <h2 id="db-profile-name">{person.name}</h2>
          {profile.role && <span>{profile.role}</span>}
          {profile.username && <small>@{profile.username}</small>}
        </div>
        <div className="db-profile-actions">
          {own ? <a href={withBase('/cai-dat?tab=account')}><NewsIcon name="edit" size={16} /> Sửa hồ sơ</a> : friendStatus === 'incoming' && onFriendChange ? (
            <>
              <button type="button" onClick={() => onFriendChange('friends')}><NewsIcon name="friends" size={16} /> Chấp nhận</button>
              <button type="button" onClick={() => onFriendChange('')}>Từ chối</button>
            </>
          ) : friendStatus === 'friends' && onFriendChange ? (
            <span className="db-profile-friend-status"><NewsIcon name="friends" size={16} /> Bạn bè</span>
          ) : friendStatus === 'blocked' ? (
            <span className="db-profile-friend-status">Không thể kết bạn</span>
          ) : friendStatus === 'unavailable' ? (
            <span className="db-profile-friend-status">Chưa thể kết bạn</span>
          ) : (
            <button type="button" onClick={onFriend}><NewsIcon name="friends" size={16} />{friendStatus === 'pending' ? 'Hủy lời mời' : 'Kết bạn'}</button>
          )}
          {profile.chat && <a href={withBase('/chat')}><NewsIcon name="comment" size={16} /> Tin nhắn</a>}
        </div>
      </div>
      <nav className="db-feed-modes db-profile-tabs" aria-label="Hồ sơ">
        {views.filter(item => own || item.key !== 'following').map(item => <button key={item.key} type="button" className={view === item.key ? 'active' : ''}
          aria-pressed={view === item.key} onClick={() => onView(item.key)}>{item.label}</button>)}
      </nav>
    </section>
  )
}
