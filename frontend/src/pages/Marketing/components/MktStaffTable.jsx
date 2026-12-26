/* Bảng Nhân sự của tab Nhân sự & thiết lập: tài khoản phòng Marketing + người thêm tay, lưu ở máy chủ (lib/useMktStaff).
   money = được thấy cột lương; lương chưa lưu ở máy chủ nên hiện "—". */
import { useRef, useState } from 'react'
import DatePicker from '../../../components/ui/DatePicker'
import { PAL, dm, ymd } from '../lib/mktEngine'
import { staffKey } from '../lib/useMktStaff'
import { Avatar, EyeIcon } from './MktCommon'

const TEAMS = { ALL: 'Cả 2 team', BRANDS: 'Team BRANDS', THAU: 'Team THẦU', ADS: 'Ads' }
const PICK_TEAMS = ['BRANDS', 'THAU', 'ALL']
const STATUS = { work: 'Đang làm', trial: 'Thử việc', left: 'Đã nghỉ' }
const NEW = { name: '', position: 'content', team: 'BRANDS', status: 'trial' }
const shortName = n => String(n || '').trim().split(/\s+/).pop()
const fullDay = d => (d ? `${dm(d)}/${d.slice(0, 4)}` : '')

export default function MktStaffTable({ box, money, ym, onMonth, say }) {
  const [draft, setDraft] = useState(NEW)
  const [busy, setBusy] = useState({})   // khoá dòng đang lưu -> true; 'new' = đang thêm
  const lock = useRef({})

  const run = (key, fn, done) => {
    if (lock.current[key]) return
    lock.current[key] = true
    setBusy(b => ({ ...b, [key]: true }))
    fn().then(done, e => say(e.message || 'Không lưu được')).finally(() => {
      delete lock.current[key]
      setBusy(b => { const n = { ...b }; delete n[key]; return n })
    })
  }

  if (box.status === 'loading') return <div className="mk-card mk-empty" role="status">Đang tải nhân sự…</div>
  if (box.status === 'error') {
    return (
      <div className="mk-card mk-empty" role="alert">
        <p style={{ margin: '0 0 12px' }}>Không tải được nhân sự: {box.error}</p>
        <button type="button" className="mk-btn" onClick={() => box.reload(false)}>Thử lại</button>
      </div>
    )
  }

  const { staff, positions, canEdit } = box.data
  const people = staff.map((s, i) => ({ id: staffKey(s), name: s.name, ab: shortName(s.name).slice(0, 2), c: PAL[i % PAL.length] }))
  const posOf = id => positions.find(p => p.id === id)
  const monthLabel = `Lương tháng ${ym.slice(5)}/${ym.slice(0, 4)}`
  const cols = money ? 5 : 4

  const add = () => {
    if (!draft.name.trim()) { say('Chưa nhập họ tên'); return }
    const { name, position, team, status } = draft
    run('new', () => box.add({ name, position, team: position === 'ads' ? 'ADS' : team, status, ...(status === 'left' ? { leftDate: ymd(new Date()) } : {}) }), () => setDraft(NEW))
  }
  const addBtn = <button type="button" className="mk-btn sm pri" disabled={!!busy.new} onClick={add}>Thêm</button>

  const renderRow = s => {
    const key = staffKey(s), nm = shortName(s.name), off = !!busy[key]
    const set = patch => run(key, () => box.save(s, patch))
    const pos = posOf(s.position)
    const fixed = s.position === 'head' && s.status === 'work'
    return (
      <tr key={key} className={s.status === 'left' ? 'is-left' : undefined}>
        <td data-l="Nhân sự">
          <div className="mk-row" style={{ flexWrap: 'nowrap' }}>
            <Avatar id={key} staff={people} />
            <div className="mk-tt">
              <b>{s.name}</b>
              <small>gọi là {nm}</small>
            </div>
          </div>
        </td>
        <td data-l="Vị trí">
          {canEdit ? (
            <select aria-label={`Vị trí ${s.name}`} value={s.position} disabled={off} onChange={e => set({ position: e.target.value })}>
              {!s.position && <option value="" disabled>Chưa xếp</option>}
              {positions.map(p => <option key={p.id} value={p.id}>{p.name}</option>)}
            </select>
          ) : (pos ? pos.name : 'Chưa xếp')}
        </td>
        <td data-l="Team">
          {canEdit && s.position !== 'ads' ? (
            <select aria-label={`Team ${s.name}`} value={s.team} disabled={off} onChange={e => set({ team: e.target.value })}>
              {!s.team && <option value="" disabled>Chưa xếp</option>}
              {PICK_TEAMS.map(k => <option key={k} value={k}>{TEAMS[k]}</option>)}
            </select>
          ) : (TEAMS[s.team] || 'Chưa xếp')}
        </td>
        <td data-l="Trạng thái">
          {!canEdit || fixed ? <span className="mk-small">{STATUS[s.status]}</span> : (
            <select
              aria-label={`Trạng thái ${s.name}`} className={`mk-stt-${s.status}`} value={s.status} disabled={off}
              onChange={e => set({ status: e.target.value, ...(e.target.value === 'left' ? { leftDate: ymd(new Date()) } : {}) })}
            >
              {Object.keys(STATUS).map(k => <option key={k} value={k}>{STATUS[k]}</option>)}
            </select>
          )}
          {s.status === 'left' && (
            <div className="mk-small mk-muted" style={{ marginTop: 4 }}>
              nghỉ từ{' '}
              {canEdit && !off   // lịch không khoá được: đang lưu thì chỉ hiện ngày
                ? <DatePicker value={s.leftDate} ariaLabel={`Ngày nghỉ ${s.name}`} onChange={v => { if (v && v !== s.leftDate) set({ leftDate: v }) }} />
                : fullDay(s.leftDate)}
            </div>
          )}
          {s.status === 'trial' && (canEdit || s.trialEnd) && (
            <div className="mk-small mk-muted" style={{ marginTop: 4 }}>
              thử việc đến{' '}
              {canEdit && !off   // lịch không khoá được: đang lưu thì chỉ hiện ngày
                ? <DatePicker value={s.trialEnd} clearable ariaLabel={`Ngày kết thúc thử việc ${s.name}`} onChange={v => { if ((v || '') !== s.trialEnd) set({ trialEnd: v || '' }) }} />
                : fullDay(s.trialEnd)}
            </div>
          )}
        </td>
        {money && <td data-l={monthLabel} className="n">—</td>}
      </tr>
    )
  }

  return (
    <>
      {money && (
        <div className="mk-row mk-small" style={{ marginBottom: 8 }}>
          <label htmlFor="mk-salM">Lương tháng</label>
          <input id="mk-salM" type="month" value={ym} onChange={e => { if (e.target.value) onMonth(e.target.value) }} />
          <span className="mk-muted">Đổi lương một tháng không ảnh hưởng các tháng trước.</span>
          <span className="mk-sp" />
          <button type="button" className="mk-btn sm" disabled title="Chưa nhập được lương"><EyeIcon /> Hiện lương</button>
        </div>
      )}
      {box.stale && (
        <div className="mk-row mk-small" role="status" style={{ marginBottom: 8 }}>
          <span className="mk-late">Chưa cập nhật được, đang hiện dữ liệu cũ: {box.stale}</span>
          <button type="button" className="mk-btn sm" onClick={() => box.reload(true)}>Thử lại</button>
        </div>
      )}
      <div className="mk-card mk-scroll">
        <table className="mk-tbl mk-stack">
          <thead>
            <tr>
              <th>Nhân sự</th>
              <th>Vị trí</th>
              <th>Team</th>
              <th>Trạng thái</th>
              {money && <th className="n">{monthLabel}</th>}
            </tr>
          </thead>
          <tbody>
            {staff.map(renderRow)}
            {!staff.length && (
              <tr><td colSpan={cols} className="mk-muted">Chưa có nhân sự. Tài khoản có phòng ban Marketing sẽ tự hiện ở đây.</td></tr>
            )}
            {canEdit && (
              <tr className="mk-addrow">
                <td>
                  <input
                    type="text" placeholder="Họ tên nhân sự mới" aria-label="Họ tên nhân sự mới" maxLength={100} disabled={!!busy.new} style={{ width: '100%' }}
                    value={draft.name} onChange={e => setDraft(p => ({ ...p, name: e.target.value }))}
                  />
                </td>
                <td>
                  <select aria-label="Vị trí" disabled={!!busy.new} value={draft.position} onChange={e => setDraft(p => ({ ...p, position: e.target.value }))}>
                    {positions.map(p => <option key={p.id} value={p.id}>{p.name}</option>)}
                  </select>
                </td>
                <td>
                  {draft.position === 'ads' ? TEAMS.ADS : (
                    <select aria-label="Team" disabled={!!busy.new} value={draft.team} onChange={e => setDraft(p => ({ ...p, team: e.target.value }))}>
                      {PICK_TEAMS.map(k => <option key={k} value={k}>{TEAMS[k]}</option>)}
                    </select>
                  )}
                </td>
                <td>
                  <div className="mk-row" style={{ flexWrap: 'nowrap' }}>
                    <select aria-label="Trạng thái" disabled={!!busy.new} value={draft.status} onChange={e => setDraft(p => ({ ...p, status: e.target.value }))}>
                      {['trial', 'work', 'left'].map(k => <option key={k} value={k}>{STATUS[k]}</option>)}
                    </select>
                    {!money && addBtn}
                  </div>
                </td>
                {money && <td className="n">{addBtn}</td>}
              </tr>
            )}
            {money && (
              <tr>
                <td colSpan={4}><b>Tổng lương tháng</b></td>
                <td className="n"><b>—</b></td>
              </tr>
            )}
          </tbody>
        </table>
      </div>
    </>
  )
}
