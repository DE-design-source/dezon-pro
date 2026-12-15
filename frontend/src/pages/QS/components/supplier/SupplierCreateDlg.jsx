import { useEffect, useId, useRef, useState } from 'react'
import Icon from '../../../../components/ui/Icon'
import { MrootPortal } from '../common/Mroot'
import { qsConfirm } from '../common/dialogs'
import { qbNorm_ } from '../../lib/format.js'
import '../common/common.css'
import './supplier.css'

/* Hộp "Tạo nhà cung cấp": tên (bắt buộc, không trùng), logo (tuỳ chọn), thông tin liên hệ, giới thiệu.
   Props: open, onClose(), onSave({ten, info:{xuatXu, website, dienThoai, email, diaChi, gioiThieu}, logoFile}) -> Promise<bool> (true thì đóng),
   exists: hàm (ten) => bool hoặc danh sách tên đã có (so bỏ dấu, không phân biệt hoa thường). */
const FIELDS = [['xuatXu', 'Xuất xứ', 'VD: Đức, Việt Nam', 'text'], ['website', 'Website', 'https://…', 'url'],
  ['dienThoai', 'Điện thoại', '', 'tel'], ['email', 'Email', '', 'email'], ['diaChi', 'Địa chỉ / showroom', '', 'text']]
const EMPTY = { ten: '', xuatXu: '', website: '', dienThoai: '', email: '', diaChi: '', gioiThieu: '' }
const s_ = v => String(v == null ? '' : v).trim()
const key_ = v => qbNorm_(s_(v)).replace(/\s+/g, ' ')

function isDup(exists, ten) {
  const k = key_(ten)
  if (!k || !exists) return false
  if (typeof exists === 'function') return !!exists(s_(ten))
  for (const x of exists) if (key_(x) === k) return true
  return false
}

