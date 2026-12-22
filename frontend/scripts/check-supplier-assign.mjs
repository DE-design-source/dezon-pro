// Kiểm hàm thuần Chỉ định sản phẩm cho nhà cung cấp (src/pages/QS/lib/supplierAssign.js) - chạy: node scripts/check-supplier-assign.mjs (từ frontend/)
import assert from 'node:assert/strict'
import { qbNorm_ } from '../src/pages/QS/lib/format.js'
import { dezonNoiOf, isCopyOff } from '../src/pages/QS/lib/dezonPlace.js'
import { nccOption, accName, assignBrief, assignChanged, assignedOf, patchAssign, syncStoreFlag, storeCount } from '../src/pages/QS/lib/supplierAssign.js'

// Ô tìm chỉ so tên + thương hiệu: chữ "sản phẩm" và số lượng không được làm mọi nhà cung cấp khớp
const opts = [{ ten: 'Lyk', soSp: 120, thuongHieu: ['Lyk', ' Aura '] }, { ten: 'Phạm Gia', soSp: 5, thuongHieu: [] }, { ten: 'Daikin', soSp: 12 }]
const tim = q => opts.map(nccOption).filter(o => qbNorm_(o[1]).indexOf(qbNorm_(q)) >= 0).map(o => o[0])
assert.deepEqual(tim('Phạm'), ['Phạm Gia'])
assert.deepEqual(tim('san'), [])
assert.deepEqual(tim('12'), [])
assert.deepEqual(tim('aura'), ['Lyk'])

// Kho Dezon đang tắt mà còn chỉ định: lưu lại được dù không đổi tên nào (máy chủ bật lại kho)
const doi = (value, ok, mat, tat) => assignChanged({ value, ok, mat, tat })
assert.equal(doi(['Lyk'], ['Lyk'], [], false), false)
assert.equal(doi(['Lyk'], ['Lyk'], [], true), true)
assert.equal(doi(['B', 'A'], ['A', 'B'], [], false), false)
assert.equal(doi(['A', 'B'], ['A'], [], false), true)
assert.equal(doi(['A'], ['A'], ['Mất'], false), true)
assert.equal(doi([], [], [], true), false)

// Dòng phụ dưới từng tài khoản; máy chủ cũ thiếu khoá thì coi là chưa chỉ định
assert.deepEqual(assignBrief({ nhaCungCap: ['A', 'B', 'C', 'D'], soChiDinh: 1200 }), { ten: 'A, B', them: '+2 · 1.200 sản phẩm', all: 'A, B, C, D' })
assert.deepEqual(assignBrief({ nhaCungCap: ['A'] }), { ten: 'A', them: '· 0 sản phẩm', all: 'A' })
assert.equal(assignBrief({ nhaCungCap: [], soChiDinh: 0 }), null)
assert.equal(assignBrief({ id: 1, username: 'a' }), null)
assert.deepEqual([undefined, null, {}, { nhaCungCap: null }].map(assignedOf), [[], [], [], []])
assert.deepEqual([{ hoTen: 'Lan', username: 'lan' }, { hoTen: '', username: 'lan' }, null].map(accName), ['Lan', 'lan', ''])

// Kết quả PUT vá đúng tài khoản và số hợp của công ty; tài khoản khác, dòng khác giữ nguyên object
const list = [
  { id: 1, ten: 'A', nhaCungCap: ['Cũ'], soChiDinh: 3, dungSpDezon: false, soSp: 2, taiKhoan: [{ id: 7, username: 'x' }, { id: 8, username: 'y', nhaCungCap: ['Cũ'], soChiDinh: 3 }] },
  { id: 2, ten: 'B', nhaCungCap: [], soChiDinh: 0, dungSpDezon: false },
]
const p = patchAssign(list, '1', '7', { nhaCungCap: ['Lyk'], soChiDinh: 44, congTy: { nhaCungCap: ['Cũ', 'Lyk'], soChiDinh: 47, dungSpDezon: true } })
assert.deepEqual(p[0], { id: 1, ten: 'A', nhaCungCap: ['Cũ', 'Lyk'], soChiDinh: 47, dungSpDezon: true, soSp: 2,
  taiKhoan: [{ id: 7, username: 'x', nhaCungCap: ['Lyk'], soChiDinh: 44 }, { id: 8, username: 'y', nhaCungCap: ['Cũ'], soChiDinh: 3 }] })
assert.equal(p[0].taiKhoan[1], list[0].taiKhoan[1])
assert.equal(p[1], list[1])
const bo = patchAssign(p, 1, 7, { nhaCungCap: [], soChiDinh: 0, congTy: { nhaCungCap: ['Cũ'], soChiDinh: 3, dungSpDezon: true } })[0]
assert.deepEqual([bo.taiKhoan[0].nhaCungCap, bo.nhaCungCap, bo.soChiDinh, bo.dungSpDezon], [[], ['Cũ'], 3, true])
// Thiếu congTy: chỉ vá tài khoản, giữ số công ty; cờ bật khi danh sách có tên, bỏ hết thì giữ nguyên
const thieu = patchAssign(list, 1, 7, { nhaCungCap: ['X'], soChiDinh: 1 })[0]
assert.deepEqual([thieu.soChiDinh, thieu.dungSpDezon, thieu.taiKhoan[0].soChiDinh], [3, true, 1])
assert.equal(patchAssign(list, 1, 7, {})[0].dungSpDezon, false)
assert.equal(patchAssign(list, 1, 7, { nhaCungCap: ['X'], congTy: { dungSpDezon: false } })[0].dungSpDezon, false)   // máy chủ trả cờ thì theo máy chủ
assert.deepEqual(patchAssign(list, 2, 7, { nhaCungCap: ['X'] })[1].taiKhoan, [])

// Bật / tắt kho ở form công ty: dòng theo danh sách công ty mới; không đổi gì thì giữ nguyên mảng
assert.equal(syncStoreFlag(p, [{ id: '1', dungSpDezon: false }])[0].dungSpDezon, false)
assert.equal(syncStoreFlag(p, [{ id: 1, dungSpDezon: true }, { id: 9 }]), p)

// Đang tắt kho thì họ không thấy sản phẩm có sẵn nào
assert.equal(storeCount(p[0]), 47)
assert.equal(storeCount({ ...p[0], dungSpDezon: false }), 0)

// Dòng chỉ định riêng cho tài khoản, công ty không thấy thương hiệu ở nơi nào: không có nút Tạo bản sao riêng
const noi = (muc, them) => dezonNoiOf({ ownNcc: ['Lyk'], spNoi: {}, brandNoi: { sanpham: { default: muc }, boc: { default: 'hidden' }, ncc: { default: 'hidden' } }, ...them })
const sp = { spChung: true, ncc: ' lyk ', thuongHieu: 'Aura' }
assert.equal(isCopyOff(sp, noi('hidden')), true)
assert.equal(isCopyOff(sp, noi('view')), false)
assert.equal(isCopyOff({ ...sp, ncc: 'Khác' }, noi('hidden')), false)
assert.equal(isCopyOff({ ...sp, spChung: false }, noi('hidden')), false)
assert.equal(isCopyOff(sp, noi('hidden', { ownNcc: [] })), false)
assert.equal(isCopyOff(sp, null), false)
console.log('ok')
