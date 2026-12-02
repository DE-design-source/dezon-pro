import { useState } from 'react'
import DatePicker from '../../../../components/ui/DatePicker'
import { noDau } from '../../utils'
import { Ic, IC_EDIT } from './CdCare'
import './care.css'
import './bidpub.css'

/* Khối "Đăng mời thầu (Vua Thầu)" của trang khách hàng: bật đăng thì khách hiện ở bid.vuathau.com.vn (máy chủ: GET /public/bids,
   chỉ công ty Dezon, không lộ SĐT / email / địa chỉ / ghi chú). Lưu qua PATCH /sales/leads/:id (onPatch) các khoá bid*;
   bật đăng bắt buộc có tiêu đề, tỉnh / thành phố, hạn đóng thầu (máy chủ kiểm lại). Không có onPatch (N21: không có quyền Sửa): chỉ xem. */
const SITE = 'https://bid.vuathau.com.vn/'
const REQUIRED = [['bidTitle', 'Tiêu đề dự án'], ['bidProvince', 'Tỉnh / Thành phố'], ['bidDeadline', 'Hạn đóng thầu']]
const TEXT = ['bidTitle', 'bidProvince', 'bidWard', 'bidDescription', 'bidResult']
const DATES = [['bidOpenDate', 'Ngày mở thầu'], ['bidDeadline', 'Hạn đóng thầu'], ['bidStartDate', 'Ngày dự tính khởi công'], ['bidFinishDate', 'Ngày dự tính hoàn công']]

/* Cùng cách làm với bidSlug của máy chủ (backend/internal/modules/sales/service_bid.go) */
export const bidSlug = t => noDau(t).replace(/[^a-z0-9]+/g, '-').replace(/^-+|-+$/g, '').slice(0, 80).replace(/-+$/, '')
export const bidUrl = l => SITE + 'du-an/' + l.id + '-' + bidSlug(l.bidTitle) + '/'

const fromLead = l => {
  const f = { bidPublished: !!l.bidPublished }
  TEXT.forEach(k => { f[k] = l[k] || '' })
  DATES.forEach(([k]) => { f[k] = l[k] || '' })
  return f
}
const missing = f => REQUIRED.filter(([k]) => !String(f[k] || '').trim()).map(x => x[1])
const fmtD = iso => (iso ? iso.split('-').reverse().join('/') : '')

