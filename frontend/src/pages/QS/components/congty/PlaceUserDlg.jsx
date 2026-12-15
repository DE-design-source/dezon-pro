import { useState } from 'react'
import * as api from '../../api/qsApi'
import { qsConfirm } from '../common/dialogs'
import QsIcon from '../common/QsIcon'
import AdmDlg from '../admin/AdmDlg'

export const EMAIL_RE = /^[^\s@]+@[^\s@]+$/   // như máy chủ (users.reEmail)
const BAD_MSG = { username: 'Chưa nhập tên đăng nhập', hoTen: 'Chưa nhập họ tên', pw: 'Mật khẩu tối thiểu 4 ký tự', email: 'Email không hợp lệ' }
/* Đuôi ".<mã công ty>" của tên đăng nhập: ô nhập giữ phần đầu, đuôi trùng (dán cả "dung.decox") bỏ khi rời ô và khi gửi, như UserModal */
export const unHead = (v, ma) => {
  let s = String(v || '')
  const suf = ma ? '.' + String(ma).toLowerCase() : ''
  while (suf && s.trim().toLowerCase().endsWith(suf)) s = s.trim().slice(0, -suf.length)
  return s
}
export const unFull = (v, ma) => {
  const h = unHead(v, ma).trim()
  return h && ma ? h + '.' + ma : h
}

/* Hộp tạo tài khoản ngay trong một ô của bảng vai trò x công ty (tab Công ty, chỉ super).
   cell = {congTyId (null = chưa thuộc công ty), ma, ctTen, role, roleId (vai trò tự tạo | null), roleTen};
   onClose(), onSaved(user, msg). */
export default function PlaceUserDlg({ cell, onClose, onSaved }) {
  const ma = cell.congTyId ? cell.ma || '' : ''
  const [username, setUsername] = useState('')
  const [hoTen, setHoTen] = useState('')
  const [email, setEmail] = useState('')
  const [pw, setPw] = useState('')
  const [show, setShow] = useState(false)
  const [busy, setBusy] = useState(false)
  const [tried, setTried] = useState(false)
  const [err, setErr] = useState('')
  const full = unFull(username, ma)
  const em = email.trim().toLowerCase()
  const bad = {
    username: !unHead(username, ma).trim(),
    hoTen: !hoTen.trim(),
    pw: String(pw).length < 4,
    email: !!em && !EMAIL_RE.test(em),
  }
  const dirty = !!(username.trim() || hoTen.trim() || email.trim() || pw)

  async function close() {
    if (busy) return
    if (dirty && !(await qsConfirm({ title: 'Bỏ tài khoản đang nhập?', note: 'Các thông tin vừa nhập sẽ mất.', ok: 'Bỏ', nguyHiem: true }))) return
    onClose()
  }

  async function save() {
    setTried(true)
    const msg = ['username', 'hoTen', 'pw', 'email'].map(k => (bad[k] ? BAD_MSG[k] : '')).filter(Boolean)[0] || ''
    if (msg) { setErr(msg); return }
    setBusy(true); setErr('')
    try {
      const r = await api.createPlacedUser({
        username: full, hoTen: hoTen.trim(), email: em, password: pw,
        congTyId: cell.congTyId || null, role: cell.role, roleId: cell.roleId || null,
      })
      const u = (r && r.user) || null
      onSaved(u, 'Đã tạo tài khoản "' + ((u && u.username) || full) + '"')
    } catch (e) { setErr(e.message); setBusy(false) }
  }

  const fCls = k => `qsco-f${tried && bad[k] ? ' bad' : ''}`
  // câu lỗi ngay dưới ô bắt buộc, hiện từ lần bấm Tạo đầu tiên (như hộp vai trò)
  const fErr = k => (tried && bad[k] ? <i className="qsco-ferr">{BAD_MSG[k]}</i> : null)
  return (
    <AdmDlg icon="plus" title="Thêm tài khoản" className="qsco-pu" onClose={close}>
      <div className="qsco-pu-ctx">
        <span><i>Công ty</i><b>{cell.congTyId ? cell.ctTen || cell.ma : 'Chưa thuộc công ty'}</b></span>
        <span><i>Vai trò</i><b>{cell.roleTen}</b></span>
      </div>
      {!cell.congTyId ? (
        <div className="qsco-rd-note warn"><QsIcon name="lock" size={13} />
          <span>Tài khoản chưa thuộc công ty không đăng nhập được cho tới khi được kéo vào một công ty.</span></div>
      ) : null}
      <div className="qsco-form">
        <div className={fCls('username')}>
          <label><span>Tên đăng nhập<em className="qsco-req">*</em></span>{ma ? <i className="qsco-fhint">Đuôi .{ma} tự thêm</i> : null}</label>
          {ma ? (
            <div className="qsa-um2-un">
              <input value={username} onChange={e => setUsername(e.target.value)} autoComplete="off" autoFocus placeholder="vd: nguyenvana"
                onBlur={() => { const h = unHead(username, ma); if (h !== username) setUsername(h) }} aria-label={'Tên đăng nhập, đuôi .' + ma + ' tự thêm'} />
              <span className="qsa-um2-suf" title={'Mã công ty: ' + ma}>.{ma}</span>
            </div>
          ) : <input value={username} onChange={e => setUsername(e.target.value)} autoComplete="off" autoFocus placeholder="vd: nguyenvana" />}
          {ma && full ? <i className="qsa-f-hint">Tên đăng nhập sẽ là <b>{full}</b></i> : null}
          {fErr('username')}
        </div>
        <div className={fCls('hoTen')}>
          <label><span>Họ tên<em className="qsco-req">*</em></span></label>
          <input value={hoTen} onChange={e => setHoTen(e.target.value)} placeholder="Nguyễn Văn A" />
          {fErr('hoTen')}
        </div>
        <div className={fCls('email')}>
          <label><span>Email đăng nhập</span><i className="qsco-fhint">Có thể để trống</i></label>
          <input type="email" value={email} onChange={e => setEmail(e.target.value)} placeholder="vd: nguyenvana@congty.vn" autoComplete="off" />
          {email.trim() && bad.email ? <i className="qsa-f-warn">Email không hợp lệ</i> : null}
        </div>
        <div className={fCls('pw')}>
          <label><span>Mật khẩu<em className="qsco-req">*</em></span><i className="qsco-fhint">Tối thiểu 4 ký tự</i></label>
          <div className="qsco-pass">
            <input type={show ? 'text' : 'password'} value={pw} onChange={e => setPw(e.target.value)} placeholder="••••" autoComplete="new-password" />
            <button type="button" className="qsco-pass-b" title={show ? 'Ẩn mật khẩu' : 'Hiện mật khẩu'} onClick={() => setShow(s => !s)}><QsIcon name="eye" size={14} /></button>
          </div>
          {fErr('pw')}
        </div>
      </div>
      <div className="qsco-rd-f">
        {err ? <span className="qsco-ferr qsco-rd-err">{err}</span> : <span className="qsco-f-sp" />}
        <button type="button" className="qsa-btn sm" disabled={busy} onClick={close}>Huỷ</button>
        <button type="button" className="qsa-btn sm blue" disabled={busy} onClick={save}>{busy ? 'Đang tạo…' : 'Tạo tài khoản'}</button>
      </div>
    </AdmDlg>
  )
}
