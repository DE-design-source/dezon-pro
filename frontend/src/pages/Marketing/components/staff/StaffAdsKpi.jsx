/* KPI nhân sự Ads: tham số thưởng còn là bản trong trình duyệt, tính trên nhân sự mẫu (state). Có tiền nên chỉ vẽ khi được xem lương.
   onChange(mã người, tham số, số) */
import { TS, adsPay, fmt, getSal } from '../../lib/mktEngine'
import { MoneyInput } from '../MktCommon'
import MktCard from '../MktCard'

const ADS_FIELDS = [
  ['base', 'Lương cứng'],
  ['min', 'Lead tối thiểu để có lương cứng'],
  ['moc', 'Mốc đạt để nhận thưởng (lead)'],
  ['atMoc', 'Thưởng tại mốc'],
  ['start', 'Lead bắt đầu lũy tiến'],
  ['h1', 'Hệ số bậc 1 (đ/lead)'],
  ['h2', 'Hệ số bậc 2 (đ/lead²)'],
]

export default function StaffAdsKpi({ state, onChange }) {
  const month = TS.slice(0, 7)
  const adsStaff = state.staff.filter(s => s.role === 'ads')

  return (
    <MktCard icon="trending" title="KPI nhân sự Ads (tháng này)">
      <table className="mk-tbl mk-tbl-sm">
        <thead>
          <tr>
            <th>Tham số</th>
            {adsStaff.map(s => <th key={s.id} className="n">{s.name}</th>)}
          </tr>
        </thead>
        <tbody>
          {ADS_FIELDS.map(([key, label]) => (
            <tr key={key}>
              <td>{label}</td>
              {adsStaff.map(s => (
                <td key={s.id} className="n">
                  {key === 'base' ? fmt(getSal(s, month)) : (
                    <MoneyInput value={state.settings.adsKpi[s.id]?.[key] || 0} aria-label={`${label} của ${s.name}`} onCommit={val => onChange(s.id, key, val)} />
                  )}
                </td>
              ))}
            </tr>
          ))}
          {adsStaff.map(s => {
            const p = adsPay(state, s, month)
            return (
              <tr key={`sum-${s.id}`} className="mk-total">
                <td colSpan={adsStaff.length}>
                  <b>Lead tháng này: {p.L} · Lương cứng + thưởng</b>
                  <div className="mk-small mk-muted">Thưởng = thưởng tại mốc + hệ số 1 × (lead − lead bắt đầu) + hệ số 2 × (lead − lead bắt đầu)²</div>
                </td>
                <td className="n"><b>{fmt(p.base)} + {fmt(p.bonus)}</b></td>
              </tr>
            )
          })}
        </tbody>
      </table>
    </MktCard>
  )
}
