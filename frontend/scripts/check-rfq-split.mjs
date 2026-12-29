// Kiểm hàm thuần Chia dòng cho từng nhà cung cấp (src/pages/QS/components/rfq/rfqSplit.js) - chạy: node scripts/check-rfq-split.mjs (từ frontend/)
import assert from 'node:assert/strict'
import { setSplit, splitGroups, namesByLine } from '../src/pages/QS/components/rfq/rfqSplit.js'

const sups = [{ id: 3, name: 'An' }, { id: 1, name: 'Bình' }, { id: 2, name: 'Chi' }]
const lines = [{ lineId: 'd3', soLuong: 2 }, { lineId: 'd1', soLuong: 1 }, { lineId: 'd2', soLuong: 0 }, { lineId: 9, soLuong: 4 }]
const canSend = l => Number(l.soLuong) > 0
const gon = gs => gs.map(g => [g.sup.id, g.lines.map(l => l.lineId)])

// Bật dòng: chỉ đổi nhà cung cấp đang chia, không sửa split cũ, giữ nguyên object của nhà cung cấp khác
const s0 = {}
const s1 = setSplit(s0, 1, ['d1', 'd2'], true)
assert.deepEqual(s0, {})
assert.deepEqual(s1, { 1: { d1: 1, d2: 1 } })
const s2 = setSplit(s1, 3, ['d1', 9], true)   // d1 gửi cho cả hai để so giá; mã dòng kiểu số vẫn khớp
assert.deepEqual(s2, { 1: { d1: 1, d2: 1 }, 3: { d1: 1, 9: 1 } })
assert.equal(s2[1], s1[1])
assert.deepEqual(setSplit(s2, 3, ['d1'], true), s2)   // bật lại dòng đã bật: không đổi gì

// Tắt dòng: hết dòng thì bỏ hẳn nhà cung cấp; tắt dòng chưa có, nhà cung cấp chưa có thì không sinh khoá rỗng
const s3 = setSplit(s2, 1, ['d1'], false)
assert.deepEqual(s3, { 1: { d2: 1 }, 3: { d1: 1, 9: 1 } })
assert.deepEqual(s2[1], { d1: 1, d2: 1 })
assert.deepEqual(setSplit(s3, 1, ['d2', 'khong-co'], false), { 3: { d1: 1, 9: 1 } })
assert.deepEqual(setSplit(s3, 2, ['d1'], false), s3)
assert.deepEqual(setSplit({}, 2, [], true), {})

// Danh sách gửi: theo thứ tự nhà cung cấp và thứ tự dòng trong dự án (không theo thứ tự tick)
const day = setSplit(setSplit({}, 1, [9, 'd1', 'd3'], true), 3, ['d1'], true)
assert.deepEqual(gon(splitGroups(day, sups, lines, canSend)), [[3, ['d1']], [1, ['d3', 'd1', 9]]])
assert.equal(splitGroups(day, sups, lines, canSend)[0].sup, sups[0])
assert.equal(splitGroups(day, sups, lines, canSend)[0].lines[0], lines[1])

// Dòng chưa có số lượng không gửi; nhà cung cấp chỉ có dòng như vậy, 0 dòng, hoặc không còn trong danh sách thì không nhận yêu cầu
const thieu = setSplit(setSplit(setSplit({}, 2, ['d2'], true), 1, ['d1', 'd2'], true), 77, ['d1'], true)
assert.deepEqual(gon(splitGroups(thieu, sups, lines, canSend)), [[1, ['d1']]])
assert.deepEqual(gon(splitGroups(setSplit({}, 1, ['da-xoa'], true), sups, lines, canSend)), [])
assert.deepEqual(splitGroups({}, sups, lines, canSend), [])
assert.deepEqual(splitGroups(day, null, lines, canSend), [])   // chưa tải xong
assert.deepEqual(splitGroups(day, sups, null, canSend), [])

// Cột Gửi cho: nối tên theo thứ tự nhà cung cấp; dòng chưa chia, dòng không gửi được thì không có khoá
assert.deepEqual(namesByLine(splitGroups(day, sups, lines, canSend)), { d1: 'An, Bình', d3: 'Bình', 9: 'Bình' })
assert.deepEqual(namesByLine(splitGroups(thieu, sups, lines, canSend)), { d1: 'Bình' })
assert.deepEqual(namesByLine([]), {})
console.log('ok')
