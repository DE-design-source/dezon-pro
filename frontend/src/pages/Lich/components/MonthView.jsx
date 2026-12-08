import { parseISO, sameMonth, hmToMin } from '../lib/lichDate'
import { eventColor, evDay, evKey, isPast } from '../useCalendar'

const DOW = ['CN', 'T2', 'T3', 'T4', 'T5', 'T6', 'T7']
const MAX_CHIPS = 3
const byTime = (a, b) => (a.allDay === b.allDay ? 0 : a.allDay ? -1 : 1) || hmToMin(a.start) - hmToMin(b.start)

/* Lưới Tháng: days = 42 ngày ISO (6 tuần, bắt đầu CN), anchor = ngày trong tháng đang xem. Bấm ô -> xem ngày đó, bấm sự kiện -> chi tiết */
export default function MonthView({ hidden, days, anchor, today, now, events, onGotoDay, onOpenDetail }) {
  return (
    <div className="lc-cal-mo" style={{ display: hidden ? 'none' : 'flex' }}>
      <div className="lc-cal-mo-head">
        {DOW.map(d => <div key={d}>{d}</div>)}
      </div>
      <div className="lc-cal-month-grid" style={{ flex: 1, display: 'grid', gridTemplateColumns: 'repeat(7,1fr)', gridTemplateRows: 'repeat(6,1fr)', overflowY: 'auto' }}>
        {days.map((d, i) => {
          const list = events.filter(ev => evDay(ev) === d).sort(byTime)
          const shown = list.length > MAX_CHIPS + 1 ? list.slice(0, MAX_CHIPS) : list
          const more = list.length - shown.length
          return (
            <div
              key={d}
              className={`lc-cal-month-cell${sameMonth(d, anchor) ? '' : ' muted'}${d === today ? ' today' : ''}${i % 7 === 0 || i % 7 === 6 ? ' weekend' : ''}`}
              title={'Xem ngày ' + parseISO(d).getDate()}
              onClick={() => onGotoDay(d)}
            >
              <div className="lc-cmc-date">{parseISO(d).getDate()}</div>
              {list.length > 0 && (
                <div className="lc-cmc-events">
                  {shown.map(ev => (
                    <button type="button" key={evKey(ev)} data-evkey={evKey(ev)} className={`lc-cmc-chip${ev.source === 'sales' ? ' sales' : ''}${isPast(ev, now) ? ' past' : ''}`} style={{ '--chip-c': eventColor(ev) }}
                      title={(ev.allDay || !ev.start ? '' : ev.start + ' ') + ev.title}
                      onClick={e => { e.stopPropagation(); onOpenDetail(ev, e.currentTarget.getBoundingClientRect()) }}>
                      {!ev.allDay && ev.start && <span className="lc-cmc-time">{ev.start}</span>}
                      {ev.title}
                    </button>
                  ))}
                  {more > 0 && <div className="lc-cmc-more">+{more} khác</div>}
                </div>
              )}
            </div>
          )
        })}
      </div>
    </div>
  )
}
