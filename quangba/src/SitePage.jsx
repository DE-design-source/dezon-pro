import { lazy, Suspense, useEffect, useRef } from 'react'
import { Link, Navigate, useLocation, useNavigate } from 'react-router-dom'
import { useTheme } from './theme'
import { can, logout, retry, useSession } from './session'
import { reportClientError } from './api/http'
import Icon from './ui/Icon'
import DezonLogo from './ui/DezonLogo'
import UserMenu from './ui/UserMenu'
import StatusView from './ui/StatusView'
import ErrorBoundary from './ui/ErrorBoundary'
import { useNavCounts } from './navCounts'

/* Khung website: đầu trang + trang đang mở theo đường dẫn. Trang chủ là Đơn vị thiết kế.
   Nhập dữ liệu không có trên thanh, chỉ mở từ nút Thêm sản phẩm của Danh sách sản phẩm */
const DezonPages = lazy(() => import('./DezonPages'))
const PAGES = [
  { key: 'dsntk', path: '/', label: 'Đơn vị thiết kế', nav: 'Đơn vị thiết kế' },
  { key: 'dsncc', path: '/nha-cung-cap', label: 'Nhà cung cấp', nav: 'Nhà cung cấp' },
  { key: 'dsduan', path: '/du-an', label: 'Dự án', nav: 'Dự án' },
  { key: 'sanpham', path: '/san-pham', label: 'Sản phẩm', nav: 'Sản phẩm' },
  { key: 'import', path: '/nhap-du-lieu', label: 'Nhập dữ liệu', hidden: true },
]

export default function SitePage() {
  const { theme, toggleTheme } = useTheme()
  const { me, congTy, access } = useSession()
  const counts = useNavCounts()
  const navigate = useNavigate()
  const { pathname } = useLocation()
  const page = PAGES.find(p => p.path === (pathname.replace(/\/+$/, '') || '/'))
  useEffect(() => { if (page) document.title = page.label + ' - Dezon' }, [page])
  // màn hẹp: thanh cuộn ngang, kéo tới trang đang mở
  const navRef = useRef(null)
  useEffect(() => {
    const nav = navRef.current, a = nav && nav.querySelector('a.on')
    if (a) nav.scrollLeft = a.offsetLeft - nav.offsetLeft - (nav.clientWidth - a.offsetWidth) / 2
  }, [page, access.ready, counts])
  if (!page) return <Navigate to="/" replace />

  const known = me.role === 'super' || access.ready
  const allowed = known && can(page.key)
  let body = null
  if (!known) {
    body = access.error
      ? <StatusView kind="error" title="Chưa tải được phân quyền" message={access.error} onRetry={retry} />
      : <StatusView kind="loading" message="Đang tải phân quyền…" />
  } else if (!allowed) body = <StatusView kind="empty" icon="lock" title="Chưa được cấp quyền" message="Tài khoản chưa được cấp quyền xem trang này. Liên hệ quản trị công ty để được cấp quyền." />

  const goTab = k => { const p = PAGES.find(x => x.key === k); if (p) navigate(p.path) }

  return (
    <div className="qs-page">
      <header className="wb-top">
        <Link to="/" className="wb-logo" title="Trang chủ"><DezonLogo /></Link>
        <nav ref={navRef} className="wb-nav" aria-label="Danh mục dữ liệu">
          {PAGES.filter(p => !p.hidden && known && can(p.key)).map(p => (
            <Link key={p.key} to={p.path} className={page === p ? 'on' : ''} aria-current={page === p ? 'page' : undefined}>
              {p.nav}<span>{counts[p.key] == null ? '…' : counts[p.key].toLocaleString('vi-VN')}</span>
            </Link>
          ))}
        </nav>
        <div className="wb-top-r">
          <button type="button" className="wb-btn ic" title="Chuyển giao diện sáng/tối" aria-label="Chuyển giao diện sáng/tối" onClick={toggleTheme}><Icon name={theme === 'dark' ? 'sun' : 'moon'} size={16} /></button>
          <UserMenu name={me.hoTen || me.username || ''} company={congTy && congTy.ten} onSignOut={logout} />
        </div>
      </header>
      {body && <div className="qs-scroll qs-scroll-dash">{body}</div>}
      {known && (
        <ErrorBoundary resetKey={page.key} onError={e => reportClientError(e && e.message, 'tai trang quangba', page.key)}>
          <Suspense fallback={allowed ? <div className="qs-scroll qs-scroll-dash"><StatusView kind="loading" /></div> : null}>
            <DezonPages tab={allowed ? page.key : ''} onTab={goTab} />
          </Suspense>
        </ErrorBoundary>
      )}
    </div>
  )
}
