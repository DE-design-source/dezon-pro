import { useEffect, useState } from 'react'
import * as api from '../../api/qsApi'
import { isAbort } from '../../api/http'
import QsIcon from '../common/QsIcon'
import './admin.css'
import '../congty/congty.css'
import './ProductScopeBox.css'

const MODES = [
  ['all', 'Tất cả', 'Thấy mọi sản phẩm của công ty mà quyền tab Danh sách sản phẩm cho phép.'],
  ['own', 'Chỉ sản phẩm tài khoản này nhập', 'Chỉ thấy sản phẩm do chính tài khoản này nhập; vẫn thêm được sản phẩm mới.'],
  ['none', 'Không thấy sản phẩm nào', 'Danh mục sản phẩm trống, kể cả Kho SP Dezon.'],
]
const normMode = m => (m === 'own' || m === 'none' ? m : 'all')

/* Lưu phạm vi sau khi lưu tài khoản (nếu đã tải xong và có đổi); lỗi không huỷ phần đã lưu, câu lỗi nối vào thông báo.
   st = ref của hộp tài khoản (giữ phần đang sửa khi đổi bước); on = đích là nhân viên và không chuyển công ty;
   ct = công ty riêng cho request (scopeCt của UserModal) */
export function psSave(st, id, msg, on, ct) {
  const s = st && st.current
  if (!on || id == null || !s || s.phase !== 'ready') return Promise.resolve(msg)
  if (s.mode === s.mode0 && s.dezon === s.dezon0) return Promise.resolve(msg)
  return api.setUserProductScope(id, { mode: s.mode, dezon: s.dezon }, undefined, ct)
    .then(() => msg, e => msg + ' — lỗi lưu phạm vi danh sách sản phẩm: ' + e.message)
}

/* Khối "Phạm vi danh sách sản phẩm" (N60) ở bước Phân quyền của tài khoản nhân viên: Tất cả / Chỉ sản phẩm tự nhập / Không thấy,
   kèm công tắc thấy Kho SP Dezon. Props: st (useRef({}) của hộp tài khoản), userId (null = đang tạo mới), moved (super đang chuyển công ty), scopeCt */
export default function ProductScopeBox({ st, userId = null, moved = false, scopeCt }) {
  const key = userId == null ? '' : String(userId)
  const saved = st.current && st.current.phase === 'ready' && st.current.key === key ? st.current : null
  const [s, setS] = useState(() => saved || (userId == null
    ? { phase: 'ready', key, mode0: 'all', dezon0: true, mode: 'all', dezon: true, err: '' }
    : { phase: 'loading', key, err: '' }))
  const [tryN, setTryN] = useState(0)
  const set = v => { st.current = v; setS(v) }

  useEffect(() => {
    if (s.phase === 'ready' || userId == null) return undefined
    const ac = new AbortController()
    setS(x => ({ ...x, phase: 'loading', err: '' }))
    api.getUserProductScope(userId, ac.signal, scopeCt).then(r => {
      if (ac.signal.aborted) return
      const mode = normMode(r && r.mode), dezon = !(r && r.dezon === false)
      set({ phase: 'ready', key, mode0: mode, dezon0: dezon, mode, dezon, err: '' })
    }, e => {
      if (ac.signal.aborted || isAbort(e)) return
      setS(x => ({ ...x, phase: 'error', err: e.message }))
    })
    return () => ac.abort()
  }, [tryN])   // eslint-disable-line react-hooks/exhaustive-deps

  const cur = MODES.find(m => m[0] === s.mode) || MODES[0]
  return (
    <div className="qsa-sub qsa-ow qsa-ps">
      <div className="qsa-sub-h">Phạm vi danh sách sản phẩm</div>
      <div className="qsa-ow-desc">Giới hạn sản phẩm tài khoản này thấy trong Danh sách sản phẩm, Bóc tách và khi xuất file.
        Dòng bóc tách đã có trong dự án không bị ẩn.</div>
      {moved ? (
        <div className="qsa-am-note warn"><QsIcon name="lock" size={13} /><span>Đang chuyển sang công ty khác: lưu xong, mở lại tài khoản để đặt phạm vi sản phẩm ở công ty mới.</span></div>
      ) : s.phase === 'error' ? (
        <div className="qsa-am-err">Không tải được phạm vi danh sách sản phẩm: {s.err}
          <button type="button" className="qsa-btn sm" onClick={() => setTryN(n => n + 1)}>Thử lại</button></div>
      ) : s.phase !== 'ready' ? <div className="qsa-empty" style={{ padding: 14 }}>Đang tải…</div> : (
        <>
          <div className="qsa-bs-def qsa-ps-row">
            <span className="qsa-bs-def-l"><b>Sản phẩm được thấy</b><i>{cur[2]}</i></span>
            <div className="qs-bd-seg qsa-bs-seg qsa-ps-seg" role="radiogroup" aria-label="Phạm vi danh sách sản phẩm">
              {MODES.map(m => (
                <button key={m[0]} type="button" role="radio" aria-checked={m[0] === s.mode ? 'true' : 'false'}
                  className={m[0] === s.mode ? 'on' : ''} title={m[2]}
                  onClick={() => { if (m[0] !== s.mode) set({ ...s, mode: m[0] }) }}>{m[1]}</button>
              ))}
            </div>
          </div>
          {s.mode !== 'none' ? (
            <label className={`qsco-sw${s.dezon ? ' on' : ''}`}>
              <input type="checkbox" checked={s.dezon} onChange={e => set({ ...s, dezon: e.target.checked })} />
              <span className="qsco-sw-b" />
              <span className="qsco-sw-t"><b>Thấy Kho SP Dezon</b>
                <i>{s.mode === 'own' ? 'Bật: thấy sản phẩm tài khoản này nhập và sản phẩm của Kho SP Dezon.' : 'Tắt: ẩn các sản phẩm của Kho SP Dezon.'}</i></span>
            </label>
          ) : null}
        </>
      )}
    </div>
  )
}
