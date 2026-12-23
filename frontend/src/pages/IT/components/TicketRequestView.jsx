import { useState } from 'react'
import { TicketInfo } from './TicketPane'
import TicketComments from './TicketComments'

/* Khối "Yêu cầu" dùng cho 3 phương án bố cục trang IT:
   - split: 2 cột Thông tin | Bình luận (phương án A - tab Yêu cầu).
   - tabs: 2 tab Thông tin / Bình luận, cao hết khung (phương án B cột trái, C drawer). */
export default function TicketRequestView({ ticket, commentRev, mode = 'split', onClose }) {
  const [tab, setTab] = useState('info')
  const [cmCount, setCmCount] = useState(null)

  if (mode === 'split') {
    return (
      <div className="it-rq it-rq-split">
        <div className="it-rq-scroll"><TicketInfo ticket={ticket} /></div>
        <div className="it-rq-cm">
          <TicketComments ticketId={ticket.id} rev={commentRev} onCount={setCmCount} />
        </div>
      </div>
    )
  }

  return (
    <div className="it-rq it-rq-tabbed">
      <div className="it-rq-tabs" role="tablist" aria-label="Thông tin và bình luận">
        <button type="button" role="tab" aria-selected={tab === 'info'} className={tab === 'info' ? 'on' : ''} onClick={() => setTab('info')}>Thông tin</button>
        <button type="button" role="tab" aria-selected={tab === 'comments'} className={tab === 'comments' ? 'on' : ''} onClick={() => setTab('comments')}>
          Bình luận{cmCount > 0 && <small>{cmCount}</small>}
        </button>
        {onClose && <button type="button" className="it-rq-x" onClick={onClose} title="Đóng thông tin yêu cầu" aria-label="Đóng thông tin yêu cầu">✕</button>}
      </div>
      <div className="it-rq-pane it-rq-scroll" hidden={tab !== 'info'}><TicketInfo ticket={ticket} /></div>
      <div className="it-rq-pane it-rq-cm" hidden={tab !== 'comments'}>
        <TicketComments ticketId={ticket.id} rev={commentRev} onCount={setCmCount} />
      </div>
    </div>
  )
}
