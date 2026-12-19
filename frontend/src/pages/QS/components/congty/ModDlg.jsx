import { useState } from 'react'
import * as api from '../../api/qsApi'
import { qsConfirm } from '../common/dialogs'
import QsIcon from '../common/QsIcon'
import AdmDlg from '../admin/AdmDlg'
import { qbNorm_ } from '../../lib/format'
import { EMAIL_RE, unHead, unFull } from './PlaceUserDlg'
import { PLATFORM_MA, staffRoles } from './platformUtil'

const BAD_MSG = {
  username: 'Chưa nhập tên đăng nhập', hoTen: 'Chưa nhập họ tên', pw: 'Mật khẩu tối thiểu 4 ký tự', email: 'Email không hợp lệ',
  role: 'Chưa chọn nhóm quyền', cts: 'Chọn ít nhất một công ty hoặc Tất cả công ty',
}
const CTS_ONE = 'Chọn ít nhất một công ty'   // người tạo không có "Tất cả công ty" (Mod chỉ giao trong công ty của mình)
const FIND_MIN = 9   // từ chừng này công ty thì hiện ô tìm

/* Hộp Thêm / Sửa Mod của Dezon Pro: nhân viên Dezon Pro làm việc ở các công ty được giao, theo một nhóm quyền.
   Super / Dev mở ở tab Công ty; Mod mở ở tab Admin để tạo Mod khác, chỉ giao trong công ty của chính mình (máy chủ kiểm tập con).
   mod = null (tạo mới) | {id, username, hoTen, email, roleId, allCompanies, companyIds}; roles = vai trò tự tạo; companies = công ty chọn được;
   allowAll = có lựa chọn "Tất cả công ty" (Mod chỉ có khi chính mình được giao tất cả); onClose(), onSaved(msg). */
