import { isAbort } from '../../api/http'
import QsIcon from '../common/QsIcon'
import StatusView from '../common/StatusView'
import { fmtDateTime_ } from './adminUtil'

/* Phần dùng chung của các khối ở Cài đặt > Yêu cầu: dòng yêu cầu (RqItem) và khối duyệt SP / NCC / dự án (Rv*) */

/* Duyệt SP / NCC / dự án: lỗi tải 1 nguồn chỉ hỏng khối của nó ({err}), không chặn 3 khối yêu cầu cũ */
export const rvSoft = e => { if (isAbort(e)) throw e; return { err: (e && e.message) || 'Không tải được' } }
/* Như rvSoft, nhưng máy chủ cũ chưa có route (404) thì {none}: ẩn khối */
export const rvSoftNew = e => (e && e.status === 404 ? { none: true } : rvSoft(e))
export const rvItems = x => (x && Array.isArray(x.items) ? x.items : [])
export const rvPend = x => rvItems(x).filter(r => r.trangThai === 'cho').length

/* Một dòng yêu cầu (rqItem_, PUB/admin.js:27-34); lead (tuỳ chọn) thay ô icon đầu dòng (ô chọn + ảnh sản phẩm) */
export function RqItem({ cls, clickable, drq, purchase, icon, lead, title, meta, badgeCls, badgeText, actions, time, onClick }) {
  return (
    <div className={`qsa-rq ${cls}${clickable ? ' clickable' : ''}`} data-drq={drq} data-purchase={purchase} onClick={onClick}>
      {lead ? <span className="qsa-rv-lead">{lead}</span> : <span className={`qsa-rq-ic ${cls}`}><QsIcon name={icon} size={16} /></span>}
      <div className="qsa-rq-main">
        <div className="qsa-rq-title">{title}</div>
        {meta ? <div className="qsa-rq-meta">{meta}</div> : null}
      </div>
      <div className="qsa-rq-side">
        <span className={`qsa-badge ${badgeCls}`}>{badgeText}</span>
        {actions ? <div className="qsa-rq-act">{actions}</div> : null}
        <span className="qsa-rq-time">{time}</span>
      </div>
    </div>
  )
}

/* ---- Khối duyệt: data = {items, duyet} | {err}; duyet = người xem được duyệt ở công ty này
   (công ty không phải công ty chính: chỉ Dezon Pro), không thì chỉ xem trạng thái ---- */
const RV_ST = { cho: ['pending', 'Chờ duyệt'], tuChoi: ['rejected', 'Từ chối'], daDuyet: ['approved', 'Đã duyệt'] }
export const rvSt = r => RV_ST[r.trangThai] || RV_ST.cho
export function RvBody({ data, onRetry, empty, children }) {
  if (!data) return <div className="qsa-empty">Đang tải…</div>
  if (data.err) return <StatusView kind="error" title="Không tải được danh sách" message={data.err} onRetry={onRetry} />
  return rvItems(data).length ? children : <div className="qsa-empty">{empty}</div>
}
export function RvBy({ r }) {
  return <>
    {r.trangThai !== 'cho' && r.nguoiDuyet ? <span className="qsa-rq-by">Xử lý bởi {r.nguoiDuyet}{r.ngayDuyet ? ' · ' + fmtDateTime_(r.ngayDuyet) : ''}</span> : null}
    {r.daLenDezon ? <span className="qsa-badge qsa-rv-dz">Đã lên kho Dezon</span> : null}
    {r.trangThai === 'tuChoi' && r.lyDo ? <span className="qsa-rq-why no"><b>Lý do từ chối:</b> {r.lyDo}</span> : null}
  </>
}
