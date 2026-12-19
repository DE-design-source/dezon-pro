/* Mục nhỏ của quyền (cấp 4) ở QS > Danh sách sản phẩm và QS > Nhập dữ liệu: cột / khối bị bỏ.
   Chỉ tính là "bị bỏ" khi tab CÓ thao tác đó mà mục bị bỏ (như ItemDenied của máy chủ): tài khoản không bị bỏ mục nào thì
   mọi hàm dưới trả như chưa có phân quyền mục nhỏ.
   Cột sửa nhanh / trường form -> mục: cột có mục riêng dùng mục đó, 4 cột tài liệu = taiLieu, tên và STT không có mục,
   mọi cột thông số theo ngành (kể cả bảo hành) = thongSo. */
import { qsCan, qsItem, useQsItem } from '../../../state/qsAccess'
import { getState } from '../../../state/store'
import { rowHid, rowHidAny } from '../../../lib/itemCols'
import { COL2PROP } from '../../../lib/productFields.js'
import { khoaCo_ } from '../../../lib/lineOwner.js'

const OWN = ['thumb', 'ma_sp', 'duyet', 'sku', 'thuong_hieu', 'nha_cung_cap', 'hang_muc', 'dong_sp', 'nhom_sp', 'gia_ban_le', 'ck_dai_ly_pct',
  'giaDaiLy', 'gia_ban_bo_nguon', 'dvt', 'trang_thai', 'ghi_chu', 'tinh_nang', 'nguoiTao', 'ngayTao', 'nguoiSua']
const BLOCKS = ['thongSo', 'taiLieu', 'projPanel', 'productInfo', 'filter', 'cardsPrice', 'combo', 'variants', 'history', 'quickEdit', 'bulkEdit', 'ptDgnt', 'ptDg']
const ITEM = { stt: '', ten: '', ten_sp: '', nganh: 'thongSo', anh_sp: 'thumb', gia_dai_ly: 'giaDaiLy',
  link_datasheet: 'taiLieu', thong_so_file: 'taiLieu', huong_dan_lap_dat: 'taiLieu', file_ban_ve: 'taiLieu' }
OWN.forEach(k => { ITEM[k] = k })
export const spItemOf_ = col => (Object.prototype.hasOwnProperty.call(ITEM, col) ? ITEM[col] : 'thongSo')

/* Mục bị bỏ ở 1 tab (mặc định Danh sách sản phẩm) */
export const itemDeny_ = (tab, item, action = 'view') => !!item && qsCan(tab, action) && !qsItem(tab, item, action)
export const spDeny = (item, action = 'view') => itemDeny_('sanpham', item, action)
export const impDeny = item => itemDeny_('import', item)
/* Không được sửa mục: bỏ Xem hoặc bỏ Sửa */
export const spLockItem = item => spDeny(item) || spDeny(item, 'edit')

/* Trường giá của form Sửa mở từ Nhập dữ liệu theo thêm mục của tab đó (giá bộ nguồn đi cùng giá bán lẻ) */
const IMP_COL = { gia_ban_le: 'giaBanLe', gia_ban_bo_nguon: 'giaBanLe', ck_dai_ly_pct: 'ckDaiLy', giaDaiLy: 'giaDaiLy', gia_dai_ly: 'giaDaiLy' }
const onImport_ = () => getState().tab === 'import'
/* Cột / trường không được xem, không được sửa (col = cột trong code hoặc khoá cột bảng) */
export const spHideCol = col => spDeny(spItemOf_(col)) || (onImport_() && !!IMP_COL[col] && impDeny(IMP_COL[col]))
export const spLockCol = col => spHideCol(col) || spDeny(spItemOf_(col), 'edit')

/* Quyền theo người tạo: cột (khoá cột bảng / cột trong code) của 1 sản phẩm bị máy chủ ẩn ("_an" của object hoặc của raw).
   3 giá (bán lẻ, %CK, đại lý) suy ra được nhau: ẩn 1 thì coi như ẩn cả 3. */
