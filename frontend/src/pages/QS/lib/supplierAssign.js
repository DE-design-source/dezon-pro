/* Hàm thuần của Chỉ định sản phẩm kho Dezon cho từng tài khoản nhà cung cấp (components/congty/Supplier*.jsx) */

const keyOf = v => v.slice().sort().join('\n')

/* Lựa chọn cho SearchSelect: nhãn cũng là chữ để tìm, nên chỉ gồm tên và thương hiệu (không ghi "n sản phẩm") */
export const nccOption = o => [o.ten, [o.ten].concat((Array.isArray(o.thuongHieu) ? o.thuongHieu : []).map(x => String(x || '').trim()).filter(Boolean)).join(' · ')]

/* Có gì để lưu không: value đang chọn, ok / mat từ splitSuppliers, tat = kho Dezon của công ty đang tắt (lưu lại là bật) */
export const assignChanged = ({ value, ok, mat, tat }) => mat.length > 0 || keyOf(value) !== keyOf(ok) || (tat && value.length > 0)

/* Nhà cung cấp chỉ định của một tài khoản hoặc công ty; máy chủ cũ thiếu khoá thì coi là rỗng */
export const assignedOf = x => (x && Array.isArray(x.nhaCungCap) ? x.nhaCungCap : [])

/* Tên gọi của tài khoản trên giao diện */
export const accName = u => String((u && (u.hoTen || u.username)) || '').trim()

/* Dòng phụ dưới tài khoản: {ten: 'A, B', them: '+1 · 12 sản phẩm', all: đủ tên}; chưa chỉ định -> null */
export function assignBrief(u, max = 2) {
  const v = assignedOf(u)
  if (!v.length) return null
  return { ten: v.slice(0, max).join(', '), them: (v.length > max ? '+' + (v.length - max) + ' ' : '') + '· ' + (Number(u.soChiDinh) || 0).toLocaleString('vi-VN') + ' sản phẩm', all: v.join(', ') }
}

/* Vá kết quả PUT chỉ định của tài khoản userId vào dòng công ty id; r.congTy = hợp mọi tài khoản của công ty (thiếu thì giữ số cũ, chờ
   tải lại). Máy chủ bật kho Dezon khi danh sách có tên, bỏ hết thì giữ nguyên cờ */
export const patchAssign = (list, id, userId, r) => list.map(s => {
  if (String(s.id) !== String(id)) return s
  const ct = (r && r.congTy) || null, ten = assignedOf(r)
  return {
    ...s, ...(ct ? { nhaCungCap: assignedOf(ct), soChiDinh: Number(ct.soChiDinh) || 0 } : {}),
    dungSpDezon: ct && typeof ct.dungSpDezon === 'boolean' ? ct.dungSpDezon : ten.length > 0 || s.dungSpDezon,
    taiKhoan: (s.taiKhoan || []).map(u => (String(u.id) !== String(userId) ? u : { ...u, nhaCungCap: ten, soChiDinh: Number(r && r.soChiDinh) || 0 })),
  }
})

/* Kho Dezon vừa bật / tắt ở form công ty: chép cờ từ danh sách công ty vào các dòng */
export function syncStoreFlag(list, companies) {
  const by = new Map(companies.filter(c => typeof c.dungSpDezon === 'boolean').map(c => [String(c.id), c.dungSpDezon]))
  const lech = s => by.has(String(s.id)) && by.get(String(s.id)) !== s.dungSpDezon
  return list.some(lech) ? list.map(s => (lech(s) ? { ...s, dungSpDezon: by.get(String(s.id)) } : s)) : list
}

/* Số sản phẩm có sẵn các tài khoản của công ty đang thấy (hợp, mỗi sản phẩm một lần): tắt kho Dezon thì không thấy gì */
export const storeCount = s => (s.dungSpDezon === false ? 0 : Number(s.soChiDinh) || 0)
