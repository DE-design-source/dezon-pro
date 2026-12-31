import { useMemo, useState } from 'react'
import NewsIcon from './NewsIcon'
import './NewsFriends.css'

const sections = [
  { key: 'suggestions', label: 'Gợi ý' },
  { key: 'incoming', label: 'Lời mời' },
  { key: 'pending', label: 'Đã gửi' },
  { key: 'friends', label: 'Bạn bè' },
]

function normalize(value) {
  return value.normalize('NFD').replace(/\p{Diacritic}/gu, '').replace(/đ/g, 'd').toLowerCase()
}

export default function NewsFriends({ people, friends, onOpenPerson, onChange }) {
  const [section, setSection] = useState('suggestions')
  const [search, setSearch] = useState('')
  const [confirmRemove, setConfirmRemove] = useState('')
  const [busy, setBusy] = useState('')
  const [error, setError] = useState('')

  const counts = useMemo(() => {
    const result = { suggestions: 0, incoming: 0, pending: 0, friends: 0 }
    people.forEach(person => {
      const status = friends[person.id || person.name] || 'suggestions'
      if (status in result) result[status]++
    })
    return result
  }, [people, friends])

  const keyword = normalize(search.trim())
  const visible = people.filter(person => {
    const status = friends[person.id || person.name] || 'suggestions'
    const searchable = [person.name, person.username, person.role, person.department].filter(Boolean).join(' ')
    return status === section && normalize(searchable).includes(keyword)
  })

  async function change(name, status) {
    if (busy) return
    setBusy(name)
    setError('')
    try {
      await onChange(name, status)
      setConfirmRemove('')
    } catch {
      setError('Không lưu được thay đổi. Hãy thử lại.')
    } finally {
      setBusy('')
    }
  }

  function openSection(key) {
    setSection(key)
    setConfirmRemove('')
  }

  return (
    <section className="db-friends" aria-labelledby="db-friends-title">
      <div className="db-friends-header">
        <div>
          <h2 id="db-friends-title">Bạn bè</h2>
          <p>Kết nối với đồng nghiệp trong công ty</p>
        </div>
        <label className="db-friends-search">
          <NewsIcon name="search" size={16} />
          <input type="search" aria-label="Tìm đồng nghiệp" placeholder="Tìm đồng nghiệp..." value={search}
            onChange={event => setSearch(event.target.value)} />
        </label>
      </div>
      <div className="db-friends-tabs" aria-label="Danh sách bạn bè">
        {sections.map(item => (
          <button type="button" key={item.key} className={section === item.key ? 'active' : ''}
            aria-pressed={section === item.key} onClick={() => openSection(item.key)}>
            {item.label}<span>{counts[item.key]}</span>
          </button>
        ))}
      </div>
      {error && <p className="db-friends-error" role="alert">{error}</p>}
      {visible.length ? (
        <div className="db-friends-grid">
          {visible.map(person => (
            <article className="db-friend-card" key={person.id || person.name}>
              <button type="button" className="db-friend-identity" onClick={() => onOpenPerson(person)}>
                <span className="db-social-avatar" aria-hidden="true">{person.initials}</span>
                <span><strong>{person.name}</strong><small>{[person.role, person.department, person.username ? `@${person.username}` : ''].filter(Boolean).join(' · ') || 'Đồng nghiệp'}</small></span>
              </button>
              <div className="db-friend-actions">
                {section === 'suggestions' && <button type="button" disabled={!!busy} onClick={() => change(person.id || person.name, 'pending')}>Kết bạn</button>}
                {section === 'incoming' && <>
                  <button type="button" disabled={!!busy} onClick={() => change(person.id || person.name, 'friends')}>Chấp nhận</button>
                  <button type="button" className="secondary" disabled={!!busy} onClick={() => change(person.id || person.name, '')}>Từ chối</button>
                </>}
                {section === 'pending' && <button type="button" className="secondary" disabled={!!busy} onClick={() => change(person.id || person.name, '')}>Hủy lời mời</button>}
                {section === 'friends' && (confirmRemove === (person.id || person.name) ? <>
                  <span className="db-friend-confirm">Hủy kết bạn?</span>
                  <button type="button" disabled={!!busy} onClick={() => change(person.id || person.name, '')}>Xác nhận</button>
                  <button type="button" className="secondary" disabled={!!busy} onClick={() => setConfirmRemove('')}>Hủy</button>
                </> : <button type="button" className="secondary" disabled={!!busy} onClick={() => setConfirmRemove(person.id || person.name)}>Bạn bè</button>)}
              </div>
            </article>
          ))}
        </div>
      ) : (
        <div className="db-friends-empty">
          <strong>{keyword ? 'Không tìm thấy đồng nghiệp' : section === 'incoming' ? 'Chưa có lời mời kết bạn' : section === 'pending' ? 'Chưa gửi lời mời nào' : section === 'friends' ? 'Chưa có bạn bè' : 'Chưa có gợi ý kết bạn'}</strong>
          <span>{keyword ? 'Thử tìm bằng tên hoặc phòng ban khác.' : 'Bạn có thể xem hồ sơ và kết nối với đồng nghiệp.'}</span>
        </div>
      )}
    </section>
  )
}
