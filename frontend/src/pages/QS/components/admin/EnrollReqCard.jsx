import { useState } from 'react'
import { money } from '../../lib/format'
import { fmtDateTime_ } from './adminUtil'
import { Card } from './UsersCard'
import { RqItem, RvBody, rvItems } from './ReviewRow'

/* Khối "Ghi danh sản phẩm / nhà cung cấp vào dự án" (N67, N68; Cài đặt > Yêu cầu, chỉ super): nhà cung cấp ghi danh SP (kind 'sp')
   hoặc thêm nhà cung cấp (kind 'ncc') vào dự án Dezon được chia sẻ / dự án chung của công ty khác -> 1 phiếu chờ duyệt;
   duyệt xong máy chủ mới thêm dòng vào bóc tách (sp) hoặc thêm tên vào danh sách nhà cung cấp (ncc) của dự án đích.
   data = {items} (phiếu đang chờ, GET /enroll-requests) | {err} | {none} (máy chủ cũ chưa có route: ẩn khối) | null (đang tải).
   onResolve(r, approve) tự hỏi xác nhận / lý do và bỏ phiếu khỏi danh sách khi xong */
// costPrice / discountPct / salePrice: máy chủ cũ không gửi khoá -> không hiện dòng tương ứng; máy chủ cũ không gửi kind -> phiếu SP
const pct = x => (Math.round((Number(x) || 0) * 10) / 10).toLocaleString('vi-VN') + '%'
const isNccReq = r => r && r.kind === 'ncc'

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
    <Card title="Ghi danh sản phẩm / nhà cung cấp vào dự án" icon="pluscircle" card="gdrv" badge={items.length} bodyCls="qsa-rq-body"
      hint="nhà cung cấp ghi danh vào dự án Dezon / dự án chung · chỉ Dezon Pro duyệt">
      <p className="qsa-rv-note">Duyệt xong, sản phẩm được thêm vào bóc tách của dự án đích (tầng Chưa phân tầng), nhà cung cấp được thêm vào tab Nhà cung cấp của dự án. Từ chối cần lý do, gửi kèm thông báo cho nhà cung cấp.</p>
      <RvBody data={!data || data.err ? data : { items }} onRetry={onRetry} empty="Chưa có yêu cầu ghi danh sản phẩm / nhà cung cấp nào chờ duyệt.">
        {items.map(r => {
          const ncc = isNccReq(r)
          const ten = r.productName || r.productCode || (ncc ? 'nhà cung cấp' : 'sản phẩm'), daMa = r.projectCode || r.projectName || 'dự án'
          const viec = ncc ? 'thêm nhà cung cấp ' : 'ghi danh '
          return (
            <RqItem key={r.id} cls="pending" icon={ncc ? 'building' : 'pluscircle'}
              title={ncc
                ? <>Thêm nhà cung cấp <b>{r.productName || r.productCode || '—'}</b></>
                : <><b>{r.productName || r.productCode || '—'}</b>{r.productCode && r.productName ? <span className="qsa-muted"> · {r.productCode}</span> : null}
                  {r.brand ? <span className="qsa-muted"> · {r.brand}</span> : null}</>}
              meta={<><span>Nhà cung cấp <b>{r.companyName || '—'}</b></span>
                <span>Dự án <b>{r.projectCode || '—'}</b>{r.projectName ? ' · ' + r.projectName : ''}</span>
                {!ncc ? <span className="it">Số lượng {r.quantity != null ? r.quantity : 1}</span> : null}
                <span>Người gửi <b>{r.requesterName || '—'}</b></span>
                {!ncc && r.costPrice !== undefined ? <span>Giá bán lẻ <b>{r.costPrice != null ? money(r.costPrice) : '—'}</b></span> : null}
                {!ncc && r.discountPct !== undefined ? <span>CK <b>{r.discountPct != null ? pct(r.discountPct) : '—'}</b></span> : null}
                {!ncc && r.salePrice !== undefined ? <span>Giá bán <b>{r.salePrice != null ? money(r.salePrice) : '—'}</b></span> : null}</>}
              badgeCls="pending" badgeText="Chờ duyệt"
              actions={<>
                <button type="button" className="qsa-btn blue xs" disabled={busy} title={'Duyệt ' + viec + ten + ' vào ' + daMa}
                  aria-label={'Duyệt ' + viec + ten + ' vào ' + daMa} onClick={() => run(r, true)}>Duyệt</button>
                <button type="button" className="qsa-btn ghost xs danger" disabled={busy} title={'Từ chối ' + viec + ten + ' vào ' + daMa}
                  aria-label={'Từ chối ' + viec + ten + ' vào ' + daMa} onClick={() => run(r, false)}>Từ chối</button>
              </>}
              time={fmtDateTime_(r.createdAt)} />
          )
        })}
      </RvBody>
    </Card>
  )
}
