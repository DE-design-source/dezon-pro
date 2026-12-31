/* Kiểm hàm thuần của tab Profile (hồ sơ KTS): node scripts/check-ntk-profile.mjs */
import { gopHoSo_, khoaUrl_, linkWeb_, profileDs_, sachProfile_, tenLink_ } from '../src/dezon/pages/QS/components/designer/profileModel.js'

let loi = 0
const eq = (ten, got, want) => { const ok = JSON.stringify(got) === JSON.stringify(want); if (!ok) { loi++; console.log('SAI ', ten, '\n   ra  ', JSON.stringify(got), '\n   muốn', JSON.stringify(want)) } else console.log('OK  ', ten) }

eq('link thiếu https', linkWeb_('behance.net/a'), 'https://behance.net/a')
eq('link có cổng', linkWeb_('a.vn:8080/x'), 'https://a.vn:8080/x')
;['', 'abc', 'javascript:alert(document.cookie)', 'mailto:a@b.com', 'a@b.com', 'data:text/html,x', 'C:\\a.pdf', 'ftp://a.vn/x', 'https://', 'a.vn/x y', '/files/a.pdf', null]
  .forEach(v => eq('không phải link web: ' + v, linkWeb_(v), ''))
eq('cùng một trang', new Set(['http://behance.net/thu', 'https://behance.net/thu/', 'https://www.behance.net/thu', linkWeb_('HTTPS://Behance.net/thu')].map(khoaUrl_)).size, 1)
eq('khác tham số là khác trang', khoaUrl_('https://a.vn/?id=1') === khoaUrl_('https://a.vn/?id=2'), false)
eq('tên theo file', tenLink_('https://a.vn/b/Ho%20so.pdf?x=1'), 'Ho so.pdf')
eq('tên theo địa chỉ', [tenLink_('https://www.behance.net/a'), tenLink_('https://behance.net/b/')], ['behance.net/a', 'behance.net/b'])
eq('mã % hỏng', tenLink_('https://a.vn/%E0%A4%A'), 'a.vn/%E0%A4%A')
eq('dữ liệu hỏng', sachProfile_([null, 1, {}, { url: { a: 1 } }, { url: '/files/a.pdf', name: { a: 1 } }, { url: '/files/a.pdf', name: 'b' }]), [{ url: '/files/a.pdf', name: 'a.pdf' }])
eq('không phải mảng', sachProfile_('x'), [])
eq('link trong hồ sơ đứng đầu', profileDs_({ portfolio: 'behance.net/a', profile: [{ url: '/files/a.pdf', name: 'A' }] }).map(x => [x.name, !!x.co]), [['behance.net/a', true], ['A', false]])
eq('link trong hồ sơ trùng mục đã thêm', profileDs_({ portfolio: 'http://behance.net/a/', profile: [{ url: 'https://behance.net/a', name: 'A' }] }).map(x => !!x.co), [true])
eq('lưu form giữ phần người khác vừa sửa', gopHoSo_({ id: 1, ten: 'A', email: 'moi@x.vn', profile: [1] }, { id: 1, ten: 'A ', email: '' }, { id: 1, ten: 'A', email: '', mst: '9', profile: [] }), { id: 1, ten: 'A', email: 'moi@x.vn', profile: [1], mst: '9' })
eq('lưu form xoá trắng một trường', gopHoSo_({ zalo: '1' }, { zalo: '1' }, { zalo: '' }), { zalo: '' })
console.log(loi ? '\nSAI ' + loi : '\nĐạt hết'); process.exit(loi ? 1 : 0)
