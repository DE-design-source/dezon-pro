// Kiểm hàm thuần màu sơn (src/pages/QS/lib/paintColor.js): họ màu theo RGB, HEX, chữ ô, chú thích - chạy: node scripts/check-paint-color.mjs (từ frontend/)
import assert from 'node:assert/strict'
import { mauHo, hexOf, mauTip, mauText, mauFromColor, mauNode, swatchBg } from '../src/pages/QS/lib/paintColor.js'

const ho = hex => mauHo(parseInt(hex.slice(0, 2), 16), parseInt(hex.slice(2, 4), 16), parseInt(hex.slice(4, 6), 16))
const cases = [
  ['FFFFFF', 'trang'], ['F2ECDE', 'trang'], ['E5E5E5', 'trang'], ['A0A0A0', 'xam'], ['3C3C3C', 'xam'], ['1A1C1F', 'xam'],
  ['D8C8A8', 'be'], ['6B4A2F', 'be'], ['C8102E', 'do'], ['F4C2C2', 'do'], ['E87722', 'cam'], ['F2C200', 'vang'],
  ['D4E157', 'chanh'], ['4CAF50', 'la'], ['26A69A', 'ngoc'], ['1E5AA8', 'duong'], ['7E57C2', 'tim'],
]
cases.forEach(([h, want]) => assert.equal(ho(h), want, h + ' -> ' + ho(h) + ', cần ' + want))

assert.equal(hexOf({ hex: '#f2ecde' }), 'F2ECDE')
assert.equal(hexOf({ hex: 'xyz', r: 242, g: 236, b: 222 }), 'F2ECDE')
const m = mauFromColor({ code: '00YY 41/475', name: 'WHISKERS', effect: 'Thường', hex: 'c8b89a', r: 200, g: 184, b: 154, c: 0.02, m: 0.08, y: 0.23, k: 0.22 }, 'Dulux')
assert.deepEqual(m, { ma: '00YY 41/475', ten: 'WHISKERS', hieuUng: 'Thường', hex: 'C8B89A', r: 200, g: 184, b: 154, c: 0.02, m: 0.08, y: 0.23, k: 0.22, hang: 'Dulux' })
const l = { extra: { nganh: 'X', mau: m } }
assert.equal(mauText(l, 'maMau'), '00YY 41/475')
assert.equal(mauText(l, 'mau'), '#C8B89A')
assert.equal(mauText(l, 'hieuUng'), 'Thường')
assert.equal(mauText(l, 'tenMau'), 'WHISKERS')
assert.equal(mauText({ extra: {} }, 'maMau'), '')
assert.equal(mauTip(m), '00YY 41/475 · WHISKERS\nCMYK 2 · 8 · 23 · 22 · RGB 200, 184, 154 · HEX #C8B89A')
assert.ok(mauNode('3.2.2') && mauNode('3.2.2.1') && !mauNode('3.2') && !mauNode('3.2.20') && !mauNode('3.2.3'))
// màu thiếu RGB trong bảng màu hãng (hex "", r/g/b null): không thuộc họ nào, ô gạch chéo, vẫn lưu được
const thieu = { code: '10BB 83/014', name: 'X', effect: '', hex: '', r: null, g: null, b: null, c: null, m: null, y: null, k: null }
assert.equal(mauHo(null, null, null), '')
assert.equal(hexOf(thieu), '')
assert.equal(swatchBg(thieu), null)
const mt = mauFromColor(thieu, 'Dulux')
assert.equal(mt.r, null); assert.equal(mt.c, null); assert.equal(mt.hex, '')
assert.equal(mauText({ extra: { mau: mt } }, 'mau'), '')
assert.equal(mauText({ extra: { mau: mt } }, 'maMau'), '10BB 83/014')
assert.equal(mauTip(mt), '10BB 83/014 · X\nChưa có mã màu (CMYK · RGB · HEX) trong bảng màu hãng')
console.log('paintColor: OK (' + cases.length + ' màu mẫu)')
