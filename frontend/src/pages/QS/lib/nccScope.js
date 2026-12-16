/* Giá theo nhà cung cấp (N47) ở hộp Tài khoản: hàm thuần cho khối SupplierScope và bước lưu của UserModal.
   Tên NCC so như máy chủ (access/supplier.go nccNorm): bỏ khoảng trắng đầu cuối, không phân biệt hoa thường. */

/* Dạng gửi lên máy chủ / so có đổi: suppliers sắp xếp, bỏ trùng */
export const supplierList = sel => [...new Set([...(sel || [])].map(String))].sort((a, b) => a.localeCompare(b, 'vi'))
export const supplierKey = (all, sel) => JSON.stringify({ all: !!all, s: supplierList(sel) })

export const nccKey = v => String(v).trim().toLowerCase()

/* Danh sách hiện: options (cách viết trên sản phẩm) + NCC đã lưu không còn trên sản phẩm nào; gộp theo nccKey, "" đứng đầu */
export function nccList(opts, sel) {
  const seen = new Set()
  const rest = []
  ;(opts || []).concat([...(sel || [])]).map(String).forEach(v => {
    const k = nccKey(v)
    if (seen.has(k)) return
    seen.add(k)
    if (k !== '') rest.push(v)
  })
  return [''].concat(rest.sort((a, b) => a.localeCompare(b, 'vi')))
}

/* key0 không khớp lựa chọn nào: luôn gửi khi lưu */
export const NS_FORCE = '__force__'

/* Trạng thái đầu của khối: r = GET của tài khoản đích (sửa), cap = phạm vi của Admin phụ đang sửa (tạo mới bắt đầu từ đó).
   Đích đang là quản trị công ty / super: GET trả all=true mà không đọc dòng đã lưu. Khối chỉ hiện khi đang hạ xuống nhân viên /
   Admin phụ -> bắt đầu từ "chưa mở NCC nào" và luôn gửi sau khi đổi vai trò (ghi đè cả dòng cũ còn sót), không hiện "Tất cả" sai */
export function nsInit(isEdit, tgtRole, r, cap) {
  if (isEdit && (tgtRole === 'admin' || tgtRole === 'super')) return { all0: false, sup0: [], key0: NS_FORCE }
  const all0 = isEdit ? !!(r && r.all) : !!(cap && cap.all)
  const sup0 = isEdit ? ((r && Array.isArray(r.suppliers)) ? r.suppliers.map(String) : []) : (cap ? (cap.suppliers || []).map(String) : [])
  return { all0, sup0, key0: supplierKey(all0, sup0) }
}

/* Thân PUT supplier-access khi lưu, null = không gửi. on: khối đang áp (đích là nhân viên / Admin phụ); wasAdm: tài khoản đang là
   quản trị công ty / super (đang hạ xuống) -> gửi cả khi chưa mở bước Phân quyền: "chưa mở NCC nào", ghi đè dòng cũ còn sót.
   ctMoved: super chuyển tài khoản sang công ty khác -> không gửi (danh sách NCC đang hiện là của công ty cũ, máy chủ lưu theo
   công ty hiện tại của tài khoản: gửi trước bước chuyển là ghi vào công ty cũ) */
/* selfOK / selfOK0: tài khoản nhà cung cấp tự duyệt sản phẩm của NCC mình (phiếu IT #114); chỉ gửi selfApprove khi là tài khoản NCC */
export function nsPayload(on, phase, ctMoved, wasAdm, all, sel, key0, seller = false, seller0 = false, selfOK = true, selfOK0 = true) {
  if (!on || ctMoved) return null
  if (phase !== 'ready') return wasAdm ? { all: false, suppliers: [] } : null
  if (supplierKey(all, sel) === key0 && !!seller === !!seller0 && (!seller || !!selfOK === !!selfOK0)) return null
  return { all: !!all, suppliers: supplierList(sel), supplierAccount: !!seller, ...(seller ? { selfApprove: !!selfOK } : {}) }
}
