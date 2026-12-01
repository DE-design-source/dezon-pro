// Kiểm hàm thuần của Huấn luyện tư vấn (pages/KinhDoanh/components/customer/voicePcm.js) - chạy: node frontend/scripts/check-voice.mjs
import assert from 'node:assert/strict'
import {
  IN_RATE, OUT_RATE, addLate, addPiece, base64ToFloat, closeLines, createResampler, durMs, finalLines, floatToPcm16, levelOf, parseFrame,
  pcm16ToBase64, rateOfMime, rms,
} from '../src/pages/KinhDoanh/components/customer/voicePcm.js'

const sine = (n, rate, hz, amp = 0.5) => Float32Array.from({ length: n }, (_, i) => amp * Math.sin((2 * Math.PI * hz * i) / rate))
const chop = (x, sizes) => { const out = []; let p = 0, k = 0; while (p < x.length) { const n = sizes[k++ % sizes.length]; out.push(x.subarray(p, p + n)); p += n } return out }
const run = (inRate, x, sizes, outRate) => { const f = createResampler(inRate, outRate); return chop(x, sizes).flatMap(b => [...f(b)]) }

// đổi tần số: đủ số mẫu, cắt khung kiểu nào cũng ra như nhau, giữ biên độ tiếng nói, dập bớt âm trên 8 kHz
for (const rate of [48000, 44100, 32000, 22050, 96000]) {
  const x = sine(rate, rate, 440)
  const one = run(rate, x, [rate]), many = run(rate, x, [128, 4410, 1, 777])
  assert.ok(Math.abs(one.length - IN_RATE) <= 1, rate + ': ' + one.length)
  assert.equal(many.length, one.length)
  one.forEach((v, i) => assert.ok(Math.abs(v - many[i]) < 1e-6, rate + ' lệch ở mẫu ' + i))
  assert.ok(Math.abs(rms(one) - 0.5 / Math.SQRT2) < 0.01, rate + ' rms ' + rms(one))
}
assert.ok(rms(run(48000, sine(48000, 48000, 16000), [480])) < 0.02)
const up = run(8000, sine(8000, 8000, 300), [80, 33])
assert.ok(Math.abs(up.length - 16000) <= 2)
assert.ok(Math.abs(rms(up) - 0.5 / Math.SQRT2) < 0.01)
const same = sine(100, IN_RATE, 440)
assert.equal(createResampler(IN_RATE)(same), same)
assert.equal(createResampler(48000)(new Float32Array(0)).length, 0)
// khung 100ms của micro ra đúng 1600 mẫu
assert.equal(createResampler(48000)(new Float32Array(4800)).length, 1600)
assert.equal(createResampler(44100)(new Float32Array(4410)).length, 1600)

// float -> PCM16: kẹp biên, NaN thành 0
assert.deepEqual([...floatToPcm16([0, 1, -1, 2, -2, NaN, 0.5])], [0, 32767, -32768, 32767, -32768, 0, 16384])

// base64: byte thấp trước, đi về khớp, khung dài không tràn ngăn xếp
assert.equal(pcm16ToBase64(Int16Array.from([1, -2])), Buffer.from([1, 0, 0xfe, 0xff]).toString('base64'))
assert.equal(pcm16ToBase64(new Int16Array(0)), '')
assert.deepEqual([...base64ToFloat(Buffer.from([0, 0x80, 0xff, 0x7f, 0, 0x40]).toString('base64'))], [-1, 32767 / 32768, 0.5])
assert.equal(base64ToFloat(Buffer.from([0, 0, 1]).toString('base64')).length, 1)   // byte lẻ bị bỏ
assert.equal(base64ToFloat('###').length, 0)
assert.equal(base64ToFloat(undefined).length, 0)
assert.equal(base64ToFloat('-_8=').length, base64ToFloat('+/8=').length)
const long = sine(200000, OUT_RATE, 200, 0.9)
const back = base64ToFloat(pcm16ToBase64(floatToPcm16(long)))
assert.equal(back.length, long.length)
back.forEach((v, i) => assert.ok(Math.abs(v - long[i]) < 1e-4))

assert.equal(rateOfMime('audio/pcm;rate=16000'), 16000)
assert.equal(rateOfMime('audio/pcm'), OUT_RATE)
assert.equal(rateOfMime('audio/pcm;rate=0'), OUT_RATE)
assert.equal(rateOfMime(null), OUT_RATE)
assert.equal(rms([]), 0)
assert.equal(levelOf(0), 0); assert.equal(levelOf(9), 1); assert.equal(levelOf(0.1), 0.5); assert.equal(levelOf(0.101), levelOf(0.1))
assert.equal(durMs('9.5s'), 9500); assert.equal(durMs('60s'), 60000); assert.equal(durMs(undefined), 0); assert.equal(durMs('-3s'), 0)

// khung máy chủ: chữ, ArrayBuffer, rác
assert.deepEqual(parseFrame('{"setupComplete":{}}'), { setupComplete: {} })
assert.deepEqual(parseFrame(new TextEncoder().encode('{"t":"Chào anh"}').buffer), { t: 'Chào anh' })
for (const bad of ['', 'x', 'null', '5', undefined]) assert.equal(parseFrame(bad), null)

