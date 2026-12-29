import { useEffect, useId, useRef, useState } from 'react'
import { MrootPortal } from './Mroot'

/* Hộp nhập 1 ô, mở qua qsAsk() (dialogs.js). Props: opts = {title, note, label, value, placeholder, confirmText, check};
   onDone(chuỗi đã trim), Huỷ / Esc / bấm ra ngoài -> null. Để trống thì báo và không đóng;
   check(chuỗi) -> câu lỗi | '' : sai thì báo ngay trong hộp, không đóng */
export default function InputDialog({ opts: o, onDone }) {
  const [val, setVal] = useState(o.value || '')
  const [err, setErr] = useState('')
  const uid = useId()
  const inp = useRef(null)
  const doneRef = useRef(onDone)
  doneRef.current = onDone

  useEffect(() => {
    const esc = e => { if (e.key === 'Escape') doneRef.current(null) }
    document.addEventListener('keydown', esc)
    const t = setTimeout(() => { if (inp.current) { inp.current.focus(); inp.current.select() } }, 40)
    return () => { document.removeEventListener('keydown', esc); clearTimeout(t) }
  }, [])

  function submit() {
    const v = val.trim()
    const bad = !v ? 'Vui lòng nhập đầy đủ.' : o.check ? o.check(v) : ''
    if (bad) setErr(bad); else onDone(v)
  }

  return (
    <MrootPortal>
      <div className="qsc-ov" onClick={e => { if (e.target === e.currentTarget) onDone(null) }}
        onKeyDown={e => { if (e.key === 'Enter') { e.preventDefault(); submit() } }}>
        <div className="qsc-dlg qsc-ask" role="dialog" aria-modal="true">
          <div className="qsc-ask-h">
            <h3>{o.title || 'Nhập thông tin'}</h3>
            <button type="button" className="qsc-x" onClick={() => onDone(null)}>✕</button>
          </div>
          {o.note ? <p className="qsc-ask-note">{o.note}</p> : null}
          <div className="qsc-ask-f">
            <label htmlFor={uid}>{o.label || ''}</label>
            <input id={uid} ref={inp} className="qsc-ask-in" type="text" value={val} placeholder={o.placeholder || ''}
              onChange={e => { setErr(''); setVal(e.target.value) }} />
          </div>
          {err ? <div className="qsc-ask-err">{err}</div> : null}
          <div className="qsc-ask-btns">
            <button type="button" className="qsc-btn" onClick={() => onDone(null)}>Huỷ</button>
            <button type="button" className="qsc-btn blue" onClick={submit}>{o.confirmText || 'Xác nhận'}</button>
          </div>
        </div>
      </div>
    </MrootPortal>
  )
}
