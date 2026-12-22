/* Thực thi đề xuất Dezbot nhóm Dự án - đăng ký bằng registerExecutor('da.<thaoTac>', ...) (xem registry.js).
   da.sua (proposeProjectUpdate của máy chủ): ghi như nút "Sửa thông tin / Yêu cầu sửa" của trang chi tiết dự án (editProjectForm,
   project/projectActions.js): api.requestProjectEdit -> người duyệt lưu thẳng ({applied}), người khác tạo phiếu chờ duyệt ({pending});
   máy chủ kiểm quyền + VAT bị khoá lúc ghi. Chỉ gửi đúng các trường của thẻ (không qua formFields_, tránh xoá trắng trường khác).
   Không có đề xuất xoá dự án (làm trên giao diện). */
import { registerExecutor, sameVal, staleRes } from './registry'
import * as api from '../../api/qsApi'
import { getState, ownProjs, reloadProjects } from '../../state/store'
import { qsCan } from '../../state/qsAccess'
import { sameNameGroups_ } from '../../lib/dashModel.js'

const norm = v => (typeof v === 'string' ? v.trim() : v)

registerExecutor('da.sua', async t => {
  const ma = t.maDA || ''
  const fields = t.fields || {}
  const n = Object.keys(fields).length
  if (!ma || !n) return { ok: false, n: 0, error: 'Đề xuất không có thay đổi nào nên chưa ghi gì' }
  if (!qsCan('duan', 'edit') && !qsCan('dsduan', 'edit')) return { ok: false, n: 0, error: 'Bạn chưa được cấp quyền Sửa ở QS > Dự án' }
  const S = getState()
  const p = (S.projects || []).find(x => x.maDA === ma) || (S.cur && S.cur.maDA === ma ? S.cur : null)
  if (!p) return staleRes('Không còn thấy dự án ' + ma + ' nên chưa ghi gì')
  const truoc = t.truoc || {}
  if (Object.keys(truoc).some(k => !sameVal(norm(p[k]), norm(truoc[k])))) return staleRes()
  /* Như saveEdit của ProjectDetail: đổi sang tên đã có của dự án khác thì chặn */
  if (fields.ten != null) {
    const same = sameNameGroups_(ownProjs(S.projects), fields.ten, p.ten)
    if (same.exact) return { ok: false, n: 0, error: 'Đã có dự án tên "' + same.exact.name + '" - đặt tên khác (vd thêm khu vực) để không trùng' }
  }
  const r = await api.requestProjectEdit(ma, fields, t.lyDo || '')
  if (r && r.applied) {
    await reloadProjects()
    return { ok: true, n, msg: 'Đã lưu ' + n + ' thông tin dự án', meta: { applied: true, pending: false } }
  }
  if (r && r.pending) return { ok: true, n, msg: 'Đã gửi yêu cầu sửa ' + n + ' thông tin - chờ Admin / người có quyền duyệt', meta: { applied: false, pending: true } }
  return { ok: false, n: 0, error: 'Máy chủ không ghi thay đổi nào' }
})