// ghép phiên âm
let k = 0
const add = (ls, who, t, at = 0) => addPiece(ls, who, t, at, 'k' + (++k))
let ls = add(add(add([], 'kh', 'Alo'), 'kh', ', tôi'), 'kh', ' nghe ')
assert.deepEqual(ls, [{ k: 'k1', who: 'kh', t: 'Alo, tôi nghe ', at: 0, done: false }])
const before = ls
ls = add(ls, 'nv', ' Dạ', 5)                                   // đổi người: đóng dòng cũ
assert.deepEqual(ls.map(l => [l.who, l.t, l.done, l.at]), [['kh', 'Alo, tôi nghe ', true, 0], ['nv', 'Dạ', false, 5]])
assert.equal(before[0].done, false)                            // không sửa mảng cũ
ls = add(ls, 'nv', ' em chào anh', 6)
assert.equal(ls[1].t, 'Dạ em chào anh'); assert.equal(ls[1].at, 5)
ls = add(ls, 'kh', 'Ừ', 8)
ls = addLate(ls, ' ạ', 8, 'x', ls[2].k)                        // mẩu về trễ của nhân viên: nối câu trước, không cắt lời khách
assert.deepEqual(ls.map(l => [l.who, l.t, l.done]), [['kh', 'Alo, tôi nghe ', true], ['nv', 'Dạ em chào anh ạ', true], ['kh', 'Ừ', false]])
ls = add(ls, 'nv', 'Khoan đã', 12)                             // câu mới thật sự
assert.deepEqual(ls.map(l => l.who), ['kh', 'nv', 'kh', 'nv'])
assert.equal(closeLines(ls, 'kh'), ls)                         // ngắt lời: dòng của nhân viên vẫn mở
const closed = closeLines(ls)
assert.ok(closed.every(l => l.done))
assert.equal(closeLines(closed), closed)
assert.equal(add(closed, 'nv', 'Dạ', 20).length, 5)            // đã đóng (turnComplete): cùng người cũng sang dòng mới

// mẩu rỗng / tiếng ồn: không tạo dòng, không đóng dòng người kia
for (const p of ['', null, undefined, '  ', '<noise>', ' <noise> ']) { assert.equal(add(ls, 'kh', p), ls); assert.equal(add([], 'nv', p).length, 0) }
assert.equal(add(add([], 'nv', 'Dạ <noise'), 'nv', '> vâng')[0].t, 'Dạ vâng')
assert.deepEqual(closeLines(add(add([], 'nv', '<noi'), 'nv', 'se>')), [])

// cả câu nhân viên về SAU mẩu đầu của khách: chèn trước dòng khách, dòng khách không đóng, không bị cắt đôi
let q = closeLines(add([], 'kh', 'Alo', 0))
q = add(q, 'kh', 'Nhà tôi', 7)
const kh = q[1].k
q = addLate(q, 'Anh chị ', 8, 'n1', kh)
q = add(q, 'kh', ' ba tầng', 8)
q = addLate(q, 'xây mấy tầng ', 8, 'n2', kh)
q = addLate(q, 'ạ?', 9, 'n3', kh)
q = add(q, 'kh', ' nhé', 9)
assert.deepEqual(q.slice(1), [{ k: 'n1', who: 'nv', t: 'Anh chị xây mấy tầng ạ?', at: 7, done: false }, { k: kh, who: 'kh', t: 'Nhà tôi ba tầng nhé', at: 7, done: false }])
// đã qua turnComplete vẫn chèn đúng chỗ; nối sau khoảng trắng cuối không dính chữ
q = closeLines(add(add([], 'nv', 'Dạ '), 'kh', 'Ừ'))
q = addLate(q, 'em', 1, 'n4', q[1].k)
assert.deepEqual(q.map(l => [l.t, l.done]), [['Dạ em', true], ['Ừ', true]])
const solo = [{ k: 'a', who: 'kh', t: 'Ừ', at: 0, done: false }]
for (const p of ['', null, '  ', '<noise>']) assert.equal(addLate(solo, p, 0, 'b', 'a'), solo)
assert.deepEqual(addLate([], 'Dạ', 3, 'n5', 'khong-co'), [{ k: 'n5', who: 'nv', t: 'Dạ', at: 3, done: false }])

for (const [a, b, want] of [['nhỏ', 'Câu', 'nhỏ Câu'], ['Dạ.', 'em', 'Dạ. em'], ['B', 'IM', 'BIM'], ['3.', '5', '3.5'], ['ngh', 'e', 'nghe'], ['Dạ', ' Anh', 'Dạ Anh']]) {
  assert.equal(add(add([], 'nv', a), 'nv', b)[0].t, want)
}

// hết buổi: đóng hết, cắt khoảng trắng, đã gọn thì trả chính mảng cũ
const fin = finalLines([{ k: 'a', who: 'nv', t: 'Dạ ', at: 0, done: true }, { k: 'b', who: 'kh', t: 'Ừ', at: 1, done: false }, { k: 'c', who: 'nv', t: ' ', at: 2, done: false }])
assert.deepEqual(fin.map(l => [l.t, l.done]), [['Dạ', true], ['Ừ', true]])
assert.equal(finalLines(fin), fin)

console.log('check-voice: đạt')
