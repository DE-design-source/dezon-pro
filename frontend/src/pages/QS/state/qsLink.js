import { showTab, getState, selectProject, canTab, PERM_TABS } from './store'
import { qsCan } from './qsAccess'
import { qsToast } from '../components/common/dialogs'

/* Mở đúng đối tượng theo tham số link của thẻ Lark (backend larkreport: Item.Link, contentLink):
   da=<mã dự án>&tab=<tab> mở dự án ở tab đó (tab lạ -> Dự án), sp=<mã SP> mở sản phẩm, ncc=<tên> tìm sản phẩm của nhà cung ứng.
   Tab không được xem thì báo, không lặng lẽ sang tab khác (showTab tự đổi sang tab đầu tiên được phép).
   p: URLSearchParams. Trả true khi có tham số để mở. */
const PROJECT_TABS = { dash: 1, boc: 1, chiphi: 1, export: 1, muahang: 1, duan: 1 }

const canView = t => qsCan(t, 'view') && canTab(t)
function denied(t) {
  if (canView(t)) return false
  const x = PERM_TABS.find(r => r[0] === t)
  qsToast('Bạn không có quyền xem ' + (x ? x[1] : t))
  return true
}

export function openQsLink(p) {
  const da = p.get('da'), sp = p.get('sp'), ncc = p.get('ncc'), t = p.get('tab')
  if (sp || ncc) {
    if (denied('sanpham')) return true
    showTab('sanpham', sp ? { spSearch: sp, openFirst: true } : { spSearch: ncc })
    return true
  }
  if (!da) return false
  const tab = PROJECT_TABS[t] ? t : 'duan'
  if (denied(tab)) return true
  if (!getState().projects.some(x => x.maDA === da)) {
    qsToast('Không tìm thấy dự án ' + da + ' (có thể đã bị xoá hoặc bạn không có quyền xem)')
    return true
  }
  selectProject(da).then(ok => { if (ok) showTab(tab) })
  return true
}
