/* KPI theo page và buổi quay theo team; lead bật "Sửa KPI tháng" thì ô thành ô nhập.
   d = dữ liệu /marketing/performance; R = kỳ xem {from, to}; lead = được sửa; kpi = useMktTargets; onSaved = tải lại số sau khi lưu */
import { TEAMN, TYPES, datesInRange, dim } from '../../lib/mktEngine'
import MktNumCell from '../MktNumCell'
import PerfCard from './PerfCard'

const KINDS = ['post', 'video', 'long']
const barTone = r => (r >= 1 ? 'var(--mk-ok)' : r >= 0.7 ? 'var(--mk-warn)' : 'var(--mk-bad)')

function Progress({ done, target, unit = '', month, width, tone }) {
  return (
    <>
      <div className="mk-perf-prog">
        <span><b>{done}</b> / {target}{unit}</span>
        {month != null && <span className="mk-muted">(tháng: {month})</span>}
      </div>
      <div className="mk-bar"><i style={{ width: `${width}%`, background: tone }} /></div>
    </>
  )
}

export default function PerfPageKpi({ d, R, lead, editing, onEditing, kpi, onSaved, say }) {
  const ke = lead && editing
  const oneMonth = R.from.slice(0, 7) === R.to.slice(0, 7)
  const part = d.months < 0.999 || !oneMonth
  const saveKpi = (kind, subject, type) => (value, was) => kpi.save({ kind, subject, type, value, was, month: kpi.data.month }).then(onSaved)

  const actions = lead && (
    <button type="button" className={`mk-btn sm${ke ? ' pri' : ''}`} onClick={() => onEditing(!editing)}>
      {ke ? 'Xong' : 'Sửa KPI tháng'}
    </button>
  )
  const note = (
    <>
      {ke && kpi.stale && <span className="mk-late">Chưa cập nhật được, đang hiện số cũ: {kpi.stale} </span>}
      {ke
        ? kpi.data && `Áp dụng từ tháng ${+kpi.data.month.slice(5)}/${kpi.data.month.slice(0, 4)}, các tháng trước giữ nguyên.`
        : !part
        ? 'KPI tháng của từng page.'
        : oneMonth
          ? `KPI tháng chia theo số ngày của kỳ đang xem (${datesInRange(R).length}/${dim(R.from)} ngày), làm tròn.`
          : 'KPI của các tháng trong kỳ cộng lại, tháng không trọn thì chia theo số ngày, làm tròn.'}
    </>
  )

  return (
    <PerfCard icon="target" title="KPI theo page" actions={actions} note={note}>
      <table className="mk-tbl mk-perf-sm mk-perf-kpi">
        <thead>
          <tr>
            <th>Page</th>
            <th>Post</th>
            <th>Video ngắn</th>
            <th>Video dài</th>
          </tr>
        </thead>
        <tbody>
          {ke && !kpi.data && (
            <tr>
              <td colSpan={4} className="mk-muted">
                {kpi.status !== 'error' ? 'Đang tải KPI…' : <>Không tải được KPI: {kpi.error} <button type="button" className="mk-btn sm" onClick={() => kpi.reload(false)}>Thử lại</button></>}
              </td>
            </tr>
          )}
          {ke && kpi.data && kpi.data.pages.map(p => (
            <tr key={p.id}>
              <td>{p.name}</td>
              {KINDS.map(ty => (
                <td key={ty}>
                  <MktNumCell className="mk-kp-in" label={`KPI ${p.name} ${TYPES[ty]}`} value={p[ty]} disabled={!kpi.data.canEdit} onSave={saveKpi('page_kpi', p.id, ty)} say={say} />
                </td>
              ))}
            </tr>
          ))}
          {!ke && d.pages.map(p => (
            <tr key={p.id}>
              <td>{p.name}</td>
              {KINDS.map(ty => {
                const { done, kpi: month, target } = p[ty]
                if (!target) return <td key={ty} className="mk-muted mk-small">{done ? `${done} (không KPI)` : '—'}</td>
                const ratio = done / target
                return (
                  <td key={ty}>
                    <Progress done={done} target={target} month={part ? month : null} width={Math.min(100, ratio * 100)} tone={barTone(ratio)} />
                  </td>
                )
              })}
            </tr>
          ))}
          {!d.pages.length && <tr><td colSpan={4} className="mk-muted mk-perf-none">Chưa có page nào.</td></tr>}
          <tr className="mk-perf-group">
            <td colSpan={4}>
              <b>Buổi quay</b> · KPI theo team, trung bình 1 buổi/tuần
            </td>
          </tr>
          {ke && kpi.data && kpi.data.shoots.map(x => (
            <tr key={x.team}>
              <td>{TEAMN[x.team]}</td>
              <td colSpan={3}>
                <MktNumCell className="mk-kp-in" label={`KPI buổi quay ${TEAMN[x.team]}`} value={x.kpi} disabled={!kpi.data.canEdit} onSave={saveKpi('team_shoot', x.team, '')} say={say} /> buổi / tháng
              </td>
            </tr>
          ))}
          {!ke && d.shoots.map(x => (
            <tr key={x.team}>
              <td>{TEAMN[x.team]}</td>
              {x.target
                ? <td colSpan={3}><Progress done="—" target={x.target} unit=" buổi" month={part ? x.kpi : null} width={0} /></td>
                : <td colSpan={3} className="mk-muted mk-small">— (không KPI)</td>}
            </tr>
          ))}
        </tbody>
      </table>
    </PerfCard>
  )
}
