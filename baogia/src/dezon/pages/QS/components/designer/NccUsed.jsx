import { useEffect, useLayoutEffect, useMemo, useRef, useState } from 'react'
import { useQs } from '../../state/QsData'
import { showTab, useQsStore } from '../../state/store'
import { imgUrl, mediaUrl } from '../../api/files'
import * as api from '../../api/qsApi'
import { money, qbNorm_ } from '../../lib/format.js'
import { prodGiaHid } from '../../lib/itemCols.js'
import { spNodeCodeOf_, nodeName } from '../../lib/tree.js'
import { useItemOff } from '../project/itemAccess'
import { useAccess } from '../../../../services/accessService'
import { scopeLevel } from '../../lib/brandScope'
import { placeCfg, cutRow, isOwnRow, nccOf } from '../../lib/dezonPlace.js'
import { logoBg_ } from '../supplier/logoBg'
import '../supplier/supplier.css'

/* Tab "Nhà cung cấp đã dùng" ở hồ sơ đơn vị thiết kế: thẻ chép từ trang Nhà cung cấp (supplier/SupplierPage.jsx, kiểu Lưới lớn),
   chỉ xem (không có nút logo, không có trạng thái duyệt). Gom sản phẩm theo thương hiệu cùng cách lọc quyền như trang đó;
   sửa cách gom / lọc ở SupplierPage thì sửa cả ở đây. Số dự án = số dự án của hồ sơ dùng nhà cung cấp đó */
const s_ = v => String(v == null ? '' : v).trim()
const img1 = v => (v ? imgUrl(String(v).split('\n')[0].trim()) : '')
const HUES = [212, 196, 168, 28, 262, 340, 145, 18]
const hue_ = s => { let h = 0; for (const c of String(s || '')) h = (h * 31 + c.charCodeAt(0)) >>> 0; return HUES[h % HUES.length] }
const N_TAG = 2