const AN_KEY = { gia_ban_le: ['giaBanLe'], ck_dai_ly_pct: ['ckDaiLy'], giaDaiLy: ['donGiaBan', 'donGiaVon', 'gia_dai_ly'],
  ma_sp: ['ma'], ten_sp: ['ten'], thumb: ['hinhAnh', 'anhTatCa', 'anh_sp'], anh_sp: ['hinhAnh', 'anhTatCa'], tinh_nang: ['tinhNang'],
  link_datasheet: ['linkDatasheet'], thong_so_file: ['thongSoFile'], huong_dan_lap_dat: ['huongDanLapDat'], file_ban_ve: ['fileBanVe'] }
const GIA3 = ['gia_ban_le', 'ck_dai_ly_pct', 'giaDaiLy']
const anKeys_ = col => AN_KEY[col] || (COL2PROP[col] ? [COL2PROP[col]] : [])
const hid1_ = (p, col) => rowHid(p, col) || rowHid(p.raw, col) || rowHidAny(p, anKeys_(col))
export function spRowHid(p, col) {
  if (!p || !(p._an || (p.raw && p.raw._an))) return false
  if (col === 'gia_dai_ly') col = 'giaDaiLy'
  return GIA3.indexOf(col) >= 0 ? GIA3.some(c => hid1_(p, c)) : hid1_(p, col)
}
/* Ô col của sản phẩm không sửa được theo người tạo / giá theo NCC: bị ẩn, hoặc có trong "_khoa" (của object hoặc raw).
   Khoá giá đại lý thì khoá cả giá bán lẻ và %CK (suy ra nhau, như chuQuyen_) */
export function spRowKhoa(p, col) {
  if (!p) return false
  if (spRowHid(p, col)) return true
  if (col === 'gia_dai_ly') col = 'giaDaiLy'
  if (khoaCo_(p, [col].concat(anKeys_(col)))) return true
  return (col === 'gia_ban_le' || col === 'ck_dai_ly_pct') && khoaCo_(p, ['giaDaiLy', 'gia_dai_ly', 'donGiaBan', 'donGiaVon'])
}
/* Giá đại lý / giá bán lẻ của sản phẩm bị ẩn theo người tạo (cùng nhóm 3 giá) */
export const spGiaHid = p => spRowHid(p, 'giaDaiLy')

/* Câu giải thích ô bị ẩn / khoá theo "_an" / "_khoa". Máy chủ không nói lý do: cột giá và Thương hiệu còn có thể do mức
   xem theo thương hiệu (chưa "Thấy, có giá": ẩn giá, khoá sửa thương hiệu), nên câu nói cả hai khả năng.
   th = thương hiệu đang lưu của sản phẩm. */
const GIA_COL = { gia_ban_le: 1, ck_dai_ly_pct: 1, giaDaiLy: 1, gia_dai_ly: 1, gia_ban_bo_nguon: 1 }
const TH_COL = { thuong_hieu: 1, thuongHieu: 1 }
export function spChuLyDo(col, th, xem) {
  const chu = 'chưa được cấp quyền ' + (xem ? 'xem' : 'sửa') + ' trường này của sản phẩm do người khác tạo'
  if (!GIA_COL[col] && !TH_COL[col]) return 'Bạn ' + chu
  const n = String(th == null ? '' : th).trim()
  const gia = 'Bạn chưa được xem giá ' + (n ? 'thương hiệu ' + n : 'sản phẩm chưa ghi thương hiệu')
  return gia + (TH_COL[col] ? ' nên không đổi được thương hiệu' : '') + ' (hoặc ' + chu + ')'
}
export const spBrand = p => (!p ? '' : (p.thuongHieu != null ? p.thuongHieu : (p.raw && p.raw.thuong_hieu) || ''))

/* Phần thô (3.1) của Danh sách sản phẩm: cột dgnt / dg của công tác */
const PT_ITEM = { dgnt: 'ptDgnt', dg: 'ptDg' }
export const ptHide = k => spDeny(PT_ITEM[k])
export const ptLock = k => spLockItem(PT_ITEM[k])

/* Giá hiện ngoài bảng (thẻ, lưới, combo, biến thể, gợi ý): giá đại lý, giá bán lẻ */
export const spCardDl = () => !spDeny('cardsPrice') && !spHideCol('giaDaiLy')
export const spCardLe = () => !spDeny('cardsPrice') && !spHideCol('gia_ban_le')

