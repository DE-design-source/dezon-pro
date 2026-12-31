import { useEffect, useRef, useState } from 'react'
import { Link, NavLink, useLocation } from 'react-router-dom'
import { useTheme } from '../../hooks/useTheme'
import { useSidebar } from '../../hooks/useSidebar'
import { NAV_MAIN, NAV_BOTTOM } from '../../data/navigation'
import { useNavHidden } from '../../hooks/useNavHidden'
import { DezonWordmark } from '../ui/DezonLogo'
import { useChatUnreadTotal } from '../../pages/Chat/state/chatStore'
import { useWorkSession, otherAccounts, switchAccount, addAccount } from '../../services/workSession'
import { ROLE_LBL, roleKey, initials } from './Topbar'

function NavIcon({ pathData }) {
  return (
    <svg
      width="17" height="17" viewBox="0 0 24 24"
      fill="none" stroke="currentColor"
      strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round"
      style={{ flex: 'none' }}
      dangerouslySetInnerHTML={{ __html: pathData }}
    />
  )
}

function NavItem({ item, collapsed, badge = item.badge }) {
  return (
    <NavLink
      to={item.path}
      end={item.path === '/'}
      title={collapsed ? item.label : undefined}
      className={({ isActive }) => 'sidebar-nav-item' + (isActive ? ' active' : '')}
      style={collapsed ? { justifyContent: 'center', padding: '10px 0' } : undefined}
    >
      <NavIcon pathData={item.icon} />
      {!collapsed && <span className="nav-label" style={{ flex: 1, fontSize: '13px' }}>{item.label}</span>}
      {badge && !collapsed && (
        <span style={{
          background: 'var(--danger, #ff4d4f)', color: '#fff',
          fontSize: '10px', fontWeight: 700,
          padding: '1px 6px', borderRadius: '20px', flex: 'none',
        }}>
          {badge}
        </span>
      )}
      {badge && collapsed && (
        <span style={{
          position: 'absolute', top: 6, right: 6,
          width: 7, height: 7, borderRadius: '50%',
          background: 'var(--danger, #ff4d4f)', border: '1.5px solid var(--sb-bg)',
        }} />
      )}
    </NavLink>
  )
}

/* Tài khoản đang đăng nhập ở đáy sidebar (luôn hiện, kể cả tài khoản chỉ có QS + Cài đặt):
   bấm avatar / tên mở Cài đặt > Tài khoản, nút bên cạnh Đăng xuất (như menu tài khoản ở thanh trên).
   Nút Chuyển tài khoản (phiếu IT #108): danh sách tài khoản khác đã đăng nhập trên trình duyệt này + Đăng nhập thêm tài khoản */
