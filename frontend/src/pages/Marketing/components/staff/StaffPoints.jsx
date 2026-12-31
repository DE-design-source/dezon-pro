/* Hệ số quy đổi: điểm (kpi = useMktTargets) và giờ chuẩn (items = useMktItems) lưu ở máy chủ; riêng điểm Buổi quay còn là bản trong trình
   duyệt, khoá theo locked. onPoint(loại, số) ghi vào bản trong trình duyệt */
import { TYPES } from '../../lib/mktEngine'
import MktCard from '../MktCard'
import MktNumCell from '../MktNumCell'

export default function StaffPoints({ settings, kpi, items, locked, onPoint, onPointsSaved, say }) {
  return (
    <MktCard icon="sliders" title="Hệ số quy đổi">
      <table className="mk-tbl mk-tbl-sm">
        <thead>
          <tr><th>Loại task</th><th className="n">Điểm</th><th className="n">Giờ chuẩn</th></tr>
        </thead>
        <tbody>
          {Object.entries(TYPES).map(([k, v]) => (
            <tr key={k}>
              <td>{v}</td>
              <td className="n">
                {k === 'quay' ? (
                  <input
                    type="number" min="0" step="0.5" aria-label={`Điểm ${v}`}
                    value={settings.k[k]} disabled={locked}
                    onChange={e => onPoint(k, +e.target.value || 0)}
                  />
                ) : kpi.data ? (
                  <MktNumCell
                    half label={`Điểm ${v}`} value={kpi.data.points[k]} disabled={!kpi.data.canEdit} say={say}
                    onSave={(value, was) => kpi.save({ kind: 'points', type: k, value, was, month: kpi.data.month }).then(() => { onPoint(k, value); onPointsSaved() })}
                  />
                ) : kpi.status === 'error' ? '—' : '…'}
              </td>
              <td className="n">
                {items.data ? (
                  <MktNumCell
                    half name="Giờ chuẩn" label={`Giờ chuẩn ${v}`} value={items.data.hours[k]} disabled={!items.data.canEdit} say={say}
                    onSave={(value, was) => items.setHour(k, value, was)}
                  />
                ) : items.error ? '—' : '…'}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </MktCard>
  )
}
