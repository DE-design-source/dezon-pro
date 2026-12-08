import { useEffect, useRef } from 'react'
import { HOUR_LABELS, GRID_HEIGHT, DAYCOL_ROW_HEIGHT } from '../../../data/lichData'
import { todayISO, addDays, parseISO, fmtDayMonth, hmToMin, minToHM, minToTop } from '../lib/lichDate'
import Avatar from './Avatar'

const MIN_COL = 150 // cột hẹp nhất trước khi phải cuộn ngang
const GUTTER_WIDTH = 52
const DOW_LONG = ['Chủ nhật', 'Thứ Hai', 'Thứ Ba', 'Thứ Tư', 'Thứ Năm', 'Thứ Sáu', 'Thứ Bảy']
const clampMin = m => Math.min(24 * 60, Math.max(0, m))
const px = m => minToTop(clampMin(m))

/* Một khung bận: busy() chỉ trả khung giờ, không trả tiêu đề sự kiện của người khác */
function Block({ color, start, end }) {
  const top = px(start)
  const height = Math.max(18, px(end) - top)
  const label = start <= 0 && end >= 24 * 60 ? 'Cả ngày' : minToHM(start) + ' - ' + minToHM(end)
  return (
    <div className={`lc-gs-block${height < 34 ? ' compact' : ''}`} style={{ '--ev-c': color, '--ev-tint': color.startsWith('#') ? color + '22' : 'var(--primary-tint)', top, height }} title={'Bận · ' + label}>
      <span className="lc-t">Bận</span>
      <span className="lc-s">{label}</span>
    </div>
  )
}

/* Khung bận của 1 người trong ngày đang xem, đổi sang phút */
export function busyBlocks(list) {
  return (list || []).map(b => (b.allDay || !b.start
    ? { start: 0, end: 24 * 60 }
    : { start: hmToMin(b.start), end: b.end ? hmToMin(b.end) : 24 * 60 }))
}

/*
 * Bảng so lịch bên cạnh modal "Tạo sự kiện": mỗi cột là một người (mình + khách mời),
 * hiện giờ bận trong ngày đang chọn (lấy từ busy()) và tô khung giờ của sự kiện sắp tạo.
 * busyByUser = { userId: [{ date, start, end, allDay }] } ; startMin / endMin = khung giờ đang chọn (phút).
 */
export default function GuestSchedulePanel({ date, onDate, host, guests, busyByUser, startMin, endMin, conflict, loading, error, onRetry }) {
  const scrollRef = useRef(null)

  /* Cuộn tới khung giờ đang chọn mỗi khi đổi giờ / ngày / khách */
  useEffect(() => {
    if (scrollRef.current) scrollRef.current.scrollTop = Math.max(0, px(startMin) - DAYCOL_ROW_HEIGHT)
  }, [startMin, date, guests.length])

  const people = [host, ...guests].map(p => ({
    ...p,
    key: p.userId || 'ext:' + p.name,
    note: p === host ? '' : p.external ? 'Khách bên ngoài' : 'Chỉ hiện giờ bận',
    blocks: p.userId && busyByUser ? busyBlocks(busyByUser[p.userId]) : [],
  }))
  const bandTop = px(startMin)
  const bandHeight = px(endMin) - bandTop
  const today = todayISO()
  const dow = date ? DOW_LONG[parseISO(date).getDay()] : ''
  const dateLabel = date ? (date === today ? 'Hôm nay, ' : dow + ', ') + fmtDayMonth(date) + '/' + date.slice(0, 4) : ''

  return (
    // rộng cố định (CSS), không đổi theo số khách; các cột chia đều, nhiều người quá thì cuộn ngang
    <div className="lc-gs-panel">
      <div className="lc-gs-head">
        <button type="button" className="lc-cal-today-btn" onClick={() => onDate(today)}>Hôm nay</button>
        <button type="button" className="lc-cal-icon-btn" title="Ngày trước" aria-label="Ngày trước" onClick={() => onDate(addDays(date, -1))}><svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.4" strokeLinecap="round" strokeLinejoin="round"><path d="M15 18l-6-6 6-6" /></svg></button>
        <button type="button" className="lc-cal-icon-btn" title="Ngày sau" aria-label="Ngày sau" onClick={() => onDate(addDays(date, 1))}><svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.4" strokeLinecap="round" strokeLinejoin="round"><path d="M9 18l6-6-6-6" /></svg></button>
        <span className="lc-gs-date">{dateLabel}</span>
      </div>
      <div className="lc-gs-scroll" ref={scrollRef}>
        <div style={{ minWidth: GUTTER_WIDTH + people.length * MIN_COL }}>
          <div className="lc-gs-people">
            <div className="lc-gs-gutter">GMT+7</div>
            {people.map(p => (
              <div key={p.key} className="lc-gs-person">
                <Avatar person={p} />
                <span className="lc-name">{p.name}</span>
                {p.note && <span className="lc-note">{p.note}</span>}
              </div>
            ))}
          </div>
          <div className="lc-gs-grid" style={{ height: GRID_HEIGHT }}>
            <div className="lc-gs-gutter">
              {HOUR_LABELS.map(([top, label]) => <span key={label} style={{ top }}>{label}</span>)}
            </div>
            <div className="lc-gs-cols">
              {bandHeight > 0 && <div className={`lc-gs-band${conflict ? ' conflict' : ''}`} style={{ top: bandTop, height: bandHeight }} />}
              {people.map(p => (
                <div key={p.key} className="lc-gs-col">
                  {p.blocks.map((b, i) => <Block key={i} color={p.color || 'var(--primary)'} start={b.start} end={b.end} />)}
                </div>
              ))}
            </div>
          </div>
        </div>
      </div>
      <div className="lc-gs-foot">
        {error ? (
          <span className="lc-gs-err">Không tải được lịch bận. <button type="button" onClick={onRetry}>Thử lại</button></span>
        ) : loading ? (
          <span>Đang tải lịch bận…</span>
        ) : (
          <><i className={conflict ? 'conflict' : ''} />{conflict ? 'Khung giờ đang chọn trùng giờ bận của khách' : 'Khung giờ sự kiện đang chọn'}</>
        )}
      </div>
    </div>
  )
}