function SidebarUser({ collapsed }) {
  const { me, congTy, logout } = useWorkSession()
  const [open, setOpen] = useState(false)
  const box = useRef(null)
  useEffect(() => {
    if (!open) return undefined
    const out = e => { if (box.current && !box.current.contains(e.target)) setOpen(false) }
    const key = e => { if (e.key === 'Escape') setOpen(false) }
    document.addEventListener('mousedown', out)
    document.addEventListener('keydown', key)
    return () => { document.removeEventListener('mousedown', out); document.removeEventListener('keydown', key) }
  }, [open])
  if (!me) return null
  const others = open ? otherAccounts() : []
  const name = me.hoTen || me.username || ''
  const cty = (congTy && congTy.ten) || (me.role === 'super' ? 'Toàn hệ thống' : '')
  const role = [ROLE_LBL[roleKey(me)] || 'Nhân viên', cty].filter(Boolean).join(' · ')
  return (
    <div className={'sidebar-user' + (collapsed ? ' col' : '')} ref={box}>
      {open && (
        <div className="sidebar-acc" role="menu">
          <div className="sidebar-acc-h">Chuyển tài khoản</div>
          {others.map(a => (
            <button key={a.uid} type="button" role="menuitem" className="sidebar-acc-i" onClick={() => switchAccount(a.uid)}>
              <span className="sidebar-user-av">{initials(a.name)}</span>
              <span className="sidebar-user-tx"><b>{a.name}</b><small>{[ROLE_LBL[a.role] || 'Nhân viên', a.cty].filter(Boolean).join(' · ')}</small></span>
            </button>
          ))}
          {!others.length && <div className="sidebar-acc-empty">Chưa có tài khoản khác trên trình duyệt này.</div>}
          <button type="button" role="menuitem" className="sidebar-acc-add" onClick={() => { setOpen(false); addAccount() }}>
            <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round"><path d="M12 5v14M5 12h14" /></svg>
            Đăng nhập thêm tài khoản
          </button>
        </div>
      )}
      <Link to="/cai-dat?tab=account" className="sidebar-user-me" title={'Tài khoản: ' + name + (role ? ' (' + role + ')' : '')}>
        <span className="sidebar-user-av">{initials(name)}</span>
        {!collapsed && <span className="sidebar-user-tx"><b>{name}</b><small>{role}</small></span>}
      </Link>
      <button type="button" className={'sidebar-user-out' + (open ? ' on' : '')} title="Chuyển tài khoản" aria-label="Chuyển tài khoản"
        aria-expanded={open} onClick={() => setOpen(o => !o)}>
        <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><path d="M17 3l4 4-4 4M21 7H9M7 21l-4-4 4-4M3 17h12" /></svg>
      </button>
      <button type="button" className="sidebar-user-out" title="Đăng xuất" aria-label="Đăng xuất" onClick={logout}>
        <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><path d="M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4M16 17l5-5-5-5M21 12H9" /></svg>
      </button>
    </div>
  )
}

