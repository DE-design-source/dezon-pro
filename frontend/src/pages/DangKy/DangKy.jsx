import { useRef, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import logo from '../../assets/logo/dezon-pro-logo-white.svg'
import '../../components/layout/AppGate.css'
import './DangKy.css'
import { CT_GROUPS, ctType, useCompanyTypes } from '../QS/lib/companyTypes'
import { maCamErr, slugMa } from '../QS/components/congty/CongTyForm'
import { register } from './api'

const EMAIL_RE = /^[^\s@]+@[^\s@]+$/   // như máy chủ (users.reEmail)
const SDT_OK = s => /^[0-9+().\s-]+$/.test(s) && s.replace(/\D/g, '').length >= 9

/* Trang đăng ký tự phục vụ (/dang-ky, ngoài AppGate): chọn loại người dùng (lib/companyTypes.js) rồi nhập thông tin.
   Tổ chức: tạo công ty + tài khoản Admin; Cá nhân: công ty một người. Khách mua hàng dùng trang riêng (làm sau).
   Gói tính năng lấy theo gói mặc định của loại (máy chủ quyết định). */
export default function DangKy() {
  useCompanyTypes()
  const nav = useNavigate()
  const [grp, setGrp] = useState('to-chuc')
  const [loai, setLoai] = useState('')
  const [f, setF] = useState({ ten: '', ma: '', email: '', sdt: '', hoTen: '', user: '', pw: '', pw2: '' })
  const [maTay, setMaTay] = useState(false)
  const [tried, setTried] = useState(false)
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState('')
  const [done, setDone] = useState(null)
  const sent = useRef(false)
  const g = CT_GROUPS.filter(x => x.key === grp)[0]
  const caNhan = grp === 'ca-nhan'
  const khach = loai === 'khach'
  const v = k => String(f[k] || '').trim()
  // Mã: tự sinh từ tên tổ chức (cá nhân: họ tên) tới khi người dùng tự sửa
  const maGoc = caNhan ? v('hoTen') : v('ten')
  const ma = maTay ? slugMa(f.ma) : slugMa(maGoc)
  const set = (k, x) => setF(s => ({ ...s, [k]: x }))

  function pickGrp(k) {
    setGrp(k); setErr('')
    const one = CT_GROUPS.filter(x => x.key === k)[0].items
    setLoai(one.length === 1 ? one[0][0] : (ctType(loai) && ctType(loai).group === k ? loai : ''))
  }

  const E = {}
  if (!loai) E.loai = 'Chọn loại phù hợp với bạn'
  if (!caNhan && !v('ten')) E.ten = 'Chưa nhập tên tổ chức'
  if (!ma) E.ma = 'Mã phải có chữ hoặc số'
  else if (maCamErr(ma)) E.ma = maCamErr(ma)
  if (!v('hoTen')) E.hoTen = 'Chưa nhập họ tên'
  if (!v('email')) E.email = 'Chưa nhập email'
  else if (!EMAIL_RE.test(v('email'))) E.email = 'Email không hợp lệ'
  if (!v('sdt')) E.sdt = 'Chưa nhập số điện thoại'
  else if (!SDT_OK(v('sdt'))) E.sdt = 'Số điện thoại không hợp lệ'
  if (!slugMa(f.user)) E.user = 'Chưa nhập tên đăng nhập'
  if (f.pw.length < 4) E.pw = 'Mật khẩu tối thiểu 4 ký tự'
  else if (f.pw !== f.pw2) E.pw2 = 'Mật khẩu nhập lại không khớp'
  const userFull = slugMa(f.user) ? slugMa(f.user) + (ma ? '.' + ma : '') : ''
  const shown = tried ? E : {}

  async function submit(e) {
    e.preventDefault()
    if (busy || sent.current || khach) return
    setTried(true)
    const ks = Object.keys(E)
    if (ks.length) { setErr(ks.length > 1 ? 'Còn ' + ks.length + ' ô chưa nhập đủ hoặc chưa đúng' : E[ks[0]]); return }
    setBusy(true); setErr('')
    const body = {
      phanLoai: loai, ten: caNhan ? v('hoTen') : v('ten'), ma, email: v('email').toLowerCase(), sdt: v('sdt'),
      hoTen: v('hoTen'), username: userFull, password: f.pw,
    }
    try {
      const r = await register(body)
      sent.current = true
      setDone({ user: (r && r.username) || userFull, choDuyet: !!(r && r.choDuyet) })
    } catch (x) {
      const st = x && x.status
      setErr(st === 429 ? 'Gửi quá nhiều lần, thử lại sau ít phút'
        : st === 404 ? 'Máy chủ chưa mở chức năng đăng ký. Vui lòng liên hệ Dezon để được cấp tài khoản.'
          : (x && x.message) || 'Đăng ký không thành công, thử lại sau')
      setBusy(false)
    }
  }

  const fld = (k, label, input, hint) => (
    <label className={`dk-f${shown[k] ? ' bad' : ''}`}>
      <span className="dk-f-l">{label}<em>*</em></span>
      {input}
      {shown[k] ? <span className="dk-f-err">{shown[k]}</span> : hint ? <span className="dk-f-hint">{hint}</span> : null}
    </label>
  )
  const inp = (k, ph, extra) => <input value={f[k]} onChange={e => set(k, e.target.value)} placeholder={ph} {...extra} />

  return (
    <div className="dz-gate dk-page">
      <div className="dk-card">
        <div className="dz-login-brand">
          <img src={logo} alt="Dezon Pro" />
          <div className="dz-login-tag">Một tài khoản cho mọi phần mềm của Dezon</div>
        </div>
        {done ? (
          <div className="dk-body dk-done">
            <div className="dk-ok-ic" aria-hidden="true">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="3" strokeLinecap="round" strokeLinejoin="round"><path d="M20 6 9 17l-5-5" /></svg>
            </div>
            <h1 className="dk-h">{done.choDuyet ? 'Đã gửi đăng ký, đang chờ duyệt' : 'Đã đăng ký'}</h1>
            <p className="dk-sub">{done.choDuyet
              ? 'Tài khoản chưa đăng nhập được cho tới khi Dezon duyệt. Dezon sẽ báo qua email; sau khi được duyệt, đăng nhập bằng:'
              : 'Tài khoản đã sẵn sàng. Đăng nhập bằng:'}</p>
            <div className="dk-acc">{done.user}</div>
            <button type="button" className="dk-btn" onClick={() => nav('/')}>Đến trang đăng nhập</button>
          </div>
        ) : (
          <form className="dk-body" onSubmit={submit} noValidate>
            <h1 className="dk-h">Đăng ký tài khoản</h1>
            <p className="dk-sub">Chọn loại phù hợp, gói tính năng sẽ theo loại bạn chọn.</p>

            <div className="dk-sec">Bạn là</div>
            <div className="dk-seg" role="radiogroup" aria-label="Nhóm người dùng">
              {CT_GROUPS.map(x => (
                <button key={x.key} type="button" role="radio" aria-checked={grp === x.key} className={`dk-seg-b${grp === x.key ? ' on' : ''}`} onClick={() => pickGrp(x.key)}>{x.ten}</button>
              ))}
            </div>
            {g.items.length ? (
              <div className={`dk-chips${shown.loai ? ' bad' : ''}`} role="radiogroup" aria-label="Loại">
                {g.items.map(([k, ten]) => (
                  <button key={k} type="button" role="radio" aria-checked={loai === k} className={`dk-chip${loai === k ? ' on' : ''}`} onClick={() => { setLoai(k); setErr('') }}>{ten}</button>
                ))}
              </div>
            ) : null}
            {shown.loai ? <div className="dk-f-err">{shown.loai}</div> : null}

            <div className={`dk-forms${khach ? ' off' : ''}`}>
              {khach ? <div className="dk-note dk-cover">Trang riêng cho khách mua hàng đang được xây dựng. Hiện chưa đăng ký được, vui lòng quay lại sau.</div> : null}
                <div className="dk-sec">{caNhan ? 'Thông tin của bạn' : 'Thông tin tổ chức'}</div>
                <div className="dk-grid">
                  {caNhan ? fld('hoTen', 'Họ tên', inp('hoTen', 'VD: Nguyễn Văn A', { autoComplete: 'name' }))
                    : fld('ten', 'Tên tổ chức', inp('ten', 'VD: Nội thất An Phát', { autoComplete: 'organization' }))}
                  {fld('ma', caNhan ? 'Mã của bạn' : 'Mã công ty',
                    <input value={maTay ? f.ma : ma} placeholder="vd: an-phat" autoCapitalize="none" spellCheck={false}
                      onChange={e => { setMaTay(true); set('ma', e.target.value) }} />,
                    ma ? 'Đường dẫn: pro.dezon.vn/' + ma : 'Chữ không dấu, số, dấu gạch ngang')}
                  {fld('email', 'Email', inp('email', 'ten@congty.vn', { type: 'email', autoComplete: 'email' }))}
                  {fld('sdt', 'Điện thoại', inp('sdt', '09xx xxx xxx', { type: 'tel', autoComplete: 'tel' }))}
                </div>
                <div className="dk-sec">Tài khoản đăng nhập{caNhan ? '' : ' (Admin của công ty)'}</div>
                <div className="dk-grid">
                  {caNhan ? null : fld('hoTen', 'Họ tên người quản trị', inp('hoTen', 'VD: Nguyễn Văn A', { autoComplete: 'name' }))}
                  {fld('user', 'Tên đăng nhập',
                    <span className="dk-sfx">
                      <input value={f.user} onChange={e => set('user', e.target.value)} placeholder="vd: dung" autoCapitalize="none" spellCheck={false} autoComplete="username" />
                      {ma ? <span className="dk-sfx-t">.{ma}</span> : null}
                    </span>,
                    userFull ? 'Đăng nhập bằng ' + userFull + ' hoặc email' : '')}
                  {fld('pw', 'Mật khẩu', inp('pw', 'Tối thiểu 4 ký tự', { type: 'password', autoComplete: 'new-password' }))}
                  {fld('pw2', 'Nhập lại mật khẩu', inp('pw2', 'Nhập lại', { type: 'password', autoComplete: 'new-password' }))}
                </div>
            </div>

            {err ? <div className="dk-msg" role="alert">{err}</div> : null}
            <button type="submit" className="dk-btn" disabled={busy || khach}>{busy ? 'Đang gửi…' : 'Đăng ký'}</button>
            <div className="dk-foot">Đã có tài khoản? <button type="button" className="dk-link" onClick={() => nav('/')}>Đăng nhập</button></div>
          </form>
        )}
      </div>
    </div>
  )
}
