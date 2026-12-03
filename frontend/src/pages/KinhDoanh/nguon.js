import { srcFold } from './utils'

/* Nguồn khách hàng (MarkUp 2026-12-03): chỉ chọn 1 kênh. Danh sách kênh = kênh ở Marketing ▸ Chi tiêu quảng cáo (mkAds.kenh, chỉ sửa ở đó)
   + Zalo, Hotline; nguồn không thuộc kênh nào tính là "Nguồn khác". Dùng chung form Kinh doanh, Tổng quan và báo cáo Hiệu quả kênh. */
export const KENH_RIENG = ['Zalo', 'Hotline']
export const NGUON_KHAC = 'Nguồn khác'

const tenCu = (bd, k) => (bd && Array.isArray(bd[k]) ? bd[k] : [])
/* Kênh Marketing + Zalo, Hotline (Marketing đã có kênh cùng tên, hoặc kênh đổi tên từ Zalo / Hotline, thì dùng kênh đó) */
export function nguonKenh(mk, biDanh) {
  const ds = mk || []
  const f = new Set([].concat(...ds.map(k => [k, ...tenCu(biDanh, k)])).map(srcFold))
  return [...ds, ...KENH_RIENG.filter(k => !f.has(srcFold(k)))]
}

/* Kênh của 1 chuỗi nguồn; không thuộc kênh nào -> ''.
   Kênh Marketing: đúng tên hoặc tên cũ trước khi đổi (biDanh {kênh: [tên cũ]}).
   Zalo / Hotline: "Zalo" hoặc "Zalo <trang>" (nguồn cũ ghép Kênh + Trang / Thương hiệu) */
export function kenhCua(source, mk, biDanh) {
  const s = srcFold(source)
  if (!s) return ''
  const ds = mk || []
  // tên hiện tại của mọi kênh trước, rồi mới tới tên cũ (kênh mới trùng tên cũ của kênh khác nhận lead của mình)
  for (const k of ds) if (srcFold(k) === s) return k
  for (const k of ds) if (tenCu(biDanh, k).some(x => srcFold(x) === s)) return k
  // "Zalo <trang>" / "Hotline <trang>": về Zalo / Hotline, hoặc kênh Marketing cùng tên / đổi tên từ đó
  for (const r of KENH_RIENG) {
    const x = srcFold(r)
    if (s !== x && s.indexOf(x + ' ') !== 0) continue
    return ds.find(k => srcFold(k) === x) || ds.find(k => tenCu(biDanh, k).some(a => srcFold(a) === x)) || r
  }
  return ''
}

/* "Nguồn khác" và "Khác" (kênh Khác của form cũ) cùng nghĩa: không tính là nguồn riêng */
export const laNguonKhac = s => { const v = srcFold(s); return !v || v === srcFold(NGUON_KHAC) || v === 'khác' }

/* Nguồn Kinh doanh tự thêm (kdOptions.srcKenh) còn dùng được: bỏ mục trùng kênh Marketing / Zalo / Hotline (kể cả tên cũ, "Zalo <trang>"),
   bỏ "Khác" của form cũ (mục "Nguồn khác" tự thêm vẫn giữ), bỏ mục chỉ khác hoa thường */
export function nguonRieng(tu, mk, biDanh) {
  const seen = new Set(nguonKenh(mk, biDanh).map(srcFold))
  return (tu || []).filter(x => { const k = srcFold(x); if (!k || k === 'khác' || seen.has(k) || kenhCua(x, mk, biDanh)) return false; seen.add(k); return true })
}
