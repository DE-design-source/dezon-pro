/* KPI nhân sự Ads của tháng đang chọn, lưu và tính ở máy chủ (ads = useMktAdsKpi); chỉ vẽ khi được xem lương. Lương cứng lấy từ bảng Nhân
   sự, che theo nút Hiện lương ở đó (shown). */
import { useState } from 'react'
import { fmt } from '../../lib/mktEngine'
import MktCard from '../MktCard'
import SalaryInput from './SalaryInput'

const FIELDS = [
  ['base', 'Lương cứng'],
  ['pages', 'Page phụ trách'],
  ['min', 'Lead tối thiểu để có lương cứng'],
  ['moc', 'Mốc đạt để nhận thưởng (lead)'],
  ['atMoc', 'Thưởng tại mốc'],
  ['start', 'Lead bắt đầu lũy tiến'],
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
    <div className="mk-chips mk-set-pages">
      {pages.map(p => (
        <label key={p.id}>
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

export default function StaffAdsKpi({ ads, month, shown, say }) {
  const d = ads.data
  const list = d ? d.staff : []
  const label = `tháng ${month.slice(5)}/${month.slice(0, 4)}`
  const save = (s, key) => (value, was) => ads.save({ staffId: s.staffId, key, value, was })
  const money = n => (n == null ? '—' : shown ? fmt(n) : MASK)
  const note = d && ads.error && <span className="mk-late" role="status">Chưa cập nhật được, đang hiện số cũ: {ads.error}</span>

  return (
    <MktCard icon="trending" title={`KPI nhân sự Ads (${label})`} note={note}>
      <table className="mk-tbl mk-tbl-sm">
        <thead>
          <tr>
            <th>Tham số</th>
            {list.map(s => <th key={s.staffId} className="n">{s.name}</th>)}
          </tr>
        </thead>
        <tbody>
          {!d && (
            <tr>
              <td className="mk-muted">
                {!ads.error ? 'Đang tải…' : <>Không tải được KPI Ads: {ads.error} <button type="button" className="mk-btn sm" onClick={ads.reload}>Thử lại</button></>}
              </td>
            </tr>
          )}
          {d && !list.length && <tr><td className="mk-muted">Chưa có nhân sự chạy ads.</td></tr>}
          {list.length > 0 && FIELDS.map(([key, name]) => (
            <tr key={key}>
              <td>{name}</td>
              {list.map(s => (
                <td key={s.staffId} className="n">
                  {key === 'base' ? money(s.base) : key === 'pages' ? <PagePick staff={s} pages={d.pages} onSave={save(s, key)} say={say} /> : (
                    <SalaryInput key={month} className="mk-money" name="Số" amount={s[key]} label={`${name} của ${s.name}`} onSave={save(s, key)} say={say} />
                  )}
                </td>
              ))}
            </tr>
          ))}
          {list.map(s => (
            <tr key={`sum-${s.staffId}`} className="mk-total">
              <td colSpan={list.length}>
                <b>Lead {label}: {s.leads ?? '—'} · Lương cứng + thưởng</b>
                <div className="mk-small mk-muted">Thưởng = thưởng tại mốc + hệ số 1 × (lead − lead bắt đầu) + hệ số 2 × (lead − lead bắt đầu)²</div>
              </td>
              <td className="n"><b>{money(s.baseDue)} + {s.bonus == null ? '—' : fmt(s.bonus)}</b></td>
            </tr>
          ))}
        </tbody>
      </table>
    </MktCard>
  )
}
