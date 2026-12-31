/* Thành phần trình bày dùng chung trong trang Bàn làm việc. */
import { Link } from 'react-router-dom'
import Icon from '../../../components/ui/Icon'
import StatusView from '../../QS/components/common/StatusView'
import { PRIORITY_LABELS, SOURCE_LABELS, groupSources, sanitizeDestination, sourceStateOf } from '../model'

export function DestLink({ dest, className = 'blv-link', children, onNavigate }) {
  const d = sanitizeDestination(dest)
  if (!d) return null
  const label = children || <>{d.label}<Icon name="chevron" size={13} /></>
  if (onNavigate) {
    return (
      <button type="button" className={className} onClick={e => { e.preventDefault(); onNavigate(d) }} title={d.kind === 'record' ? 'Mở hồ sơ nguồn' : 'Mở trang nguồn'}>
        {label}
      </button>
    )
  }
  return <Link to={d.path} className={className} title={d.kind === 'record' ? 'Mở hồ sơ nguồn' : 'Mở trang nguồn'}>{label}</Link>
}

export function StatusChip({ tone = 'muted', children }) {
  return <span className={`blv-chip tone-${tone}`}>{children}</span>
}

export function PriorityChip({ priority }) {
  const p = PRIORITY_LABELS[priority] ? priority : 'low'
  return <span className={`blv-priority ${p}`}>{PRIORITY_LABELS[p]}</span>
}

export function WidgetCard({ id, title, icon, tone = 'accent', sub, actions, children, footer }) {
  const titleId = id ? `blv-wt-${id}` : undefined
  return (
    <section className={`blv-w${id ? ' blv-w-' + id : ''}`} aria-labelledby={titleId}>
      <div className="blv-w-head">
        <span className={`blv-w-ico tone-${tone}`}><Icon name={icon || 'grid'} size={16} /></span>
        <div className="blv-w-titles">
          <h3 id={titleId} className="blv-w-title">{title}</h3>
          {sub ? <div className="blv-w-sub">{sub}</div> : null}
        </div>
        {actions ? <div className="blv-w-actions">{actions}</div> : null}
      </div>
      <div className="blv-w-body">{children}</div>
      {footer ? <div className="blv-w-foot">{footer}</div> : null}
    </section>
  )
}

export function WidgetState({ kind, title, message, onRetry, children }) {
  return (
    <div className="blv-state">
      <StatusView kind={kind} title={title} message={message} onRetry={onRetry}>{children}</StatusView>
    </div>
  )
}

function sourceStateText(st) {
  if (st.state === 'forbidden') return 'Không có quyền xem'
  return 'Lỗi nguồn'
}

export function SourceStatus({ overview, keys, onRetry, refreshing = false, busyText = 'Đang tải lại…' }) {
  const g = groupSources(overview, keys)
  const visible = (keys || []).filter(key => sourceStateOf(overview, key).state === 'error')
  const showRetry = !!onRetry && g.errorKeys.length > 0
  if (!visible.length && !showRetry) return null
  return (
    <div className="blv-srcbar">
      {visible.length ? <div className="blv-src-list">
        {visible.map(key => {
          const st = sourceStateOf(overview, key)
          return (
            <span key={key} className={`blv-src ${st.state}`} title={`${SOURCE_LABELS[key] || key}: ${sourceStateText(st)}`}>
              <i aria-hidden="true" />{SOURCE_LABELS[key] || key}: {sourceStateText(st)}
            </span>
          )
        })}
      </div> : null}
      {showRetry ? (
        <button type="button" className="blv-link blv-src-retry" disabled={refreshing} onClick={onRetry}>
          {refreshing ? busyText : 'Thử lại'}
        </button>
      ) : null}
    </div>
  )
}

export function SourceDestinations({ overview, keys }) {
  const data = overview || {}
  const dests = data.sourceDestinations && typeof data.sourceDestinations === 'object' ? data.sourceDestinations : {}
  const list = (keys || [])
    .filter(key => sourceStateOf(overview, key).state === 'ok')
    .map(key => ({ key, dest: sanitizeDestination(dests[key]) }))
    .filter(x => x.dest)
  if (!list.length) return null
  return (
    <div className="blv-foot-dests">
      {list.map(({ key, dest }) => (
        <DestLink key={key} dest={dest} className="blv-link blv-foot-link">
          {dest.label}<Icon name="chevron" size={13} />
        </DestLink>
      ))}
    </div>
  )
}

export function WidgetSources({ overview, keys, onRetry, refreshing, includeDestinations = false }) {
  const g = groupSources(overview, keys)
  const hasIssue = g.errorKeys.length > 0
  const dests = overview && overview.sourceDestinations && typeof overview.sourceDestinations === 'object' ? overview.sourceDestinations : {}
  const hasDest = includeDestinations && (keys || []).some(key => sourceStateOf(overview, key).state === 'ok' && sanitizeDestination(dests[key]))
  if (!hasIssue && !hasDest) return null
  return (
    <div className="blv-foot-row">
      {hasIssue ? <SourceStatus overview={overview} keys={keys} onRetry={onRetry} refreshing={refreshing} /> : null}
      {includeDestinations ? <SourceDestinations overview={overview} keys={keys} /> : null}
    </div>
  )
}

export function ListEmpty({ completeText, group, onRetry }) {
  if (group.okKeys.length === 0) {
    if (group.errorKeys.length > 0) {
      return <WidgetState kind="error" title="Không tải được nguồn" message="Không tải được dữ liệu." onRetry={onRetry} />
    }
    return <WidgetState kind="forbidden" title="Không có quyền xem" />
  }
  const title = completeText || 'Chưa có mục nào'
  return (
    <div className="blv-list-empty">
      <Icon name="inbox" size={18} />
      <div>
        <strong>{title}</strong>

      </div>
    </div>
  )
}