let logoCache = null
function useLogos() {
  const [logos, setLogos] = useState(logoCache || {})
  useEffect(() => {
    if (logoCache) return
    api.getCtyData().then(d => { logoCache = (d && d.nccLogo && typeof d.nccLogo === 'object') ? d.nccLogo : {}; setLogos(logoCache) }, () => {})
  }, [])
  return logos
}
function SpCell({ src }) {
  const [bad, setBad] = useState('')
  const ok = !!src && bad !== src
  return <span className={ok ? '' : 'emp'}>{ok ? <img src={src} alt="" loading="lazy" onError={() => setBad(src)} /> : null}</span>
}
function fitCover_(im, p) {
  const r = p.clientWidth / Math.max(p.clientHeight, 1), ri = im.naturalWidth / Math.max(im.naturalHeight, 1)
  return ri > 0 && r > 0 && Math.abs(ri / r - 1) <= 0.3
}
function LogoImg({ src, alt, ini }) {
  const [bad, setBad] = useState('')
  const ref = useRef(null)
  const noneRef = useRef(false)
  useLayoutEffect(() => {
    const p = ref.current && ref.current.parentElement
    return () => {
      if (!p) return
      p.style.background = ''
      if (ref.current) ref.current.style.objectFit = ''
      if (noneRef.current) { p.classList.remove('none'); noneRef.current = false }
    }
  }, [src])
  if (bad === src) return ini
  return (
    <img ref={ref} src={src} alt={alt} loading="lazy" crossOrigin={/\/files\//.test(src) ? 'anonymous' : undefined}
      onLoad={e => { const im = e.currentTarget, p = im.parentElement; if (p) { p.style.background = logoBg_(im); im.style.objectFit = fitCover_(im, p) ? 'cover' : '' } }}
      onError={e => {
        const p = e.currentTarget.parentElement
        if (p) { p.style.background = ''; if (!p.classList.contains('none')) { p.classList.add('none'); noneRef.current = true } }
        setBad(src)
      }} />
  )
}

export default function NccUsed({ names, nccN }) {
  const giaOn = !useItemOff()('dsncc', 'price')
  const logos = useLogos()
  const { products } = useQs()
  const brandScope = useAccess().brandScope
  const meName = String(useQsStore(s => s.me && s.me.username) || '')
  const dzNoi = useQsStore(s => s.dezonNoi)
  const dzNcc = useMemo(() => placeCfg(dzNoi, 'ncc'), [dzNoi])
  /* như SupplierPage: bỏ dòng kho chung bị ẩn ở tab Nhà cung cấp, thương hiệu mức Ẩn (trừ sản phẩm người xem tạo), giá bị ẩn không tính */
  const byKey = useMemo(() => {
    const want = new Set(names.map(qbNorm_))
    const m = {}
    const an = ten => scopeLevel(brandScope)(ten) === 'hidden'
    ;(products || []).forEach(p0 => {
      const p = cutRow(p0, dzNcc); if (!p) return
      const k = s_(p.thuongHieu) || (isOwnRow(p, dzNoi) ? s_(nccOf(p)) : ''); if (!k || !want.has(qbNorm_(k))) return
      if (an(k) && p.nguoiTao !== undefined && s_(p.nguoiTao) !== meName) return
      const o = m[qbNorm_(k)] || (m[qbNorm_(k)] = { sp: [], nganh: {}, min: Infinity, max: 0, an: 0 })
      o.sp.push(p)
      const ng = spNodeCodeOf_(p); if (ng) o.nganh[ng] = (o.nganh[ng] || 0) + 1
      if (prodGiaHid(p)) { o.an++; return }
      const g = Number(p.donGiaBan) || 0; if (g > 0) { o.min = Math.min(o.min, g); o.max = Math.max(o.max, g) }
    })
    return m
  }, [products, names, brandScope, meName, dzNoi, dzNcc])
  return (
    <div className="qs-sup-grid grid qs-ntk-supg" style={{ '--cols': 4 }}>
      {names.map(ten => {
        const o = byKey[qbNorm_(ten)] || { sp: [], nganh: {}, min: Infinity, max: 0, an: 0 }
        const imgs = [...new Set(o.sp.map(p => img1(p.hinhAnh)).filter(Boolean))].slice(0, 3)
        const ngs = Object.keys(o.nganh).sort((a, b) => o.nganh[b] - o.nganh[a])
        const logo = logos[ten]
        const ini = <b className="ini">{ten.slice(0, 2).toUpperCase()}</b>
        return (
          <div key={ten} className="qs-sup-card" style={{ '--h': hue_(ten) }} role="button" tabIndex={0} title={'Mở trang Nhà cung cấp'}
            onClick={() => showTab('dsncc')} onKeyDown={e => { if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); showTab('dsncc') } }}>
            <div className={'qs-sup-m1' + (logo ? '' : ' none')}>{logo ? <LogoImg src={mediaUrl(logo)} alt={'Logo ' + ten} ini={ini} /> : ini}</div>
            <div className="qs-sup-m2">{[0, 1, 2].map(j => <SpCell key={j} src={imgs[j]} />)}</div>
            <div className="qs-sup-body">
              <div className="qs-sup-name"><span className="t" title={ten}>{ten}</span></div>
              <hr className="qs-sup-hr" />
              <div className="qs-sup-tags">{ngs.length ? ngs.slice(0, N_TAG).map(n => <span key={n} title={n + '. ' + nodeName(n)}>{nodeName(n)}</span>) : <i>Chưa rõ ngành hàng</i>}
                {ngs.length > N_TAG ? <span className="more" title={ngs.slice(N_TAG).map(n => n + '. ' + nodeName(n)).join('\n')}>+{ngs.length - N_TAG}</span> : null}</div>
              <div className="qs-sup-meta">{o.sp.length ? <span><b>[{o.sp.length}]</b> sản phẩm</span> : <span>Chưa có sản phẩm</span>}<span><b>[{nccN[ten] || 0}]</b> dự án</span></div>
              {giaOn && o.sp.length > 0 && (o.max > 0 || !o.an) && <div className="qs-sup-price">{o.max > 0 ? (o.min === o.max ? money(o.min) + ' đ' : money(o.min) + ' – ' + money(o.max) + ' đ') : 'Chưa có giá'}</div>}
            </div>
          </div>
        )
      })}
    </div>
  )
}
