/* Chế độ Danh sách của tab Nhiệm vụ: mỗi nhóm một thẻ gập được, thanh đầu thẻ theo thẻ quản trị của tab QS.
   groups = [[tên nhóm, việc[]]]; collapsed = {tên nhóm: true}; grp = kiểu nhóm đang chọn (week | page | st);
   me = tài khoản đăng nhập (chỉ me bấm giờ được); opens: thuộc tính mở chi tiết bằng chuột / Enter */
import Icon from '../../../../components/ui/Icon'
import { DOW, dm, parseDate } from '../../lib/mktEngine'
import { canTime, dur, isLate, workOf } from '../../lib/taskModel'
import { PauseIcon, PlayIcon, StatusPill } from '../MktCommon'
import { LiveClock } from '../MktTimer'

const GROUP_ICON = { week: 'calendar', page: 'flag', st: 'list' }

export default function TaskList({ groups, grp, collapsed = {}, onToggle, me, runId, pageName, typeName, opens, renderPeople, onOpenTask, onStart, onPause }) {
  const hasQuickBtn = groups.some(([, items]) => items.some(t => canTime(t, me)))

  const quickBtn = t => {
    if (!canTime(t, me)) return null
    const on = t.id === runId
    const label = on ? 'Tạm dừng' : workOf(t, me).myLastAt ? 'Tiếp tục' : 'Bắt đầu làm'
    return (
      <button
        type="button" className={`mk-qb${on ? ' on' : ''}`} title={label} aria-label={`${label} ${t.title}`}
        onClick={e => { e.stopPropagation(); (on ? onPause : onStart)(t.id) }}
      >
        {on ? <PauseIcon size={11} /> : <PlayIcon size={11} />}
      </button>
    )
  }
  const timeCell = t => {
    const w = workOf(t, me)
    if (w.open) return <LiveClock get={() => workOf(t, me).ms} />
    return w.any ? dur(w.ms) : <span className="mk-muted">—</span>
  }

  return groups.map(([label, items]) => {
    const folded = !!collapsed[label]
    return (
      <section key={label} className={`mk-card mk-tgrp${folded ? ' folded' : ''}`}>
        <h2>
          <button type="button" className="mk-tgrp-h" aria-expanded={!folded} onClick={() => onToggle(label, !folded)}>
            <span className="mk-tgrp-ic"><Icon name={GROUP_ICON[grp] || 'list'} size={14} /></span>
            <span className="mk-tgrp-t">{label}</span>
            <small>{items.length}</small>
            <span className="mk-tgrp-fold"><Icon name="chevronDown" size={14} /></span>
          </button>
        </h2>
        {!folded && (
          <div className="mk-scroll">
            <table className="mk-tbl mk-stack mk-task-tbl">
              <colgroup>
                <col className="mk-col-task" />
                <col className="mk-col-st" />
                <col className="mk-col-who" />
                <col className="mk-col-dl" />
                <col className="mk-col-tm" />
              </colgroup>
              <thead>
                <tr>
                  <th>Task</th>
                  <th>Trạng thái</th>
                  <th>Người làm</th>
                  <th>Deadline</th>
                  <th className="n">Giờ làm</th>
                </tr>
              </thead>
              <tbody>
                {items.map(t => (
                  <tr key={t.id} className="click" {...opens(() => onOpenTask(t.id))}>
                    <td data-l="Task">
                      <div className="mk-tt">
                        {t.title}
                        <small>{pageName(t.page)} · {typeName(t.type)}</small>
                      </div>
                    </td>
                    <td data-l="Trạng thái"><StatusPill task={{ type: t.type, st: t.status }} /></td>
                    <td data-l="Người làm">{renderPeople(t)}</td>
                    <td data-l="Deadline" className={isLate(t) ? 'mk-dl mk-late' : 'mk-dl'}>
                      {DOW[parseDate(t.deadline).getDay()]} {dm(t.deadline)}
                    </td>
                    <td data-l="Giờ làm" className="n">
                      <div className="mk-tm">
                        {timeCell(t)}
                        {quickBtn(t) || (hasQuickBtn && <span className="mk-qb-sp" aria-hidden="true" />)}
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </section>
    )
  })
}