export default function ModDlg({ mod, roles, companies, allowAll = true, onClose, onSaved }) {
  const isNew = !mod
  const m = mod || {}
  const [username, setUsername] = useState('')
  const [hoTen, setHoTen] = useState(m.hoTen || '')
  const [email, setEmail] = useState(m.email || '')
  const [pw, setPw] = useState('')
  const [show, setShow] = useState(false)
  const [roleId, setRoleId] = useState(m.roleId ? String(m.roleId) : '')
  const [all, setAll] = useState(allowAll && !!m.allCompanies)
  const [cts, setCts] = useState(() => (m.companyIds || []).map(String))
  const [find, setFind] = useState('')
  const [busy, setBusy] = useState(false)
  const [tried, setTried] = useState(false)
  const [err, setErr] = useState('')
  const list = staffRoles(roles)
  const full = unFull(username, PLATFORM_MA)
  const em = email.trim().toLowerCase()
  const bad = {
    username: isNew && !unHead(username, PLATFORM_MA).trim(),
    hoTen: !hoTen.trim(),
    pw: isNew && String(pw).length < 4,
    email: !!em && em !== String(m.email || '') && !EMAIL_RE.test(em),
    role: !list.some(r => String(r.id) === roleId),
    cts: !all && !cts.length,
  }
  const key = JSON.stringify([username.trim(), hoTen.trim(), em, pw, roleId, all, all ? [] : cts.slice().sort()])
  const [key0] = useState(key)
  const q = qbNorm_(find)
  const shown = q ? companies.filter(c => qbNorm_((c.ten || '') + ' ' + (c.ma || '')).indexOf(q) >= 0) : companies
  const toggle = id => setCts(s => (s.indexOf(id) >= 0 ? s.filter(x => x !== id) : s.concat(id)))

  async function close() {
    if (busy) return
    if (key !== key0 && !(await qsConfirm({ title: 'Bỏ thay đổi?', note: 'Các thông tin vừa nhập sẽ mất.', ok: 'Bỏ', nguyHiem: true }))) return
    onClose()
  }

  async function save() {
    setTried(true)
    const msg = Object.keys(BAD_MSG).map(k => (bad[k] ? errMsg(k) : '')).filter(Boolean)[0] || ''
    if (msg) { setErr(msg); return }
    setBusy(true); setErr('')
    const d = { hoTen: hoTen.trim(), email: em, roleId, allCompanies: all, companyIds: all ? [] : cts }
    try {
      if (isNew) {
        const r = await api.createMod({ ...d, username: full, password: pw })
        onSaved('Đã tạo Mod "' + ((r && r.user && r.user.username) || full) + '"')
      } else {
        await api.updateMod(m.id, d)
        onSaved('Đã lưu Mod "' + m.username + '"')
      }
    } catch (e) { setErr(e.message); setBusy(false) }
  }

  function errMsg(k) { return k === 'cts' && !allowAll ? CTS_ONE : BAD_MSG[k] }
  const fCls = k => `qsco-f${tried && bad[k] ? ' bad' : ''}`
  const fErr = k => (tried && bad[k] ? <i className="qsco-ferr">{errMsg(k)}</i> : null)
  return (
    <AdmDlg icon={isNew ? 'plus' : 'edit'} title={isNew ? 'Thêm Mod Dezon Pro' : 'Sửa Mod: ' + m.username} className="qsco-pu" onClose={close}>
      <div className="qsco-form">
        <div className={fCls('username')}>
          <label><span>Tên đăng nhập{isNew ? <em className="qsco-req">*</em> : null}</span>{isNew ? null : <i className="qsco-fhint">Không đổi được</i>}</label>
          {isNew ? (
            <div className="qsa-um2-un">
              <input value={username} onChange={e => setUsername(e.target.value)} autoComplete="off" autoFocus placeholder="vd: nguyenvana"
                onBlur={() => { const h = unHead(username, PLATFORM_MA); if (h !== username) setUsername(h) }} aria-label={'Tên đăng nhập, đuôi .' + PLATFORM_MA + ' tự thêm'} />
              <span className="qsa-um2-suf">.{PLATFORM_MA}</span>
            </div>
          ) : <input value={m.username || ''} readOnly />}
          {fErr('username')}
        </div>
        <div className={fCls('hoTen')}>
          <label><span>Họ tên<em className="qsco-req">*</em></span></label>
          <input value={hoTen} onChange={e => setHoTen(e.target.value)} placeholder="Nguyễn Văn A" maxLength={100} />
          {fErr('hoTen')}
        </div>
        <div className={fCls('email') + (isNew ? '' : ' wide')}>
          <label><span>Email đăng nhập</span><i className="qsco-fhint">Có thể để trống</i></label>
          <input type="email" value={email} onChange={e => setEmail(e.target.value)} placeholder="vd: nguyenvana@congty.vn" autoComplete="off" />
          {fErr('email')}
        </div>
        {isNew ? (
          <div className={fCls('pw')}>
            <label><span>Mật khẩu<em className="qsco-req">*</em></span><i className="qsco-fhint">Tối thiểu 4 ký tự</i></label>
            <div className="qsco-pass">
              <input type={show ? 'text' : 'password'} value={pw} onChange={e => setPw(e.target.value)} placeholder="••••" autoComplete="new-password" />
              <button type="button" className="qsco-pass-b" title={show ? 'Ẩn mật khẩu' : 'Hiện mật khẩu'} onClick={() => setShow(s => !s)}><QsIcon name="eye" size={14} /></button>
            </div>
            {fErr('pw')}
          </div>
        ) : null}
        <div className={fCls('role') + ' wide'}>
          <label><span>Nhóm quyền<em className="qsco-req">*</em></span><i className="qsco-fhint">Đặt ở mục Quyền theo phòng ban</i></label>
          <select value={roleId} onChange={e => setRoleId(e.target.value)}>
            <option value="">{list.length ? '— Chọn nhóm quyền —' : '— Chưa có nhóm quyền cấp Nhân viên —'}</option>
            {list.map(r => <option key={r.id} value={String(r.id)}>{r.name}</option>)}
          </select>
          {fErr('role')}
        </div>
      </div>
      <div className="qsco-grp-t qsco-md-h">Công ty được giao</div>
      {allowAll ? (
        <label className={`qsco-sw${all ? ' on' : ''}`}>
          <input type="checkbox" checked={all} onChange={e => setAll(e.target.checked)} />
          <span className="qsco-sw-b" />
          <span className="qsco-sw-t"><b>Tất cả công ty</b><i>Gồm cả công ty tạo sau này.</i></span>
        </label>
      ) : null}
      {!all ? (
        <>
          {companies.length >= FIND_MIN ? (
            <div className="qsco-f qsco-md-find"><input value={find} onChange={e => setFind(e.target.value)} placeholder="Tìm công ty" aria-label="Tìm công ty" /></div>
          ) : null}
          <div className="qsco-md-cts">
            {shown.map(c => {
              const id = String(c.id), on = cts.indexOf(id) >= 0
              return (
                <label key={id} className={`qsco-fchk${on ? ' on' : ''}`} title={c.ten + ' (' + c.ma + ')'}>
                  <input type="checkbox" checked={on} onChange={() => toggle(id)} />
                  <span className="qsco-fchk-box">{on ? <QsIcon name="check" size={11} stroke={3} /> : null}</span>
                  <span className="qsco-fchk-t">{c.ten || c.ma}</span>
                </label>
              )
            })}
            {!shown.length ? <span className="qsco-mx-muted">{companies.length ? 'Không có công ty khớp.' : 'Chưa có công ty nào.'}</span> : null}
          </div>
          {tried && bad.cts ? <i className="qsco-ferr">{errMsg('cts')}</i> : null}
        </>
      ) : null}
      <div className="qsco-rd-f">
        {err ? <span className="qsco-ferr qsco-rd-err">{err}</span> : <span className="qsco-f-sp" />}
        <button type="button" className="qsa-btn sm" disabled={busy} onClick={close}>Huỷ</button>
        <button type="button" className="qsa-btn sm blue" disabled={busy} onClick={save}>{busy ? 'Đang lưu…' : isNew ? 'Tạo Mod' : 'Lưu'}</button>
      </div>
    </AdmDlg>
  )
}
