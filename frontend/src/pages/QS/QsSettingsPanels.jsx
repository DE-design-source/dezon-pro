import { useEffect, useRef } from 'react'
import { Link } from 'react-router-dom'
import './QS.css'
import './qsSettings.css'
import AdminTab from './components/admin/AdminTab'
import CongTyTab from './components/congty/CongTyTab'
import ModalHost from './components/common/ModalHost'
import { QsSecCtx } from './components/common/Mroot'
import ErrorBoundary from './components/common/ErrorBoundary'
import { useQsStore, getState, setState, showTab } from './state/store'
import { useQsSession } from './session/QsSession'
import { reportClientError } from './api/http'

/* Tab Công ty của QS (super: CongTyTab; quản trị công ty: AdminTab), đặt trong trang Cài đặt (không còn nút trên thanh tab của /qs).
   Dùng lại nguyên AdminTab / CongTyTab: chúng tải dữ liệu khi panelVisible(tab) (= tab của store QS), nên lúc mục
   Cài đặt tương ứng đang mở thì đặt tab của store sang 'admin' / 'congty', rời mục thì trả lại tab cũ cho trang /qs.
   Trang Cài đặt phải bọc trong <QsDataProvider> (phiên QS + thông báo). */
export const QS_SETTINGS = [
  /* Quản trị Dezon Pro tách khỏi Công ty thành mục riêng (MarkUp 2026-12-15): cùng tab 'congty' của store, CongTyTab view='platform' */
  { key: 'qs-dezonpro', tab: 'congty', view: 'platform', label: 'Quản trị Dezon Pro' },
  { key: 'qs-congty', tab: 'congty', view: 'companies', label: 'Công ty' },
  /* Báo cáo SP nhập mới, nhắc gia hạn, thông báo Lark theo lịch tách khỏi Công ty thành mục riêng (MarkUp 2026-12-15): CongTyTab view='lark' */
  { key: 'qs-lark', tab: 'congty', view: 'lark', label: 'Báo cáo & Lark' },
  /* Gộp Admin vào Công ty (2026-12-21): super chỉ có mục qs-congty; admin / subadmin / Mod không vào được tab 'congty' nên giữ khoá
     qs-admin (AdminTab của công ty mình), cùng nhãn Công ty. Mở nhầm khoá kia (link cũ) thì qsSettingsKey đổi sang mục đúng */
  { key: 'qs-admin', tab: 'admin', view: 'admin', label: 'Công ty', noSuper: true },
  /* Yêu cầu xoá sản phẩm + mua hàng tách thành mục riêng (MarkUp 2026-11-12): cùng tab 'admin' của store, AdminTab view='yeucau' */
  { key: 'qs-yeucau', tab: 'admin', view: 'yeucau', label: 'Yêu cầu', adminOnly: true },
  { key: 'qs-nhatky', tab: 'admin', view: 'nhatky', label: 'Nhật ký hoạt động', adminOnly: true },
  /* adminOnly: chỉ admin / super ('subadmin' và Mod vào tab 'admin' nhưng chỉ thấy mục Công ty = tài khoản trong công ty) */
]

/* Đường dẫn mở thẳng 1 mục (vd. chuông thông báo của /qs mở chi tiết đơn ở Yêu cầu) */
export const qsSettingsPath = tab => '/cai-dat?tab=qs-' + tab

/* Khoá mục thực mở theo tài khoản: qs-admin và qs-congty là một mục Công ty (super: qs-congty; còn lại: qs-admin).
   Phiên chưa tải xong (me rỗng) thì giữ nguyên khoá */
export function qsSettingsKey(key, me) {
  if (!me || (key !== 'qs-admin' && key !== 'qs-congty')) return key
  return me.role === 'super' ? 'qs-congty' : 'qs-admin'
}

const mucOk_ = (t, { canTab, isSuper, isAdmin }) => canTab(t.tab) && !(t.noSuper && isSuper) && !(t.adminOnly && !isAdmin)

/* Các mục QS tài khoản đang đăng nhập được thấy (Quản trị Dezon Pro, Công ty, Báo cáo & Lark: super; Công ty của mình: admin / subadmin / Mod;
   Yêu cầu, Nhật ký: admin / super) */
