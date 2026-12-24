/* Biến thể sản phẩm dạng bảng (VariantTable): MỖI DÒNG = 1 biến thể {id, v:{nhãn trục: giá trị}, ma, gia, anh}.
   Dùng chung cho Nhập dữ liệu (tdSave_) và Tạo nhanh biến thể (Danh sách SP). */
const BM_GY = ['Men bóng (Glossy)', 'Men mờ (Matt)', 'Bóng kiếng (Polished)', 'Bán bóng (Semi-polished)', 'Siêu bóng', 'Sần (Structured)']
/* Dòng điện định mức thường gặp của MCB / MCCB / RCBO (phiếu IT #125) */
const DONG_CB = ['6A', '10A', '16A', '20A', '25A', '32A', '40A', '50A', '63A', '80A', '100A', '125A', '160A', '200A', '250A']
export const LB_DONG = 'DÒNG ĐIỆN ĐỊNH MỨC (A)'
const CB_HM = 'Thiết bị đóng cắt'
let seq = 0
export const varRow_ = (a = {}) => ({ id: 'v' + (++seq) + Date.now().toString(36), v: { ...(a.v || {}) }, ma: a.ma || '', gia: '', anh: '' })

/* Trục biến thể theo ngành; ds = gợi ý (danh sách chọn của spec theo hạng mục) */
export function varCols_(ng, SPEC, hm) {
  const ds = lb => (SPEC && SPEC.METRIC && SPEC.METRIC[lb] ? SPEC.optsOf(hm || '', lb) : [])
  const c = (lb, ten, ph) => ({ lb, ten, ph, ds: ds(lb) })
  const mau = c('MÀU SẮC', 'Màu sắc', 'VD: Trắng')
  if (ng === 'gach') return [c('KÍCH THƯỚC', 'Kích thước', 'VD: 600 x 1200 (mm)'), { ...c('BỀ MẶT HOÀN THIỆN', 'Bề mặt', 'VD: Men bóng'), ds: ds('BỀ MẶT HOÀN THIỆN').length ? ds('BỀ MẶT HOÀN THIỆN') : BM_GY }, mau]
  if (ng === 'son' || ng === 'son2') return [mau, c('BỀ MẶT HOÀN THIỆN', 'Bề mặt', 'VD: Mờ'), c('KÍCH THƯỚC', 'Dung tích', 'VD: 5L')]
  if (ng === 'vs') return [mau, c('BỀ MẶT HOÀN THIỆN', 'Bề mặt', 'VD: Bóng'), c('KÍCH THƯỚC', 'Kích thước', 'VD: L580 x W380')]
  // CB - tủ điện: 'cb' = ngành giao diện (chưa chọn hạng mục vẫn hiện cột dòng điện); vỏ tủ điện không có dòng điện định mức
  if ((ng === 'cb' && !hm) || ((ng === 'cb' || ng === 'ct') && hm === CB_HM)) return [{ ...c(LB_DONG, 'Dòng điện định mức', 'VD: 16A'), ds: DONG_CB }, mau]
  if (ng === 'cb' || ng === 'ct' || ng === 'dl') return [mau]
  /* Cửa nội thất: đúng các cột "Biến thể n" của hạng mục (HM[hm].bt; chưa chọn hạng mục = gộp mọi hạng mục), nhãn theo METRIC */
  if (ng === 'cua') {
    if (!SPEC || !SPEC.METRIC) return [mau]
    const h = SPEC.hmOf ? SPEC.hmOf(hm || '') : null
    const truc = h && h.bt ? h.bt : (SPEC.gom ? SPEC.gom('bt') : [])
    return truc.filter(lb => SPEC.METRIC[lb]).map(lb => c(lb, SPEC.METRIC[lb][1], SPEC.METRIC[lb][3] || ''))
  }
  // phiếu IT #9: thêm Quang thông, CRI, kích thước (đường kính / chiều cao) theo từng biến thể đèn
  return [c('NHIỆT ĐỘ MÀU (K)', 'Nhiệt độ màu (K)', 'VD: 3000'), c('CÔNG SUẤT (W)', 'Công suất (W)', 'VD: 9'), c('GÓC CHIẾU (°)', 'Góc chiếu (°)', 'VD: 36'), mau,
    c('QUANG THÔNG (lm)', 'Quang thông (lm)', 'VD: 650'), c('CRI', 'CRI', 'VD: Ra>90'), c('ĐƯỜNG KÍNH (mm)', 'Đường kính (mm)', 'VD: 90'), c('CHIỀU CAO (mm)', 'Chiều cao (mm)', 'VD: 72')]
}
/* Dòng có nội dung (trục / mã / giá / ảnh) */
export const varRowCo_ = r => !!(r && (Object.keys(r.v || {}).some(k => String(r.v[k] || '').trim()) || String(r.ma || '').trim() || String(r.gia || '').trim() || r.anh))
/* CB: máy chủ nhận ra sản phẩm theo mã + màu + kích thước, KHÔNG theo dòng điện -> 2 dòng khác dòng điện mà cùng mã (và màu) sẽ đè nhau.
   Trả về mã bị lặp ('' = không). maGoc / mauGoc = giá trị chung dùng cho ô để trống; mã trống thì máy chủ luôn tạo mới. */
export function varTrungDong_(rows, cols, maGoc, mauGoc) {
  if (!cols.some(c => c.lb === LB_DONG)) return ''
  const g = v => String(v || '').trim(), co = {}
  for (const r of rows) {
    const ma = g(r.ma) || g(maGoc); if (!ma) continue
    const k = ma.toLowerCase() + '|' + (g((r.v || {})['MÀU SẮC']) || g(mauGoc)).toLowerCase()
    if (co[k]) return ma
    co[k] = 1
  }
  return ''
}
/* Nhãn biến thể: giá trị các trục nối bằng · */
export const varRowLb_ = (r, cols) => cols.map(c => String((r.v || {})[c.lb] || '').trim()).filter(Boolean).join(' · ')
