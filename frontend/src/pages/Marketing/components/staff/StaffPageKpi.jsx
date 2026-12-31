/* KPI theo page và buổi quay theo team, lưu ở máy chủ (kpi = useMktTargets) */
import { TEAMN, TYPES } from '../../lib/mktEngine'
import MktCard from '../MktCard'
import MktNumCell from '../MktNumCell'

const KINDS = ['post', 'video', 'long']

export default function StaffPageKpi({ kpi, say }) {
  const d = kpi.data
  const save = body => (value, was) => kpi.save({ ...body, value, was, month: d.month })
  const note = kpi.stale && <span className="mk-late" role="status">Chưa cập nhật được KPI, điểm quy đổi, đang hiện số cũ: {kpi.stale}</span>

  return (
    <MktCard icon="target" title="KPI theo page (mỗi tháng)" note={note}>
      <table className="mk-tbl mk-tbl-sm">
        <thead>
          <tr><th>Page</th><th className="n">Post</th><th className="n">Video ngắn</th><th className="n">Video dài</th></tr>
        </thead>
        <tbody>
          {!d && (
            <tr>
              <td colSpan={4} className="mk-muted">
                {kpi.status !== 'error' ? 'Đang tải…' : <>Không tải được KPI, điểm quy đổi: {kpi.error} <button type="button" className="mk-btn sm" onClick={() => kpi.reload(false)}>Thử lại</button></>}
              </td>
            </tr>
          )}
          {d && d.pages.map(p => (
            <tr key={p.id}>
              <td>{p.name}</td>
              {KINDS.map(k => (
                <td key={k} className="n">
                  <MktNumCell label={`KPI ${p.name} ${TYPES[k]}`} value={p[k]} disabled={!d.canEdit} say={say} onSave={save({ kind: 'page_kpi', subject: p.id, type: k })} />
                </td>
              ))}
            </tr>
          ))}
          {d && !d.pages.length && <tr><td colSpan={4} className="mk-muted">Chưa có page nào.</td></tr>}
          <tr className="mk-set-group"><td colSpan={4}><b>Buổi quay mỗi tháng</b> · theo team</td></tr>
          {d && d.shoots.map(x => (
            <tr key={x.team}>
              <td>{TEAMN[x.team]}</td>
              <td className="n">
                <MktNumCell label={`KPI buổi quay ${TEAMN[x.team]}`} value={x.kpi} disabled={!d.canEdit} say={say} onSave={save({ kind: 'team_shoot', subject: x.team })} />
              </td>
              <td colSpan={2} className="mk-small mk-muted">buổi / tháng</td>
            </tr>
          ))}
        </tbody>
      </table>
    </MktCard>
  )
}
