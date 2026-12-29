/* Super nhập hộ sản phẩm cho 1 nhà cung cấp (Cài đặt > Quản trị Dezon Pro): mở tab Nhập dữ liệu của QS ở chế độ "xem như" công ty đó,
   và đường quay về. Form + danh sách chờ giữ riêng theo từng công ty (importStore: khoá = tài khoản | công ty đang xem). */
import { firstAllowedTab_, getState, setState, setViewAs, showTab } from '../state/store'
import { qsConfirm, qsToast } from '../components/common/dialogs'
import { impFlush_, impGet } from '../components/importer/importStore'
import { ctGet } from '../components/importer/pt/ctImpStore'

/* Mỗi lời gọi máy chủ đọc công ty đang xem lúc gửi: đang lưu / đang tải ảnh mà đổi công ty thì phần còn lại vào nhầm công ty */
async function canSwitch() {
  const st = impGet(), ct = ctGet()
  if (st.committing || ct.committing) { qsToast('Đang lưu sản phẩm vào Database, đợi xong rồi chuyển công ty'); return false }
  if (st.imgUploading > 0) { qsToast('Đang tải ảnh / tài liệu lên, đợi xong rồi chuyển công ty'); return false }
  const nFile = (st.bulk.products || []).length, nCt = (ct.pending || []).length
  const lost = [nFile && nFile + ' dòng đọc từ file chưa đưa vào danh sách chờ', nCt && nCt + ' công tác phần thô chưa lưu'].filter(Boolean)
  if (lost.length && !await qsConfirm({ title: 'Chuyển công ty sẽ mất dữ liệu đang nhập', dong: lost, ok: 'Vẫn chuyển', huy: 'Ở lại', nguyHiem: true })) return false
  impFlush_()
  return true
}

let busy = false
/* Đổi công ty rồi go() ngay trong cùng nhịp, trước khi React vẽ: router dựng lại theo mã công ty mới đọc luôn đường dẫn mới */
async function switchTo(id, ct, go) {
  if (busy) return false
  busy = true
  try {
    if (String(getState().viewAs || '') !== String(id || '') && !await canSwitch()) return false
    await new Promise((resolve, reject) => { setViewAs(id, ct, () => { go(); resolve() }).catch(reject) })
    return true
  } finally { busy = false }
}

/* ct = {id, ten, ma, ...} của công ty nhà cung cấp; trả false khi chưa chuyển (đang lưu dở, người dùng chọn ở lại) */
export function openImportFor(ct, navigate) {
  return switchTo(String(ct.id), { ...ct, phanLoai: ct.phanLoai || 'ncc' }, () => { showTab('import'); navigate('/qs') })
}

/* Nút "Thoát chế độ xem" của dải chung khi đang ở QS: cùng các bước chặn, và không để tab Nhập dữ liệu mở sẵn ở công ty mình */
export function exitViewAs() {
  return switchTo('', null, () => { if (getState().tab === 'import') setState({ tab: firstAllowedTab_() || 'dash' }) })
}

/* Thoát "xem như", về Quản trị Dezon Pro. Bỏ tab Nhập dữ liệu để lần mở QS sau không nhập nhầm vào kho của công ty mình */
export function leaveImport(navigate) {
  return switchTo('', null, () => { setState({ tab: firstAllowedTab_() || 'dash' }); navigate('/cai-dat?tab=qs-dezonpro') })
}
