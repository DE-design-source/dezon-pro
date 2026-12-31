/* Hàng chờ theo quyền nguồn: mở hồ sơ được server cấp. */
import { Link } from 'react-router-dom'
import Icon from '../../../components/ui/Icon'
import { approvalKindLabel, requestTypeMeta, sanitizeDestination, sourceLabel, sourceStateOf } from '../model'
import { StatusChip } from './BlvParts'

const SOURCE_ICON = { hrApprovals: 'clock', marketingReview: 'send', purchasing: 'cart', qs: 'fileText' }
const SOURCE_TONE = { hrApprovals: 'attendance', marketingReview: 'finance', purchasing: 'success', qs: 'accent' }

function requestRowMeta(r) {
  const meta = requestTypeMeta(r.type)
  const typeTitle = r.typeLabel || meta.title
  const active = r.activeStep
  const step = active ? `Bước ${active.stepNo}${active.label ? ' · ' + active.label : ''}` : 'Chờ xử lý'
  const names = active && Array.isArray(active.approvers)
    ? active.approvers.map(a => a.label || a.username || a.id).filter(Boolean).join(', ')
    : ''
  return { meta, typeTitle, text: [typeTitle, step, names].filter(Boolean).join(' · ') }
}

export default function ApprovalList({ items, overview, requestItems = [] }) {
  const list = (items || []).filter(item => sourceStateOf(overview, item.source).state === 'ok')
  const reqList = Array.isArray(requestItems) ? requestItems : []
  return (
    <>
      <div className="blv-list">
        {list.map(item => {
          const dest = sanitizeDestination(item.destination)
          const content = <>
            <span className={`blv-row-ico tone-${SOURCE_TONE[item.source] || 'accent'}`}><Icon name={SOURCE_ICON[item.source] || 'shield'} size={15} /></span>
            <span className="blv-row-main"><span className="blv-row-title">{item.title || '(không có tiêu đề)'}</span><span className="blv-row-meta">{sourceLabel(item.source)} · {approvalKindLabel(item.kind)}</span></span>
            {item.statusLabel ? <StatusChip tone="finance">{item.statusLabel}</StatusChip> : null}
            {dest ? <Icon name="chevron" size={15} /> : <span className="blv-muted blv-row-nolink">Chưa có đường mở hồ sơ</span>}
          </>
          const key = `${item.source}:${item.kind}:${item.sourceId}`
          if (dest) return <Link key={key} to={dest.path} className="blv-row blv-approval-row blv-approval-action">{content}</Link>
          return <div key={key} className="blv-row blv-approval-row">{content}</div>
        })}
        {reqList.map(r => {
          const { meta, typeTitle, text } = requestRowMeta(r)
          const to = `/ban-lam-viec?tab=requests&view=inbox&source=requests&request=${encodeURIComponent(String(r.id))}`
          return (
            <Link key={'requestsInbox:' + r.id} to={to} className="blv-row blv-approval-row blv-approval-action" data-request-id={r.id}>
              <span className={`blv-row-ico tone-${meta.tone || 'accent'}`} aria-hidden="true"><Icon name={meta.icon || 'fileText'} size={15} /></span>
              <span className="blv-row-main">
                <span className="blv-row-title">{r.title || typeTitle}</span>
                <span className="blv-row-meta">Phiếu yêu cầu · {text}</span>
              </span>
              <StatusChip tone="finance">Trong phạm vi xử lý</StatusChip>
              <Icon name="chevron" size={15} />
            </Link>
          )
        })}
      </div>
    </>
  )
}
