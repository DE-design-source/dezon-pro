import { useEffect, useMemo, useSyncExternalStore } from 'react'
import * as api from '../../api/qsApi'
import { qbNorm_ } from '../../lib/format.js'
import { projectGroups } from '../../lib/dashModel.js'
import { getState, ownProjs, subscribe, useQsStore } from '../../state/store'
import { useQsCan } from '../../state/qsAccess'
import { useItemOff } from '../project/itemAccess'
import { useNccInfo } from '../supplier/SupplierInfo'

/* Nguồn dữ liệu chung của trang Đơn vị thiết kế (DesignerPage.jsx) và số đếm trên thanh đầu trang. */
export const s_ = v => String(v == null ? '' : v).trim()
export const SUBS = [['kts', 'Kiến trúc sư', 'kienTrucSu', 'user'], ['studio', 'Studio', 'studio', 'building']]
export const SUB_ITEM = { kts: 'tabKts', studio: 'tabStudio' }   // tab con -> mục quyền (N21 cấp 4)
export const loaiOf_ = l => (l === 'Kiến trúc sư' ? 'kts' : l === 'Công ty thiết kế' || l === 'Studio thiết kế' ? 'studio' : '')
// giá trị ở bản nháp mới nhất có ghi
export const truong_ = (g, field) => s_((g.drafts.slice().reverse().find(d => s_(d[field])) || {})[field])

/* Hồ sơ tạo tay 'ntkInfo' và ảnh, khu vực của kho Dezon (máy chủ gửi khoá chỉ đọc 'ntkAnh', 'ntkKhuVuc' = {studio: {tên: giá trị}, kts: {...}}).
   Đọc một lần cho mỗi phiên: key khác phiên đang mở thì coi như chưa có. state: 'load' | 'ok' | 'err' */
const RONG = { key: null, state: 'load', err: '', list: [], anh: null, kv: null, ncc: {} }
let st = RONG, chay = null
const subs = new Set()
const dat = v => { st = v; subs.forEach(f => f()) }
export const ntkGet = () => (st.key === getState().key ? st : RONG)
const kho_ = v0 => {
  const out = { kts: {}, studio: {} }
  const v = v0 || {}
  Object.keys(out).forEach(t => Object.keys(v[t] || {}).forEach(ten => { out[t][qbNorm_(s_(ten))] = s_(v[t][ten]) }))
  return out
}
export function ntkPut(d, key = getState().key) {
  if (key !== getState().key) return
  dat({ key, state: 'ok', err: '', list: Array.isArray(d && d.ntkInfo) ? d.ntkInfo : [], anh: kho_(d && d.ntkAnh), kv: kho_(d && d.ntkKhuVuc),
    ncc: (d && d.nccInfo && typeof d.nccInfo === 'object') ? d.nccInfo : {} })
}
export const ntkPutList = list => dat({ ...ntkGet(), key: getState().key, list })
export function ntkLoad() {
  const key = getState().key
  if (ntkGet().state === 'ok' || chay === key) return
  chay = key
  dat({ ...RONG, key })
  api.getCtyData().then(d => ntkPut(d, key), e => { if (key === getState().key) dat({ ...RONG, key, state: 'err', err: (e && e.message) || '' }) })
    .finally(() => { if (chay === key) chay = null })
}
const nghe = f => { subs.add(f); const bo = subscribe(f); return () => { subs.delete(f); bo() } }
/* on = false: chưa cần (không có quyền) thì không tải */
export function useNtkData(on = true) {
  const key = useQsStore(s => s.key)
  useEffect(() => { if (on) ntkLoad() }, [on, key])
  return useSyncExternalStore(nghe, ntkGet)
}
/* Hồ sơ nhà cung cấp: bản đang dùng chung, chưa có thì lấy từ lần đọc trên */
export function useNtkNcc(d) {
  const { info } = useNccInfo()
  return Object.keys(info || {}).length ? info : d.ncc
}

/* Số đơn vị theo loại {kts, studio}: tên khác nhau trong hồ sơ, dự án và đối tác của nhà cung cấp (cùng nguồn với danh sách ở DesignerPage) */
function dem_(list, projects, info) {
  const m = { kts: new Set(), studio: new Set() }
  const them = (t, ten) => { if (m[t] && s_(ten)) m[t].add(qbNorm_(s_(ten))) }
  list.forEach(h => them(h.loai, h.ten))
  projectGroups(ownProjs(projects)).forEach(g => SUBS.forEach(([t, , field]) => them(t, truong_(g, field))))
  Object.values(info).forEach(x => ((x && x.doiTac) || []).forEach(p => them(loaiOf_(p.loai), p.ten)))
  return { kts: m.kts.size, studio: m.studio.size }
}

/* Tổng số mục của trang cho thanh đầu trang (navCounts.js), chỉ tính loại được quyền xem; null = chưa biết / lỗi / không có quyền */
export function useDesignerCount() {
  const co = useQsCan()('dsntk')
  const off = useItemOff()
  const projects = useQsStore(s => s.projects)
  const d = useNtkData(co)
  const info = useNtkNcc(d)
  const ok = co && d.state === 'ok'
  const n = useMemo(() => (ok ? dem_(d.list, projects, info) : null), [ok, d.list, projects, info])
  const xem = SUBS.filter(x => !off('dsntk', SUB_ITEM[x[0]]))
  return n && xem.length ? xem.reduce((t, x) => t + n[x[0]], 0) : null
}
