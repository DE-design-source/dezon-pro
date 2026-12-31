import { useEffect, useRef, useState } from 'react'
import { Link } from 'react-router-dom'
import './Dashboard.css'
import { useTheme } from '../../hooks/useTheme'
import { NF_TABS } from '../../data/dashboardData'
import NewsTab from './components/NewsTab'
import NewsEvents from './components/NewsEvents'
import RankTab from './components/RankTab'
import Dezbot from './components/Dezbot'
import NotifBell from '../../components/ui/NotifBell'
import { ROLE_LBL, roleKey } from '../../components/layout/Topbar'
import { NewsProfileMenu } from './components/NewsProfile'
import NewsNavigation from './components/NewsNavigation'
import NewsIcon from './components/NewsIcon'
import { newsfeedPerson } from './newsfeedModel'
import { useWorkSession } from '../../services/workSession'
import { readViewAs } from '../QS/api/http'
import { useAccess } from '../../services/accessService'
import SidebarToggle from '../../components/ui/SidebarToggle'

export default function Dashboard() {
  const preview = import.meta.env.DEV
  const { theme, toggleTheme } = useTheme()
  const [activeTab, setActiveTab] = useState('tintuc')
  const [query, setQuery] = useState('')
  const [ownProfileRequest, setOwnProfileRequest] = useState(0)
  const [eventOpen, setEventOpen] = useState(false)
  const [mockEvents, setMockEvents] = useState([])
  const [section, setSection] = useState('home')
  const feedColumn = useRef(null)
  const content = useRef(null)
  const { me, congTy, logout } = useWorkSession()
  const companyId = (me?.role === 'super' && readViewAs()) || congTy?.id || me?.congTyId
  const storageKey = me?.id && companyId ? JSON.stringify([String(companyId), String(me.id)]) : null
  const person = newsfeedPerson(me)
  const [rankPeriod, setRankPeriod] = useState('week')
  // phân quyền 3 cấp (N21, module newsfeed): chỉ hiện tab được xem; tab đang mở bị ẩn -> sang tab được xem đầu tiên
  const { can } = useAccess()
  const canReadNews = can('newsfeed', 'tintuc')
  const showSearch = activeTab === 'tintuc' && canReadNews
  const profile = { username: me?.username, role: me ? ROLE_LBL[roleKey(me)] : '', chat: can('chat') }

  function openSection(next) {
    setActiveTab('tintuc')
    setSection(next)
    feedColumn.current?.scrollTo({ top: 0 })
    content.current?.scrollTo({ top: 0 })
  }
  const tabs = NF_TABS.filter(t => can('newsfeed', t.key))
  const tabKeys = tabs.map(t => t.key).join(',')
  useEffect(() => {
    if (tabs.length && !tabs.some(t => t.key === activeTab)) setActiveTab(tabs[0].key)
  }, [tabKeys, activeTab]) // eslint-disable-line react-hooks/exhaustive-deps

  return (
    <div className="db-page">
      <header className={`db-topbar db-app-topbar${showSearch ? ' db-topbar-searchable' : ''}`}>
        <div className="db-topbar-start">
          <SidebarToggle path="/" />
          <div className="db-header-tabs">{tabs.map(tab => <button type="button" key={tab.key}
            className={`db-newsfeed-tab${activeTab === tab.key ? ' active' : ''}`}
            onClick={() => { setActiveTab(tab.key); if (tab.key === 'tintuc') setSection('home') }}>{tab.label}</button>)}</div>
          {showSearch && <label className="db-search db-news-search">
            <NewsIcon name="search" size={16} />
            <input type="search" aria-label="Tìm bài viết" placeholder="Tìm bài viết…" value={query} onChange={event => setQuery(event.target.value)} />
          </label>}
        </div>
        {canReadNews && <NewsNavigation section={showSearch ? section : null} onChange={openSection} />}
        <div className="db-topbar-tools">
          <NotifBell onOpen={n => {
            const kind = n?.kind || ''
            const ref = n?.refId != null ? String(n.refId) : ''
            if (!kind.startsWith('nf_')) return false
            setActiveTab('tintuc')
            if (ref.startsWith('p:')) {
              setSection('home')
              window.location.hash = 'news-' + encodeURIComponent(ref.slice(2).split(':')[0])
              return true
            }
            if (ref.startsWith('g:')) {
              setSection('groups')
              window.location.hash = 'news-group-' + encodeURIComponent(ref.slice(2).split(':')[0])
              return true
            }
            return false
          }} />
          <button className="db-theme-toggle" title="Chuyển giao diện sáng/tối" onClick={toggleTheme}>
            {theme === 'dark'
              ? <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2"><circle cx="12" cy="12" r="4" /><path d="M12 2v2M12 20v2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M2 12h2M20 12h2M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4" /></svg>
              : <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2"><path d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79Z" /></svg>}
          </button>
          <NewsProfileMenu person={person} onOpen={canReadNews ? () => { setOwnProfileRequest(value => value + 1); openSection('profile') } : undefined} onLogout={logout} />
        </div>
      </header>

      <div ref={content} className={`db-content${activeTab === 'tintuc' ? ' db-content-social' : ''}${section === 'profile' && activeTab === 'tintuc' ? ' db-content-profile' : ''}`}>
        <div className="db-feed-col" ref={feedColumn}>
          {!tabs.length && <div style={{ color: 'var(--text-muted)', fontSize: 13 }}>Tài khoản chưa được cấp quyền xem Newsfeed. Nhờ quản trị viên cấp quyền.</div>}
          {can('newsfeed', 'tintuc') && (
            <NewsTab key={JSON.stringify([storageKey, me?.id, preview])} preview={preview} active={activeTab === 'tintuc'} person={person} section={section} profile={profile} ownProfileRequest={ownProfileRequest} onSectionChange={openSection} onCreateEvent={section !== 'profile' && (preview || can('lich', 'main', 'create')) ? () => setEventOpen(true) : undefined}
              storageKey={storageKey} canEdit={can('newsfeed', 'tintuc', 'edit')} canDelete={can('newsfeed', 'tintuc', 'delete')}
              canCreate={can('newsfeed', 'tintuc', 'create')} query={query} onClearQuery={() => setQuery('')} />
          )}
          <RankTab active={activeTab === 'nhiemvu' && can('newsfeed', 'nhiemvu')} period={rankPeriod} onPeriod={setRankPeriod} />
        </div>

        {activeTab === 'tintuc' && section === 'profile' ? null : activeTab === 'tintuc' && can('newsfeed', 'tintuc') ? <NewsEvents key={storageKey} preview={preview} enabled={!!storageKey && can('lich', 'main')}
          canCreate={preview || can('lich', 'main', 'create')} open={eventOpen} onOpen={() => setEventOpen(true)} onClose={() => setEventOpen(false)}
          mockEvents={mockEvents} onAddMock={event => setMockEvents(items => [...items, event])} /> : <Dezbot />}
      </div>
      {can('chat') && <Link className="db-chat-launcher" to="/chat" aria-label="Mở Chat"><NewsIcon name="comment" size={22} /></Link>}
    </div>
  )
}
