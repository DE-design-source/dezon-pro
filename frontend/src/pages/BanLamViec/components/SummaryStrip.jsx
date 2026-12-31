import Icon from '../../../components/ui/Icon'
import { WIDGETS, groupSources } from '../model'

const METRICS = [
  { key: 'assignedShown', label: 'Việc phụ trách', icon: 'list', tone: 'accent', sources: WIDGETS.tasks.sources },
  { key: 'overdueShown', label: 'Quá hạn', icon: 'clock', tone: 'danger', sources: WIDGETS.tasks.sources },
  { key: 'approvalsShown', label: 'Chờ xử lý', icon: 'shield', tone: 'finance', sources: WIDGETS.approvals.sources },
]

export default function SummaryStrip({ data, requestInbox }) {
  const inboxReady = !!requestInbox && requestInbox.status === 'ready'
  const inboxCount = inboxReady && Array.isArray(requestInbox.items) ? requestInbox.items.length : 0
  const available = METRICS
    .map(metric => ({ ...metric, group: groupSources(data, metric.sources) }))
    .filter(m => m.group.allowed || (m.key === 'approvalsShown' && inboxReady))
  if (!available.length) return null
  return (
    <section className="blv-metrics" aria-label="Tóm tắt công việc">
      {available.map(m => {
        let value = data.summary?.[m.key]
        if (m.key === 'approvalsShown' && inboxReady) value = (Number.isFinite(value) ? value : 0) + inboxCount
        const hasValue = Number.isFinite(value) && (value !== 0 || m.group.emptySafe || (m.key === 'approvalsShown' && inboxReady))
        return (
          <div key={m.key} className={`blv-bstat tone-${m.tone}`}>
            <span className={`blv-metric-icon tone-${m.tone}`}><Icon name={m.icon} size={16} /></span>
            <span className="blv-bstat-label">{m.label}</span>
            <strong aria-hidden={!hasValue || undefined}>{hasValue ? value : '—'}</strong>
            {!hasValue || !m.group.emptySafe ? (
              <span className="blv-bstat-note">{hasValue ? 'Đã tải một phần' : 'Chưa đủ dữ liệu'}</span>
            ) : null}
          </div>
        )
      })}
      {[
        { label: 'Hoàn thành tuần này', icon: 'checkCircle', tone: 'success' },
        { label: 'Ngày công tháng này', icon: 'clock', tone: 'attendance' },
        { label: 'Ngày phép còn lại', icon: 'sun', tone: 'finance' },
      ].map(m => (
        <div key={m.label} className={`blv-bstat tone-${m.tone}`}>
          <span className={`blv-metric-icon tone-${m.tone}`}><Icon name={m.icon} size={16} /></span>
          <span className="blv-bstat-label">{m.label}</span>
          <strong aria-hidden="true">—</strong>
          <span className="blv-bstat-note">Chưa có dữ liệu tổng hợp</span>
        </div>
      ))}
    </section>
  )
}
