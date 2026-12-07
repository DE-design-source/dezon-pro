import { useEffect, useState } from 'react'
import { noDau } from '../../utils'
import { listBidRegistrations } from '../../customerApi'
import { useKdMap } from '../ShortlistSelect'
import './care.css'
import './bidpub.css'

/* Phần Vua Thầu trong thẻ "Mời thầu" (CdOwners bid), chỉ hiện khi khách đang ở tab Mời thầu (kdOptions.moiThau): khách đó hiện ở
   bid.vuathau.com.vn (máy chủ: GET /public/bids, chỉ công ty Dezon, không lộ SĐT / email / địa chỉ / ghi chú).
   - "Nhà thầu đăng ký (N)": nhà thầu đăng ký trên trang công khai, Vua Thầu ghi về máy chủ (GET /sales/leads/:id/bid-registrations).
   - Link "Xem": trang công khai của khách trên Vua Thầu. */
const SITE = 'https://bid.vuathau.com.vn/'

/* Cùng cách làm với máy chủ (backend/internal/modules/sales/service_bid.go: bidTitle, bidSlug) */
export const bidTitle = l => {
  const t = String(l.bidTitle || '').trim(), type = String(l.projectType || '').trim(), name = String(l.name || '').trim()
  return t || (type ? type + ' – ' + name : name)
}
export const bidSlug = t => noDau(t).replace(/[^a-z0-9]+/g, '-').replace(/^-+|-+$/g, '').slice(0, 80).replace(/-+$/, '')
export const bidUrl = l => SITE + 'du-an/' + l.id + '-' + bidSlug(bidTitle(l)) + '/'

const p2 = n => String(n).padStart(2, '0')
const fmtAt = iso => {
  const d = new Date(iso)
  return isNaN(d) ? '' : p2(d.getDate()) + '/' + p2(d.getMonth() + 1) + '/' + d.getFullYear() + ' ' + p2(d.getHours()) + ':' + p2(d.getMinutes())
}

function Registrations({ id }) {
  const [rows, setRows] = useState(null)   // null = đang tải
  const [err, setErr] = useState('')
  const [n, setN] = useState(0)             // đổi để tải lại
  useEffect(() => {
    let off = false
    setRows(null)
    setErr('')
    listBidRegistrations(id).then(r => { if (!off) setRows(r) }, e => { if (!off) setErr((e && e.message) || 'Không tải được danh sách nhà thầu đăng ký') })
    return () => { off = true }
  }, [id, n])
  return (
    <>
      <div className="cd-bp-h">Nhà thầu đăng ký{rows ? ' (' + rows.length + ')' : ''}</div>
      {err ? <div className="cd-bp-none err">{err} <button type="button" className="cd-link-btn acc" onClick={() => setN(x => x + 1)}>Thử lại</button></div>
        : !rows ? <div className="cd-bp-none">Đang tải...</div>
        : !rows.length ? <div className="cd-bp-none">Chưa có nhà thầu đăng ký</div>
        : (
          <ol className="cd-bp-list">
            {rows.map((r, i) => (
              <li key={r.id} title={r.ref ? 'Mã đăng ký: ' + r.ref : undefined}>
                {i + 1}. <b>{r.name}</b> · <a href={'tel:' + r.phone}>{r.phone}</a>
                {r.source ? <> · {r.source}</> : null}
                {fmtAt(r.createdAt) ? <em> · {fmtAt(r.createdAt)}</em> : null}
              </li>
            ))}
          </ol>
        )}
    </>
  )
}

export default function CdBidPublish({ lead: l }) {
  const on = !!useKdMap('moiThau')[String(l.id)]
  if (!on) return null
  return (
    <div className="cd-bp">
      <Registrations id={l.id} />
      <div className="cd-bp-pub">
        <a href={bidUrl(l)} target="_blank" rel="noopener noreferrer" title="Xem trang công khai trên Vua Thầu">Xem</a>
      </div>
    </div>
  )
}
