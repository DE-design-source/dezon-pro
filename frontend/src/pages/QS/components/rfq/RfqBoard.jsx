import { useEffect, useRef, useState } from 'react'
import Icon from '../../../../components/ui/Icon'
import { fmtDate } from '../../lib/format.js'
import { useQsStore } from '../../state/store'
import { COLS, bySupplier, canMove, vnd } from './rfqModel'

/* Bảng Kanban theo trạng thái (dáng bảng Pipeline của Kinh doanh, màu theo QS).
   Props: cards (đã lọc), statusF ('' = mọi cột), canPrice, canEdit, drag {kind: 'proj' | 'rfq', id, card?} | null, onDrag(drag | null), onMove(card, trạng thái), onOpen(card) */
export default function RfqBoard({ cards, statusF, canPrice, canEdit, drag, onDrag, onMove, onOpen }) {
  const kan = useRef(null)
  const [hover, setHover] = useState('')
  useEffect(() => { if (!drag) setHover('') }, [drag])
  const cols = statusF ? COLS.filter(c => c.key === statusF) : COLS
  return (
    <>
      <div className="qsrq-kan" ref={kan}>
        {cols.map(col => {
          const items = cards.filter(c => c.status === col.key)
          const priced = items.filter(c => c.total != null)
          const ok = !!drag && (drag.kind === 'proj' ? col.key === 'sent' : canMove(drag.card, col.key))
          const over = e => {
            if (!ok || drag.kind !== 'rfq') return   // thẻ dự án: cả vùng phải nhận thả (QuoteRequestTab)
            e.preventDefault(); e.dataTransfer.dropEffect = 'move'
            if (hover !== col.key) setHover(col.key)
          }
          const drop = e => {
            if (!ok || drag.kind !== 'rfq') return
            e.preventDefault(); e.stopPropagation()
            const c = drag.card
            onDrag(null)
            onMove(c, col.key)
          }
          return (
            <section key={col.key} className={'qsrq-col' + (ok ? ' can' : '') + (hover === col.key ? ' over' : '')} style={{ '--lane': col.color }} aria-label={col.label}
              onDragOver={over} onDrop={drop} onDragLeave={e => { if (!e.currentTarget.contains(e.relatedTarget)) setHover(h => (h === col.key ? '' : h)) }}>
              <div className="qsrq-head tint">
                <div className="qsrq-head-t"><i /><span>{col.label}</span><b>{items.length}</b></div>
                <small>{!canPrice ? items.length + ' yêu cầu' : priced.length ? 'Tổng ' + vnd(priced.reduce((s, c) => s + Number(c.total), 0)) : 'Chưa có giá'}</small>
              </div>
              <div className="qsrq-body">
                {!items.length && <div className="qsrq-drop">{col.key === 'sent' ? 'Kéo dự án vào đây để gửi yêu cầu' : col.key === 'quoted' ? 'Nhà cung cấp gửi báo giá thì thẻ tự sang đây' : 'Kéo thẻ vào đây'}</div>}
                {items.map(c => (
                  <RfqCard key={c.id} c={c} canPrice={canPrice} canDrag={canEdit} dragging={!!drag && drag.kind === 'rfq' && drag.id === c.id}
                    onDragStart={() => onDrag({ kind: 'rfq', id: c.id, card: c })} onDragEnd={() => onDrag(null)} onOpen={() => onOpen(c)} />
                ))}
              </div>
            </section>
          )
        })}
      </div>
      <HScroll target={kan} dep={cols.length} />
    </>
  )
}

/* Thẻ Từ chối: lý do chiếm chỗ dòng giá (2 dòng chữ), giá đã báo nếu có thì thay chỗ hạn trả lời để mọi thẻ cao bằng nhau */
function RfqCard({ c, canPrice, canDrag, dragging, onDragStart, onDragEnd, onOpen }) {
  const off = c.status === 'rejected', price = canPrice && c.total != null, vat = Number(c.vatPct) ? 'gồm VAT' : 'chưa có VAT'
  const why = (bySupplier(c) ? 'Nhà cung cấp từ chối' : 'Bên mình đóng') + (c.closeReason ? ': ' + c.closeReason : '')
  return (
    <article className={'qsrq-card qsrq-req' + (dragging ? ' dragging' : '')} role="button" tabIndex={0} draggable={canDrag}
      aria-label={'Yêu cầu báo giá gửi ' + c.supplierName + ', dự án ' + c.projectName}
      onClick={onOpen} onKeyDown={e => { if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); onOpen() } }}
      onDragStart={e => { e.dataTransfer.setData('text/plain', String(c.id)); e.dataTransfer.effectAllowed = 'move'; onDragStart() }} onDragEnd={onDragEnd}>
      <b className="qsrq-nm" title={c.supplierName}>{c.supplierName}</b>
      <span className="qsrq-pj" title={c.projectName + ' (' + c.projectCode + ')'}><Icon name="folder" size={14} />{c.projectName || c.projectCode}</span>
      <div className="qsrq-meta">
        <span><Icon name="layers" size={14} />{c.itemCount} dòng</span>
        {off && price ? <span className="gia" title={'Giá đã báo, ' + vat}>{vnd(c.total)}</span>
          : <span className={c.late ? 'late' : ''}><Icon name="clock" size={14} />{c.deadline ? 'Hạn ' + fmtDate(c.deadline) : 'Không đặt hạn'}</span>}
      </div>
      <div className="qsrq-mid">
        {!off && price && <div className="qsrq-total">{vnd(c.total)}<small>{vat}</small></div>}
        {off && <p className="qsrq-why" title={why}>{why}</p>}
      </div>
      <div className="qsrq-foot">
        <RfqTags c={c} />
        <span className="by" title={'Người gửi: ' + (c.createdByName || '—')}>{fmtDate(c.createdAt)}</span>
      </div>
    </article>
  )
}

