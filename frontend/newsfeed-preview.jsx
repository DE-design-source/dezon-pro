import React, { useState } from 'react'
import { createRoot } from 'react-dom/client'
import NewsNavigation from './src/pages/Dashboard/components/NewsNavigation'
import { NewsProfileMenu } from './src/pages/Dashboard/components/NewsProfile'
import NewsTab from './src/pages/Dashboard/components/NewsTab'
import NewsEvents from './src/pages/Dashboard/components/NewsEvents'
import NewsIcon from './src/pages/Dashboard/components/NewsIcon'
import './src/assets/styles/fonts.css'
import './src/pages/Dashboard/Dashboard.css'

const person = { name: 'Trần Anh', initials: 'TA' }

function Preview() {
  const [eventOpen, setEventOpen] = useState(false)
  const [mockEvents, setMockEvents] = useState([])
  const [section, setSection] = useState('home')
  const [dark, setDark] = useState(false)
  const [query, setQuery] = useState('')

  function toggleTheme() {
    document.documentElement.dataset.theme = dark ? 'light' : 'dark'
    setDark(!dark)
  }

  return (
    <div className="db-page" style={{ height: '100vh', '--page-gutter': '20px' }}>
      <header className="db-topbar db-app-topbar db-topbar-searchable">
        <div className="db-topbar-start">
        <label className="db-search db-news-search">
          <NewsIcon name="search" size={16} />
          <input type="search" aria-label="Tìm bài viết" placeholder="Tìm bài viết..." value={query} onChange={event => setQuery(event.target.value)} />
        </label>
        </div>
        <NewsNavigation section={section} onChange={setSection} />
        <div className="db-topbar-tools"><button type="button" className="db-theme-toggle" onClick={toggleTheme} aria-label="Chuyển sáng tối">{dark ? '☀' : '☾'}</button>
        <NewsProfileMenu person={person} onOpen={() => setSection('profile')} /></div>
      </header>
      <div className={`db-content db-content-social${section === 'profile' ? ' db-content-profile' : ''}`}>
        <main className="db-feed-col">
          <NewsTab preview section={section} onSectionChange={setSection} onCreateEvent={section !== 'profile' ? () => setEventOpen(true) : undefined} profile={{ username: 'trananh' }} active canCreate person={person} query={query} onClearQuery={() => setQuery('')} />
        </main>
        {section !== 'profile' && <NewsEvents preview canCreate open={eventOpen} onOpen={() => setEventOpen(true)} onClose={() => setEventOpen(false)} mockEvents={mockEvents} onAddMock={event => setMockEvents(items => [...items, event])} />}
      </div>
    </div>
  )
}

createRoot(document.getElementById('root')).render(<Preview />)