export default function Sidebar() {
  const { toggleTheme } = useTheme()
  // Lấy các hàm điều khiển từ hook (có hỗ trợ expand nếu hook của bạn có)
  const sidebarControls = useSidebar()
  const { level: savedLevel, cycle, collapse } = sidebarControls
  // Trang không có icon đầu trang (SidebarToggle): ẩn hẳn là hết lối mở menu, nên giữ thanh icon
  const { pathname } = useLocation()
  const level = savedLevel === 'logo' && pathname === '/cham-cong-mobile' ? 'icons' : savedLevel
  const expand = sidebarControls.expand || cycle // Sử dụng expand nếu có, không thì cycle về trạng thái mở

  const isCollapsed = level === 'icons'
  const isUltra = level === 'logo'
  const chatUnread = useChatUnreadTotal() // 0 = không hiện số (chưa đăng nhập chat / không có tin chưa đọc)
  // chỉ hiện trang tài khoản được cấp quyền (Cài đặt > Công ty) và chưa bị người dùng ẩn ở Cài đặt > Hiển thị; Cài đặt luôn hiện
  const navHidden = useNavHidden()
  const shown = item => navHidden.indexOf(item.path) < 0
  const { canPage } = useWorkSession()
  const navMain = NAV_MAIN.filter(it => canPage(it.perm) && shown(it))
  const navBottom = NAV_BOTTOM.filter(it => canPage(it.perm) && shown(it))

  /* Thu gọn tối đa: sidebar không chiếm chỗ, mở lại bằng icon đầu trang (SidebarToggle) */
  /* Báo mức thu gọn cho CSS */
  useEffect(() => {
    document.documentElement.setAttribute('data-sidebar-level', level)
  }, [level])

  const width = isUltra ? 0 : isCollapsed ? 76 : 232

  return (
    <>
      {/* Màu của sidebar lấy từ các biến --sb-* trong global.css để đổi theo chế độ sáng/tối */}
      <style>{`
        .sidebar-nav-item {
          display: flex;
          align-items: center;
          gap: 11px;
          padding: 9px 10px 9px 13px;
          border-radius: 9px;
          color: var(--sb-text);
          text-decoration: none;
          font-weight: 400;
          font-size: 13px;
          position: relative;
          border-left: 3px solid transparent;
          transition: background 0.13s, color 0.13s;
        }
        .sidebar-nav-item:hover {
          background: var(--sb-hover);
          color: var(--sb-strong);
        }
        .sidebar-nav-item.active {
          background: var(--sb-active-bg);
          color: var(--sb-active-text);
          font-weight: 600;
          border-left-color: var(--primary, #2F5DA8);
        }
        .sidebar-divider {
          height: 1px;
          background: var(--sb-border);
          margin: 8px 0;
        }
        .sidebar-user { flex: none; display: flex; align-items: center; gap: 6px; margin-top: 8px; padding: 10px 0 0; border-top: 1px solid var(--sb-border); }
        .sidebar-user.col { flex-direction: column; }
        .sidebar-user-me { flex: 1; min-width: 0; display: flex; align-items: center; gap: 10px; padding: 4px 6px; border-radius: 8px; color: var(--sb-text); text-decoration: none; }
        .sidebar-user.col .sidebar-user-me { flex: none; padding: 4px; }
        .sidebar-user-me:hover { background: var(--sb-hover); }
        .sidebar-user-av { width: 32px; height: 32px; flex: none; border-radius: 50%; background: var(--sb-chip); color: var(--sb-strong); display: flex; align-items: center; justify-content: center; font-weight: 600; font-size: 12.5px; }
        .sidebar-user-tx { min-width: 0; display: flex; flex-direction: column; line-height: 1.3; }
        .sidebar-user-tx b { font-size: 13px; font-weight: 600; color: var(--sb-strong); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
        .sidebar-user-tx small { font-size: 11.5px; color: var(--sb-muted); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
        .sidebar-user-out { width: 28px; height: 28px; flex: none; padding: 0; border: none; border-radius: 8px; background: none; color: var(--sb-muted); cursor: pointer; display: flex; align-items: center; justify-content: center; }
        .sidebar-user-out:hover { background: var(--sb-hover); color: var(--danger); }
        .sidebar-user-out.on, .sidebar-user-out[aria-label="Chuyển tài khoản"]:hover { background: var(--sb-hover); color: var(--sb-strong); }
        .sidebar-user { position: relative; }
        .sidebar-acc { position: absolute; left: 0; right: 0; bottom: calc(100% + 6px); z-index: 60; padding: 6px; border: 1px solid var(--sb-border); border-radius: 12px; background: var(--surface); box-shadow: 0 14px 40px rgba(15,23,42,.14); display: flex; flex-direction: column; gap: 2px; }
        .sidebar-acc-h { padding: 4px 8px 6px; font-size: 11px; font-weight: 600; text-transform: uppercase; color: var(--sb-muted); }
        .sidebar-acc-i, .sidebar-acc-add { display: flex; align-items: center; gap: 10px; width: 100%; padding: 6px 8px; border: none; border-radius: 8px; background: none; color: var(--sb-text); font: inherit; text-align: left; cursor: pointer; }
        .sidebar-acc-i:hover, .sidebar-acc-add:hover { background: var(--sb-hover); }
        .sidebar-acc-add { margin-top: 4px; border-top: 1px solid var(--sb-border); border-radius: 0 0 8px 8px; padding-top: 10px; font-size: 13px; font-weight: 600; color: var(--sb-strong); }
        .sidebar-user.col .sidebar-acc { position: fixed; left: 84px; right: auto; bottom: 16px; width: 240px; }
        .sidebar-acc-empty { padding: 4px 8px; font-size: 12px; color: var(--sb-muted); }
      `}</style>

      <div
        id="appSidebar"
        className="app-sidebar"
        style={{
          width, flex: 'none', background: 'var(--sb-bg)', color: 'var(--sb-text)',
          display: 'flex', flexDirection: 'column',
          boxSizing: 'border-box', padding: isUltra ? 0 : '20px 10px',
          transition: 'width .18s ease', overflow: 'hidden',
        }}
      >
        {/* Brand & Toggle Buttons */}
        {!isUltra && <div style={{
          display: 'flex',
          flexDirection: (isCollapsed || isUltra) ? 'column' : 'row',
          alignItems: 'center',
          gap: 10,
          padding: isCollapsed || isUltra ? '0 0 16px' : '0 4px 22px',
          justifyContent: isCollapsed || isUltra ? 'center' : 'space-between',
        }}>
          {/* Khi đang mở rộng: Hiện tên và 2 nút thu gọn */}
          {!isCollapsed && !isUltra && (
            <>
              <span style={{ flex: 1, minWidth: 0, color: 'var(--sb-strong)' }}><DezonWordmark height={18} /></span>
              
              <div style={{ display: 'flex', gap: 4 }}>
                <button
                  onClick={collapse}
                  title="Ẩn thanh menu (bấm icon cạnh tên trang để mở lại)"
                  style={{
                    width: 24, height: 24, borderRadius: 6,
                    border: '1px solid var(--sb-border)', background: 'transparent',
                    color: 'var(--sb-text)', display: 'flex', alignItems: 'center',
                    justifyContent: 'center', cursor: 'pointer', flex: 'none',
                  }}
                >
                  <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.2" strokeLinecap="round" strokeLinejoin="round">
                    <line x1="3" y1="6" x2="21" y2="6"/><line x1="9" y1="12" x2="21" y2="12"/><line x1="3" y1="18" x2="21" y2="18"/>
                  </svg>
                </button>

                <button
                  onClick={cycle}
                  title="Thu gọn menu"
                  style={{
                    width: 24, height: 24, borderRadius: 6,
                    border: '1px solid var(--sb-border)', background: 'transparent',
                    color: 'var(--sb-text)', display: 'flex', alignItems: 'center',
                    justifyContent: 'center', cursor: 'pointer', flex: 'none',
                  }}
                >
                  <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.4" strokeLinecap="round" strokeLinejoin="round">
                    <path d="M15 18l-6-6 6-6"/>
                  </svg>
                </button>
              </div>
            </>
          )}

          {/* NÚT MỞ RỘNG KHI ĐANG THU GỌN (Hiện ở cả chế độ icons lẫn logo) */}
          {(isCollapsed || isUltra) && (
            <button
              onClick={expand}
              title="Mở rộng sidebar"
              style={{
                width: 26, height: 26, borderRadius: 6,
                border: '1px solid var(--sb-border)', background: 'var(--sb-btn-bg)',
                color: 'var(--sb-strong)', display: 'flex', alignItems: 'center',
                justifyContent: 'center', cursor: 'pointer', flex: 'none',
              }}
            >
              <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.4" strokeLinecap="round" strokeLinejoin="round">
                <path d="M9 18l6-6-6-6"/>
              </svg>
            </button>
          )}
        </div>}

        {/* Main nav */}
        {!isUltra && (
          // Màn hình thấp (laptop, cỡ chữ lớn): menu tự cuộn thay vì bị cắt mất các mục cuối
          <nav style={{ display: 'flex', flexDirection: 'column', gap: 2, flex: 1, minHeight: 0, overflowY: 'auto', overflowX: 'hidden' }}>
            {navMain.map(item => (
              <NavItem key={item.path} item={item} collapsed={isCollapsed}
                badge={item.path === '/chat' ? (chatUnread > 99 ? '99+' : chatUnread || null) : item.badge} />
            ))}

            {navMain.length > 0 && <div className="sidebar-divider" style={{ margin: '10px 0 6px' }} />}

            {navBottom.map(item => (
              <NavItem key={item.path} item={item} collapsed={isCollapsed} />
            ))}
          </nav>
        )}


        {!isUltra && <SidebarUser collapsed={isCollapsed} />}
      </div>
    </>
  )
}