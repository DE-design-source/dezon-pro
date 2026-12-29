import { useEffect, useState } from 'react'
import { Navigate, Route, Routes, useLocation, useNavigate } from 'react-router-dom'
import { useSession } from './session'
import LoginPage from './LoginPage'
import QuotePage from './QuotePage'

/* Class của file này và LoginPage.jsx đều có tiền tố bgl-, CSS ở styles/login.css (không dùng class nào của Dezon Pro). */

/* late: quá 0,6 giây mới hiện, phiên thường kiểm tra xong trước đó nên không nháy thẻ mỗi lần tải trang */
function StatusCard({ title, text, onRetry, late }) {
  return (
    <div className={'bgl-gate plain' + (late ? ' bgl-late' : '')}>
      <div className="bgl-status" role="status">
        <div className="bgl-status-t">{title}</div>
        <div className="bgl-status-x">{text}</div>
        {onRetry ? <button type="button" className="bgl-btn sm" onClick={onRetry}>Thử lại</button> : null}
      </div>
    </div>
  )
}

function Gate() {
  const s = useSession()
  const navigate = useNavigate()
  const uid = s.auth === 'ready' && s.me ? String(s.me.id) : ''
  const [owner, setOwner] = useState('')   // tài khoản mà địa chỉ ?id= đang mở thuộc về
  useEffect(() => {
    if (!uid || uid === owner) return
    if (owner) navigate('/', { replace: true })   // đổi tài khoản: yêu cầu đang mở là của người trước
    setOwner(uid)
  }, [uid, owner, navigate])

  if (s.auth === 'unconfigured') return <StatusCard title="Báo giá" text="Chưa cấu hình địa chỉ máy chủ (VITE_API_URL) nên chưa đăng nhập được." />
  if (s.auth === 'checking') return <StatusCard late title="Báo giá" text="Đang kiểm tra phiên đăng nhập…" />
  if (s.auth === 'unreachable') return <StatusCard title="Chưa mở được trang Báo giá" text={s.error} onRetry={s.retry} />
  if (!uid) return <LoginPage />
  return uid === owner ? <QuotePage key={uid} /> : null
}

/* Địa chỉ cũ (/bao-gia, /<mã công ty>/bao-gia) và mọi đường lạ: về trang chính, giữ nguyên ?id=...&tab=... */
function ToHome() {
  const { search } = useLocation()
  return <Navigate to={{ pathname: '/', search }} replace />
}

export default function App() {
  return (
    <Routes>
      <Route path="/" element={<Gate />} />
      <Route path="*" element={<ToHome />} />
    </Routes>
  )
}
