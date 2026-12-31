import { useEffect, useRef, useState } from 'react'
import * as api from '../../api/qsApi'
import { isAbort } from '../../api/http'
import { qbNorm_ } from '../../lib/format'
import { brandNorm as tenNorm } from '../../lib/brandScope'
import { brandList, countOf, limitOf, nccOption, pruneBrands, toggleBrand } from '../../lib/supplierAssign'
import QsIcon from '../common/QsIcon'
import SearchSelect from '../common/SearchSelect'

const NO_BRANDS = Object.freeze({})
const NEAR_MAX = 6, NEAR_MIN = 3   // số gợi ý tối đa; tên ngắn hơn 3 chữ thì không gợi ý kiểu "có chứa"
const num = n => (Number(n) || 0).toLocaleString('vi-VN')
// so tên: không phân biệt hoa thường, dấu, khoảng trắng
const nameKey = s => qbNorm_(s).replace(/\s+/g, '')
const words = s => qbNorm_(s).split(/[^a-z0-9]+/).filter(Boolean)
const hasWords = (big, small) => (' ' + big.join(' ') + ' ').indexOf(' ' + small.join(' ') + ' ') >= 0

/* Máy chủ chưa có đường dẫn chỉ định sẽ trả 404 không kèm câu lỗi */
export const assignErr = e => (e && e.message === 'HTTP 404' ? 'Máy chủ chưa cập nhật chức năng chỉ định sản phẩm, cần cập nhật máy chủ rồi thử lại' : e.message)

/* Nhà cung cấp ở kho Dezon để chỉ định: {phase: 'loading' | 'ready' | 'error', list: [{ten, soSp, thuongHieu, thuongHieuSp?: [{ten, soSp}]}], err, retry} */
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
   brands = giới hạn thương hiệu {"<nhà cung cấp>": ["<thương hiệu>"]} (thiếu khoá = mọi thương hiệu), onBrands(giới hạn mới), không truyền
   onBrands thì không hiện phần thương hiệu; ten = tên công ty (để gợi ý tên gần giống, rỗng = không gợi ý); cho = tài khoản được chỉ định,
   viết trong câu chú thích; suggested = value đang là gợi ý theo tên, người dùng chưa đụng tới. */
export default function SupplierPick({ opts, value, onChange, brands, onBrands, ten, cho = 'tài khoản này', suggested, disabled, failNote }) {
  const box = useRef(null)
  const th = brands || NO_BRANDS
  const note = <p className="qsco-sa-note">Chọn nhà cung cấp tương ứng trong kho Dezon. Chỉ {cho} thấy các sản phẩm đó (chỉ xem, không sao chép), tài khoản khác cùng công ty không thấy theo; sản phẩm mới của nhà cung cấp đã chọn cũng tự hiện.{onBrands ? ' Nhà cung cấp có nhiều thương hiệu: bỏ chọn thương hiệu để chỉ định một phần; thương hiệu mới về sau chỉ tự hiện khi để đủ mọi thương hiệu.' : ''}</p>
  if (opts.phase === 'loading') return <>{note}<div className="qsco-sa-st" role="status">Đang tải nhà cung cấp ở kho Dezon…{failNote ? ' ' + failNote + '.' : ''}</div></>
  if (opts.phase === 'error') {
    return (
      <>{note}<div className="qsco-sa-st err" role="alert">Không tải được nhà cung cấp ở kho Dezon: {opts.err}{failNote ? '. ' + failNote : ''}
        <button type="button" className="qsa-btn xs" onClick={opts.retry}>Thử lại</button></div></>
    )
  }
  if (!opts.list.length) return <>{note}<div className="qsco-sa-st">Kho Dezon chưa có sản phẩm nào ghi nhà cung cấp.</div></>
  // bỏ nhà cung cấp thì bỏ luôn giới hạn thương hiệu của nó
  const set = v => {
    if (disabled) return
    onChange(v)
    if (onBrands) { const nb = pruneBrands(th, v); if (nb !== th) onBrands(nb) }
  }
  const flip = (o, t) => { if (!disabled && onBrands) { const nb = toggleBrand(th, o, t); if (nb !== th) onBrands(nb) } }
  const on = opts.list.filter(o => value.indexOf(o.ten) >= 0)
  const many = onBrands ? on.filter(o => (brandList(o) || []).length >= 2) : []
  const near = nearNames(opts.list, ten, value)
  return (
    <>{note}
      <div className="qsco-sa-pick" ref={box}
        onFocus={e => { if (e.target.tagName === 'INPUT') requestAnimationFrame(() => { if (box.current) box.current.scrollIntoView({ block: 'nearest' }) }) }}>
        <SearchSelect className="qsco-own-ss" inline multi allLabel={null} value={value} onChange={set} placeholder="Gõ nhà cung cấp hoặc thương hiệu để tìm"
          options={opts.list.map(nccOption)} noteOf={v => num((opts.list.find(o => o.ten === v) || {}).soSp) + ' sản phẩm'} />
        {on.length ? <>
          <div className="qsco-sa-chips">
            {on.map(o => {
              const lim = limitOf(th, o.ten)
              return (
                <span key={o.ten} className={`qsco-sa-chip${suggested ? ' sg' : ''}`} title={lim ? o.ten + ', chỉ thương hiệu ' + lim.join(', ') : o.ten}><b>{o.ten}</b>
                  {lim ? <em className="qsco-sa-lim">chỉ {lim.join(', ')}</em> : null}<i>{num(countOf(o, th))}</i>
                  <button type="button" disabled={disabled} title={'Bỏ nhà cung cấp ' + o.ten} aria-label={'Bỏ nhà cung cấp ' + o.ten}
                    onClick={() => set(value.filter(x => x !== o.ten))}><QsIcon name="x" size={11} /></button></span>
              )
            })}
          </div>
          {many.map(o => {
            const lim = limitOf(th, o.ten), ks = lim ? lim.map(tenNorm) : null
            const bl = brandList(o), nOn = ks ? ks.length : bl.length
            return (
              <div key={o.ten} className="qsco-sa-th" role="group" aria-label={'Thương hiệu của ' + o.ten}><span>Thương hiệu của <b>{o.ten}</b>:</span>
                {bl.map(b => {
                  const bat = !ks || ks.indexOf(tenNorm(b.ten)) >= 0, last = bat && nOn <= 1
                  return (
                    <button key={b.ten} type="button" className={bat ? 'on' : undefined} aria-pressed={bat} disabled={disabled || last} onClick={() => flip(o, b.ten)}
                      title={last ? 'Phải giữ ít nhất một thương hiệu của ' + o.ten + ', muốn bỏ hẳn thì bỏ nhà cung cấp' : (bat ? 'Bỏ chỉ định thương hiệu ' : 'Chỉ định thêm thương hiệu ') + b.ten + ' của ' + o.ten}>
                      {bat ? <QsIcon name="check" size={11} /> : null}<b>{b.ten}</b><i>{num(b.soSp)}</i></button>
                  )
                })}
              </div>
            )
          })}
          <div className="qsco-sa-sum">Đã chọn <b>{num(on.length)}</b> nhà cung cấp, <b>{num(on.reduce((s, o) => s + countOf(o, th), 0))}</b> sản phẩm{suggested ? <i>Gợi ý theo tên, bỏ được</i> : null}</div>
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