export default function SupplierCreateDlg({ open, onClose, onSave, exists }) {
  const [f, setF] = useState(EMPTY)
  const [logo, setLogo] = useState(null)   // {file, url}
  const [err, setErr] = useState('')
  const [busy, setBusy] = useState(false)
  const uid = useId()
  const tenRef = useRef(null)
  const fileRef = useRef(null)
  const askRef = useRef(false)
  const liveRef = useRef(true)

  useEffect(() => { liveRef.current = true; return () => { liveRef.current = false } }, [])
  useEffect(() => {
    if (!open) return
    setF(EMPTY); setLogo(null); setErr(''); setBusy(false)
    const t = setTimeout(() => { if (tenRef.current) tenRef.current.focus() }, 40)
    return () => clearTimeout(t)
  }, [open])
  useEffect(() => () => { if (logo) URL.revokeObjectURL(logo.url) }, [logo])

  const dup = isDup(exists, f.ten)
  const dirty = Object.keys(EMPTY).some(k => s_(f[k])) || !!logo

  async function close() {
    if (busy || askRef.current) return
    if (dirty) {
      askRef.current = true
      const ok = await qsConfirm({ title: 'Bỏ nhà cung cấp đang tạo?', note: 'Thông tin vừa nhập sẽ không được lưu.', ok: 'Bỏ', huy: 'Tiếp tục nhập', nguyHiem: true })
      askRef.current = false
      if (!ok) return
    }
    onClose()
  }
  const closeRef = useRef(close)
  closeRef.current = close
  useEffect(() => {
    if (!open) return
    const esc = e => { if (e.key === 'Escape' && !askRef.current) { e.preventDefault(); closeRef.current() } }
    document.addEventListener('keydown', esc)
    return () => document.removeEventListener('keydown', esc)
  }, [open])

  function pick(e) {
    const file = e.target.files && e.target.files[0]
    e.target.value = ''
    if (!file) return
    if (!/^image\//.test(file.type)) { setErr('Logo chỉ nhận file ảnh (png, jpg, svg, webp…).'); return }
    setErr('')
    setLogo({ file, url: URL.createObjectURL(file) })
  }

  async function submit() {
    if (busy) return
    const ten = s_(f.ten)
    if (!ten) { setErr('Vui lòng nhập tên nhà cung cấp.'); if (tenRef.current) tenRef.current.focus(); return }
    if (dup) { if (tenRef.current) tenRef.current.focus(); return }
    const info = {}
    FIELDS.forEach(r => { info[r[0]] = s_(f[r[0]]) })
    info.gioiThieu = s_(f.gioiThieu)
    setErr(''); setBusy(true)
    let ok = false
    try { ok = !!(await onSave({ ten, info, logoFile: logo ? logo.file : null })) } catch (e) {
      if (liveRef.current) setErr('Không lưu được: ' + ((e && e.message) || e))
    }
    if (!liveRef.current) return
    setBusy(false)
    if (ok) onClose()
  }

  if (!open) return null
  const set = k => e => { setF({ ...f, [k]: e.target.value }); if (err) setErr('') }
  const enter = e => { if (e.key === 'Enter' && !e.nativeEvent.isComposing) { e.preventDefault(); submit() } }

  return (
    <MrootPortal>
      <div className="qsc-ov" onClick={e => { if (e.target === e.currentTarget) close() }}>
        <div className="qsc-dlg qs-sup-cd" role="dialog" aria-modal="true" aria-labelledby={uid + 'h'}>
          <div className="qs-sup-cd-h">
            <span className="ic"><Icon name="building" size={16} /></span>
            <h3 id={uid + 'h'}>Tạo nhà cung cấp</h3>
            <button type="button" className="qsc-x" title="Đóng hộp tạo nhà cung cấp" aria-label="Đóng hộp tạo nhà cung cấp" disabled={busy} onClick={close}>✕</button>
          </div>
          <div className="qs-sup-cd-b">
            <div className="qs-sup-cd-cols">
            <div className="qs-sup-cd-side">
              <div className="qs-sup-cd-logo">
                <button type="button" className={'qs-sup-cd-lbox' + (logo ? ' has' : '')} disabled={busy}
                  title={logo ? 'Đổi logo' : 'Chọn ảnh logo'} aria-label={logo ? 'Đổi logo' : 'Chọn ảnh logo'}
                  onClick={() => fileRef.current && fileRef.current.click()}>
                  {logo ? <img src={logo.url} alt="Logo xem trước" /> : <><Icon name="upload" size={18} /><span>Logo</span></>}
                </button>
                {logo
                  ? <button type="button" className="qs-sup-cd-lrm" disabled={busy} onClick={() => setLogo(null)}>Bỏ logo</button>
                  : <small>Tuỳ chọn</small>}
                <input ref={fileRef} type="file" accept="image/*" hidden onChange={pick} />
              </div>
              {FIELDS.map(r => (
                <div key={r[0]} className="qs-sup-cd-f">
                  <label htmlFor={uid + r[0]}>{r[1]}</label>
                  <input id={uid + r[0]} type={r[3]} value={f[r[0]]} placeholder={r[2]} disabled={busy} onChange={set(r[0])} onKeyDown={enter} />
                </div>
              ))}
            </div>
            <div className="qs-sup-cd-main">
              <div className={'qs-sup-cd-f' + (dup ? ' bad' : '')}>
                <label htmlFor={uid + 'ten'}>Tên nhà cung cấp <em>*</em></label>
                <input id={uid + 'ten'} ref={tenRef} value={f.ten} maxLength={120} disabled={busy} autoComplete="off"
                  placeholder="VD: TOTO, Dulux, Daikin" aria-invalid={dup || undefined} onChange={set('ten')} onKeyDown={enter} />
                {dup
                  ? <div className="qs-sup-cd-msg">Đã có nhà cung cấp này</div>
                  : <div className="qs-sup-cd-hint">Tên trùng với thương hiệu của sản phẩm thì sản phẩm sẽ hiện ở nhà cung cấp này.</div>}
              </div>
              <div className="qs-sup-cd-f grow">
                <label htmlFor={uid + 'gt'}>Giới thiệu</label>
                <textarea id={uid + 'gt'} rows={10} value={f.gioiThieu} disabled={busy}
                  placeholder="Lịch sử thương hiệu, thế mạnh, dòng sản phẩm chính…" onChange={set('gioiThieu')} />
              </div>
            </div>
            </div>
            {err ? <div className="qs-sup-cd-err" role="alert">{err}</div> : null}
          </div>
          <div className="qs-sup-cd-ft">
            <button type="button" className="qsc-btn" disabled={busy} onClick={close}>Huỷ</button>
            <button type="button" className="qsc-btn blue" disabled={busy || dup} onClick={submit}>
              <Icon name={busy ? 'refresh' : 'check'} size={14} />{busy ? 'Đang lưu…' : 'Tạo nhà cung cấp'}
            </button>
          </div>
        </div>
      </div>
    </MrootPortal>
  )
}
