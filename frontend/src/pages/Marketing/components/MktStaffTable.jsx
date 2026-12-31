/* Bảng Nhân sự của tab Nhân sự & thiết lập: tài khoản phòng Marketing + người thêm tay, lưu ở máy chủ (lib/useMktStaff).
   Cột lương chỉ có khi máy chủ cho (canMoney): lương từng người bị che mỗi lần mở tab, tổng luôn hiện (lib/useMktSalary). shown, onShown:
   nút Hiện lương; onPaid: vừa đổi lương hoặc ngày nghỉ. */
import { useRef, useState } from 'react'
import DatePicker from '../../../components/ui/DatePicker'
import { PAL, dm, ymd } from '../lib/mktEngine'
import { staffKey } from '../lib/useMktStaff'
import { useMktSalary } from '../lib/useMktSalary'
import { Avatar, EyeIcon, EyeOffIcon, MoneyInput } from './MktCommon'
import MktLinkDialog from './MktLinkDialog'
import MktCard from './MktCard'
import SalaryInput from './staff/SalaryInput'

const TEAMS = { ALL: 'Cả 2 team', BRANDS: 'Team BRANDS', THAU: 'Team THẦU', ADS: 'Ads' }
const PICK_TEAMS = ['BRANDS', 'THAU', 'ALL']
const STATUS = { work: 'Đang làm', trial: 'Thử việc', left: 'Đã nghỉ' }
const NEW = { name: '', position: 'content', team: 'BRANDS', status: 'trial', amount: 0 }
const shortName = n => String(n || '').trim().split(/\s+/).pop()
const fullDay = d => (d ? `${dm(d)}/${d.slice(0, 4)}` : '')
const MASK = '••••••'

