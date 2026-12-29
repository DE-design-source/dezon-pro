import { useSyncExternalStore } from 'react'
import Icon from '../../../../components/ui/Icon'
import { requestListProject, cancelListProject } from '../../api/qsApi'
import { dsState, isSharedProj, reloadDuyetDS, setDuyetDS } from '../../state/store'
import { qsCanOwn, useQsCan } from '../../state/qsAccess'
import { qsToast as toast, qsConfirm, qsAlert } from '../common/dialogs'
import './listReview.css'

/* Duyệt dự án lên Danh sách dự án (N63): dự án của công ty (không phải công ty chính) chỉ hiện ở Danh sách dự án sau khi quản trị
   Dezon Pro duyệt. Không tự gửi: người có quyền QS > Dự án > Sửa bấm "Gửi duyệt" ở từng bản nháp. Trạng thái ở p.duyetDS (store dsState).
   useListReview(p)   -> {on, st, lyDo, canE, show, busy, send(), remove(), why()}; on = dự án cần duyệt, show = có gì để vẽ
   <ListReviewBadge>  nhãn trạng thái + nút theo trạng thái (dòng bản nháp ở Bảng điều khiển)
   <ListReviewBar>    như trên kèm câu giải thích (trang chi tiết dự án, hộp Thông tin dự án)
   <ListReviewTag>    chỉ nhãn, chữ ngắn (ô Biểu tượng, cả ô đã là 1 nút) */
const NHAN = {
  cho: { txt: 'Chờ duyệt', ngan: 'Chờ duyệt', icon: 'clock', tip: 'Đang chờ quản trị Dezon Pro duyệt để hiện ở Danh sách dự án' },
  tuChoi: { txt: 'Từ chối', ngan: 'Từ chối', icon: 'alert', tip: 'Quản trị Dezon Pro không cho hiện ở Danh sách dự án' },
  daDuyet: { txt: 'Đã lên danh sách', ngan: 'Đã duyệt', icon: 'check', tip: 'Đang hiện ở Danh sách dự án của mọi công ty, chỉ xem, không có khách hàng và giá' },
}
const GUI_TIP = 'Gửi quản trị Dezon Pro duyệt để hiện ở Danh sách dự án'

/* Mã dự án đang hỏi / đang gửi, dùng chung cho mọi nơi hiện cùng dự án: bấm nhanh 2 lần chỉ chạy 1 lần */
let ban = new Set()
const subs = new Set()
const setBan = (ma, v) => { ban = new Set(ban); if (v) ban.add(ma); else ban.delete(ma); subs.forEach(fn => fn()) }
const subBan = fn => { subs.add(fn); return () => subs.delete(fn) }

async function chay_(p, hoi, goi, xong) {
  const ma = p.maDA
  if (ban.has(ma)) return
  setBan(ma, true)
  try {
    if (hoi && !(await qsConfirm(hoi))) return
    const r = await goi(ma)
    setDuyetDS(new Map([[ma, { trangThai: (r && r.trangThai) || '', lyDo: '' }]]))
    toast(xong)
  } catch (e) {
    if (e && e.name === 'QsAuthError') return
    toast('Lỗi: ' + ((e && e.message) || e))
    if (e && e.status >= 400 && e.status < 500) reloadDuyetDS()   // máy chủ từ chối: trạng thái đang hiện có thể đã cũ
  } finally { setBan(ma, false) }
}
const ten_ = p => '"' + (p.ten || p.maDA) + '" (' + (p.tenBanNhap ? p.tenBanNhap + ', ' : '') + p.maDA + ')'

