import { lazy, Suspense, useEffect } from 'react'
import { Routes, Route, Navigate } from 'react-router-dom'
import { ThemeProvider } from './context/ThemeContext'
import AppShell from './components/layout/AppShell'
import AppGate from './components/layout/AppGate'
import PageGuard from './components/layout/PageGuard'
import './assets/styles/pageStyles'

/* Mỗi trang là một gói JS riêng, chỉ tải khi mở; trình duyệt rảnh thì tải trước lần lượt (preloadPages) để chuyển trang không phải chờ.
   CSS của trang vẫn nạp từ đầu, đúng thứ tự cũ: assets/styles/pageStyles.js */
const LOAD = {
  Dashboard: () => import('./pages/Dashboard/Dashboard'),
  Chat: () => import('./pages/Chat/Chat'),
  Marketing: () => import('./pages/Marketing/Marketing'),
  KinhDoanh: () => import('./pages/KinhDoanh/KinhDoanh'),
  DuAn: () => import('./pages/DuAn/DuAn'),
  QuanLyThietKe: () => import('./pages/QuanLyThietKe/QuanLyThietKe'),
  Gantt: () => import('./pages/Gantt/Gantt'),
  NhiemVu: () => import('./pages/NhiemVu/NhiemVu'),
  ChamCong: () => import('./pages/ChamCong/ChamCong'),
  ChamCongMobile: () => import('./pages/ChamCongMobile/ChamCongMobile'),
  TaiChinh: () => import('./pages/TaiChinh/TaiChinh'),
  QS: () => import('./pages/QS/QS'),
  QSPro: () => import('./pages/QSPro/QSPro'),
  BIM: () => import('./pages/BIM/BIM'),
  MuaHang: () => import('./pages/MuaHang/MuaHang'),
  BaoGiaRedirect: () => import('./components/layout/BaoGiaRedirect'),
  Wiki: () => import('./pages/Wiki/Wiki'),
  Lich: () => import('./pages/Lich/Lich'),
  BanLamViec: () => import('./pages/BanLamViec/BanLamViec'),
  SanXuat: () => import('./pages/SanXuat/SanXuat'),
  IT: () => import('./pages/IT/IT'),
  RD: () => import('./pages/RD/RD'),
  CaiDat: () => import('./pages/CaiDat/CaiDat'),
  DangKy: () => import('./pages/DangKy/DangKy'),
}
/* Vừa cập nhật bản mới thì gói trang cũ không còn trên máy chủ: tải lại trang một lần để lấy bản mới */
const RELOAD_KEY = 'dz-page-reload'
function lazyPage(load) {
  return lazy(() => load().then(m => { sessionStorage.removeItem(RELOAD_KEY); return m }, err => {
    if (sessionStorage.getItem(RELOAD_KEY) === location.pathname) throw err
    sessionStorage.setItem(RELOAD_KEY, location.pathname)
    location.reload()
    return new Promise(() => {})
  }))
}
const Dashboard = lazyPage(LOAD.Dashboard)
const Chat = lazyPage(LOAD.Chat)
const Marketing = lazyPage(LOAD.Marketing)
const KinhDoanh = lazyPage(LOAD.KinhDoanh)
const DuAn = lazyPage(LOAD.DuAn)
const QuanLyThietKe = lazyPage(LOAD.QuanLyThietKe)
const Gantt = lazyPage(LOAD.Gantt)
const NhiemVu = lazyPage(LOAD.NhiemVu)
const ChamCong = lazyPage(LOAD.ChamCong)
const ChamCongMobile = lazyPage(LOAD.ChamCongMobile)
const TaiChinh = lazyPage(LOAD.TaiChinh)
const QS = lazyPage(LOAD.QS)
const QSPro = lazyPage(LOAD.QSPro)
const BIM = lazyPage(LOAD.BIM)
const MuaHang = lazyPage(LOAD.MuaHang)
const BaoGiaRedirect = lazyPage(LOAD.BaoGiaRedirect)
const Wiki = lazyPage(LOAD.Wiki)
const Lich = lazyPage(LOAD.Lich)
const BanLamViec = lazyPage(LOAD.BanLamViec)
const SanXuat = lazyPage(LOAD.SanXuat)
const IT = lazyPage(LOAD.IT)
const RD = lazyPage(LOAD.RD)
const CaiDat = lazyPage(LOAD.CaiDat)
const DangKy = lazyPage(LOAD.DangKy)