export function useQsSettingsTabs() {
  const session = useQsSession()
  return session.me ? QS_SETTINGS.filter(t => mucOk_(t, session)) : []
}

const PANEL_STYLE = { flexDirection: 'column', gap: 10 }

/* Props: active = khoá mục Cài đặt đang mở, đã qua qsSettingsKey ('qs-admin' / 'qs-dezonpro' / 'qs-congty' / mục khác của Cài đặt) */
export default function QsSettingsPanels({ active }) {
  const session = useQsSession()
  const visSeq = useQsStore(s => s.visSeq)
  const cur = QS_SETTINGS.find(t => t.key === active)
  const tab = cur ? cur.tab : ''
  const me = session.me
  const allowed = !!me && !!cur && mucOk_(cur, session)
  /* Mục đang mở không phải của tab nào thì tab đó (đang ẩn) giữ view gần nhất: không vẽ lại nội dung khác, quay lại không nháy.
     AdminTab của super chỉ phục vụ Yêu cầu / Nhật ký nên không bao giờ nhận view 'admin' */
  const views = useRef({})
  if (allowed) views.current[tab] = cur.view

  /* Khung cột nội dung bên phải của Cài đặt (px của khung nhìn) -> biến --emb-* trên .qs-embed: hộp Sửa công ty
     phủ đúng cột này, không che menu trái và thanh đầu trang (congty.css, MarkUp 2026-12-15) */
  const rootRef = useRef(null)
  useEffect(() => {
    const root = rootRef.current
    const col = root && root.parentElement
    if (!col) return undefined
    const put = () => {
      const r = col.getBoundingClientRect()
      const st = root.style
      st.setProperty('--emb-t', Math.max(0, r.top) + 'px')
      st.setProperty('--emb-l', Math.max(0, r.left) + 'px')
      st.setProperty('--emb-r', Math.max(0, window.innerWidth - r.right) + 'px')
      st.setProperty('--emb-b', Math.max(0, window.innerHeight - r.bottom) + 'px')
    }
    put()
    const ro = new ResizeObserver(put)
    ro.observe(col)
    window.addEventListener('resize', put)
    return () => { ro.disconnect(); window.removeEventListener('resize', put) }
  }, [])

  useEffect(() => {
    if (!allowed) return undefined
    const prev = getState().tab
    showTab(tab)
    return () => { if (getState().tab === tab) setState({ tab: prev }) }
  }, [tab, allowed])

  /* Màu chính công ty, như .qs-page của /qs */
  const mau = session.congTy && session.congTy.mauChinh
  const brand = mau ? { '--primary': mau, '--blue': mau, '--dash-accent': mau } : null

  const guard = (key, el) => (
    <ErrorBoundary resetKey={key + '|' + (visSeq[key] || 0)} onError={e => reportClientError(e && e.message, 'render ' + key, key)}>{el}</ErrorBoundary>
  )
  const panel = key => ({ display: tab === key && allowed ? 'flex' : 'none', ...PANEL_STYLE })

  let note = null
  if (cur && !allowed) {
    const a = session.auth
    note = a === 'login' || a === 'unconfigured' || a === 'unreachable'
      ? <>Đăng nhập QS để dùng mục này. <Link to="/qs">Mở QS</Link></>
      : me ? 'Tài khoản không có quyền vào mục này.' : 'Đang tải…'
  }

  return (
    <div ref={rootRef} className="qs-page qs-embed" style={{ ...brand, display: cur ? 'flex' : 'none' }}>
      <QsSecCtx.Provider value={active || null}>
      <div className="qs-scroll qs-scroll-dash">
        {note && <div className="qsc-state">{note}</div>}
        {me && session.canTab('congty') && <div style={panel('congty')}>{guard('congty', <CongTyTab view={views.current.congty || 'companies'} />)}</div>}
        {me && session.canTab('admin') && <div style={panel('admin')}>{guard('admin', <AdminTab view={views.current.admin || (session.isSuper ? 'yeucau' : 'admin')} />)}</div>}
      </div>
      </QsSecCtx.Provider>
      <ModalHost />
    </div>
  )
}