export function useListReview(p) {
  useQsCan()   // vẽ lại khi quyền đổi
  const busy = useSyncExternalStore(subBan, () => ban.has(p.maDA))
  const on = !!p.duyetDS && !isSharedProj(p)
  const st = dsState(p)
  // xét quyền sửa dự án của mình, không xét dự án đang mở (đang mở dự án chung chỉ xem vẫn gửi được dự án của mình)
  const canE = on && qsCanOwn('duan', 'edit')
  const lyDo = String((p.duyetDS && p.duyetDS.lyDo) || '').trim()
  return {
    on, st, lyDo, canE, busy, show: on && (canE || !!NHAN[st]),
    send: () => chay_(p, {
      title: 'Gửi duyệt dự án ' + ten_(p) + '?',
      note: 'Quản trị Dezon Pro duyệt xong thì dự án hiện ở Danh sách dự án của mọi công ty, chỉ xem.',
      dong: ['Công ty khác thấy: tên, ảnh, khu vực, sản phẩm, nhà cung cấp', 'Không có: thông tin khách hàng và giá'],
      ok: 'Gửi duyệt',
    }, requestListProject, 'Đã gửi duyệt, chờ quản trị Dezon Pro xem xét'),
    remove: () => chay_(p, st === 'daDuyet' ? {
      title: 'Gỡ dự án ' + ten_(p) + ' khỏi Danh sách dự án?',
      note: 'Các công ty khác không còn xem được dự án này. Dự án vẫn còn nguyên ở Bảng điều khiển của Dezon Pro; muốn hiện lại phải gửi duyệt lại.',
      ok: 'Gỡ khỏi danh sách', nguyHiem: true,
    } : null, ma => cancelListProject(ma, st), st === 'daDuyet' ? 'Đã gỡ dự án khỏi Danh sách dự án' : 'Đã rút yêu cầu duyệt'),
    why: () => qsAlert({ title: 'Lý do từ chối', note: lyDo || 'Quản trị Dezon Pro không ghi lý do.', nguyHiem: false }),
  }
}

function Nhan({ r }) {
  const n = NHAN[r.st]
  if (!n) return null
  const cls = 'qs-pd-ds-tag ' + r.st
  if (r.st !== 'tuChoi') return <span className={cls} title={n.tip}><Icon name={n.icon} size={11} />{n.txt}</span>
  return (
    <button type="button" className={cls} title={(r.lyDo ? 'Lý do: ' + r.lyDo : n.tip) + ' (bấm để đọc)'} onClick={r.why}>
      <Icon name={n.icon} size={11} />{n.txt}
    </button>
  )
}
function Nut({ r }) {
  if (!r.canE) return null
  const { st, busy } = r
  if (st === 'cho') return <button type="button" className="qs-pd-ds-btn" disabled={busy} title="Rút yêu cầu duyệt, dự án vẫn ở Bảng điều khiển của Dezon Pro" onClick={r.remove}>{busy ? 'Đang rút…' : 'Rút yêu cầu'}</button>
  if (st === 'daDuyet') return <button type="button" className="qs-pd-ds-btn del" disabled={busy} title="Gỡ dự án khỏi Danh sách dự án" onClick={r.remove}>Gỡ</button>
  return (
    <button type="button" className="qs-pd-ds-btn go" disabled={busy} title={GUI_TIP} onClick={r.send}>
      <Icon name="send" size={11} />{st === 'tuChoi' ? 'Gửi lại' : 'Gửi duyệt'}
    </button>
  )
}

export function ListReviewBadge({ p }) {
  const r = useListReview(p)
  if (!r.show) return null
  return <div className="qs-pd-ds" onClick={e => e.stopPropagation()}><Nhan r={r} /><Nut r={r} /></div>
}

export function ListReviewBar({ p }) {
  const r = useListReview(p)
  if (!r.on) return null
  const txt = r.st === 'cho' ? 'Đang chờ quản trị Dezon Pro duyệt để hiện ở Danh sách dự án.'
    : r.st === 'daDuyet' ? 'Dự án đang hiện ở Danh sách dự án của mọi công ty, chỉ xem, không có khách hàng và giá.'
    : r.st === 'tuChoi' ? 'Quản trị Dezon Pro không cho dự án hiện ở Danh sách dự án.' + (r.lyDo ? ' Lý do: ' + r.lyDo : '')
    : 'Dự án mới có ở Bảng điều khiển của Dezon Pro, chưa hiện ở Danh sách dự án.' + (r.canE ? ' Bấm Gửi duyệt để quản trị Dezon Pro xem xét.' : '')
  return (
    <div className="qs-pd-dsbar">
      <span className="tx">{txt}</span>
      <ListReviewBadge p={p} />
    </div>
  )
}

export function ListReviewTag({ st }) {
  const n = NHAN[st]
  return n ? <span className={'qs-pd-ds-tag ' + st} title={n.tip}>{n.ngan}</span> : null
}