export default function CdBidPublish({ lead: l, onPatch }) {
  const [f, setF] = useState(null)   // null = đang xem; object = đang sửa
  const [busy, setBusy] = useState(false)
  if (!l) return null
  const save = changes => {
    if (busy || !onPatch) return
    setBusy(true)
    Promise.resolve(onPatch(changes)).then(saved => { setBusy(false); if (saved) setF(null) }, () => setBusy(false))
  }
  const on = f ? f.bidPublished : !!l.bidPublished
  const flip = () => {
    if (!onPatch || busy) return
    if (f) { setF({ ...f, bidPublished: !f.bidPublished }); return }
    if (on) { save({ bidPublished: false }); return }   // gỡ đăng: bật lại được ngay, không hỏi lại
    const cur = fromLead(l)
    if (missing(cur).length) setF({ ...cur, bidPublished: true })   // thiếu thông tin: mở form để nhập rồi Lưu
    else save({ bidPublished: true })
  }
  const miss = f && f.bidPublished ? missing(f) : []
  const set = (k, v) => setF(x => ({ ...x, [k]: v }))
  const at = l.bidPublishedAt ? new Date(l.bidPublishedAt) : null
  const place = [l.bidWard, l.bidProvince].filter(Boolean).join(', ')

  return (
    /* cd-owners: chỉ để dùng chung kiểu nút gạt .pf2-vf (profile2.css) với thẻ Mời thầu */
    <section className="cd-cc cd-owners cd-bp" aria-label="Đăng mời thầu (Vua Thầu)">
      <div className="cd-cc-h">
        <h3 className="cd-cc-t sm">Đăng mời thầu (Vua Thầu)</h3>
        <span className={'pf2-vf' + (on ? ' on' : '')}>
          <button type="button" role="switch" aria-checked={on} aria-label="Đăng lên Vua Thầu" className="pf2-sw" onClick={flip} disabled={!onPatch || busy}
            title={on ? 'Gỡ khỏi bid.vuathau.com.vn' : 'Đăng lên bid.vuathau.com.vn'}><i /></button>
          <span className={'pf2-vf-t' + (on ? '' : ' off')}>{on ? 'Đang đăng' : 'Chưa đăng'}</span>
        </span>
      </div>

      {!f && (
        <>
          {l.bidPublished && (
            <div className="cd-bp-link">
              <a href={bidUrl(l)} target="_blank" rel="noopener noreferrer">Xem trên Vua Thầu</a>
              {at && !isNaN(at) && <span>Đăng lúc {at.toLocaleString('vi-VN', { hour: '2-digit', minute: '2-digit', day: '2-digit', month: '2-digit', year: 'numeric' })}</span>}
            </div>
          )}
          {l.bidTitle || place || l.bidDeadline ? (
            <div className="cd-bp-sum">
              {l.bidTitle && <b>{l.bidTitle}</b>}
              {place && <span>{place}</span>}
              {l.bidDeadline && <span>Hạn đóng thầu {fmtD(l.bidDeadline)}</span>}
            </div>
          ) : <div className="cd-task-none">Chưa có thông tin mời thầu.</div>}
          {onPatch && <div><button type="button" className="cd-cbtn sm" onClick={() => setF(fromLead(l))}><Ic d={IC_EDIT} size={13} />Sửa thông tin</button></div>}
        </>
      )}

      {f && (
        <div className="cd-task-form cd-bp-form" data-cd-busy="1"
          onKeyDown={e => { if (e.key === 'Escape' && !document.querySelector('[role=dialog]')) { e.preventDefault(); e.stopPropagation(); setF(null) } }}>
          <label className="cd-bp-f"><span>Tiêu đề dự án *</span>
            <input autoFocus className="cd-task-in" value={f.bidTitle} placeholder="VD: Thiết kế Trường Cao đẳng Cơ Điện Hà Nội" onChange={e => set('bidTitle', e.target.value)} />
          </label>
          <div className="cd-bp-grid">
            <label className="cd-bp-f"><span>Tỉnh / Thành phố *</span>
              <input className="cd-task-in" value={f.bidProvince} placeholder="VD: Hà Nội" onChange={e => set('bidProvince', e.target.value)} />
            </label>
            <label className="cd-bp-f"><span>Phường / Xã</span>
              <input className="cd-task-in" value={f.bidWard} placeholder="VD: Phường Bắc Từ Liêm" onChange={e => set('bidWard', e.target.value)} />
            </label>
            {DATES.map(([k, lbl]) => (
              <div key={k} className="cd-bp-f"><span>{lbl}{k === 'bidDeadline' ? ' *' : ''}</span>
                <DatePicker value={f[k]} onChange={v => set(k, v || '')} clearable ariaLabel={lbl} />
              </div>
            ))}
          </div>
          <label className="cd-bp-f"><span>Mô tả</span>
            <textarea className="cd-task-in" rows={5} value={f.bidDescription} onChange={e => set('bidDescription', e.target.value)}
              placeholder={'1. Hiện trạng\n- Đất trống 300 m²\n2. Nhu cầu\n- Thiết kế 5 tầng'} />
            <em>Dòng "1. Tiêu đề" thành tiêu đề, dòng "- ..." thành gạch đầu dòng.</em>
          </label>
          <label className="cd-bp-f"><span>Thông báo kết quả</span>
            <textarea className="cd-task-in" rows={2} value={f.bidResult} placeholder="Để trống khi chưa có kết quả" onChange={e => set('bidResult', e.target.value)} />
          </label>
          {miss.length > 0 && <div className="cd-bp-err">Đăng mời thầu cần nhập: {miss.join(', ')}</div>}
          <div className="cd-care-foot">
            <button type="button" className="cd-cbtn" onClick={() => setF(null)}>Hủy</button>
            <button type="button" className="cd-cbtn-or" disabled={busy || miss.length > 0}
              onClick={() => { const c = { ...f }; TEXT.forEach(k => { c[k] = String(c[k] || '').trim() }); save(c) }}>{busy ? 'Đang lưu...' : 'Lưu'}</button>
          </div>
        </div>
      )}
    </section>
  )
}
