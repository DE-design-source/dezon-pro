// Kiểm biến thể dòng điện CB (phiếu IT #125) và các bước Hướng dẫn nhập (phiếu IT #126): node scripts/check-import-form.mjs
import { varCols_, varTrungDong_, LB_DONG } from '../src/pages/QS/lib/variants.js'
import { tourSteps_ } from '../src/pages/QS/components/importer/tourSteps.js'
const eq = (n, got, want) => { const a = JSON.stringify(got), b = JSON.stringify(want); if (a !== b) { console.error('FAIL', n, a, '!=', b); process.exitCode = 1 } }
const lbs = (ng, hm) => varCols_(ng, null, hm).map(c => c.lb)
eq('cb chưa chọn hạng mục', lbs('cb', ''), [LB_DONG, 'MÀU SẮC'])
eq('cb đóng cắt', lbs('cb', 'Thiết bị đóng cắt'), [LB_DONG, 'MÀU SẮC'])
eq('ct lưu, hạng mục CB', lbs('ct', 'Thiết bị đóng cắt'), [LB_DONG, 'MÀU SẮC'])
eq('tủ điện', lbs('cb', 'Tủ điện / Vỏ tủ điện'), ['MÀU SẮC'])
eq('ổ cắm giữ nguyên', lbs('ct', 'Ổ cắm điện'), ['MÀU SẮC'])
const cols = varCols_('cb', null, ''), r = (a, ma, mau) => ({ v: { [LB_DONG]: a, 'MÀU SẮC': mau || '' }, ma })
eq('mã riêng', varTrungDong_([r('6A', 'A6'), r('10A', 'A10')], cols, 'A', ''), '')
eq('ô mã trống = mã chung', varTrungDong_([r('6A', ''), r('10A', '')], cols, 'A', ''), 'A')
eq('khác màu', varTrungDong_([r('6A', 'A', 'Trắng'), r('10A', 'A', 'Đen')], cols, '', ''), '')
eq('không mã', varTrungDong_([r('6A', ''), r('10A', '')], cols, '', ''), '')
eq('ngành khác không chặn', varTrungDong_([r('6A', 'A'), r('10A', 'A')], varCols_('ct', null, 'Ổ cắm điện'), '', ''), '')

const SPEC = { METRIC: { DONG: ['d', 'Dòng điện'], COI: ['c', 'Cực'] }, HM: { CB: { mau: { DONG: '16A' } } }, isReq: (h, l) => l === 'DONG' }
const groups = [{ g: 'Cơ bản', f: [['TÊN SẢN PHẨM', 'Tên', 'text', 1], ['GIÁ BÁN LẺ', 'Giá', 'num', 1], ['GIÁ ĐẠI LÝ', 'x', 'calc', 0]] },
  { g: 'Thông số', vs: 1, f: [['DONG', 'Dòng điện', 'text', 0, [], '', 'vs'], ['COI', 'Cực', 'text', 0, [], '', 'vs']] }]
const S = (hm, vals, an = () => false) => tourSteps_({ groups, vs: hm ? { SPEC, hm, cho: ['DONG', 'COI'] } : { SPEC, hm: '', cho: [] }, form: { vals }, an, co: {} })
eq('chưa chọn hạng mục', S('', {}).map(s => s.key), ['nganh', 'anh', 'f:TÊN SẢN PHẨM', 'f:GIÁ BÁN LẺ', 'dua', 'luu'])
eq('có hạng mục', S('CB', {}).map(s => s.key), ['nganh', 'anh', 'f:TÊN SẢN PHẨM', 'f:GIÁ BÁN LẺ', 'f:DONG', 'g:Thông số', 'dua', 'luu'])
eq('ví dụ theo hạng mục', S('CB', {}).find(s => s.key === 'f:DONG').vd, '16A')
eq('ô đã điền', S('CB', { DONG: '20A' }).filter(s => s.req && !s.ok).length, 2)
eq('ẩn theo quyền', S('', {}, l => l === 'GIÁ BÁN LẺ').some(s => s.key === 'f:GIÁ BÁN LẺ'), false)
const bt = rows => tourSteps_({ groups, vs: { SPEC, hm: 'CB', cho: ['DONG', 'COI'] }, form: { vals: {}, varRows: rows }, an: () => false, co: { bienThe: true } }).find(s => s.key === 'f:DONG').ok
eq('dòng điện ở mọi biến thể', bt([{ v: { DONG: '6A' } }, { v: { DONG: '10A' } }]), true)
eq('còn biến thể trống', bt([{ v: { DONG: '6A' } }, { v: {} }]), false)
console.log(process.exitCode ? 'có lỗi' : 'ok')
