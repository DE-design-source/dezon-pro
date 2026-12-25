/* Tab Nhiệm vụ: danh sách bên trái, tìm/lọc/nhóm, chế độ Danh sách và Kanban 6 cột */
import {
  DOW, PAGES, PG, ST, TS, TYPES, addD, canTime, dm, dur, inR, lateOf,
  listDefs, monday, openSes, parseDate, people, workMs, ymd,
} from '../lib/mktEngine'
import { AvatarStack, PauseIcon, PlayIcon, StatusPill } from './MktCommon'

export default function MktTasksTab({
  state, isHead, onPatchUi, onOpenTask, onQuickStart, onQuickPause,
}) {
  const { ui, tasks, staff } = state
  const L = listDefs(ui.me, isHead)
  const activeListKey = L.some(l => l[0] === ui.list) ? ui.list : 'mine'
  const TT = tasks.filter(t => t.type !== 'quay')

  const filterFn = L.find(l => l[0] === activeListKey)[2]
  const q = (ui.q || '').trim().toLowerCase()
  const last30 = { from: ymd(addD(TODAY_DATE(), -30)), to: TS }

  let ts = TT.filter(filterFn).filter(t => (
    (!ui.fp || t.page === ui.fp) &&
    (!q || t.title.toLowerCase().includes(q))
  ))
  if (activeListKey === 'done') ts = ts.filter(t => inR(t.doneAt, last30))
  ts.sort((a, b) => (a.dl < b.dl ? 1 : a.dl > b.dl ? -1 : (b.doneAt || b.created || 0) - (a.doneAt || a.created || 0)))

  const renderQuickBtn = t => {
    const m = ui.me
    if (!canTime(t, m)) return null
    const open = openSes(t, m)
    if (open) {
      return (
        <button
          type="button"
          className="mk-qb on"
          title="Tạm dừng"
          aria-label={`Tạm dừng ${t.title}`}
          onClick={e => { e.stopPropagation(); onQuickPause(t.id) }}
        >
          <PauseIcon size={11} />
        </button>
      )
    }
    const had = t.ses.some(x => x.by === m)
    return (
      <button
        type="button"
        className="mk-qb"
        title={had ? 'Tiếp tục' : 'Bắt đầu làm'}
        aria-label={`${had ? 'Tiếp tục' : 'Bắt đầu'} ${t.title}`}
        onClick={e => { e.stopPropagation(); onQuickStart(t.id) }}
      >
        <PlayIcon size={11} />
      </button>
    )
  }

  const renderListBody = () => {
    const vm = ui.vm || 'kb'
    if (vm === 'kb') {
      const cols = ['todo', 'doing', 'review', 'fix', 'approved', 'posted']
      return (
        <div className="mk-kb">
          {cols.map(c => {
            const cs = ts.filter(t => t.st === c)
            return (
              <div key={c}>
                <h3>
                  <span>{ST[c]}</span>
                  <small className="mk-muted">{cs.length}</small>
                </h3>
                {cs.slice(0, 40).map(t => (
                  <div key={t.id} className="mk-kc" onClick={() => onOpenTask(t.id)}>
                    <div>{t.title}</div>
                    <div className="mk-row">
                      <AvatarStack ids={people(t)} staff={staff} />
                      <span className="mk-sp" />
                      <span className={lateOf(t) ? 'mk-late' : undefined}>{dm(t.dl)}</span>
                    </div>
                  </div>
                ))}
                {cs.length > 40 && <p className="mk-small mk-muted">+{cs.length - 40} task khác</p>}
              </div>
            )
          })}
        </div>
      )
    }

    const m0 = monday(TODAY_DATE()).getTime()
    const wOf = t => Math.round((monday(parseDate(t.dl)).getTime() - m0) / 6048e5)
    const keyOf = t => {
      if (ui.grp === 'page') return PG[t.page]?.name || t.page
      if (ui.grp === 'st') return ST[t.st] || t.st
      const w = wOf(t)
      const m = monday(parseDate(t.dl))
      return `Tuần ${dm(m)} – ${dm(addD(m, 5))}${w === 0 ? ' · tuần này' : w === 1 ? ' · tuần sau' : w === -1 ? ' · tuần trước' : ''}`
    }
    const rankOf = t => { const w = wOf(t); return w === 0 ? 0 : w > 0 ? w : 100 - w }
    const groups = {}
    const rk = {}
    ts.forEach(t => {
      const k = keyOf(t)
      ;(groups[k] = groups[k] || []).push(t)
      rk[k] = rankOf(t)
    })
    const ks = Object.keys(groups)
    if (ui.grp === 'week') ks.sort((a, b) => rk[a] - rk[b])

    if (!ks.length) {
      return <div className="mk-card mk-pad mk-muted">Không có task nào ở đây.</div>
    }

    const hasQuickBtn = ts.some(t => canTime(t, ui.me))

    return ks.map(k => {
      const collapsed = !!ui.collapsed?.[k]
      return (
        <div key={k} className="mk-grp">
          <button
            type="button"
            aria-expanded={!collapsed}
            onClick={() => onPatchUi({ collapsed: { ...(ui.collapsed || {}), [k]: !collapsed } })}
          >
            <span>{collapsed ? '▸' : '▾'} {k}</span>
            <small>{groups[k].length}</small>
          </button>
          {!collapsed && (
            <div className="mk-card mk-scroll">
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
                  {groups[k].map(t => {
                    const running = t.ses.some(x => !x.e)
                    const quickBtn = renderQuickBtn(t)
                    return (
                      <tr key={t.id} className="click" onClick={() => onOpenTask(t.id)}>
                        <td data-l="Task">
                          <div className="mk-tt">
                            {t.title}
                            <small>
                              {PG[t.page]?.name} · {TYPES[t.type]}
                              {t.cm.length ? ` · ${t.cm.length} trao đổi` : ''}
                            </small>
                          </div>
                        </td>
                        <td data-l="Trạng thái"><StatusPill task={t} /></td>
                        <td data-l="Người làm"><AvatarStack ids={people(t)} staff={staff} /></td>
                        <td data-l="Deadline" className={lateOf(t) ? 'mk-dl mk-late' : 'mk-dl'}>
                          {DOW[parseDate(t.dl).getDay()]} {dm(t.dl)}
                        </td>
                        <td data-l="Giờ làm" className="n">
                          <div className="mk-tm">
                            {running
                              ? <span className="mk-run">{dur(workMs(t))}</span>
                              : t.ses.length ? dur(workMs(t)) : '—'}
                            {quickBtn || (hasQuickBtn && <span className="mk-qb-sp" aria-hidden="true" />)}
                          </div>
                        </td>
                      </tr>
                    )
                  })}
                </tbody>
              </table>
            </div>
          )}
        </div>
      )
    })
  }

  return (
    <section className="mk-view">
      <div className="mk-row" style={{ marginBottom: 12 }}>
        <div className="mk-seg" role="group" aria-label="Danh sách">
          {L.map(([key, label, fn]) => {
            const count = TT.filter(fn).filter(t => key !== 'done' || inR(t.doneAt, last30)).length
            return (
              <button
                key={key}
                type="button"
                className={activeListKey === key ? 'on' : undefined}
                onClick={() => onPatchUi({ list: key })}
              >
                {label}
                <small>{count}</small>
              </button>
            )
          })}
        </div>
        
        <select
          className="mk-filter-sel"
          aria-label="Lọc page"
          value={ui.fp || ''}
          onChange={e => onPatchUi({ fp: e.target.value })}
        >
          <option value="">Mọi page</option>
          {PAGES.map(p => <option key={p.id} value={p.id}>{p.name}</option>)}
        </select>
        <select
          className="mk-filter-sel"
          aria-label="Nhóm theo"
          value={ui.grp || 'week'}
          onChange={e => onPatchUi({ grp: e.target.value })}
        >
          <option value="week">Nhóm theo tuần</option>
          <option value="page">Nhóm theo page</option>
          <option value="st">Nhóm theo trạng thái</option>
        </select>
        <input
          type="text"
          placeholder="Tìm task…"
          value={ui.q || ''}
          onChange={e => onPatchUi({ q: e.target.value })}
          style={{ flex: '1 1 180px' }}
        />
        <div className="mk-seg">
          <button type="button" className={(ui.vm || 'kb') === 'kb' ? 'on' : undefined} onClick={() => onPatchUi({ vm: 'kb' })}>Bảng</button>
          <button type="button" className={(ui.vm || 'kb') === 'list' ? 'on' : undefined} onClick={() => onPatchUi({ vm: 'list' })}>Danh sách</button>
        </div>
        
      </div>
      {renderListBody()}
    </section>
  )
}

function TODAY_DATE() {
  const d = new Date()
  d.setHours(0, 0, 0, 0)
  return d
}
