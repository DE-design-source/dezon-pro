import { useState } from 'react'
import { fmtDateTime_ } from './adminUtil'
import { Card } from './UsersCard'
import { RqItem, RvBody, RvBy, rvItems, rvPend, rvSt } from './ReviewRow'

/* Khối "Dự án chờ duyệt lên Danh sách dự án" (N63, Cài đặt > Yêu cầu): dự án của công ty không phải công ty chính.
   data = {items, duyet} | {err} | {none} (máy chủ cũ chưa có route: ẩn khối); duyet = super. Chỉ duyệt được yêu cầu đang chờ;
   dự án đã duyệt gỡ khỏi danh sách được, từ chối / gỡ đều cần lý do (onResolve hỏi) */
export default function ProjectReviewCard({ data, byU, onResolve, onRetry }) {
  const [busy, setBusy] = useState(false)
  if (data && data.none) return null
  const items = rvItems(data).filter(byU)
  const can = !!(data && data.duyet)
  async function run(r, approve) {
    if (busy) return
    setBusy(true)
    try { await onResolve(r, approve) } finally { setBusy(false) }
  }
  return (
    <Card title="Dự án chờ duyệt lên Danh sách dự án" icon="home" card="darv" badge={rvPend({ items })} bodyCls="qsa-rq-body"
      hint={can ? 'duyệt xong mọi công ty đều thấy' : 'chỉ Dezon Pro duyệt · bạn xem được trạng thái'}>
      <p className="qsa-rv-note">Sau khi duyệt, mọi công ty xem được tên, ảnh, khu vực, sản phẩm và nhà cung cấp của dự án. Không hiện thông tin khách hàng và giá.</p>
      <RvBody data={data} onRetry={onRetry} empty="Chưa có dự án nào gửi duyệt.">
        {items.map(r => {
          const st = rvSt(r), ten = r.ten || r.maDA || ''
          return (
            <RqItem key={r.maDA} cls={st[0]} icon="home"
              title={<><b>{ten || '—'}</b>{r.maDA && r.ten ? <span className="qsa-muted"> · {r.maDA}</span> : null}</>}
              meta={<>{r.khuVuc ? <span className="it">{r.khuVuc}</span> : null}{r.nSP != null ? <span className="it">{r.nSP} sản phẩm</span> : null}
                <span>Người gửi <b>{r.nguoiGui || '—'}</b></span><RvBy r={r} /></>}
              badgeCls={st[0]} badgeText={st[1]}
              actions={!can ? null : r.trangThai === 'cho' ? <>
                <button type="button" className="qsa-btn blue xs" disabled={busy} aria-label={'Duyệt dự án ' + ten} onClick={() => run(r, true)}>Duyệt</button>
                <button type="button" className="qsa-btn ghost xs danger" disabled={busy} aria-label={'Từ chối dự án ' + ten} onClick={() => run(r, false)}>Từ chối</button>
              </> : r.trangThai === 'daDuyet'
                ? <button type="button" className="qsa-btn ghost xs danger" disabled={busy} aria-label={'Gỡ dự án ' + ten + ' khỏi danh sách'} onClick={() => run(r, false)}>Gỡ khỏi danh sách</button>
                : null}
              time={fmtDateTime_(r.ngayGui)} />
          )
        })}
      </RvBody>
    </Card>
  )
}
