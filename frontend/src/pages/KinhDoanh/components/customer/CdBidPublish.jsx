import { useEffect, useState } from 'react'
import DatePicker from '../../../../components/ui/DatePicker'
import { noDau } from '../../utils'
import { listBidRegistrations } from '../../customerApi'
import { useKdMap } from '../ShortlistSelect'
import './care.css'
import './bidpub.css'

/* Phần Vua Thầu trong thẻ "Mời thầu" (CdOwners bid), chỉ hiện khi khách đang ở tab Mời thầu (kdOptions.moiThau): khách đó hiện ở
   bid.vuathau.com.vn (máy chủ: GET /public/bids, chỉ công ty Dezon, không lộ SĐT / email / địa chỉ / ghi chú).
   - "Nhà thầu đăng ký (N)": nhà thầu đăng ký trên trang công khai, Vua Thầu ghi về máy chủ (GET /sales/leads/:id/bid-registrations).
   - "Thông tin đăng trên Vua Thầu" (thu gọn): 9 khoá bid*, lưu qua PATCH /sales/leads/:id (onPatch), mọi ô tuỳ chọn.
     Không có onPatch (N21: không có quyền Sửa): không mở được form, vẫn có link trang công khai. */
const SITE = 'https://bid.vuathau.com.vn/'
const TEXT = ['bidTitle', 'bidProvince', 'bidWard', 'bidDescription', 'bidResult']
const DATES = [['bidOpenDate', 'Ngày mở thầu'], ['bidDeadline', 'Hạn đóng thầu'], ['bidStartDate', 'Ngày dự tính khởi công'], ['bidFinishDate', 'Ngày dự tính hoàn công']]

/* Cùng cách làm với máy chủ (backend/internal/modules/sales/service_bid.go: bidTitle, bidSlug) */
export const bidTitle = l => {
  const t = String(l.bidTitle || '').trim(), type = String(l.projectType || '').trim(), name = String(l.name || '').trim()
  return t || (type ? type + ' – ' + name : name)
}
export const bidSlug = t => noDau(t).replace(/[^a-z0-9]+/g, '-').replace(/^-+|-+$/g, '').slice(0, 80).replace(/-+$/, '')
export const bidUrl = l => SITE + 'du-an/' + l.id + '-' + bidSlug(bidTitle(l)) + '/'

const fromLead = l => {
  const f = {}
  TEXT.concat(DATES.map(x => x[0])).forEach(k => { f[k] = l[k] || '' })
  return f
}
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

export default function CdBidPublish({ lead: l, onPatch }) {
  const on = !!useKdMap('moiThau')[String(l.id)]
  const [f, setF] = useState(null)   // null = thu gọn; object = đang sửa
  const [busy, setBusy] = useState(false)
  if (!on) return null
  const set = (k, v) => setF(x => ({ ...x, [k]: v }))
  const save = () => {
    if (busy || !onPatch) return
    const c = { ...f }
    TEXT.forEach(k => { c[k] = String(c[k] || '').trim() })
    setBusy(true)
    Promise.resolve(onPatch(c)).then(saved => { setBusy(false); if (saved) setF(null) }, () => setBusy(false))
  }
  return (
    <div className="cd-bp">
      <Registrations id={l.id} />
      <div className="cd-bp-pub">
        {onPatch && (
          <button type="button" className="cd-bp-tg" aria-expanded={!!f} onClick={() => setF(f ? null : fromLead(l))}>
            Thông tin đăng trên Vua Thầu
            <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true"><polyline points="6 9 12 15 18 9" /></svg>
          </button>
        )}
        <a href={bidUrl(l)} target="_blank" rel="noopener noreferrer">Xem trang công khai</a>
      </div>
      {f && (
        <div className="cd-task-form" data-cd-busy="1"
          onKeyDown={e => { if (e.key === 'Escape' && !document.querySelector('[role=dialog]')) { e.preventDefault(); e.stopPropagation(); setF(null) } }}>
          <label className="cd-bp-f"><span>Tiêu đề dự án</span>
            <input autoFocus className="cd-task-in" value={f.bidTitle} placeholder={bidTitle({ ...l, bidTitle: '' })} onChange={e => set('bidTitle', e.target.value)} />
          </label>
          <div className="cd-bp-grid">
            <label className="cd-bp-f"><span>Tỉnh / Thành phố</span>
              <input className="cd-task-in" value={f.bidProvince} placeholder="VD: Hà Nội" onChange={e => set('bidProvince', e.target.value)} />
            </label>
            <label className="cd-bp-f"><span>Phường / Xã</span>
              <input className="cd-task-in" value={f.bidWard} placeholder="VD: Phường Bắc Từ Liêm" onChange={e => set('bidWard', e.target.value)} />
            </label>
            {DATES.map(([k, lbl]) => (
              <div key={k} className="cd-bp-f"><span>{lbl}</span>
                <DatePicker value={f[k]} onChange={v => set(k, v || '')} clearable ariaLabel={lbl} />
              </div>
            ))}
          </div>
          <div className="cd-bp-hint">Để trống ngày mở thầu = ngày gạt Mời thầu; để trống hạn đóng thầu = 30 ngày sau ngày gạt Mời thầu.</div>
          {/* div, không label: label chứa nút thì gắn vào nút chứ không vào ô mô tả */}
          <div className="cd-bp-f"><span className="cd-bp-fh">Mô tả
            {String(l.concept || '').trim() && (
              <button type="button" className="cd-bp-copy" title="Chép nội dung Concept vào ô Mô tả (chưa lưu, xem lại rồi bấm Lưu)"
                onClick={() => set('bidDescription', [String(f.bidDescription || '').trim(), String(l.concept).trim()].filter(Boolean).join('\n\n'))}>
                Lấy từ Concept
              </button>
            )}
            </span>
            <textarea className="cd-task-in" rows={5} aria-label="Mô tả" value={f.bidDescription} onChange={e => set('bidDescription', e.target.value)}
              placeholder={'1. Hiện trạng\n- Đất trống 300 m²\n2. Nhu cầu\n- Thiết kế 5 tầng'} />
            <em>Dòng "1. Tiêu đề" thành tiêu đề, dòng "- ..." thành gạch đầu dòng. Lấy từ Concept: xoá ghi chú nội bộ (giá, nhận xét khách) trước khi lưu, mô tả hiện công khai.</em>
          </div>
          <label className="cd-bp-f"><span>Thông báo kết quả</span>
            <textarea className="cd-task-in" rows={2} value={f.bidResult} placeholder="Để trống khi chưa có kết quả" onChange={e => set('bidResult', e.target.value)} />
          </label>
          <div className="cd-care-foot">
            <button type="button" className="cd-cbtn" onClick={() => setF(null)}>Hủy</button>
            <button type="button" className="cd-cbtn-or" disabled={busy} onClick={save}>{busy ? 'Đang lưu...' : 'Lưu'}</button>
          </div>
        </div>
      )}
    </div>
  )
}
