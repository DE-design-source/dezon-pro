import { showTab, getState, subscribe, selectProject, canTab, PERM_TABS } from './store'
import { qsCan } from './qsAccess'
import { getAccess, subscribeAccess } from '../../../services/accessService'
import { qsToast } from '../components/common/dialogs'
import { openLarkChanges, closeLarkChanges } from '../components/lark/LarkChangesDialog'

/* Mở đúng đối tượng theo tham số link của thẻ Lark (backend larkreport: Item.Link, contentLink):
   - da=<mã dự án>&tab=dsduan (mục Dự án mới / Cập nhật dữ liệu dự án): mở trang chi tiết dự án ở Danh sách dự án, không đổi
     dự án đang làm việc. da=<mã dự án>&tab=<tab>: mở dự án ở tab đó (tab lạ -> Dự án).
   - sp=<mã SP>&spid=<id SP>: mở hộp chi tiết đúng sản phẩm đó (Danh sách SP xử lý ý định { spId, spMa });
     link cũ chỉ có sp=<mã> -> { spMa } (trùng mã thì Danh sách SP lọc theo mã ở mọi hạng mục).
   - ncc=<tên>: tìm sản phẩm của nhà cung ứng ở mọi hạng mục ({ spSearch, allNodes }).
   - da=<mã>&tab=export&ver=<số> (mục "Báo giá khởi tạo trong tuần"): Xuất báo giá nhận ý định { ver, da }, nạp xong lịch sử thì
     mở bản xem phiên bản đó (QuoteTab). Mở tab Xuất báo giá không kèm ver thì ghi ý định null để bỏ ý định cũ còn sót.
   - da=<mã>&tab=muahang&po=<mã đơn> | &dx=<mã phiếu> (nút Mở ở trang Mua hàng): tab Mua hàng cuộn tới và tô đơn đó | mở chi tiết phiếu đề xuất.
   - tab=<dsntk|dsncc|dsduan|sanpham|import> không kèm đối tượng nào: mở tab đó.
   - cf=<giây>&ct=<giây> (mục "cập nhật" của thẻ): mở xong đối tượng thì hiện hộp Nội dung cập nhật (LarkChangesDialog) của
     dự án (da) / sản phẩm (spid) trong khoảng đó; hộp nằm trên hộp Thông tin sản phẩm. Lần mở mới đóng hộp của lần cũ.
   Chờ dữ liệu QS (boot xong, không còn vẽ từ bản đệm) và quyền thực (/access/me) nạp xong rồi mới kết luận
   "không thấy" / "không có quyền". Tab không được xem thì báo, không lặng lẽ sang tab khác.
   p: URLSearchParams. Trả ngay true khi có tham số để mở, false khi không có (LarkItemsDialog báo "không có đối tượng").
   onDone: gọi khi đã mở xong hoặc đã báo (QS.jsx xoá tham số khỏi địa chỉ lúc đó).
   Mỗi lần mở có số thứ tự (như openSeq của selectProject): có lần mở mới hoặc cancelQsLinks() (QS.jsx gọi khi rời trang QS)
   thì lần cũ thôi đổi tab / báo. Lần cũ bị lần mới thay vẫn gọi onDone (nơi gọi tự kiểm địa chỉ còn là link đó);
   lần bị cancelQsLinks() huỷ thì không gọi. */
const PROJECT_TABS = { dash: 1, boc: 1, chiphi: 1, export: 1, muahang: 1, duan: 1 }
const ONLY_TABS = { dsntk: 'Đơn vị thiết kế', dsncc: 'Nhà cung cấp', dsduan: 'Danh sách dự án', sanpham: 'Danh sách sản phẩm', import: 'Nhập dữ liệu' }
const WAIT_MS = 15000
let linkSeq = 0, cancelGen = 0

/* Khoảng thời gian của link: giây unix; thiếu cả hai -> null (không hiện hộp nội dung) */
function changeRange(p) {
  const sec = k => { const v = (p.get(k) || '').trim(); return /^\d+$/.test(v) ? v : '' }
  const from = sec('cf'), to = sec('ct')
  return from || to ? { from, to } : null
}

const canView = t => qsCan(t, 'view') && canTab(t)
function denied(t) {
  if (canView(t)) return false
  const x = PERM_TABS.find(r => r[0] === t)
  qsToast('Bạn không có quyền xem ' + (x ? x[1] : ONLY_TABS[t] || t))
  return true
}

