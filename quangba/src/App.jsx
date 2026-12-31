import { useSession } from './session'
import LoginPage from './LoginPage'
import SitePage from './SitePage'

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

export default function App() {
  const s = useSession()
  if (s.auth === 'checking') return <StatusCard late title="Dezon" text="Đang kiểm tra phiên đăng nhập…" />
  if (s.auth === 'unreachable') return <StatusCard title="Chưa mở được trang" text={s.error} onRetry={s.retry} />
  if (s.auth !== 'ready' || !s.me) return <LoginPage />
  return <SitePage key={String(s.me.id)} />
}
