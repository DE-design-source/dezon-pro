import { useEffect, useMemo, useState } from 'react'
import * as api from '../../api/qsApi'
import { useQsStore } from '../../state/store'
import { useQsCan } from '../../state/qsAccess'
import { useAccess } from '../../../../services/accessService'
import { prodGiaHid } from '../../lib/itemCols.js'
import { qbNorm_ } from '../../lib/format.js'
import { spNodeCodeOf_ } from '../../lib/tree.js'
import { scopeLevel } from '../../lib/brandScope'
import { placeCfg, cutRow, isOwnRow, nccOf } from '../../lib/dezonPlace.js'
import { useNccInfo } from './SupplierInfo'

/* Danh sách nhà cung cấp gom từ sản phẩm + hồ sơ tạo tay: trang Nhà cung cấp và số trên thanh đầu trang dùng chung, chỉ gom một lần (nho) */
const s_ = v => String(v == null ? '' : v).trim()
const RONG = {}
let nho = null
function gom_(...d) {
  if (nho && d.every((x, i) => x === nho.d[i])) return nho.r
  const [products, info, brandScope, meName, dzNoi] = d
  const dzNcc = placeCfg(dzNoi, 'ncc')
  const m = {}
  /* Mức theo thương hiệu của người xem (me.brandScope): thương hiệu mức Ẩn không có thẻ (kể cả thẻ tạo tay). Máy chủ đã bỏ sản phẩm
     của thương hiệu đó trừ sản phẩm do chính người xem tạo; ở đây bỏ thêm phần còn sót (bản đệm cũ) */
  const lvOf = scopeLevel(brandScope)
  const an = ten => lvOf(ten) === 'hidden'
  ;(products || []).forEach(p0 => {
    /* Chia sẻ Dezon, nơi "ncc" (dezonNoi, lib/dezonPlace.js): dòng kho chung của thương hiệu mức Ẩn ở tab này không gom vào thẻ,
       mức Không giá thì ẩn giá; trừ dòng của nhà cung cấp được chỉ định cho công ty (chưa ghi thương hiệu thì gom theo tên nhà cung cấp) */
    const p = cutRow(p0, dzNcc); if (!p) return
    const k = s_(p.thuongHieu) || (isOwnRow(p, dzNoi) ? s_(nccOf(p)) : ''); if (!k) return
    // sản phẩm không rõ người tạo (cột bị ẩn) thì theo máy chủ; người khác tạo thì bỏ
    if (an(k) && p.nguoiTao !== undefined && s_(p.nguoiTao) !== meName) return
    const o = m[k] || (m[k] = { ten: k, sp: [], nganh: {}, hm: {}, dist: {}, min: Infinity, max: 0 })
    o.sp.push(p)
    /* ngành hàng = hạng mục của sản phẩm trên cây hạng mục (cùng tên với trang Danh sách sản phẩm, vd 3.2.6.1 Thiết bị đèn) */
    const ng = spNodeCodeOf_(p); if (ng) o.nganh[ng] = (o.nganh[ng] || 0) + 1
    const hm = s_(p.hangMuc); if (hm) o.hm[hm] = (o.hm[hm] || 0) + 1
    const dd = s_(p.ncc); if (dd) o.dist[dd] = (o.dist[dd] || 0) + 1
    // giá bị ẩn theo người tạo / NCC (số 0 giả): không tính vào khoảng giá, đếm để không ghi "Chưa có giá"
    if (prodGiaHid(p)) { o.an = (o.an || 0) + 1; return }
    const g = Number(p.donGiaBan) || 0; if (g > 0) { o.min = Math.min(o.min, g); o.max = Math.max(o.max, g) }
  })
  /* Nhà cung cấp tạo tay (nccInfo có taoTay) chưa có sản phẩm nào mang thương hiệu đó: thêm thẻ 0 sản phẩm;
     ngành hàng lấy theo mã ngành đã chọn khi tạo (nếu có) */
  const daCo = new Set(Object.keys(m).map(qbNorm_))
  Object.keys(info).forEach(k => {
    const h = info[k]; const ten = s_(k)
    if (!ten || !h || !h.taoTay || daCo.has(qbNorm_(ten)) || an(ten)) return
    daCo.add(qbNorm_(ten))
    const ng = s_(h.nganh)
    m[ten] = { ten, sp: [], nganh: ng ? { [ng]: 0 } : {}, hm: {}, dist: {}, min: Infinity, max: 0, taoTay: true }
  })
  const r = Object.values(m).sort((a, b) => b.sp.length - a.sp.length || a.ten.localeCompare(b.ten, 'vi'))
  nho = { d, r }
  return r
}

let daTai = null   // dữ liệu công ty đọc lần đầu (hồ sơ tạo tay, logo); trang mở sau lấy lại, không tải lần nữa
export const ctyLanDau = () => (daTai ? Promise.resolve(daTai) : api.getCtyData())
/* { sups, info, du }: du = đã đọc đủ sản phẩm + hồ sơ + quyền theo thương hiệu nên số lượng là số thật */
export function useSuppliers() {
  const { info: i0 } = useNccInfo()
  const products = useQsStore(s => s.products)
  const dzNoi = useQsStore(s => s.dezonNoi)
  const meName = String(useQsStore(s => s.me && s.me.username) || '')
  const acc = useAccess()
  const [ok, setOk] = useState(!!daTai)
  useEffect(() => {
    if (daTai) return undefined
    let bo = false
    // cùng lượt với useNccInfo nên dùng chung một lời gọi (getCtyData gộp)
    api.getCtyData().then(d => { daTai = d || {}; if (!bo) setOk(true) }, () => {})
    return () => { bo = true }
  }, [])
  const coHoSo = Object.keys(i0 || RONG).length > 0
  const info = coHoSo ? i0 : RONG
  const sups = useMemo(() => gom_(products, info, acc.brandScope, meName, dzNoi), [products, info, acc.brandScope, meName, dzNoi])
  return { sups, info, du: acc.ready && (ok || coHoSo) }
}

/* Tổng số mục của trang cho thanh đầu trang (navCounts.js); null = chưa biết */
export function useSupplierCount() {
  const { sups, du } = useSuppliers()
  return useQsCan()('dsncc') && du ? sups.length : null
}
