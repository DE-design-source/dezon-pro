// Kiểm chống trùng tên dự án (phiếu IT #82, #112): npm run test:names
import { sameNameGroups_ } from '../src/pages/QS/lib/dashModel.js'
const P = n => ({ ten: n, maDA: n, ngayTao: '' })
const ps = [P('Himlam Quận 6'), P('T-Villa Di Linh (Lâm Đồng)'), P('Villa Mystery'), P('Nhà phố Q1')]
const t = (n, want) => { const r = sameNameGroups_(ps, n); const got = r.exact ? 'exact:' + r.exact.name : r.similar.map(g => g.name).join('|'); if (got !== want) { console.error('FAIL', n, got, '!=', want); process.exitCode = 1 } }
t('anh Hùng - Him Lam Quận 6', 'Himlam Quận 6')
t('Him Lam Quận 6', 'Himlam Quận 6')
t('himlam quan 6', 'exact:Himlam Quận 6')
t('T-Villa Di Linh', 'T-Villa Di Linh (Lâm Đồng)')
t('Villa', '')
t('Nhà phố Q2', '')
console.log(process.exitCode ? 'có lỗi' : 'ok')
