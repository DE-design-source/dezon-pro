import { useEffect, useSyncExternalStore } from 'react'
import { request, apiConfigured } from '../api/http'
import { saveSysDefault } from '../../../services/systemDefaultsService'

/* Phân loại người dùng (bảng của chủ sản phẩm, 2026-12-15): mỗi công ty trong hệ thống mang một hạng mục.
   Cá nhân = công ty một người; Người dùng cuối (Khách mua hàng) dùng trang riêng cho khách (làm sau).
   Khoá hạng mục lưu ở công ty (trường phanLoai, máy chủ lưu ở cong_ty.phan_loai từ migration 0092); nhóm suy từ hạng mục. */
/* Hạng mục có sẵn (máy chủ: contracts.BuiltinCompanyTypes); super thêm hạng mục khác (Quản trị Dezon Pro > hộp Trần quyền), lấy qua
   GET /company-types (công khai) rồi gộp vào CT_GROUPS / CT_TYPES TẠI CHỖ: component dùng useCompanyTypes() để vẽ lại khi danh sách đổi. */
const BASE = [
  { key: 'to-chuc', ten: 'Tổ chức', items: [['ncc', 'Nhà cung cấp'], ['xay-dung', 'Công ty xây dựng'], ['thiet-ke', 'Công ty thiết kế'],
    ['tk-xd', 'Công ty thiết kế xây dựng'], ['cty-khac', 'Công ty (khác)']] },
  { key: 'ca-nhan', ten: 'Cá nhân', items: [['kts', 'Kiến trúc sư'], ['ntk', 'Nhà thiết kế'], ['qs', 'QS (Nhân viên dự toán)']] },
  { key: 'end-user', ten: 'Người dùng cuối', items: [['khach', 'Khách mua hàng']] },
]

export const CT_GROUPS = BASE.map(g => ({ key: g.key, ten: g.ten, items: [] }))
export const CT_TYPES = []

let ver = 0
let them = []
let sua = {}
let nhomThem = []   // nhóm super tự thêm [{key, ten}] (hộp Tạo quyền mới); nằm sau nhóm có sẵn trong CT_GROUPS
const subs = new Set()

/* Tên / nhóm mặc định của loại có sẵn; null = không phải loại có sẵn */
export function baseType(key) {
  for (const g of BASE) {
    const x = g.items.filter(i => i[0] === key)[0]
    if (x) return { key, ten: x[1], nhom: g.key }
  }
  return null
}

const isObj = x => !!x && typeof x === 'object' && !Array.isArray(x)

/* Chỉ giữ mục sửa hợp lệ, khác mặc định (khớp máy chủ: trùng đúng tên + nhóm mặc định thì bỏ) */
function cleanSua(s) {
  const out = {}
  if (!isObj(s)) return out
  Object.keys(s).forEach(k => {
    const b = baseType(k), v = s[k]
    if (!b || !isObj(v)) return
    const ten = String(v.ten || '').trim().replace(/\s+/g, ' ') || b.ten
    const nhom = CT_GROUPS.some(g => g.key === v.nhom) ? v.nhom : b.nhom
    if (ten !== b.ten || nhom !== b.nhom) out[k] = { ten, nhom }
  })
  return out
}

/* Dựng lại CT_GROUPS / CT_TYPES: nhóm có sẵn rồi nhóm tự thêm; loại có sẵn (áp sua: đổi tên, chuyển nhóm, vẫn custom:false) rồi loại tự thêm */
function rebuild(list, s, groups) {
  nhomThem = Array.isArray(groups) ? groups.filter(g => g && g.key && g.ten && !BASE.some(b => b.key === g.key)).map(g => ({ key: g.key, ten: g.ten })) : []
  CT_GROUPS.length = BASE.length
  nhomThem.forEach(g => CT_GROUPS.push({ key: g.key, ten: g.ten, items: [], custom: true }))
  them = Array.isArray(list) ? list.filter(t => t && t.key && t.ten) : []
  sua = cleanSua(s)
  CT_GROUPS.forEach(g => { g.items.length = 0 })
  BASE.forEach(bg => bg.items.forEach(([key, ten]) => {
    const o = sua[key]
    const g = CT_GROUPS.filter(x => x.key === ((o && o.nhom) || bg.key))[0]
    g.items.push([key, (o && o.ten) || ten])
  }))
  CT_GROUPS.forEach(g => {
    them.filter(t => t.nhom === g.key && !g.items.some(x => x[0] === t.key)).forEach(t => g.items.push([t.key, t.ten, true]))
  })
  CT_TYPES.length = 0
  CT_GROUPS.forEach(g => g.items.forEach(([key, ten, custom]) => CT_TYPES.push({ key, ten, group: g.key, groupTen: g.ten, custom: !!custom })))
  ver++
  subs.forEach(f => f())
}
rebuild([], {})