const idle = fn => (typeof requestIdleCallback === 'function' ? requestIdleCallback(fn, { timeout: 4000 }) : setTimeout(fn, 300))
let preloaded = false
function preloadPages() {
  if (preloaded || navigator.connection?.saveData) return
  preloaded = true
  const list = Object.values(LOAD)
  const step = () => { const load = list.shift(); if (load) load().catch(() => { /* mở trang sẽ tải lại */ }).finally(() => idle(step)) }
  setTimeout(() => idle(step), 3000)
}

export default function App() {
  useEffect(preloadPages, [])
  return (
    <ThemeProvider>
      <Suspense fallback={null}>
        <Routes>
          {/* Đăng ký tự phục vụ: không cần đăng nhập nên nằm ngoài AppGate; 'dang-ky' có trong ROUTE_SEGS (services/companyPath.js) */}
          <Route path="dang-ky" element={<DangKy />} />
          {/* trang Báo giá của nhà cung cấp là app riêng (baogia/), có màn đăng nhập riêng: ngoài AppGate để khỏi đăng nhập hai lần */}
          <Route path="bao-gia" element={<BaoGiaRedirect />} />
          {/* Một đăng nhập cho mọi trang (AppGate); quyền từng trang kiểm trong AppShell / QSPro theo data/navigation.js */}
          <Route element={<AppGate />}>
            {/* QS Pro (trang ngoài) phủ kín màn hình, nằm ngoài AppShell nên không có sidebar */}
            <Route path="qs-pro" element={<PageGuard><QSPro /></PageGuard>} />
            <Route element={<AppShell />}>
              <Route index element={<Dashboard />} />
              <Route path="chat" element={<Chat />} />
              {/* link mời vào nhóm chat (API.md "Quản trị nhóm" - đường dẫn tham gia) */}
              <Route path="chat/join/:token" element={<Chat />} />
              {/* xác nhận đăng nhập bằng mã QR: /chat/qr#<mã> (API.md "Đăng nhập bằng QR") */}
              <Route path="chat/qr" element={<Chat />} />
              <Route path="marketing" element={<Marketing />} />
              {/* /kinh-doanh/<mã khách> = link riêng của 1 khách hàng (sao chép gửi cho nhân viên); 1 route tham số tuỳ chọn để trang không dựng lại khi mở khách */}
              <Route path="kinh-doanh/:leadId?" element={<KinhDoanh />} />
              <Route path="du-an" element={<DuAn />} />
              <Route path="quan-ly-thiet-ke" element={<QuanLyThietKe />} />
              <Route path="gantt" element={<Gantt />} />
              <Route path="nhiem-vu" element={<NhiemVu />} />
              <Route path="cham-cong" element={<ChamCong />} />
              <Route path="cham-cong-mobile" element={<ChamCongMobile />} />
              <Route path="tai-chinh" element={<TaiChinh />} />
              <Route path="qs" element={<QS />} />
              <Route path="bim" element={<BIM />} />
              <Route path="mua-hang" element={<MuaHang />} />
              <Route path="wiki" element={<Wiki />} />
              <Route path="lich" element={<Lich />} />
              <Route path="ban-lam-viec" element={<BanLamViec />} />
              <Route path="san-xuat" element={<SanXuat />} />
              <Route path="it" element={<IT />} />
              <Route path="rd" element={<RD />} />
              <Route path="cai-dat" element={<CaiDat />} />
              <Route path="*" element={<Navigate to="/" replace />} />
            </Route>
          </Route>
        </Routes>
      </Suspense>
    </ThemeProvider>
  )
}
