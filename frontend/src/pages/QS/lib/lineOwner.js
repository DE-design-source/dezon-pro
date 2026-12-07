/* Quyền theo người tạo / giá theo nhà cung cấp (N46, N47) ở dòng bóc tách: dòng có "_an" (máy chủ đã ẩn giá SP / công tác nguồn)
   không xoá, không dời hạng mục, không đổi nhà cung cấp / thương hiệu, không đổi nguồn (mã SP, chọn SP / công tác khác) được.
   Máy chủ trả 403 (takeoff owner_scope.go ownerHideUpdate, item_scope.go xoá dòng); giao diện chặn trước bằng đúng câu đó. */
export const MSG_AN_DOI = 'Bạn chưa được cấp quyền xem giá của dòng này nên không dời / xoá / đổi nhà cung cấp được'
export const MSG_AN_DOI_NGUON = 'Bạn chưa được cấp quyền xem giá của dòng này nên không đổi sản phẩm / công tác được'

export const lineOwnerAn = l => !!(l && Array.isArray(l._an) && l._an.length)

// cột bảng không sửa được ở dòng bị ẩn giá (đổi là máy chủ 403)
const COL_KHOA = { ncc: 1, thuongHieu: 1, maSP: 1 }
export const cellKhoaChu = (l, k) => lineOwnerAn(l) && !!COL_KHOA[k]

const s = v => (v == null ? '' : String(v))
const code = v => s(v).trim().toLowerCase()   // như normCode của máy chủ
const exOf = o => (o && o.extra && typeof o.extra === 'object' ? o.extra : {})
const ctOf = o => s(exOf(o).ctId) || s(o && o.ctId)

/* Lần sửa f của dòng l bị máy chủ chặn vì dòng đang bị ẩn giá -> câu báo; không bị chặn -> '' */
export function lineAnChan(l, f) {
  if (!lineOwnerAn(l) || !f) return ''
  for (const k of ['nhom', 'ncc', 'thuongHieu']) if (k in f && s(f[k]) !== s(l[k])) return MSG_AN_DOI
  if ('maSP' in f && code(f.maSP) !== code(l.maSP)) return MSG_AN_DOI_NGUON
  if (s(f.recordId) !== '') return MSG_AN_DOI_NGUON
  if (s(f.ctId) !== '' && s(f.ctId) !== ctOf(l)) return MSG_AN_DOI_NGUON
  if ('extra' in f) {
    const ne = exOf(f), ce = exOf(l)
    // extra thiếu spId / ctId: máy chủ giữ nguồn đang lưu; chỉ chặn khi gửi nguồn khác
    if (s(ne.spId) !== '' && s(ne.spId) !== s(ce.spId)) return MSG_AN_DOI_NGUON
    if (s(ne.ctId) !== '' && s(ne.ctId) !== ctOf(l)) return MSG_AN_DOI_NGUON
  }
  return ''
}

/* Sản phẩm bị bỏ quyền sửa theo người tạo / NCC: "_khoa" của object (tên khoá như ncc, ten, ma) hoặc của raw (tên cột như
   nha_cung_cap, ten_sp, ma_sp). Khoá có mà không phải mảng (mơ hồ) -> mọi trường đều khoá (như chuQuyen_ ở editModel.js) */
const khoaOf_ = o => (o && o._khoa != null ? (Array.isArray(o._khoa) ? o._khoa.map(String) : true) : null)
export function khoaCo_(p, keys) {
  if (!p) return false
  const a = khoaOf_(p), b = khoaOf_(p.raw)
  if (a === true || b === true) return true
  return (keys || []).some(k => (a && a.indexOf(k) >= 0) || (b && b.indexOf(k) >= 0))
}

/* Tổng có dòng bị ẩn giá (số máy chủ đặt 0): tổng thiếu, không được hiện như số đủ */
export const anCount = list => (list || []).filter(lineOwnerAn).length
export const AN_TONG_TIP = n => 'Chưa tính được tổng: ' + n + ' dòng bạn chưa được cấp quyền xem giá'
export const anNote = n => (n ? ' · chưa gồm ' + n + ' dòng bị ẩn giá' : '')