/* Đã nạp danh sách loại tự thêm từ máy chủ (lần dựng đầu chỉ có loại có sẵn) */
export const typesLoaded = () => ver > 1

/* Hạng mục super tự thêm đang dùng: [{key, ten, nhom}] */
export const customTypes = () => them

/* Loại có sẵn đang bị đổi tên / nhóm: {khoá: {ten, nhom}} */
export const typeOverrides = () => sua

/* Nhóm super tự thêm: [{key, ten}] */
export const customGroups = () => nhomThem

let inflight = null
export function loadCompanyTypes(force) {
  if (!apiConfigured()) return Promise.resolve(CT_TYPES)
  if (inflight && !force) return inflight
  inflight = request('GET', '/company-types', { noLog: true })
    .then(r => { if (r && Array.isArray(r.them)) rebuild(r.them, r.sua, Array.isArray(r.groups) ? r.groups.filter(g => g && g.custom) : []); return CT_TYPES }, () => { inflight = null; return CT_TYPES })
  return inflight
}

/* Chỉ super: lưu mục companyTypes (luôn ghi đủ them + sua + nhomThem để không mất phần khác; thiếu nextNhom = giữ nhóm tự thêm đang có),
   null khi cả ba rỗng, rồi nạp lại danh sách. Máy chủ bỏ nhóm tự thêm không còn loại nào */
export async function saveCompanyTypes(nextThem, nextSua, nextNhom) {
  const t = Array.isArray(nextThem) ? nextThem : []
  const g = Array.isArray(nextNhom) ? nextNhom : nhomThem
  const s = cleanSua(nextSua)
  const v = !t.length && !Object.keys(s).length && !g.length ? null : { them: t, sua: s, nhomThem: g }
  await saveSysDefault('companyTypes', v)
  return loadCompanyTypes(true)
}

const subscribe = f => { subs.add(f); return () => subs.delete(f) }
const getVer = () => ver

/* Vẽ lại khi danh sách hạng mục đổi; lần đầu tự tải */
export function useCompanyTypes() {
  useEffect(() => { loadCompanyTypes() }, [])
  return useSyncExternalStore(subscribe, getVer, getVer)
}

const slug = ten => String(ten || '').normalize('NFD').replace(/[\u0300-\u036f]/g, '').replace(/đ/g, 'd').replace(/Đ/g, 'd')
  .toLowerCase().replace(/[^a-z0-9]+/g, '-').replace(/^-+|-+$/g, '').slice(0, 30)

/* Khoá cho hạng mục mới từ tên: bỏ dấu, chữ thường, gạch ngang, tiền tố x-, không trùng khoá đang có */
export function newTypeKey(ten) {
  const b = 'x-' + (slug(ten) || 'loai')
  let k = b, i = 2
  while (CT_TYPES.some(t => t.key === k)) k = b + '-' + i++
  return k
}

/* Khoá cho nhóm mới từ tên: như newTypeKey, tiền tố g-, không trùng nhóm đang có */
export function newGroupKey(ten) {
  const b = 'g-' + (slug(ten) || 'nhom')
  let k = b, i = 2
  while (CT_GROUPS.some(g => g.key === k)) k = b + '-' + i++
  return k
}

/* Hạng mục theo khoá; null = chưa phân loại / khoá lạ */
export const ctType = key => CT_TYPES.filter(t => t.key === key)[0] || null

export const ctGroup = key => CT_GROUPS.filter(g => g.key === key)[0] || null

/* Nhãn ngắn hiện trên thẻ / cột công ty */
export const ctTypeTen = key => { const t = ctType(key); return t ? t.ten : 'Chưa phân loại' }
