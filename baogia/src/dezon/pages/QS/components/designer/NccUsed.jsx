import { useEffect, useMemo, useState } from 'react'
import { useQs } from '../../state/QsData'
import { showTab, useQsStore } from '../../state/store'
import { mediaUrl } from '../../api/files'
import * as api from '../../api/qsApi'
import { qbNorm_ } from '../../lib/format.js'
import { useAccess } from '../../../../services/accessService'
import { scopeLevel } from '../../lib/brandScope'
import { placeCfg, cutRow, isOwnRow, nccOf } from '../../lib/dezonPlace.js'
import LogoImg from '../supplier/LogoImg'
import '../supplier/supplier.css'

/* Tab "Nhà cung cấp đã dùng" ở hồ sơ đơn vị thiết kế: thẻ chép từ trang Nhà cung cấp (supplier/SupplierPage.jsx, kiểu Lưới lớn),
   chỉ xem (không có nút logo, không có trạng thái duyệt). Gom sản phẩm theo thương hiệu cùng cách lọc quyền như trang đó;
   sửa cách gom / lọc ở SupplierPage thì sửa cả ở đây. Số dự án = số dự án của hồ sơ dùng nhà cung cấp đó */
const s_ = v => String(v == null ? '' : v).trim()
const HUES = [212, 196, 168, 28, 262, 340, 145, 18]
const hue_ = s => { let h = 0; for (const c of String(s || '')) h = (h * 31 + c.charCodeAt(0)) >>> 0; return HUES[h % HUES.length] }

let logoCache = null
function useLogos() {
  const [logos, setLogos] = useState(logoCache || {})
  useEffect(() => {
    if (logoCache) return
    api.getCtyData().then(d => { logoCache = (d && d.nccLogo && typeof d.nccLogo === 'object') ? d.nccLogo : {}; setLogos(logoCache) }, () => {})
  }, [])
  return logos
}

export default function NccUsed({ names, nccN }) {
  const logos = useLogos()
  const { products } = useQs()
  const brandScope = useAccess().brandScope
  const meName = String(useQsStore(s => s.me && s.me.username) || '')
  const dzNoi = useQsStore(s => s.dezonNoi)
  const dzNcc = useMemo(() => placeCfg(dzNoi, 'ncc'), [dzNoi])
  /* như SupplierPage: bỏ dòng kho chung bị ẩn ở tab Nhà cung cấp, thương hiệu mức Ẩn (trừ sản phẩm người xem tạo) */
  const soSp = useMemo(() => {
    const want = new Set(names.map(qbNorm_))
    const m = {}
    const an = ten => scopeLevel(brandScope)(ten) === 'hidden'
    ;(products || []).forEach(p0 => {
      const p = cutRow(p0, dzNcc); if (!p) return
      const k = s_(p.thuongHieu) || (isOwnRow(p, dzNoi) ? s_(nccOf(p)) : ''); if (!k || !want.has(qbNorm_(k))) return
      if (an(k) && p.nguoiTao !== undefined && s_(p.nguoiTao) !== meName) return
      m[qbNorm_(k)] = (m[qbNorm_(k)] || 0) + 1
    })
    return m
  }, [products, names, brandScope, meName, dzNoi, dzNcc])
  // có logo lên trước (như trang Nhà cung cấp), trong mỗi nhóm giữ thứ tự nhiều dự án trước
  const xep = [...names.filter(n => logos[n]), ...names.filter(n => !logos[n])]
  return (
    <div className="qs-sup-grid grid qs-ntk-supg" style={{ '--cols': 4 }}>
      {xep.map(ten => {
        const logo = logos[ten], sp = soSp[qbNorm_(ten)] || 0
        const ini = <b className="ini">{ten.slice(0, 2).toUpperCase()}</b>
        return (
          <div key={ten} className="qs-sup-card" style={{ '--h': hue_(ten) }} role="button" tabIndex={0} title="Mở trang Nhà cung cấp"
            onClick={() => showTab('dsncc')} onKeyDown={e => { if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); showTab('dsncc') } }}>
            <div className="qs-sup-m1"><span className={'qs-sup-tron' + (logo ? '' : ' none')}>{logo ? <LogoImg src={mediaUrl(logo)} alt={'Logo ' + ten} lazy tron ini={ini} /> : ini}</span></div>
            <div className="qs-sup-body">
              <div className="qs-sup-name"><span className="t" title={ten}>{ten}</span></div>
              <div className="qs-sup-meta"><span>{sp ? <><b>[{sp}]</b> sản phẩm</> : 'Chưa có sản phẩm'}</span><span><b>[{nccN[ten] || 0}]</b> dự án</span></div>
            </div>
          </div>
        )
      })}
    </div>
  )
}
