import { useEffect, useRef, useState } from 'react'
import * as api from '../../api/qsApi'
import { isAbort } from '../../api/http'
import { qbNorm_ } from '../../lib/format'
import { brandNorm as tenNorm } from '../../lib/brandScope'
import { nccOption } from '../../lib/supplierAssign'
import QsIcon from '../common/QsIcon'
import SearchSelect from '../common/SearchSelect'

const NEAR_MAX = 6, NEAR_MIN = 3   // số gợi ý tối đa; tên ngắn hơn 3 chữ thì không gợi ý kiểu "có chứa"
const num = n => (Number(n) || 0).toLocaleString('vi-VN')
// so tên: không phân biệt hoa thường, dấu, khoảng trắng
const nameKey = s => qbNorm_(s).replace(/\s+/g, '')
const words = s => qbNorm_(s).split(/[^a-z0-9]+/).filter(Boolean)
const hasWords = (big, small) => (' ' + big.join(' ') + ' ').indexOf(' ' + small.join(' ') + ' ') >= 0

/* Máy chủ chưa có đường dẫn chỉ định sẽ trả 404 không kèm câu lỗi */
export const assignErr = e => (e && e.message === 'HTTP 404' ? 'Máy chủ chưa cập nhật chức năng chỉ định sản phẩm, cần cập nhật máy chủ rồi thử lại' : e.message)

/* Nhà cung cấp ở kho Dezon để chỉ định: {phase: 'loading' | 'ready' | 'error', list: [{ten, soSp, thuongHieu}], err, retry} */
export function useSupplierOptions() {
  const [st, setSt] = useState({ phase: 'loading', list: [], err: '' })
  const [n, setN] = useState(0)
  useEffect(() => {
    const ac = new AbortController()
    setSt({ phase: 'loading', list: [], err: '' })
    api.getSupplierOptions(ac.signal).then(r => setSt({ phase: 'ready', list: ((r && r.suppliers) || []).filter(o => o && o.ten), err: '' }),
      e => { if (!isAbort(e)) setSt({ phase: 'error', list: [], err: assignErr(e) }) })
    return () => ac.abort()
  }, [n])
  return { ...st, retry: () => setN(x => x + 1) }
}

/* Nhà cung cấp trùng tên với công ty ("LYK" ra Lyk): được chọn sẵn */
export function sameNames(list, ten) {
  const k = nameKey(ten)
  return k ? list.filter(o => nameKey(o.ten) === k).map(o => o.ten) : []
}

/* Nhà cung cấp chưa chọn mà tên trùng, chứa hoặc nằm trong tên công ty theo cả từ ("Daikin" ra "Daikin Việt Nam"): chỉ gợi ý để bấm */
function nearNames(list, ten, value) {
  const me = words(ten), k = nameKey(ten)
  return list.filter(o => {
    if (value.indexOf(o.ten) >= 0) return false
    if (k && nameKey(o.ten) === k) return true
    const w = words(o.ten)
    const [big, small] = w.length >= me.length ? [w, me] : [me, w]
    return small.join('').length >= NEAR_MIN && hasWords(big, small)
  }).sort((a, b) => (Number(b.soSp) || 0) - (Number(a.soSp) || 0)).slice(0, NEAR_MAX)
}

/* Danh sách đã lưu -> {ok: theo cách viết hiện có ở kho Dezon, mat: nhà cung cấp không còn sản phẩm nào ở kho} */
export function splitSuppliers(list, value) {
  const by = new Map(list.map(o => [tenNorm(o.ten), o.ten]))
  const ok = [], mat = []
  value.forEach(v => { const t = by.get(tenNorm(v)); if (!t) mat.push(v); else if (ok.indexOf(t) < 0) ok.push(t) })
  return { ok, mat }
}

/* Chọn nhiều nhà cung cấp ở kho Dezon. opts = useSupplierOptions(); value = tên nhà cung cấp đang chọn; onChange(danh sách mới);
   ten = tên công ty (để gợi ý tên gần giống, rỗng = không gợi ý); cho = tài khoản được chỉ định, viết trong câu chú thích; suggested = value đang là gợi ý theo tên, người dùng chưa đụng tới. */
export default function SupplierPick({ opts, value, onChange, ten, cho = 'tài khoản này', suggested, disabled, failNote }) {
  const box = useRef(null)
  const note = <p className="qsco-sa-note">Chọn nhà cung cấp tương ứng trong kho Dezon. Chỉ {cho} thấy các sản phẩm đó (chỉ xem, không sao chép), tài khoản khác cùng công ty không thấy theo; sản phẩm mới của nhà cung cấp đã chọn cũng tự hiện.</p>
  if (opts.phase === 'loading') return <>{note}<div className="qsco-sa-st" role="status">Đang tải nhà cung cấp ở kho Dezon…{failNote ? ' ' + failNote + '.' : ''}</div></>
  if (opts.phase === 'error') {
    return (
      <>{note}<div className="qsco-sa-st err" role="alert">Không tải được nhà cung cấp ở kho Dezon: {opts.err}{failNote ? '. ' + failNote : ''}
        <button type="button" className="qsa-btn xs" onClick={opts.retry}>Thử lại</button></div></>
    )
  }
  if (!opts.list.length) return <>{note}<div className="qsco-sa-st">Kho Dezon chưa có sản phẩm nào ghi nhà cung cấp.</div></>
  const set = v => { if (!disabled) onChange(v) }
  const on = opts.list.filter(o => value.indexOf(o.ten) >= 0)
  const near = nearNames(opts.list, ten, value)
  return (
    <>{note}
      <div className="qsco-sa-pick" ref={box}
        onFocus={e => { if (e.target.tagName === 'INPUT') requestAnimationFrame(() => { if (box.current) box.current.scrollIntoView({ block: 'nearest' }) }) }}>
        <SearchSelect className="qsco-own-ss" inline multi allLabel={null} value={value} onChange={set} placeholder="Gõ nhà cung cấp hoặc thương hiệu để tìm"
          options={opts.list.map(nccOption)} noteOf={v => num((opts.list.find(o => o.ten === v) || {}).soSp) + ' sản phẩm'} />
        {on.length ? <>
          <div className="qsco-sa-chips">
            {on.map(o => (
              <span key={o.ten} className={`qsco-sa-chip${suggested ? ' sg' : ''}`} title={o.ten}><b>{o.ten}</b><i>{num(o.soSp)}</i>
                <button type="button" disabled={disabled} title={'Bỏ nhà cung cấp ' + o.ten} aria-label={'Bỏ nhà cung cấp ' + o.ten}
                  onClick={() => set(value.filter(x => x !== o.ten))}><QsIcon name="x" size={11} /></button></span>
            ))}
          </div>
          <div className="qsco-sa-sum">Đã chọn <b>{num(on.length)}</b> nhà cung cấp, <b>{num(on.reduce((s, o) => s + (Number(o.soSp) || 0), 0))}</b> sản phẩm{suggested ? <i>Gợi ý theo tên, bỏ được</i> : null}</div>
        </> : <div className="qsco-sa-sum">Chưa chọn nhà cung cấp nào</div>}
        {near.length ? (
          <div className="qsco-sa-near"><span>Có thể cũng là nhà cung cấp này:</span>
            {near.map(o => (
              <button key={o.ten} type="button" disabled={disabled} title={'Chọn thêm nhà cung cấp ' + o.ten} onClick={() => set(value.concat(o.ten))}>
                <QsIcon name="plus" size={11} /><b>{o.ten}</b><i>{num(o.soSp)}</i></button>
            ))}
          </div>
        ) : null}
      </div>
    </>
  )
}
