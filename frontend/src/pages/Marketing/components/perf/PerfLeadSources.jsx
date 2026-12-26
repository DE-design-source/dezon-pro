/* Lead theo nguồn, theo tuần (chưa có số liệu). R = kỳ xem {from, to}; hiện tối đa 6 tuần cuối kỳ */
import { addD, dm, monday, parseDate, ymd } from '../../lib/mktEngine'
import PerfCard from './PerfCard'

export default function PerfLeadSources({ R }) {
  const wk = []
  for (let m = monday(parseDate(R.from)); ymd(m) <= R.to; m = addD(m, 7)) wk.push(ymd(m))
  const W = wk.slice(-6)

  return (
    <PerfCard icon="inbox" title="Lead theo nguồn, theo tuần" note="Lead lấy từ trang Kinh doanh trên Dezon Pro, tính theo nguồn (page hoặc kênh) khách đến; chưa tách được tới từng bài.">
      <table className="mk-tbl mk-perf-sm">
        <thead>
          <tr>
            <th>Nguồn</th>
            {W.map(w => <th key={w} className="n">{dm(w)}</th>)}
            <th className="n">Tổng</th>
          </tr>
        </thead>
        <tbody>
          <tr>
            <td colSpan={W.length + 2} className="mk-muted mk-perf-none">Chưa có số liệu lead.</td>
          </tr>
        </tbody>
      </table>
    </PerfCard>
  )
}
