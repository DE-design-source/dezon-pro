import { TicketInfo } from './TicketPane'
import TicketComments from './TicketComments'
import { SplitHandle, useColumnSplit } from '../../../components/ui/ColumnSplitHandle'

/* Tab "Yêu cầu" (phương án A): 2 cột Thông tin yêu cầu | Bình luận, mỗi cột tự cuộn, ô viết bình luận nằm cố định dưới cột phải. */
export default function TicketRequestView({ ticket, commentRev, canAssign, staff, onAssign }) {
  const split = useColumnSplit()
  return (
    <div className="it-rq it-rq-split" ref={split.ref} style={split.style}>
      <div className="it-rq-scroll"><TicketInfo ticket={ticket} canAssign={canAssign} staff={staff} onAssign={onAssign} /></div>
      <SplitHandle split={split} className="it-rq-h" />
      <div className="it-rq-cm">
        <TicketComments ticketId={ticket.id} rev={commentRev} />
      </div>
    </div>
  )
}
