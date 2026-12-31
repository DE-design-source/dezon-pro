import { useEffect, useId, useRef, useState } from 'react'
import { MrootPortal } from './Mroot'
import './common.css'

/* Hộp nhập liệu (port askInput_, PUB/app.js:2203-2240). Thường mở qua qsAsk() (dialogs.js).
   Props: opts = {title, note, label, value, type, placeholder, fields[{key,label,value,type,placeholder}], required,
                  confirmText | ok, check, submit}; onDone(kết quả): 1 ô -> chuỗi đã trim (ô mật khẩu giữ nguyên), nhiều ô -> {key: chuỗi},
                  Huỷ / Esc / bấm ra ngoài -> null.
   Ô trống khi required !== false -> báo "Vui lòng nhập đầy đủ." và không đóng.
   check(kết quả) -> câu lỗi | '' : sai thì báo ngay trong hộp, không đóng.
   submit(kết quả) -> Promise: khoá nút khi đang gửi; lỗi thì báo câu lỗi trong hộp, không đóng; xong mới đóng.
   Ô mật khẩu có autoComplete="new-password": trình duyệt không tự điền mật khẩu đã lưu vào ô (chữ gõ thêm bị nối sau). */
export default function InputDialog({ opts, onDone }) {
  const o = opts || {}
  const fields = o.fields || [{ key: 'v', label: o.label || '', value: o.value || '', type: o.type || 'text', placeholder: o.placeholder || '' }]
  const [vals, setVals] = useState(() => fields.map(f => (f.value == null ? '' : String(f.value))))
  const [err, setErr] = useState('')
  const [busy, setBusy] = useState(false)
  const uid = useId()
  const firstRef = useRef(null)
  const busyRef = useRef(false)
  const doneRef = useRef(onDone)
  doneRef.current = onDone
  const cancel = () => { if (!busyRef.current) doneRef.current(null) }

  useEffect(() => {
    const esc = e => { if (e.key === 'Escape' && !busyRef.current) doneRef.current(null) }
    document.addEventListener('keydown', esc)
    const t = setTimeout(() => { if (firstRef.current) { firstRef.current.focus(); firstRef.current.select() } }, 40)
    return () => { document.removeEventListener('keydown', esc); clearTimeout(t) }
  }, [])

  async function submit() {
    if (busyRef.current) return
    const out = {}
    let ok = true
    fields.forEach((f, i) => {
      const raw = String(vals[i] || '')
      const v = f.type === 'password' ? raw : raw.trim()
      out[f.key] = v
      if (!v && o.required !== false) ok = false
    })
    if (!ok) { setErr('Vui lòng nhập đầy đủ.'); return }
    const res = fields.length === 1 ? out[fields[0].key] : out
    const bad = o.check ? o.check(res) : ''
    if (bad) { setErr(bad); return }
    if (o.submit) {
      busyRef.current = true; setBusy(true); setErr('')
      try { await o.submit(res) } catch (e) {
        busyRef.current = false; setBusy(false)
        setErr((e && e.message) || 'Không lưu được, thử lại.')
        return
      }
      busyRef.current = false
    }
    onDone(res)
  }

  return (
    <MrootPortal>
      <div
        className="qsc-ov"
        onClick={e => { if (e.target === e.currentTarget) cancel() }}
        onKeyDown={e => { if (e.key === 'Enter') { e.preventDefault(); submit() } }}
      >
        <div className="qsc-dlg qsc-ask" role="dialog" aria-modal="true">
          <div className="qsc-ask-h">
            <h3>{o.title || 'Nhập thông tin'}</h3>
            <button type="button" className="qsc-x" disabled={busy} onClick={cancel}>✕</button>
          </div>
          {o.note ? <p className="qsc-ask-note">{o.note}</p> : null}
          {fields.map((f, i) => (
            <div key={f.key || i} className="qsc-ask-f">
              <label htmlFor={uid + i}>{f.label || ''}</label>
              <input
                id={uid + i}
                ref={i === 0 ? firstRef : undefined}
                className="qsc-ask-in"
                type={f.type || 'text'}
                value={vals[i]}
                placeholder={f.placeholder || ''}
                autoComplete={f.type === 'password' ? 'new-password' : undefined}
                disabled={busy}
                onChange={e => { const v = e.target.value; setErr(''); setVals(a => a.map((x, j) => (j === i ? v : x))) }}
              />
            </div>
          ))}
          {err ? <div className="qsc-ask-err">{err}</div> : null}
          <div className="qsc-ask-btns">
            <button type="button" className="qsc-btn" disabled={busy} onClick={cancel}>Huỷ</button>
            <button type="button" className="qsc-btn blue" disabled={busy} onClick={submit}>{busy ? 'Đang lưu…' : (o.confirmText || o.ok || 'Xác nhận')}</button>
          </div>
        </div>
      </div>
    </MrootPortal>
  )
}
