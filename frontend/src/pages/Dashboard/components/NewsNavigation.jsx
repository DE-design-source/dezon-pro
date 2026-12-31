import NewsIcon from './NewsIcon'

const destinations = [
  { key: 'home', label: 'Trang chủ', icon: 'home' },
  { key: 'friends', label: 'Bạn bè', icon: 'friends' },
  { key: 'groups', label: 'Nhóm', icon: 'groups' },
  { key: 'videos', label: 'Video', icon: 'play' },
]

export default function NewsNavigation({ section, onChange }) {
  return (
    <nav className="db-news-nav" aria-label="Điều hướng Newsfeed">
      {destinations.map(item => <button type="button" key={item.key} title={item.label} aria-label={item.label}
        aria-pressed={section === item.key} onClick={() => onChange(item.key)}>
        <NewsIcon name={item.icon} size={22} />
      </button>)}
    </nav>
  )
}