/* Có mục nào bị bỏ (form Sửa khi đó chỉ gửi trường đã đổi) */
export const spLimited = () => OWN.concat(BLOCKS).some(k => spDeny(k) || spDeny(k, 'edit'))
  || (onImport_() && ['giaBanLe', 'ckDaiLy', 'giaDaiLy'].some(impDeny))

/* Chụp quyền lúc đọc sản phẩm (số bị che khi đọc phải coi là bị che tới khi lưu, dù quyền được cấp lại giữa chừng):
   han = spLimited, hide / lock(cột) = spHideCol / spLockCol tại lúc chụp */
export function spSnap() {
  const han = spLimited(), imp = onImport_(), hide = {}, lock = {}, hideImp = {}
  if (han) OWN.concat(BLOCKS).forEach(k => { hide[k] = spDeny(k); lock[k] = hide[k] || spDeny(k, 'edit') })
  if (han && imp) Object.keys(IMP_COL).forEach(c => { hideImp[c] = impDeny(IMP_COL[c]) })
  const hid = col => !!hide[spItemOf_(col)] || !!hideImp[col]
  return { han, hide: hid, lock: col => hid(col) || !!lock[spItemOf_(col)] }
}

/* Vẽ lại khi quyền đổi; trả chữ ký các mục bị bỏ (dùng làm deps của useMemo) */
export function useSpItems() {
  useQsItem()
  return OWN.concat(BLOCKS).map(k => (spDeny(k) ? k : (spDeny(k, 'edit') ? k + '!' : ''))).filter(Boolean).join()
}

/* Dòng lịch sử cập nhật của trường không được xem (field = nhãn cột). Lịch sử giá đại lý suy từ CK nên ẩn theo 1 trong 2 */
const HIST_ITEM = { 'GIÁ BÁN LẺ': 'gia_ban_le', 'CHIẾT KHẤU ĐẠI LÝ (%)': 'ck_dai_ly_pct', 'GIÁ ĐẠI LÝ': 'giaDaiLy', 'GIÁ BÁN BỘ NGUỒN': 'gia_ban_bo_nguon',
  'TÊN SẢN PHẨM': 'ten', 'TRẠNG THÁI DUYỆT': 'duyet', 'ẢNH SẢN PHẨM': 'thumb' }
export function spHistHide(field, L2C) {
  const col = HIST_ITEM[field] || (L2C && L2C[field])
  if (!col) return false
  return spHideCol(col) || (col === 'ck_dai_ly_pct' && spHideCol('giaDaiLy'))
}

/* Nhãn trường (dữ liệu form / file nhập) bị bỏ ở Nhập dữ liệu */
const khongDau_ = s => String(s || '').normalize('NFD').replace(/[̀-ͯ]/g, '').replace(/đ/g, 'd').replace(/Đ/g, 'D').toLowerCase().replace(/\s+/g, ' ').trim()
export function impHideLabel(lb) {
  const t = khongDau_(lb)
  if (/gia dai ly/.test(t)) return impDeny('giaDaiLy')
  if (/chiet khau/.test(t)) return impDeny('ckDaiLy')
  if (/^gia$|^gia (ban|niem yet|le|von|goc)|don gia|price/.test(t)) return impDeny('giaBanLe')   // Giá bán lẻ, Giá niêm yết, Giá bán bộ nguồn, Đơn giá
  return false
}
/* Dữ liệu 1 dòng form / file ({nhãn: giá trị}) bỏ các nhãn giá bị bỏ quyền; không vướng -> chính d */
export function impStrip_(d) {
  const bo = Object.keys(d || {}).filter(impHideLabel)
  if (!bo.length) return d
  const o = { ...d }
  bo.forEach(k => { delete o[k] })
  return o
}
/* Dòng đọc từ file nhập: bỏ cả giá (gia) và cột giá trong _raw */
export function impStripProd_(p) {
  if (!p) return p
  const raw = impStrip_(p._raw), noGia = impDeny('giaBanLe')
  return raw === p._raw && !(noGia && p.gia) ? p : { ...p, _raw: raw, gia: noGia ? 0 : p.gia }
}
/* Giá đại lý tự tính từ giá bán lẻ và %CK: thiếu 1 trong 2 thì số sai, không hiện */
export const impHideDl = () => impDeny('giaDaiLy') || impDeny('giaBanLe') || impDeny('ckDaiLy')
