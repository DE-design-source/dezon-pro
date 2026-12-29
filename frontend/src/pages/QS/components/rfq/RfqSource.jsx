import { useEffect, useRef, useState } from 'react'
import Icon from '../../../../components/ui/Icon'
import StatusView from '../common/StatusView'
import { useMoreOnScroll } from '../common/useMoreOnScroll'

/* Cột trái "Dự án đã bóc tách": mỗi thẻ = cả một dự án đã có dòng bóc tách. Kéo thẻ sang bảng bên phải (hoặc bấm Gửi yêu cầu) để mở
   hộp gửi; chưa bấm Gửi trong hộp thì chưa tạo gì.
   Props: list [{p, n}] đã lọc, sentOf {mã dự án: số yêu cầu đã gửi} (null = chưa tải được), ready (đã đếm xong số dòng), q, vis, canSend,
          dragId, onDragStart(maDA), onDragEnd(), onSend(p) */
const STEP = 40

export default function RfqSource({ list, sentOf, ready, q, vis, canSend, dragId, onDragStart, onDragEnd, onSend }) {
  const [max, setMax] = useState(STEP)
  const more = useRef(null)
  useEffect(() => { setMax(STEP) }, [q])
  useMoreOnScroll(more, () => setMax(m => m + STEP), [max, list.length, vis])
  const shown = list.slice(0, max)
  return (
    <section className="qsrq-src" aria-label="Dự án đã bóc tách">
      <div className="qsrq-head">
        <div className="qsrq-head-t"><i /><span>Dự án đã bóc tách</span><b>{ready || list.length ? list.length : '…'}</b></div>
        <small>{canSend ? 'Kéo sang phải để gửi yêu cầu' : 'Bạn chỉ được xem yêu cầu'}</small>
      </div>
      <div className="qsrq-body">
        {!list.length && !ready && <StatusView kind="loading" message="Đang đếm dòng bóc tách…" />}
        {!list.length && ready && (
          <div className="qsrq-none">{q ? 'Không có dự án khớp "' + q + '"' : 'Chưa có dự án nào có dòng bóc tách. Thêm sản phẩm ở tab Bóc tách rồi quay lại đây.'}</div>
        )}
        {shown.map(({ p, n }) => {
          const sent = sentOf ? (sentOf[p.maDA] || 0) : null
          return (
            <article key={p.maDA} className={'qsrq-card qsrq-proj' + (dragId === p.maDA ? ' dragging' : '') + (canSend ? ' grab' : '')} draggable={canSend}
              onDragStart={e => { e.dataTransfer.setData('text/plain', p.maDA); e.dataTransfer.effectAllowed = 'move'; onDragStart(p.maDA) }} onDragEnd={onDragEnd}>
              <b className="qsrq-nm" title={p.ten || p.maDA}>{p.ten || p.maDA}</b>
              <div className="qsrq-meta">
                <span className="qsrq-ma" title={'Mã dự án ' + p.maDA}>{p.maDA}</span>
                <span><Icon name="layers" size={14} />{n} dòng</span>
              </div>
              <div className="qsrq-foot">
                <span className={'qsrq-tag' + (sent ? ' sent' : '')}>{sent == null ? 'Chưa rõ' : sent ? 'Đã gửi ' + sent + ' lần' : 'Chưa gửi'}</span>
                {canSend && <button type="button" className="qsc-btn" title={'Gửi yêu cầu báo giá cho dự án ' + (p.ten || p.maDA)} onClick={() => onSend(p)}><Icon name="send" size={13} />Gửi yêu cầu</button>}
              </div>
            </article>
          )
        })}
        {shown.length < list.length && <div ref={more} className="qsrq-more">Đang hiện {shown.length} / {list.length} dự án</div>}
      </div>
    </section>
  )
}
