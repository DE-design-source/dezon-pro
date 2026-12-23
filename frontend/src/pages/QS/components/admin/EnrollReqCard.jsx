import { useState } from 'react'
import { money } from '../../lib/format'
import { fmtDateTime_ } from './adminUtil'
import { Card } from './UsersCard'
import { RqItem, RvBody, rvItems } from './ReviewRow'

/* Khối "Ghi danh sản phẩm vào dự án" (N67, Cài đặt > Yêu cầu, chỉ super): nhà cung cấp ghi danh SP vào dự án Dezon được chia sẻ
   hoặc dự án chung của công ty khác -> 1 phiếu chờ duyệt; duyệt xong máy chủ mới thêm dòng vào bóc tách của dự án đích.
   data = {items} (phiếu đang chờ, GET /enroll-requests) | {err} | {none} (máy chủ cũ chưa có route: ẩn khối) | null (đang tải).
   onResolve(r, approve) tự hỏi xác nhận / lý do và bỏ phiếu khỏi danh sách khi xong */
// costPrice / discountPct / salePrice: máy chủ cũ không gửi khoá -> không hiện dòng tương ứng
const pct = x => (Math.round((Number(x) || 0) * 10) / 10).toLocaleString('vi-VN') + '%'

export default function EnrollReqCard({ data, filter, onResolve, onRetry }) {
  const [busy, setBusy] = useState(false)
  if (data && data.none) return null
  const items = rvItems(data).filter(filter || (() => true))
  async function run(r, approve) {
    if (busy) return
    setBusy(true)
    try { await onResolve(r, approve) } finally { setBusy(false) }
  }
  return (
    <Card title="Ghi danh sản phẩm vào dự án" icon="pluscircle" card="gdrv" badge={items.length} bodyCls="qsa-rq-body"
      hint="nhà cung cấp ghi danh vào dự án Dezon / dự án chung · chỉ Dezon Pro duyệt">
      <p className="qsa-rv-note">Duyệt xong, sản phẩm được thêm vào bóc tách của dự án đích (tầng Chưa phân tầng). Từ chối cần lý do, gửi kèm thông báo cho nhà cung cấp.</p>
      <RvBody data={!data || data.err ? data : { items }} onRetry={onRetry} empty="Chưa có yêu cầu ghi danh nào chờ duyệt.">
        {items.map(r => {
          const sp = r.productName || r.productCode || 'sản phẩm', daMa = r.projectCode || r.projectName || 'dự án'
          return (
            <RqItem key={r.id} cls="pending" icon="pluscircle"
              title={<><b>{r.productName || r.productCode || '—'}</b>{r.productCode && r.productName ? <span className="qsa-muted"> · {r.productCode}</span> : null}
                {r.brand ? <span className="qsa-muted"> · {r.brand}</span> : null}</>}
              meta={<><span>Nhà cung cấp <b>{r.companyName || '—'}</b></span>
                <span>Dự án <b>{r.projectCode || '—'}</b>{r.projectName ? ' · ' + r.projectName : ''}</span>
                <span className="it">Số lượng {r.quantity != null ? r.quantity : 1}</span>
                <span>Người gửi <b>{r.requesterName || '—'}</b></span>
                {r.costPrice !== undefined ? <span>Giá bán lẻ <b>{r.costPrice != null ? money(r.costPrice) : '—'}</b></span> : null}
                {r.discountPct !== undefined ? <span>CK <b>{r.discountPct != null ? pct(r.discountPct) : '—'}</b></span> : null}
                {r.salePrice !== undefined ? <span>Giá bán <b>{r.salePrice != null ? money(r.salePrice) : '—'}</b></span> : null}</>}
              badgeCls="pending" badgeText="Chờ duyệt"
              actions={<>
                <button type="button" className="qsa-btn blue xs" disabled={busy} title={'Duyệt ghi danh ' + sp + ' vào ' + daMa}
                  aria-label={'Duyệt ghi danh ' + sp + ' vào ' + daMa} onClick={() => run(r, true)}>Duyệt</button>
                <button type="button" className="qsa-btn ghost xs danger" disabled={busy} title={'Từ chối ghi danh ' + sp + ' vào ' + daMa}
                  aria-label={'Từ chối ghi danh ' + sp + ' vào ' + daMa} onClick={() => run(r, false)}>Từ chối</button>
              </>}
              time={fmtDateTime_(r.createdAt)} />
          )
        })}
      </RvBody>
    </Card>
  )
}
