import { useSidebar } from '../../hooks/useSidebar'
import { NAV_MAIN, NAV_BOTTOM } from '../../data/navigation'
import './SidebarToggle.css'

/* Icon đầu trang (bên trái tên trang): bấm để mở / đóng thanh menu bên trái.
   path: đường dẫn trang trong navigation.js, lấy icon của trang khi không truyền children.
   className: class ô icon sẵn có của trang (giữ kích thước, màu); không truyền thì dùng ô chuẩn dz-pgico. */
export default function SidebarToggle({ path, className, children }) {
  const { level, toggle } = useSidebar()
  const mo = level === 'full'
  const nav = !children && path ? [...NAV_MAIN, ...NAV_BOTTOM].find(n => n.path === path) : null
  const nhan = mo ? 'Ẩn thanh menu' : 'Hiện thanh menu'
  return (
    <button type="button" className={(className || 'dz-pgico') + ' dz-sbtg'} onClick={toggle} title={nhan} aria-label={nhan} aria-expanded={mo}>
      {children || (nav && (
        // icon tĩnh của navigation.js (không phải dữ liệu người dùng), như NavIcon của thanh bên
        <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" dangerouslySetInnerHTML={{ __html: nav.icon }} />
      ))}
    </button>
  )
}