const dataOk = () => { const s = getState(); return s.auth === 'ready' && !!s.me && s.boot === 'ready' && !s.syncing }
const accOk = () => { const a = getAccess(); return !!(a.ready || a.error) }
/* Chờ danh sách dự án / danh mục và quyền thực nạp xong; quá WAIT_MS thì đi tiếp nếu dữ liệu đã có (quyền theo bản cũ) */
function whenReady() {
  if (dataOk() && accOk()) return Promise.resolve(true)
  return new Promise(resolve => {
    let done = false, u1 = null, u2 = null, timer = null
    const fin = v => {
      if (done) return
      done = true
      if (u1) u1()
      if (u2) u2()
      clearTimeout(timer)
      resolve(v)
    }
    const check = () => { if (dataOk() && accOk()) fin(true) }
    u1 = subscribe(check)
    u2 = subscribeAccess(check)
    timer = setTimeout(() => fin(dataOk()), WAIT_MS)
    check()
  })
}

function projectMissing(da) {
  const s = getState()
  if (s.me && s.me.role === 'super' && s.viewAs) {
    qsToast('Không tìm thấy dự án ' + da + ' trong công ty đang xem. Dự án có thể thuộc công ty khác: bấm "Thoát chế độ xem" hoặc "Xem dữ liệu" của công ty đó ở tab Công ty')
    return
  }
  qsToast('Không tìm thấy dự án ' + da + ' (có thể đã bị xoá hoặc bạn không có quyền xem)')
}

export function linkKind(p) {
  if (p.get('sp') || p.get('spid') || p.get('ncc')) return 'sanpham'
  if (p.get('da')) return 'duan'
  return Object.prototype.hasOwnProperty.call(ONLY_TABS, p.get('tab') || '') ? 'tab' : ''
}

/* Huỷ các lần mở đang chờ (rời trang QS): không đổi tab, không báo nữa */
export function cancelQsLinks() { linkSeq++; cancelGen++ }

export function openQsLink(p, onDone) {
  const kind = linkKind(p)
  if (!kind) return false
  const seq = ++linkSeq, gen = cancelGen
  closeLarkChanges()
  const done = () => { if (onDone && gen === cancelGen) onDone() }
  openKind(kind, p, () => seq === linkSeq).then(done, done)
  return true
}

async function openKind(kind, p, live) {
  const ok = await whenReady()
  if (!live()) return
  if (!ok) { qsToast('Chưa tải xong dữ liệu để mở đường link, hãy thử mở lại'); return }
  if (kind === 'tab') {
    if (!denied(p.get('tab'))) showTab(p.get('tab'))
    return
  }
  if (kind === 'sanpham') {
    if (denied('sanpham')) return
    const sp = (p.get('sp') || '').trim(), spid = (p.get('spid') || '').trim(), ncc = (p.get('ncc') || '').trim()
    if (spid) showTab('sanpham', sp ? { spId: spid, spMa: sp } : { spId: spid })
    else if (sp) showTab('sanpham', { spMa: sp })
    else showTab('sanpham', { spSearch: ncc, allNodes: true })
    /* Hộp Thông tin sản phẩm do Danh sách SP mở sau khi xử lý ý định; hộp nội dung có lớp phủ cao hơn nên vẫn nằm trên */
    const rg = changeRange(p)
    if (spid && rg) openLarkChanges({ spid, ...rg, name: sp })
    return
  }
  const da = p.get('da'), t = p.get('tab')
  const tab = PROJECT_TABS[t] || t === 'dsduan' ? t : 'duan'
  if (denied(tab)) return
  if (!getState().projects.some(x => x.maDA === da)) { projectMissing(da); return }
  if (tab === 'dsduan') showTab('dsduan', { detail: da })
  else {
    if (!(await selectProject(da)) || !live()) return
    const ver = (p.get('ver') || '').trim()
    const po = (p.get('po') || '').trim(), dx = (p.get('dx') || '').trim()
    if (tab === 'muahang' && (po || dx)) showTab(tab, po ? { donMo: po } : { dxDetail: dx })
    else showTab(tab, tab === 'export' ? (/^\d+$/.test(ver) && Number(ver) > 0 ? { ver: Number(ver), da } : null) : undefined)
  }
  const rg = changeRange(p)
  if (rg) {
    const pj = getState().projects.find(x => x.maDA === da)
    openLarkChanges({ da, ...rg, name: (pj && pj.ten) || da })
  }
}
