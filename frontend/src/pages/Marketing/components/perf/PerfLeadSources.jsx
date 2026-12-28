/* Lead theo nguồn, theo tuần. leads = {weeks, rows, total} của /marketing/performance; hiện tối đa 6 tuần cuối kỳ, cột Tổng tính cả kỳ */
import { TEAMN, dm } from '../../lib/mktEngine'
import MktCard from '../MktCard'

const SHOWN = 6

export default function PerfLeadSources({ leads }) {
  const W = leads.weeks.slice(-SHOWN)
  const from = leads.weeks.length - W.length
  // const note = `${leads.weeks.length > SHOWN ? `Hiện ${SHOWN} tuần gần nhất; cột Tổng tính cả kỳ. ` : ''}Lead lấy từ trang Kinh doanh trên Dezon Pro, tính theo nguồn (page hoặc kênh) khách đến; chưa tách được tới từng bài.`
  const note = ''
  return (
    <MktCard icon="inbox" title="Lead theo nguồn, theo tuần" note={note}>
      <table className="mk-tbl mk-tbl-sm">
        <thead>
          <tr>
            <th>Nguồn</th>
            {W.map(w => <th key={w} className="n">{dm(w)}</th>)}
            <th className="n">Tổng</th>
          </tr>
        </thead>
        <tbody>
          {leads.rows.map(r => (
            <tr key={r.id}>
              <td>
                <div className="mk-tt">
                  {r.name}
                  {r.id !== 'other' && <small>{TEAMN[r.team] || 'Nguồn riêng'}</small>}
                </div>
              </td>
              {W.map((w, i) => <td key={w} className={`n${r.weeks[from + i] ? '' : ' mk-muted'}`}>{r.weeks[from + i] || '·'}</td>)}
              <td className="n">
                <b>{r.total}</b>
                {r.won > 0 && <div className="mk-small mk-muted">{r.won} chốt</div>}
              </td>
            </tr>
          ))}
          {leads.rows.length > 0 ? (
            <tr className="mk-perf-group">
              <td><b>Tổng</b></td>
              {W.map((w, i) => <td key={w} className="n"><b>{leads.rows.reduce((a, r) => a + r.weeks[from + i], 0)}</b></td>)}
              <td className="n"><b>{leads.total}</b></td>
            </tr>
          ) : (
            <tr>
              <td colSpan={W.length + 2} className="mk-muted mk-perf-none">Chưa có lead trong kỳ này.</td>
            </tr>
          )}
        </tbody>
      </table>
    </MktCard>
  )
}
