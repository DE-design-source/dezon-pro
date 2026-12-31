/* KPI nhân sự Ads của tháng đang chọn, lưu và tính ở máy chủ (ads = useMktAdsKpi); chỉ vẽ khi được xem lương. Lương cứng lấy từ bảng Nhân
   sự, che theo nút Hiện lương ở đó (shown). */
import { useState } from 'react'
import { PAL, fmt } from '../../lib/mktEngine'
import MktCard from '../MktCard'
import { Avatar } from '../MktCommon'
import SalaryInput from './SalaryInput'

const FIELDS = [
  ['min', 'Lead để có lương cứng'],
  ['moc', 'Lead để có thưởng'],
  ['atMoc', 'Thưởng khi đạt mốc (đ)'],
  ['start', 'Tính vượt từ lead thứ'],
  ['h1', 'Hệ số bậc 1 (đ/lead)'],
  ['h2', 'Hệ số bậc 2 (đ/lead²)'],
]
const MASK = '••••••'

function PagePick({ staff, pages, onSave, say }) {
  const [draft, setDraft] = useState(null)   // danh sách đang lưu: hiện ngay, xong thì theo máy chủ
  const now = draft || staff.pages
  const toggle = (id, on) => {
    const next = on ? [...now, id] : now.filter(x => x !== id)
    setDraft(next)
    onSave(next, staff.pages)
      .catch(e => say(e.message || 'Chưa lưu được, thử lại.'))
      .finally(() => setDraft(null))
  }
  return (
    <div className="mk-chips">
      {pages.map(p => (
        <label key={p.id} className={now.includes(p.id) ? 'on' : undefined}>
          <input
            type="checkbox" checked={now.includes(p.id)} disabled={!!draft} aria-label={`${p.name}: page ${staff.name} phụ trách`}
            onChange={e => toggle(p.id, e.target.checked)}
          />
          {p.name}
        </label>
      ))}
      {!pages.length && <span className="mk-muted">Chưa có page nào.</span>}
    </div>
  )
}

/* còn thiếu bao nhiêu lead tới mức kế tiếp */
function nextStep(s) {
  if (s.leads == null) return 'Chưa có số lead'
  if (!s.pages.length) return 'Chọn page phụ trách để tính lead'
  if (s.leads < s.min) return `Còn ${fmt(s.min - s.leads)} lead để có lương cứng`
  if (s.leads < s.moc) return `Đủ lương cứng, còn ${fmt(s.moc - s.leads)} lead để có thưởng`
  return 'Đã đạt mốc thưởng'
}
const tone = s => (s.leads >= s.moc ? 'var(--mk-ok)' : s.leads >= s.min ? 'var(--mk-warn)' : 'var(--mk-bad)')

export default function StaffAdsKpi({ ads, staff, month, shown, say }) {
  const d = ads.data
  const list = d ? d.staff : []
  const label = `tháng ${month.slice(5)}/${month.slice(0, 4)}`
  const save = (s, key) => (value, was) => ads.save({ staffId: s.staffId, key, value, was })
  const money = n => (n == null ? 'chưa nhập' : shown ? `${fmt(n)} đ` : MASK)
  const people = list.map(s => ({ id: s.staffId, name: s.name, c: PAL[Math.max(0, staff.findIndex(x => x.id === s.staffId)) % PAL.length] }))
  const note = (
    <>
      {d && ads.error && <span className="mk-late" role="status">Chưa cập nhật được, đang hiện số cũ: {ads.error} </span>}
      {list.length > 0 && 'Thưởng = thưởng khi đạt mốc + hệ số 1 × số lead vượt + hệ số 2 × (số lead vượt)².'}
    </>
  )

  return (
    <MktCard icon="trending" title={`KPI nhân sự Ads (${label})`} note={((d && ads.error) || list.length > 0) && note}>
      {!d && (
        <p className="mk-set-msg" role={ads.error ? 'alert' : 'status'}>
          {!ads.error ? 'Đang tải…' : <>Không tải được KPI Ads: {ads.error} <button type="button" className="mk-btn sm" onClick={ads.reload}>Thử lại</button></>}
        </p>
      )}
      {d && !list.length && <p className="mk-set-msg">Chưa có nhân sự chạy ads. Chọn vị trí Chạy ads ở bảng Nhân sự để thêm.</p>}
      {list.length > 0 && <div className="mk-ak-list">{list.map(s => (
        <div key={s.staffId} className="mk-ak">
          <div className="mk-ak-h">
            <Avatar id={s.staffId} staff={people} />
            <b>{s.name}</b>
            <div className="mk-ak-pay">
              <span>Lương cứng <b>{money(s.base)}</b></span>
              {s.base != null && <span>Được nhận <b>{money(s.baseDue)}</b></span>}
              <span className={s.bonus > 0 ? 'plus' : undefined}>Thưởng <b>{s.bonus == null ? '—' : `${fmt(s.bonus)} đ`}</b></span>
            </div>
          </div>
          <div className="mk-ak-lead">
            <div>
              <span>Lead {label}: <b>{s.leads == null ? '—' : fmt(s.leads)} / {fmt(s.moc)}</b></span>
              <span>{nextStep(s)}</span>
            </div>
            <div className="mk-bar"><i style={{ width: `${s.moc ? Math.min(100, ((s.leads || 0) / s.moc) * 100) : 100}%`, background: tone(s) }} /></div>
          </div>
          <span className="mk-ak-lab">Page phụ trách</span>
          <PagePick staff={s} pages={d.pages} onSave={save(s, 'pages')} say={say} />
          <div className="mk-ak-f">
            {FIELDS.map(([key, name]) => (
              <div key={key}>
                <span className="mk-ak-lab" aria-hidden="true">{name}</span>
                <SalaryInput key={month} className="mk-money" name="Số" amount={s[key]} label={`${name} của ${s.name}`} onSave={save(s, key)} say={say} />
              </div>
            ))}
          </div>
        </div>
      ))}</div>}
    </MktCard>
  )
}
