import { TicketInfo } from './TicketPane'
import TicketComments from './TicketComments'

/* Tab "Yêu cầu" (phương án A): 2 cột Thông tin yêu cầu | Bình luận, mỗi cột tự cuộn, ô viết bình luận nằm cố định dưới cột phải. */
export default function TicketRequestView({ ticket, commentRev, canAssign, staff, onAssign }) {
  return (
    <div className="it-rq it-rq-split">
      <div className="it-rq-scroll"><TicketInfo ticket={ticket} canAssign={canAssign} staff={staff} onAssign={onAssign} /></div>
      <div className="it-rq-cm">
        <TicketComments ticketId={ticket.id} rev={commentRev} />
      </div>
    </div>
  )
}
