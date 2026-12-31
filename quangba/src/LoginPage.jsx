import { useEffect, useRef, useState } from 'react'
import { useSession } from './session'
import { isAbort } from './api/http'
import logo from './assets/dezon-pro-logo-white.svg'

/* Màn đăng nhập (tài khoản Dezon Pro). Class đều có tiền tố bgl-, CSS ở styles/login.css. */
const svg = { viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', strokeWidth: 2, strokeLinecap: 'round', strokeLinejoin: 'round', 'aria-hidden': true }

export default function LoginPage() {
  const { login, error } = useSession()
  const [user, setUser] = useState('')
  const [pw, setPw] = useState('')
  const [show, setShow] = useState(false)
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState(error)
  const sending = useRef(false)   // khoá ngay trong lần bấm đầu, trước khi nút kịp vẽ lại thành khoá
  const userRef = useRef(null)
  const pwRef = useRef(null)

  useEffect(() => { setErr(error) }, [error])
  useEffect(() => { if (userRef.current) userRef.current.focus() }, [])

  async function submit(e) {
    e.preventDefault()
    if (sending.current) return
    if (!user.trim() || !pw) { setErr('Nhập tên đăng nhập và mật khẩu'); return }
    sending.current = true
    setBusy(true); setErr('')
    try {
      await login(user, pw)
    } catch (x) {
      if (!isAbort(x)) setErr((x && x.message) || 'Đăng nhập thất bại')
    } finally {
      sending.current = false
      setBusy(false)
    }
  }

  return (
    <div className="bgl-gate">
      <form className="bgl-card" onSubmit={submit}>
        <div className="bgl-brand">
          <img src={logo} alt="Dezon Pro" />
          <div className="bgl-tag">Đơn vị thiết kế, nhà cung cấp, dự án, sản phẩm</div>
        </div>
        <div className="bgl-body">
          <h1 className="bgl-h">Đăng nhập</h1>
          <div className="bgl-sub">Dùng tài khoản Dezon Pro do quản trị viên cấp</div>
          {err ? <div className="bgl-msg" role="alert">{err}</div> : null}
          <div className="bgl-field">
            <svg className="bgl-ic" {...svg}><path d="M20 21v-2a4 4 0 0 0-4-4H8a4 4 0 0 0-4 4v2" /><circle cx="12" cy="7" r="4" /></svg>
            <input ref={userRef} name="username" autoComplete="username" autoCapitalize="none" spellCheck={false} placeholder="Tên đăng nhập" aria-label="Tên đăng nhập"
              value={user} onChange={e => setUser(e.target.value)} />
          </div>
          <div className="bgl-field">
            <svg className="bgl-ic" {...svg}><rect x="3" y="11" width="18" height="11" rx="2" /><path d="M7 11V7a5 5 0 0 1 10 0v4" /></svg>
            <input ref={pwRef} name="password" type={show ? 'text' : 'password'} autoComplete="current-password" placeholder="Mật khẩu" aria-label="Mật khẩu"
              value={pw} onChange={e => setPw(e.target.value)} />
            <button type="button" className={'bgl-eye' + (show ? ' on' : '')} title={show ? 'Ẩn mật khẩu' : 'Hiện mật khẩu'} aria-label={show ? 'Ẩn mật khẩu' : 'Hiện mật khẩu'}
              onClick={() => { setShow(s => !s); if (pwRef.current) pwRef.current.focus() }}>
              <svg {...svg}><path d="M2 12s3-7 10-7 10 7 10 7-3 7-10 7-10-7-10-7Z" /><circle cx="12" cy="12" r="3" /></svg>
            </button>
          </div>
          <button type="submit" className="bgl-btn" disabled={busy}>{busy ? 'Đang đăng nhập…' : 'Đăng nhập'}</button>
          <div className="bgl-foot">© Dezon Pro</div>
        </div>
      </form>
    </div>
  )
}
