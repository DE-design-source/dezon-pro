import { useEffect, useRef, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import Icon from '../../../../components/ui/Icon'
import * as api from '../../api/qsApi'
import { isAbort } from '../../api/http'
import { useQsStore, refreshNotifCount, isAdminRole_, getState, reloadDuyetDS, reloadProjects, showTab, setIntent } from '../../state/store'
import { qsSettingsPath } from '../../QsSettingsPanels'
import { qsToast } from '../common/dialogs'
import QsIcon from '../common/QsIcon'
import { EXPIRY_SHOW_EVENT } from '../common/ExpiryBanner'
import { fmtDateTime_ } from '../admin/adminUtil'
import './notifications.css'

/* Chuông thông báo (port toggleNotif / renderNotif_ / notifClick / notifMarkAll, PUB/app.js:2541-2599).
   Số chưa đọc lấy từ store (GET /notifications/unread-count, poll 30 s trong store, dừng khi rời /qs).
   Mở chuông -> tải 30 thông báo mới nhất. Bấm 1 thông báo -> đánh dấu đã đọc và mở đúng đối tượng:
     purchase_* : Admin / super -> Cài đặt > Yêu cầu + chi tiết đơn ({purDetail}); người khác -> tab Mua hàng
     delete_*   : Admin / super -> Cài đặt > Yêu cầu + làm nổi yêu cầu ({highlightDrq}); người khác -> Danh sách SP
     de_xuat*   : Admin / super -> Cài đặt > Yêu cầu + chi tiết phiếu ({dxDetail}); người khác -> tab Mua hàng + chi tiết phiếu ({dxDetail},
                  đọc qua GET /my-proposals/:code - chỉ phiếu của chính mình) (M13.1)
     sp_edit*   : Danh sách SP tìm mã và mở sản phẩm ({spSearch, openFirst})
     sp_cho_duyet, ncc_cho_duyet : Admin / super -> Cài đặt > Yêu cầu, mở khối duyệt SP / NCC ({revCard}); người khác -> Danh sách SP / Nhà cung cấp
     sp_tu_choi : Danh sách SP (tìm mã nếu có); ncc_duyet, ncc_tu_choi : tab Nhà cung cấp
     da_cho_duyet : Admin / super -> Cài đặt > Yêu cầu, mở khối duyệt dự án; người khác -> Bảng điều khiển
     da_duyet   : Danh sách dự án, mở chi tiết ({detail: mã dự án}); da_tu_choi : Bảng điều khiển (lý do ghi ở dự án)
     gd_cho_duyet : NCC ghi danh SP (N67) / thêm nhà cung cấp (N68) vào dự án Dezon / dự án chung: super -> Cài đặt > Yêu cầu, mở khối ghi danh ({revCard: 'gdrv'});
                  gd_duyet, gd_tu_choi : thông báo thường cho NCC (nội dung đã đủ, lý do từ chối ghi trong thông báo)
     kd_*       : Kinh doanh (kd_assign = được giao phụ trách khách hàng, refId = id khách) -> /kinh-doanh?lead=<id>
     it_*       : IT (it_ticket = yêu cầu mới, it_assign = được giao; refId = id yêu cầu) -> /it?ticket=<id>
     mk_*       : Marketing (việc được giao, nộp, duyệt, trả lại...; refId = mã việc) -> /marketing?task=<id>
     rfq_*      : Yêu cầu báo giá, refId = id yêu cầu. rfq_new, rfq_chosen, rfq_closed gửi cho nhà cung cấp -> trang Báo giá (/bao-gia?id=<id>);
                  rfq_quoted, rfq_declined gửi cho người gửi -> tab Gửi yêu cầu báo giá, mở đúng yêu cầu ({rfqId})
     expiry_*   : nhắc gia hạn công ty (M17.3, chỉ bản Go; chỉ admin nhận) -> hiện lại dải nhắc gia hạn ở tab đang mở
                  (common/ExpiryBanner, sự kiện EXPIRY_SHOW_EVENT) - thẻ Thông tin công ty chưa có hạn dùng
   Mục Yêu cầu của trang Cài đặt (QsSettingsPanels) dùng tab 'admin' của store: ghi ý định vào store rồi chuyển trang.
   Props cố định: {} (Batch 0). */
export default function NotificationBell() {
  const navigate = useNavigate()
  const unread = useQsStore(s => s.notifUnread)
  const me = useQsStore(s => s.me)
  const [open, setOpen] = useState(false)
  const [list, setList] = useState({ st: 'loading', items: [], err: '' })
  const [seq, setSeq] = useState(0)
  const box = useRef(null)

  useEffect(() => {
    if (!open) return undefined
    const out = e => { if (box.current && !box.current.contains(e.target)) setOpen(false) }
    document.addEventListener('mousedown', out)
    return () => document.removeEventListener('mousedown', out)
  }, [open])

  useEffect(() => {
    if (!open) return undefined
    const ac = new AbortController()
    setList(l => ({ ...l, st: 'loading', err: '' }))
    api.notifList(30, ac.signal).then(ns => setList({ st: 'ready', items: ns || [], err: '' }),
      e => { if (!isAbort(e)) setList({ st: 'error', items: [], err: e.message }) })
    return () => ac.abort()
  }, [open, seq])

  function notifClick(n) {
    const kind = n.kind || ''
    // bản gốc nuốt lỗi (app.js:2596); ở đây báo rõ theo yêu cầu không nuốt lỗi
    api.notifRead(n.id).then(refreshNotifCount, e => qsToast('Lỗi: ' + e.message))
    setOpen(false)
    const refId = n.refId != null ? String(n.refId) : ''
    const isAdmin = isAdminRole_(me)
    // mục 'yeucau' (Yêu cầu xoá SP / mua hàng) dùng chung AdminTab và ý định 'admin', chỉ khác phần hiển thị
    const openYeuCau = intent => { if (intent !== undefined) setIntent('admin', intent); navigate(qsSettingsPath('yeucau')) }
    if (/^purchase_/.test(kind)) {
      if (isAdmin && refId) openYeuCau({ purDetail: refId })
      else { showTab('muahang'); qsToast(refId ? ('Đơn ' + refId) : 'Mở tab Mua hàng') }
      return
    }
    if (/^de_xuat/.test(kind)) {
      const intent = refId ? { dxDetail: refId } : undefined
      if (isAdmin) openYeuCau(intent); else showTab('muahang', intent)
      return
    }
    if (/^delete_/.test(kind)) {
      if (isAdmin) openYeuCau({ highlightDrq: refId })
      else { showTab('sanpham'); qsToast('Yêu cầu xoá sản phẩm ' + (kind === 'delete_approved' ? 'đã được duyệt' : kind === 'delete_rejected' ? 'bị từ chối' : 'đang chờ duyệt')) }
      return
    }
    if (/^sp_edit/.test(kind)) { showTab('sanpham', refId ? { spSearch: refId, openFirst: true } : undefined); return }
    // Duyệt SP / NCC lên kho Dezon: chờ duyệt -> Cài đặt > Yêu cầu, mở sẵn đúng khối; kết quả -> Danh sách SP / tab Nhà cung cấp
    if (kind === 'sp_cho_duyet' || kind === 'ncc_cho_duyet') {
      if (isAdmin) openYeuCau({ revCard: kind === 'sp_cho_duyet' ? 'sprv' : 'nccrv' })
      else if (kind === 'sp_cho_duyet') showTab('sanpham')
      else showTab('dsncc')
      return
    }
    if (kind === 'sp_tu_choi') { showTab('sanpham', refId ? { spSearch: refId, openFirst: true } : undefined); return }
    if (kind === 'ncc_duyet' || kind === 'ncc_tu_choi') { showTab('dsncc'); return }
    // Duyệt dự án lên Danh sách dự án (N63), refId = mã dự án. Kết quả: nạp lại dự án để trạng thái / lý do mới hiện ngay
    if (kind === 'gd_cho_duyet') { if (me && me.role === 'super') openYeuCau({ revCard: 'gdrv' }); return }
    if (kind === 'gd_duyet' || kind === 'gd_tu_choi') return
    if (kind === 'da_cho_duyet') { if (isAdmin) openYeuCau({ revCard: 'darv' }); else showTab('dash'); return }
    if (kind === 'da_duyet' || kind === 'da_tu_choi') {
      const co = !refId || (getState().projects || []).some(p => p.maDA === refId)   // chưa có dự án trong bản đang giữ mới phải nạp lại hết
      ;(co ? reloadDuyetDS() : reloadProjects()).catch(e => qsToast('Lỗi tải lại danh sách dự án: ' + e.message))
      if (kind === 'da_duyet') showTab('dsduan', refId ? { detail: refId } : undefined)
      else { showTab('dash'); qsToast('Dự án ' + (refId ? refId + ' ' : '') + 'chưa được duyệt — xem lý do ở dự án trên Bảng điều khiển') }
      return
    }
    if (/^kd_/.test(kind)) { navigate(refId ? '/kinh-doanh?lead=' + encodeURIComponent(refId) : '/kinh-doanh'); return }
    if (/^it_/.test(kind)) { navigate(refId ? '/it?ticket=' + encodeURIComponent(refId) : '/it'); return }
    if (/^mk_/.test(kind)) { navigate(refId ? '/marketing?task=' + encodeURIComponent(refId) : '/marketing'); return }
    if (kind === 'rfq_quoted' || kind === 'rfq_declined') { showTab('guibaogia', refId ? { rfqId: refId } : undefined); return }
    if (/^rfq_/.test(kind)) { navigate(refId ? '/bao-gia?id=' + encodeURIComponent(refId) : '/bao-gia'); return }
    if (/^expiry_/.test(kind)) {
      if (isAdmin) window.dispatchEvent(new Event(EXPIRY_SHOW_EVENT))
      else qsToast('Liên hệ quản trị hệ thống để gia hạn')
    }
  }

  function markAll(e) {
    if (e) e.stopPropagation()
    api.notifReadAll().then(() => { refreshNotifCount(); setSeq(s => s + 1) }, e => qsToast('Lỗi: ' + e.message))
  }

  return (
    <div className="qs-nb" ref={box}>
      <button className="qs-top-btn icon" title="Thông báo" onClick={() => setOpen(o => !o)}>
        <Icon name="bell" size={15} />
        {unread > 0 ? <span className="qs-top-badge">{unread > 99 ? '99+' : unread}</span> : null}
      </button>
      {open && (
        <div className="qs-nb-dd">
          <div className="qsn-hd"><b>Thông báo</b><a onClick={markAll}>Đánh dấu đã đọc</a></div>
          <div className="qsn-list">
            {list.st === 'loading' ? <div className="qsn-empty">Đang tải…</div>
              : list.st === 'error' ? <div className="qsn-empty">Lỗi: {list.err}</div>
                : !list.items.length ? <div className="qsn-empty">Chưa có thông báo</div>
                  : list.items.map(n => <NotifItem key={n.id} n={n} onClick={() => notifClick(n)} />)}
          </div>
        </div>
      )}
    </div>
  )
}

function NotifItem({ n, onClick }) {
  const k = n.kind || ''
  const cls = /_approved$/.test(k) || k === 'ncc_duyet' || k === 'da_duyet' || k === 'gd_duyet' || k === 'rfq_chosen' ? 'ok' : (/_rejected$/.test(k) || /_tu_choi$/.test(k) || k === 'rfq_declined' ? 'no' : (/^expiry_/.test(k) ? 'warn' : 'req'))
  let ic = /^purchase_/.test(k) ? 'cart' : (/^delete_/.test(k) ? 'trash' : (/^de_xuat/.test(k) ? 'gauge' : (/^sp_edit/.test(k) ? 'edit' : (/^expiry_/.test(k) ? 'clock' : (/^it_/.test(k) ? 'wrench' : (/^rfq_/.test(k) ? 'money' : 'bell'))))))
  if (/_approved$/.test(k) || k === 'ncc_duyet' || k === 'da_duyet' || k === 'gd_duyet' || k === 'rfq_chosen') ic = 'check'; else if (/_rejected$/.test(k) || /_tu_choi$/.test(k) || k === 'rfq_declined') ic = 'x'
  return (
    <div className={`qsn-item${n.read ? '' : ' unread'}`} title="Bấm để xem chi tiết" onClick={onClick}>
      <div className={`qsn-ic ${cls}`}><QsIcon name={ic} size={15} /></div>
      <div className="qsn-tx"><b>{n.title || ''}</b><span>{n.body || ''}</span><i>{fmtDateTime_(n.at)}</i></div>
      <span className="qsn-go"><svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><path d="M9 18l6-6-6-6" /></svg></span>
    </div>
  )
}
