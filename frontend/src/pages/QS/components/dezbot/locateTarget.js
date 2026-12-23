/* Điều hướng thống nhất từ thẻ sau khi chỉnh sửa trong Dezbot tới đúng đối tượng trên QS. */
import { getState, showTab, canTab, selectProject, lineOf_, reloadProjects, setNode, setHmNode } from '../../state/store'
import { qsCan } from '../../state/qsAccess'
import { lineVisible } from '../../lib/itemCols.js'
import { qsToast } from '../common/dialogs'
import { locateProduct } from './locateProduct'

async function ensureProject(maDA) {
  if (!maDA) return true
  const st = getState()
  if (st.cur && st.cur.maDA === maDA) return true
  let found = (st.projects || []).some(x => x && x.maDA === maDA)
  if (!found) {
    await reloadProjects()
    found = (getState().projects || []).some(x => x && x.maDA === maDA)
  }
  if (!found) {
    qsToast('Không tìm thấy dự án ' + maDA)
    return false
  }
  const ok = await selectProject(maDA)
  return ok !== false
}

export async function locateTarget(target) {
  if (!target || !target.kind) return false

  if (target.kind === 'sp') {
    return locateProduct({
      key: target.key,
      recordId: target.recordId,
      ma: target.ma,
      ten: target.ten,
    })
  }

  if (target.kind === 'boc') {
    if (!(await ensureProject(target.maDA))) return false
    const line = lineOf_(target.lineId)
    if (!line) {
      qsToast('Không tìm thấy dòng này trong dự án hiện tại (có thể đã bị xoá)')
      return false
    }
    const seq = Date.now()
    if (canTab('boc') && qsCan('boc', 'view') && lineVisible('boc', line.nhom)) {
      showTab('boc', { locateLine: { lineId: line.lineId, nhom: line.nhom || target.nhom || '', seq } })
      return true
    }
    if (canTab('duan') && qsCan('duan', 'view')) {
      showTab('duan', { locateLine: { lineId: line.lineId, seq } })
      return true
    }
    qsToast('Bạn không có quyền xem bảng Bóc tách / Dự án')
    return false
  }

  if (target.kind === 'da') {
    const seq = Date.now()
    if (canTab('dsduan') && qsCan('dsduan', 'view')) {
      let found = (getState().projects || []).some(x => x && x.maDA === target.maDA)
      if (!found) {
        await reloadProjects()
        found = (getState().projects || []).some(x => x && x.maDA === target.maDA)
      }
      if (!found) {
        qsToast('Không tìm thấy dự án ' + target.maDA)
        return false
      }
      showTab('dsduan', {
        detail: target.maDA,
        locateFields: Array.isArray(target.fields) ? target.fields : [],
        pending: !!target.pending,
        seq,
      })
      return true
    }
    if (canTab('duan') && qsCan('duan', 'view')) {
      if (!(await ensureProject(target.maDA))) return false
      showTab('duan')
      return true
    }
    qsToast('Bạn không có quyền xem thông tin dự án')
    return false
  }

  if (target.kind === 'mh-order') {
    if (!canTab('muahang') || !qsCan('muahang', 'view')) {
      qsToast('Bạn không có quyền xem tab Mua hàng')
      return false
    }
    if (!(await ensureProject(target.maDA))) return false
    showTab('muahang', { donMo: target.maDon, maDA: target.maDA, seq: Date.now() })
    return true
  }

  if (target.kind === 'mh-line') {
    if (!canTab('muahang') || !qsCan('muahang', 'view')) {
      qsToast('Bạn không có quyền xem tab Mua hàng')
      return false
    }
    if (!(await ensureProject(target.maDA))) return false
    if (!lineOf_(target.lineId)) {
      qsToast('Không tìm thấy dòng này trong dự án hiện tại (có thể đã bị xoá)')
      return false
    }
    showTab('muahang', { lineMo: target.lineId, maDA: target.maDA, seq: Date.now() })
    return true
  }

  if (target.kind === 'pt') {
    if (!(await ensureProject(target.maDA))) return false
    if (canTab('boc') && qsCan('boc', 'view') && lineVisible('boc', '3.1')) {
      setNode('3.1')
      setHmNode('3.1', 'boc')
      showTab('boc')
      return true
    }
    qsToast('Bạn không có quyền xem hạng mục 3.1 Phần thô')
    return false
  }

  return false
}