export default function MktStaffTable({ box, scope, ym, onMonth, say, onLinked, shown, onShown, onPaid }) {
  const [draft, setDraft] = useState(NEW)
  const [busy, setBusy] = useState({})   // khoá dòng đang lưu -> true; 'new' = đang thêm
  const [linking, setLinking] = useState(null)   // {from, to}: đang hỏi nối người thêm tay với tài khoản
  const lock = useRef({})
  const canPay = !!(box.data && box.data.canMoney)
  /* vị trí, trạng thái đổi thì loại lương, tổng đổi theo */
  const [retired, setRetired] = useState(0)   // vừa đặt ngày nghỉ cho người ngoài danh sách: tải lại lương
  const stamp = canPay ? retired + box.data.staff.map(s => `${s.id}:${s.position}:${s.status}:${s.leftDate}`).join() : ''
  const pay = useMktSalary(scope, ym, canPay, stamp)

  const run = (key, fn, done) => {
    if (lock.current[key]) return
    lock.current[key] = true
    setBusy(b => ({ ...b, [key]: true }))
    fn().then(done, e => say(e.message || 'Không lưu được')).finally(() => {
      delete lock.current[key]
      setBusy(b => { const n = { ...b }; delete n[key]; return n })
    })
  }

  if (box.status === 'loading' || box.status === 'error') {
    return (
      <MktCard icon="users" title="Nhân sự">
        {box.status === 'loading'
          ? <p className="mk-set-msg" role="status">Đang tải nhân sự…</p>
          : (
            <div className="mk-set-msg" role="alert">
              <p>Không tải được nhân sự: {box.error}</p>
              <button type="button" className="mk-btn" onClick={() => box.reload(false)}>Thử lại</button>
            </div>
          )}
      </MktCard>
    )
  }

  const { staff, positions, canEdit, canLink } = box.data
  const accounts = staff.filter(s => s.userId)
  const people = staff.map((s, i) => ({ id: staffKey(s), name: s.name, ab: shortName(s.name).slice(0, 2), c: PAL[i % PAL.length] }))
  const posOf = id => positions.find(p => p.id === id)
  const monthLabel = `Lương tháng ${ym.slice(5)}/${ym.slice(0, 4)}`
  const cols = canPay ? 5 : 4
  const items = new Map(((pay.data && pay.data.items) || []).map(x => [x.staffId, x]))
  const former = (pay.data && pay.data.former) || []
  const waiting = <span className="mk-muted">{pay.error ? '—' : '…'}</span>

  /* ô lương của một người: x = dòng lương máy chủ trả (tài khoản chưa có dòng nhân sự: userId thay staffId), name để đọc nhãn */
  const payField = (x, name) => {
    if (x.left) return <span className="mk-small mk-muted">Đã nghỉ</span>
    if (!shown) return <span className="mk-muted">{MASK}</span>
    const target = x.staffId ? { staffId: x.staffId } : { userId: x.userId }
    return (
      <div className="mk-set-payline">
        <SalaryInput
          key={`${x.staffId || x.userId}|${ym}|${x.kind}`} amount={x.amount} say={say}
          label={`${x.kind === 'job' ? 'Giá mỗi job' : 'Lương'} của ${name}, tháng ${ym.slice(5)}/${ym.slice(0, 4)}`}
          onSave={(amount, was) => pay.save({ ...target, amount, was, kind: x.kind }).then(() => { onPaid(); if (!x.staffId) box.reload(true) })}
        />
        {x.kind === 'job' && <span className="mk-small mk-muted">đ / job, tính vào phát sinh</span>}
      </div>
    )
  }
  const payCell = s => {
    if (!pay.data) return waiting
    const x = s.id ? items.get(s.id) : { userId: s.userId, kind: 'month', amount: null, left: false }
    return x ? payField(x, s.name) : waiting
  }

  const add = () => {
    if (!draft.name.trim()) { say('Chưa nhập họ tên'); return }
    const { name, position, team, status, amount } = draft
    run('new', () => box.add({ name, position, team: position === 'ads' ? 'ADS' : team, status, ...(status === 'left' ? { leftDate: ymd(new Date()) } : {}) }), x => {
      setDraft(NEW)
      if (canPay && amount > 0) {
        pay.save({ staffId: x.id, amount, was: null, kind: position === 'ctv' ? 'job' : 'month' })
          .then(onPaid, e => say(`Đã thêm ${x.name} nhưng chưa lưu được lương: ${e.message || 'thử lại'}`))
      }
    })
  }
  const addBtn = <button type="button" className="mk-btn sm pri" disabled={!!busy.new} onClick={add}>Thêm</button>

  const link = () => {
    const { from, to } = linking
    run(staffKey(from), () => box.link(from, to.userId).finally(() => setLinking(null)), r => {
      say(`Đã chuyển ${r.tasks} việc sang tài khoản ${to.name}`)
      onLinked()
    })
  }

  const renderRow = s => {
    const key = staffKey(s), nm = shortName(s.name), off = !!busy[key]
    const set = patch => run(key, () => box.save(s, patch))
    const pos = posOf(s.position)
    const fixed = s.position === 'head' && s.status === 'work'
    return (
      <tr key={key} className={s.status === 'left' ? 'is-left' : undefined}>
        <td data-l="Nhân sự">
          <div className="mk-row mk-set-person">
            <Avatar id={key} staff={people} />
            <div className="mk-tt">
              <span>{s.name}</span>
              <small>gọi là {nm}{!s.userId && ' · không có tài khoản'}</small>
              {canLink && !s.userId && accounts.length > 0 && (
                <select
                  className="mk-set-link" aria-label={`Nối ${s.name} với tài khoản`} value="" disabled={off}
                  onChange={e => setLinking({ from: s, to: accounts.find(x => x.userId === e.target.value) })}
                >
                  <option value="" disabled>Nối với tài khoản…</option>
                  {accounts.map(x => <option key={x.userId} value={x.userId}>{x.name} ({x.username})</option>)}
                </select>
              )}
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
            <div className="mk-small mk-muted mk-set-sub">
              nghỉ từ{' '}
              {canEdit && !off   // lịch không khoá được: đang lưu thì chỉ hiện ngày
                ? <DatePicker value={s.leftDate} ariaLabel={`Ngày nghỉ ${s.name}`} onChange={v => { if (v && v !== s.leftDate) set({ leftDate: v }) }} />
                : fullDay(s.leftDate)}
            </div>
          )}
          {s.status === 'trial' && (canEdit || s.trialEnd) && (
            <div className="mk-small mk-muted mk-set-sub">
              thử việc đến{' '}
              {canEdit && !off   // lịch không khoá được: đang lưu thì chỉ hiện ngày
                ? <DatePicker value={s.trialEnd} clearable ariaLabel={`Ngày kết thúc thử việc ${s.name}`} onChange={v => { if ((v || '') !== s.trialEnd) set({ trialEnd: v || '' }) }} />
                : fullDay(s.trialEnd)}
            </div>
          )}
        </td>
        {canPay && <td data-l={monthLabel} className="n">{payCell(s)}</td>}
      </tr>
    )
  }

  const actions = canPay && (
    <>
      <span className="mk-set-label">Xem lương của</span>
      <DatePicker month value={ym} onChange={onMonth} ariaLabel={`Chọn tháng xem lương, đang xem tháng ${ym.slice(5)}/${ym.slice(0, 4)}`} />
      <button type="button" className="mk-btn sm" aria-pressed={shown} onClick={() => onShown(!shown)}>
        {shown ? <><EyeOffIcon /> Ẩn lương</> : <><EyeIcon /> Hiện lương</>}
      </button>
    </>
  )

  return (
    <MktCard icon="users" title="Nhân sự" actions={actions} note={canPay && 'Đổi lương một tháng không ảnh hưởng các tháng trước.'}>
      {box.stale && (
        <div className="mk-row mk-set-stale" role="status">
          <span>Chưa cập nhật được, đang hiện dữ liệu cũ: {box.stale}</span>
          <button type="button" className="mk-btn sm" onClick={() => box.reload(true)}>Thử lại</button>
        </div>
      )}
      {canPay && pay.error && (
        <div className="mk-row mk-set-stale" role="alert">
          <span>Không tải được lương: {pay.error}</span>
          <button type="button" className="mk-btn sm" onClick={pay.reload}>Thử lại</button>
        </div>
      )}
      <table className="mk-tbl mk-tbl-sm mk-stack">
        <thead>
          <tr>
            <th>Nhân sự</th>
            <th>Vị trí</th>
            <th>Team</th>
            <th>Trạng thái</th>
            {canPay && <th className="n">{monthLabel}</th>}
          </tr>
        </thead>
        <tbody>
          {staff.map(renderRow)}
          {former.map(x => (
            <tr key={`former${x.staffId}`}>
              <td data-l="Nhân sự">{x.name}</td>
              <td data-l="Vị trí">{(posOf(x.position) || {}).name || 'Chưa xếp'}</td>
              <td data-l="Team">—</td>
              <td data-l="Trạng thái">
                <span className="mk-small">Tài khoản đã khoá / rời phòng</span>
                <div className="mk-small mk-muted mk-set-sub">
                  nghỉ từ{' '}
                  <DatePicker
                    value={x.leftDate} ariaLabel={`Ngày nghỉ ${x.name}`}
                    onChange={v => { if (v && v !== x.leftDate) run(`former${x.staffId}`, () => box.retire(x.staffId, v, x.updatedAt), () => { setRetired(n => n + 1); onPaid() }) }}
                  />
                </div>
              </td>
              <td data-l={monthLabel} className="n">{payField(x, x.name)}</td>
            </tr>
          ))}
          {!staff.length && (
            <tr><td colSpan={cols} className="mk-muted">Chưa có nhân sự. Tài khoản có phòng ban Marketing sẽ tự hiện ở đây.</td></tr>
          )}
          {canEdit && (
            <tr className="mk-addrow">
              <td>
                <input
                  type="text" placeholder="Họ tên nhân sự mới" aria-label="Họ tên nhân sự mới" maxLength={100} disabled={!!busy.new} className="mk-set-name"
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
                <div className="mk-row mk-set-person">
                  <select aria-label="Trạng thái" disabled={!!busy.new} value={draft.status} onChange={e => setDraft(p => ({ ...p, status: e.target.value }))}>
                    {['trial', 'work', 'left'].map(k => <option key={k} value={k}>{STATUS[k]}</option>)}
                  </select>
                  {!canPay && addBtn}
                </div>
              </td>
              {canPay && (
                <td className="n">
                  <div className="mk-set-payline">
                    <MoneyInput
                      className="mk-set-pay" placeholder={draft.position === 'ctv' ? 'Giá / job' : 'Lương'} aria-label={draft.position === 'ctv' ? 'Giá mỗi job của người mới' : 'Lương của người mới'}
                      disabled={!!busy.new} value={draft.amount} onChangeValue={v => setDraft(p => ({ ...p, amount: v }))}
                    />
                    {addBtn}
                  </div>
                </td>
              )}
            </tr>
          )}
          {canPay && (
            <tr className="mk-total">
              <td colSpan={4}><b>Tổng lương tháng</b></td>
              <td className="n"><b>{pay.data ? `${pay.data.total.toLocaleString('vi-VN')} đ` : pay.error ? '—' : '…'}</b></td>
            </tr>
          )}
        </tbody>
      </table>
      {linking && (
        <MktLinkDialog
          from={linking.from} to={linking.to} money={canPay} busy={!!busy[staffKey(linking.from)]}
          onClose={() => { if (!busy[staffKey(linking.from)]) setLinking(null) }} onConfirm={link}
        />
      )}
    </MktCard>
  )
}
