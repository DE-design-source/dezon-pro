/* Tab Nhân sự & thiết lập: lương theo tháng (ẩn/hiện), hệ số quy đổi, KPI Ads, KPI theo page, thiết bị khấu hao, phần mềm */
import { useState } from 'react'
import DatePicker from '../../../components/ui/DatePicker'
import {
  PAGES, POS, TEAMN, TS, TYPES, adsPay, fmt, fullOf, getSal, goneIn,
} from '../lib/mktEngine'
import { Avatar, EyeIcon, EyeOffIcon, MoneyInput } from './MktCommon'

const TEAMS = { ALL: 'Cả 2 team', BRANDS: 'Team BRANDS', THAU: 'Team THẦU', ADS: 'Ads' }
const ADS_FIELDS = [
  ['base', 'Lương cứng', 0],
  ['min', 'Lead tối thiểu để có lương cứng', 1],
  ['moc', 'Mốc đạt để nhận thưởng (lead)', 1],
  ['atMoc', 'Thưởng tại mốc', 0],
  ['start', 'Lead bắt đầu lũy tiến', 1],
  ['h1', 'Hệ số bậc 1 (đ/lead)', 0],
  ['h2', 'Hệ số bậc 2 (đ/lead²)', 0],
]

export default function MktStaffTab({ state, onPatchUi, onUpdateState }) {
  const { ui, staff, settings } = state
  const ym = ui.salM || TS.slice(0, 7)
  const TQ = settings.teamQuay || { BRANDS: 4, THAU: 4 }
  const adsStaff = staff.filter(s => s.role === 'ads')

  const [newStaff, setNewStaff] = useState({ full: '', pos: POS[0][0], team: 'BRANDS', status: 'trial', amt: 0 })
  const [newEq, setNewEq] = useState({ name: '', qty: 1, price: 0, years: 3, shoot: true })
  const [newSw, setNewSw] = useState({ name: '', cost: 0, cyc: 'm' })

  const stOf = s => (s.left ? 'left' : s.status === 'trial' ? 'trial' : 'work')

  const addStaff = () => {
    const f = newStaff.full.trim()
    if (!f) return
    const nm = f.split(/\s+/).slice(-1)[0]
    const pv = newStaff.pos
    const role = (POS.find(p => p[0] === pv) || ['', 'prod'])[1]
    const team = role === 'ads' ? 'ADS' : newStaff.team
    const x = {
      id: 's' + Date.now(), name: nm, full: f, ab: nm.slice(0, 2),
      pos: role === 'content' ? pv + (team === 'THAU' ? ' Thầu' : team === 'BRANDS' ? ' Brand' : '') : pv,
      team, role, sal: role === 'ctv' ? 0 : newStaff.amt, does: '', hist: {}, c: '',
    }
    if (role === 'ctv') x.rate = newStaff.amt
    if (newStaff.status === 'trial') x.status = 'trial'
    if (newStaff.status === 'left') x.left = TS
    onUpdateState(prev => {
      const next = { ...prev, staff: [...prev.staff, x] }
      if (role === 'ads') {
        x.pages = []
        next.settings = {
          ...prev.settings,
          adsKpi: { ...prev.settings.adsKpi, [x.id]: { base: newStaff.amt, moc: 35, atMoc: 5e6, h1: 7e5, h2: 3e4, start: 35, min: 30 } },
        }
      }
      return next
    })
    setNewStaff({ full: '', pos: POS[0][0], team: 'BRANDS', status: 'trial', amt: 0 })
  }

  const addEquip = () => {
    const name = newEq.name.trim()
    if (!name || !newEq.price) return
    const qty = Math.max(1, Math.round(+newEq.qty || 1))
    const years = +newEq.years || 3
    onUpdateState(prev => ({
      ...prev,
      settings: {
        ...prev.settings,
        equip: [...prev.settings.equip, { id: 'eq' + Date.now(), name, qty, price: newEq.price, years, dep: Math.round(qty * newEq.price / (years * 12)), shoot: newEq.shoot }],
      },
    }))
    setNewEq({ name: '', qty: 1, price: 0, years: 3, shoot: true })
  }

  const addSoft = () => {
    const name = newSw.name.trim()
    if (!name || !newSw.cost) return
    const m = Math.round(newSw.cyc === 'y' ? newSw.cost / 12 : newSw.cost)
    onUpdateState(prev => ({
      ...prev,
      settings: {
        ...prev.settings,
        soft: [...prev.settings.soft, { name, cost: newSw.cost, cyc: newSw.cyc, m }],
      },
    }))
    setNewSw({ name: '', cost: 0, cyc: 'm' })
  }

  return (
    <section className="mk-view mk-set">
      <h2 className="mk-sec" style={{ marginTop: 0 }}>Nhân sự</h2>
      <div className="mk-row mk-small" style={{ marginBottom: 8 }}>
        <label htmlFor="mk-salM">Lương tháng</label>
        <input id="mk-salM" type="month" value={ym} onChange={e => onPatchUi({ salM: e.target.value })} />
        <span className="mk-muted">Đổi lương một tháng không ảnh hưởng các tháng trước.</span>
        <span className="mk-sp" />
        <button type="button" className="mk-btn sm" onClick={() => onPatchUi({ salShow: !ui.salShow })}>
          {ui.salShow ? <><EyeOffIcon /> Ẩn lương</> : <><EyeIcon /> Hiện lương</>}
        </button>
      </div>

      <div className="mk-card mk-scroll">
        <table className="mk-tbl mk-stack">
          <thead>
            <tr>
              <th>Nhân sự</th>
              <th>Vị trí</th>
              <th>Team</th>
              <th>Trạng thái</th>
              <th className="n">Lương tháng {ym.slice(5)}/{ym.slice(0, 4)}</th>
            </tr>
          </thead>
          <tbody>
            {staff.map(s => {
              const v = stOf(s)
              return (
                <tr key={s.id} className={s.left ? 'is-left' : undefined}>
                  <td data-l="Nhân sự">
                    <div className="mk-row" style={{ flexWrap: 'nowrap' }}>
                      <Avatar id={s.id} staff={staff} />
                      <div className="mk-tt">
                        <b>{fullOf(s)}</b>
                        <small>gọi là {s.name}</small>
                      </div>
                    </div>
                  </td>
                  <td data-l="Vị trí">
                    <input
                      type="text"
                      value={s.pos || ''}
                      aria-label={`Vị trí ${s.name}`}
                      onChange={e => onUpdateState(prev => ({ ...prev, staff: prev.staff.map(x => (x.id === s.id ? { ...x, pos: e.target.value } : x)) }))}
                    />
                  </td>
                  <td data-l="Team">{s.role === 'ctv' ? 'CTV · ' : ''}{TEAMS[s.team] || ''}</td>
                  <td data-l="Trạng thái">
                    {s.role === 'head' ? (
                      <span className="mk-small">Đang làm</span>
                    ) : (
                      <>
                        <select
                          aria-label={`Trạng thái ${s.name}`}
                          className={`mk-stt-${v}`}
                          value={v}
                          onChange={e => {
                            const nv = e.target.value
                            onUpdateState(prev => ({
                              ...prev,
                              staff: prev.staff.map(x => {
                                if (x.id !== s.id) return x
                                const nx = { ...x }
                                if (nv === 'left') { nx.left = x.left || TS; delete nx.status }
                                else if (nv === 'trial') { nx.status = 'trial'; delete nx.left }
                                else { delete nx.status; delete nx.left }
                                return nx
                              }),
                            }))
                          }}
                        >
                          <option value="work">Đang làm</option>
                          <option value="trial">Thử việc</option>
                          <option value="left">Đã nghỉ</option>
                        </select>
                        {v === 'left' && (
                          <div className="mk-small mk-muted" style={{ marginTop: 4 }}>
                            nghỉ từ{' '}
                            <DatePicker
                              value={s.left || ''}
                              ariaLabel={`Ngày nghỉ ${s.name}`}
                              onChange={val => {
                                if (!val) return
                                onUpdateState(prev => ({ ...prev, staff: prev.staff.map(x => (x.id === s.id ? { ...x, left: val } : x)) }))
                              }}
                            />
                          </div>
                        )}
                        {v === 'trial' && (
                          <div className="mk-small mk-muted" style={{ marginTop: 4 }}>
                            thử việc đến{' '}
                            <DatePicker
                              value={s.probEnd || ''}
                              ariaLabel={`Ngày kết thúc thử việc ${s.name}`}
                              onChange={val => onUpdateState(prev => ({ ...prev, staff: prev.staff.map(x => (x.id === s.id ? { ...x, probEnd: val } : x)) }))}
                            />
                          </div>
                        )}
                      </>
                    )}
                  </td>
                  <td data-l={`Lương tháng ${ym.slice(5)}/${ym.slice(0, 4)}`} className="n">
                    {!ui.salShow && !goneIn(s, ym) ? (
                      <>
                        <span className="mk-mask-txt" title="Bấm Hiện lương để xem">••••••••</span>
                        {s.role === 'ctv' && <div className="mk-small mk-muted">đ / job</div>}
                      </>
                    ) : s.role === 'ctv' ? (
                      <>
                        <MoneyInput
                          value={+s.rate || 0}
                          aria-label={`Giá mỗi job ${s.name}`}
                          onCommit={val => onUpdateState(prev => ({ ...prev, staff: prev.staff.map(x => (x.id === s.id ? { ...x, rate: val } : x)) }))}
                        />
                        <div className="mk-small mk-muted">đ / job, tính vào phát sinh</div>
                      </>
                    ) : goneIn(s, ym) ? (
                      <span className="mk-muted mk-small">Đã nghỉ</span>
                    ) : (
                      <MoneyInput
                        value={getSal(s, ym)}
                        aria-label={`Lương ${s.name}`}
                        onCommit={val => onUpdateState(prev => ({
                          ...prev,
                          staff: prev.staff.map(x => (x.id === s.id ? { ...x, hist: { ...(x.hist || {}), [ym]: val } } : x)),
                        }))}
                      />
                    )}
                  </td>
                </tr>
              )
            })}
            <tr className="mk-addrow">
              <td>
                <input
                  type="text"
                  placeholder="Họ tên nhân sự mới"
                  style={{ width: '100%' }}
                  value={newStaff.full}
                  onChange={e => setNewStaff(p => ({ ...p, full: e.target.value }))}
                />
              </td>
              <td>
                <select aria-label="Vị trí" value={newStaff.pos} onChange={e => setNewStaff(p => ({ ...p, pos: e.target.value }))}>
                  {POS.map(p => <option key={p[0]} value={p[0]}>{p[0]}</option>)}
                </select>
              </td>
              <td>
                <select aria-label="Team" value={newStaff.team} onChange={e => setNewStaff(p => ({ ...p, team: e.target.value }))}>
                  <option value="BRANDS">Team BRANDS</option>
                  <option value="THAU">Team THẦU</option>
                  <option value="ALL">Cả 2 team</option>
                </select>
              </td>
              <td>
                <select aria-label="Trạng thái" value={newStaff.status} onChange={e => setNewStaff(p => ({ ...p, status: e.target.value }))}>
                  <option value="trial">Thử việc</option>
                  <option value="work">Đang làm</option>
                  <option value="left">Đã nghỉ</option>
                </select>
              </td>
              <td className="n">
                <div className="mk-row" style={{ justifyContent: 'flex-end', flexWrap: 'nowrap' }}>
                  <MoneyInput placeholder="Lương" value={newStaff.amt} onChangeValue={val => setNewStaff(p => ({ ...p, amt: val }))} />
                  <button type="button" className="mk-btn sm pri" onClick={addStaff}>Thêm</button>
                </div>
              </td>
            </tr>
            <tr>
              <td colSpan={4}><b>Tổng lương tháng</b></td>
              <td className="n"><b>{fmt(staff.reduce((a, s) => a + getSal(s, ym), 0))}</b></td>
            </tr>
          </tbody>
        </table>
      </div>

      <div className="mk-grid2">
        <div>
          <h2 className="mk-sec">Hệ số quy đổi</h2>
          <div className="mk-card mk-scroll">
            <table className="mk-tbl">
              <thead>
                <tr><th>Loại task</th><th className="n">Điểm</th><th className="n">Giờ chuẩn</th></tr>
              </thead>
              <tbody>
                {Object.entries(TYPES).map(([k, v]) => (
                  <tr key={k}>
                    <td>{v}</td>
                    <td className="n">
                      <input
                        type="number" min="0" step="0.5" aria-label={`Điểm ${v}`}
                        value={settings.k[k]}
                        onChange={e => onUpdateState(prev => ({ ...prev, settings: { ...prev.settings, k: { ...prev.settings.k, [k]: +e.target.value || 0 } } }))}
                      />
                    </td>
                    <td className="n">
                      <input
                        type="number" min="0" step="0.5" aria-label={`Giờ chuẩn ${v}`}
                        value={settings.h[k]}
                        onChange={e => onUpdateState(prev => ({ ...prev, settings: { ...prev.settings, h: { ...prev.settings.h, [k]: +e.target.value || 0 } } }))}
                      />
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>

        <div>
          <h2 className="mk-sec">KPI nhân sự Ads (tháng này)</h2>
          <div className="mk-card mk-scroll">
            <table className="mk-tbl">
              <thead>
                <tr>
                  <th>Tham số</th>
                  {adsStaff.map(s => <th key={s.id} className="n">{s.name}</th>)}
                </tr>
              </thead>
              <tbody>
                {ADS_FIELDS.map(([key, label]) => (
                  <tr key={key}>
                    <td>{label}</td>
                    {adsStaff.map(s => (
                      <td key={s.id} className="n">
                        {key === 'base' ? fmt(getSal(s, TS.slice(0, 7))) : (
                          <MoneyInput
                            value={settings.adsKpi[s.id]?.[key] || 0}
                            aria-label={label}
                            onCommit={val => onUpdateState(prev => ({
                              ...prev,
                              settings: {
                                ...prev.settings,
                                adsKpi: { ...prev.settings.adsKpi, [s.id]: { ...prev.settings.adsKpi[s.id], [key]: val } },
                              },
                            }))}
                          />
                        )}
                      </td>
                    ))}
                  </tr>
                ))}
                {adsStaff.map(s => {
                  const p = adsPay(state, s, TS.slice(0, 7))
                  return (
                    <tr key={`sum-${s.id}`}>
                      <td>
                        <b>Lead tháng này: {p.L} · Lương cứng + thưởng</b>
                        <div className="mk-small mk-muted">Thưởng = thưởng tại mốc + hệ số 1 × (lead − lead bắt đầu) + hệ số 2 × (lead − lead bắt đầu)²</div>
                      </td>
                      <td className="n"><b>{fmt(p.base)} + {fmt(p.bonus)}</b></td>
                    </tr>
                  )
                })}
              </tbody>
            </table>
          </div>
        </div>
      </div>

      <h2 className="mk-sec">KPI theo page (mỗi tháng)</h2>
      <div className="mk-card mk-scroll">
        <table className="mk-tbl">
          <thead>
            <tr><th>Page</th><th className="n">Post</th><th className="n">Video ngắn</th><th className="n">Video dài</th></tr>
          </thead>
          <tbody>
            {PAGES.map(p => (
              <tr key={p.id}>
                <td>{p.name}</td>
                {['post', 'video', 'long'].map(k => (
                  <td key={k} className="n">
                    <input
                      type="number" min="0" aria-label={`KPI ${p.name} ${TYPES[k]}`}
                      value={settings.kpi[p.id]?.[k] || 0}
                      onChange={e => onUpdateState(prev => ({
                        ...prev,
                        settings: {
                          ...prev.settings,
                          kpi: { ...prev.settings.kpi, [p.id]: { ...prev.settings.kpi[p.id], [k]: +e.target.value || 0 } },
                        },
                      }))}
                    />
                  </td>
                ))}
              </tr>
            ))}
            <tr><td colSpan={4} className="mk-small mk-kp-hdr"><b>Buổi quay mỗi tháng</b> · theo team</td></tr>
            {['BRANDS', 'THAU'].map(T => (
              <tr key={T}>
                <td>{TEAMN[T]}</td>
                <td className="n">
                  <input
                    type="number" min="0" aria-label={`KPI buổi quay ${TEAMN[T]}`}
                    value={TQ[T] || 0}
                    onChange={e => onUpdateState(prev => ({
                      ...prev,
                      settings: { ...prev.settings, teamQuay: { ...(prev.settings.teamQuay || {}), [T]: +e.target.value || 0 } },
                    }))}
                  />
                </td>
                <td colSpan={2} className="mk-small mk-muted">buổi / tháng</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      <div className="mk-grid2">
        <div>
          <h2 className="mk-sec">Thiết bị</h2>
          <div className="mk-card mk-scroll">
            <table className="mk-tbl">
              <thead>
                <tr>
                  <th>Thiết bị</th><th className="n">Số lượng</th><th className="n">Đơn giá</th>
                  <th className="n">Số năm</th><th className="n">Khấu hao/tháng</th><th>Dùng khi quay</th><th />
                </tr>
              </thead>
              <tbody>
                {settings.equip.map((e, i) => (
                  <tr key={e.id || i}>
                    <td>
                      <input
                        type="text" value={e.name} style={{ width: '100%' }} aria-label="Tên thiết bị"
                        onChange={ev => onUpdateState(prev => ({ ...prev, settings: { ...prev.settings, equip: prev.settings.equip.map((x, j) => (j === i ? { ...x, name: ev.target.value } : x)) } }))}
                      />
                    </td>
                    <td className="n">
                      <input
                        type="number" min="1" step="1" style={{ width: 60 }} value={e.qty || 1} aria-label={`Số lượng ${e.name}`}
                        onChange={ev => onUpdateState(prev => ({ ...prev, settings: { ...prev.settings, equip: prev.settings.equip.map((x, j) => { if (j !== i) return x; const q = Math.max(1, Math.round(+ev.target.value || 1)); return { ...x, qty: q, dep: Math.round(q * (+x.price || 0) / ((+x.years || 1) * 12)) } }) } }))}
                      />
                    </td>
                    <td className="n">
                      <MoneyInput
                        style={{ width: 120 }} value={e.price || 0} aria-label={`Đơn giá ${e.name}`}
                        onCommit={val => onUpdateState(prev => ({ ...prev, settings: { ...prev.settings, equip: prev.settings.equip.map((x, j) => (j === i ? { ...x, price: val, dep: Math.round((x.qty || 1) * val / ((+x.years || 1) * 12)) } : x)) } }))}
                      />
                    </td>
                    <td className="n">
                      <input
                        type="number" step="0.5" min="0.5" style={{ width: 64 }} value={e.years || 3} aria-label={`Số năm khấu hao ${e.name}`}
                        onChange={ev => onUpdateState(prev => ({ ...prev, settings: { ...prev.settings, equip: prev.settings.equip.map((x, j) => { if (j !== i) return x; const y = +ev.target.value || 1; return { ...x, years: y, dep: Math.round((x.qty || 1) * (+x.price || 0) / (y * 12)) } }) } }))}
                      />
                    </td>
                    <td className="n">{fmt(e.dep)}</td>
                    <td>
                      <input
                        type="checkbox" checked={!!e.shoot} aria-label="Dùng khi quay"
                        onChange={ev => onUpdateState(prev => ({ ...prev, settings: { ...prev.settings, equip: prev.settings.equip.map((x, j) => (j === i ? { ...x, shoot: ev.target.checked } : x)) } }))}
                      />
                    </td>
                    <td>
                      <button type="button" className="mk-btn sm" onClick={() => onUpdateState(prev => ({ ...prev, settings: { ...prev.settings, equip: prev.settings.equip.filter((_, j) => j !== i) } }))}>Xóa</button>
                    </td>
                  </tr>
                ))}
                <tr>
                  <td><input type="text" placeholder="Thêm thiết bị mới…" style={{ width: '100%' }} value={newEq.name} onChange={e => setNewEq(p => ({ ...p, name: e.target.value }))} /></td>
                  <td className="n"><input type="number" min="1" step="1" style={{ width: 60 }} value={newEq.qty} onChange={e => setNewEq(p => ({ ...p, qty: e.target.value }))} /></td>
                  <td className="n"><MoneyInput placeholder="Đơn giá" style={{ width: 120 }} value={newEq.price} onChangeValue={val => setNewEq(p => ({ ...p, price: val }))} /></td>
                  <td className="n"><input type="number" step="0.5" min="0.5" style={{ width: 64 }} value={newEq.years} onChange={e => setNewEq(p => ({ ...p, years: e.target.value }))} /></td>
                  <td />
                  <td><input type="checkbox" checked={newEq.shoot} onChange={e => setNewEq(p => ({ ...p, shoot: e.target.checked }))} /></td>
                  <td><button type="button" className="mk-btn sm pri" onClick={addEquip}>Thêm</button></td>
                </tr>
                <tr>
                  <td colSpan={4}>
                    <b>Tổng</b>{' '}
                    <span className="mk-small mk-muted">
                      · {fmt(settings.equip.reduce((a, e) => a + (e.qty || 1), 0))} món, giá trị mua {fmt(settings.equip.reduce((a, e) => a + (e.qty || 1) * (+e.price || 0), 0))} đ
                    </span>
                  </td>
                  <td className="n"><b>{fmt(settings.equip.reduce((a, e) => a + (+e.dep || 0), 0))}</b></td>
                  <td colSpan={2} />
                </tr>
              </tbody>
            </table>
          </div>
        </div>

        <div>
          <h2 className="mk-sec">Phần mềm</h2>
          <div className="mk-card mk-scroll">
            <table className="mk-tbl">
              <thead>
                <tr><th>Phần mềm</th><th className="n">Chi phí</th><th>Chu kỳ</th><th className="n">Chi phí/tháng</th><th /></tr>
              </thead>
              <tbody>
                {settings.soft.map((x, i) => (
                  <tr key={`${x.name}-${i}`}>
                    <td>
                      <input
                        type="text" value={x.name} style={{ width: '100%' }} aria-label="Tên phần mềm"
                        onChange={ev => onUpdateState(prev => ({ ...prev, settings: { ...prev.settings, soft: prev.settings.soft.map((z, j) => (j === i ? { ...z, name: ev.target.value } : z)) } }))}
                      />
                    </td>
                    <td className="n">
                      <MoneyInput
                        style={{ width: 120 }} value={x.cost || 0} aria-label={`Chi phí ${x.name}`}
                        onCommit={val => onUpdateState(prev => ({ ...prev, settings: { ...prev.settings, soft: prev.settings.soft.map((z, j) => (j === i ? { ...z, cost: val, m: Math.round(z.cyc === 'y' ? val / 12 : val) } : z)) } }))}
                      />
                    </td>
                    <td>
                      <select
                        aria-label="Chu kỳ thanh toán" value={x.cyc || 'm'}
                        onChange={ev => onUpdateState(prev => ({ ...prev, settings: { ...prev.settings, soft: prev.settings.soft.map((z, j) => (j === i ? { ...z, cyc: ev.target.value, m: Math.round(ev.target.value === 'y' ? (+z.cost || 0) / 12 : (+z.cost || 0)) } : z)) } }))}
                      >
                        <option value="m">Tháng</option>
                        <option value="y">Năm</option>
                      </select>
                    </td>
                    <td className="n">{fmt(x.m)}</td>
                    <td>
                      <button type="button" className="mk-btn sm" onClick={() => onUpdateState(prev => ({ ...prev, settings: { ...prev.settings, soft: prev.settings.soft.filter((_, j) => j !== i) } }))}>Xóa</button>
                    </td>
                  </tr>
                ))}
                <tr>
                  <td><input type="text" placeholder="Thêm phần mềm mới…" style={{ width: '100%' }} value={newSw.name} onChange={e => setNewSw(p => ({ ...p, name: e.target.value }))} /></td>
                  <td className="n"><MoneyInput placeholder="Chi phí" style={{ width: 120 }} value={newSw.cost} onChangeValue={val => setNewSw(p => ({ ...p, cost: val }))} /></td>
                  <td>
                    <select value={newSw.cyc} onChange={e => setNewSw(p => ({ ...p, cyc: e.target.value }))}>
                      <option value="m">Tháng</option>
                      <option value="y">Năm</option>
                    </select>
                  </td>
                  <td />
                  <td><button type="button" className="mk-btn sm pri" onClick={addSoft}>Thêm</button></td>
                </tr>
                <tr>
                  <td colSpan={3}><b>Tổng</b></td>
                  <td className="n"><b>{fmt(settings.soft.reduce((a, x) => a + (+x.m || 0), 0))}</b></td>
                  <td />
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>
    </section>
  )
}