/* Nhãn phụ của yêu cầu: báo giá mới chưa xem, trễ hạn, đã xem / chưa xem, ngày trả lời */
export function RfqTags({ c }) {
  const moi = useQsStore(s => s.rfqUnread.indexOf(String(c.id)) >= 0)
  return (
    <span className="qsrq-tags">
      {moi && <span className="qsrq-tag moi" title="Báo giá mới, chưa mở xem">Mới</span>}
      {c.late && <span className="qsrq-tag late">Trễ hạn</span>}
      {c.quotedAt ? <span className="qsrq-tag ok">Báo giá {fmtDate(c.quotedAt)}</span>
        : c.status === 'sent' ? <span className={'qsrq-tag' + (c.viewedAt ? ' sent' : '')}>{c.viewedAt ? 'Đã xem ' + fmtDate(c.viewedAt) : 'Chưa xem'}</span> : null}
    </span>
  )
}

/* Thanh cuộn ngang ở đáy bảng, chỉ hiện khi các cột không vừa bề ngang */
function HScroll({ target, dep }) {
  const track = useRef(null)
  const [hs, setHs] = useState({ ratio: 1, pos: 0 })
  useEffect(() => {
    const k = target.current
    if (!k) return undefined
    const upd = () => {
      if (!k.clientWidth) return   // tab đang ẩn
      const max = k.scrollWidth - k.clientWidth
      const ratio = Math.min(1, k.clientWidth / k.scrollWidth), pos = max > 0 ? k.scrollLeft / max : 0
      setHs(h => (h.ratio === ratio && h.pos === pos ? h : { ratio, pos }))
    }
    upd()
    k.addEventListener('scroll', upd)
    const ro = new ResizeObserver(upd)
    ro.observe(k)
    return () => { k.removeEventListener('scroll', upd); ro.disconnect() }
  }, [target, dep])
  if (hs.ratio > 0.995) return null
  const step = d => { const k = target.current; if (k) k.scrollBy({ left: d * k.clientWidth * 0.6, behavior: 'smooth' }) }
  /* Vùng QS thu nhỏ .75: đổi quãng chuột (px màn hình) sang px của vùng trước khi nhân tỉ lệ */
  function grab(e) {
    e.preventDefault(); e.stopPropagation()
    const k = target.current, t = track.current, el = e.currentTarget
    if (!k || !t) return
    const z = t.getBoundingClientRect().width / t.offsetWidth || 1
    const x0 = e.clientX, left0 = k.scrollLeft, f = k.scrollWidth / t.clientWidth
    el.setPointerCapture(e.pointerId)
    const move = ev => { k.scrollLeft = left0 + (ev.clientX - x0) / z * f }
    const up = () => { el.removeEventListener('pointermove', move); el.removeEventListener('pointerup', up); el.removeEventListener('pointercancel', up) }
    el.addEventListener('pointermove', move)
    el.addEventListener('pointerup', up)
    el.addEventListener('pointercancel', up)
  }
  function jump(e) {
    const k = target.current, r = track.current.getBoundingClientRect()
    k.scrollTo({ left: Math.max(0, (e.clientX - r.left) / r.width - hs.ratio / 2) * k.scrollWidth, behavior: 'smooth' })
  }
  return (
    <div className="qsrq-hs" role="group" aria-label="Cuộn ngang các cột trạng thái">
      <button type="button" disabled={hs.pos <= 0.002} title="Cuộn sang trái" aria-label="Cuộn sang trái" onClick={() => step(-1)}><Icon name="arrowLeft" size={16} /></button>
      <div className="qsrq-hs-t" ref={track} onPointerDown={jump}>
        <div className="qsrq-hs-b" style={{ width: hs.ratio * 100 + '%', left: hs.pos * (1 - hs.ratio) * 100 + '%' }} onPointerDown={grab} />
      </div>
      <button type="button" disabled={hs.pos >= 0.998} title="Cuộn sang phải" aria-label="Cuộn sang phải" onClick={() => step(1)}><Icon name="arrowRight" size={16} /></button>
    </div>
  )
}
