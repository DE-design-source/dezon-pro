/* Tab Nhân sự & thiết lập: bảng Nhân sự (MktStaffTable), điểm quy đổi và KPI theo page lưu ở máy chủ; giờ chuẩn, điểm Buổi quay, KPI Ads,
   thiết bị khấu hao, phần mềm còn là bản trong trình duyệt. money = thấy các khối có tiền lương, thưởng */
import { useState } from 'react'
import {
  TEAMN, TS, TYPES, adsPay, fmt, getSal,
} from '../lib/mktEngine'
import { useMktStaff } from '../lib/useMktStaff'
import { useMktTargets } from '../lib/useMktTargets'
import { MoneyInput } from './MktCommon'
import MktNumCell from './MktNumCell'
import MktStaffTable from './MktStaffTable'
import MktTeamWriters from './MktTeamWriters'

const ADS_FIELDS = [
  ['base', 'Lương cứng', 0],
  ['min', 'Lead tối thiểu để có lương cứng', 1],
  ['moc', 'Mốc đạt để nhận thưởng (lead)', 1],
  ['atMoc', 'Thưởng tại mốc', 0],
  ['start', 'Lead bắt đầu lũy tiến', 1],
  ['h1', 'Hệ số bậc 1 (đ/lead)', 0],
  ['h2', 'Hệ số bậc 2 (đ/lead²)', 0],
]

export default function MktStaffTab({ state, scope, needCompany, accessError, onRetryAccess, money, say, onPatchUi, onUpdateState, onPointsSaved }) {
  const { ui, staff, settings } = state   // staff: nhân sự mẫu, chỉ còn khối KPI Ads dùng
  const ym = ui.salM || TS.slice(0, 7)
  const adsStaff = staff.filter(s => s.role === 'ads')

  const box = useMktStaff(scope)
  const kpi = useMktTargets(scope)
  const kpiWait = kpi.status !== 'error' ? 'Đang tải…' : (
    <>Không tải được KPI, điểm quy đổi: {kpi.error} <button type="button" className="mk-btn sm" onClick={() => kpi.reload(false)}>Thử lại</button></>
  )
  // tab Chi phí còn tính bằng điểm lưu trong trình duyệt
  const localPoint = (k, v) => onUpdateState(prev => ({ ...prev, settings: { ...prev.settings, k: { ...prev.settings.k, [k]: v } } }))
  const locked = !(box.data && box.data.canEdit) // KPI, điểm khoá riêng theo kpi.data.canEdit
  const [newEq, setNewEq] = useState({ name: '', qty: 1, price: 0, years: 3, shoot: true })
  const [newSw, setNewSw] = useState({ name: '', cost: 0, cyc: 'm' })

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

  if (needCompany) return <div className="mk-card mk-empty">Chọn công ty (Xem như công ty) để xem nhân sự Marketing.</div>
  if (accessError) {
    return (
      <div className="mk-card mk-empty" role="alert">
        <p style={{ margin: '0 0 12px' }}>Không tải được phân quyền: {accessError}</p>
        <button type="button" className="mk-btn" onClick={onRetryAccess}>Thử lại</button>
      </div>
    )
  }

  return (
    <section className="mk-view mk-set">
      <h2 className="mk-sec" style={{ marginTop: 0 }}>Nhân sự</h2>
      <MktStaffTable box={box} money={money} ym={ym} onMonth={v => onPatchUi({ salM: v })} say={say} />
      <MktTeamWriters scope={scope} say={say} />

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
                      {k === 'quay' ? (
                        <input
                          type="number" min="0" step="0.5" aria-label={`Điểm ${v}`}
                          value={settings.k[k]}
                          disabled={locked}
                          onChange={e => localPoint(k, +e.target.value || 0)}
                        />
                      ) : kpi.data ? (
                        <MktNumCell
                          half label={`Điểm ${v}`} value={kpi.data.points[k]} disabled={!kpi.data.canEdit} say={say}
                          onSave={(value, was) => kpi.save({ kind: 'points', type: k, value, was, month: kpi.data.month }).then(() => { localPoint(k, value); onPointsSaved() })}
                        />
                      ) : kpi.status === 'error' ? '—' : '…'}
                    </td>
                    <td className="n">
                      <input
                        type="number" min="0" step="0.5" aria-label={`Giờ chuẩn ${v}`}
                        value={settings.h[k]} disabled={locked}
                        onChange={e => onUpdateState(prev => ({ ...prev, settings: { ...prev.settings, h: { ...prev.settings.h, [k]: +e.target.value || 0 } } }))}
                      />
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>

        {money && (
        <fieldset className="mk-fs" disabled={locked}>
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
        </fieldset>
        )}
      </div>

      <h2 className="mk-sec">KPI theo page (mỗi tháng)</h2>
      <div className="mk-card mk-scroll">
        <table className="mk-tbl">
          <thead>
            <tr><th>Page</th><th className="n">Post</th><th className="n">Video ngắn</th><th className="n">Video dài</th></tr>
          </thead>
          <tbody>
            {!kpi.data && <tr><td colSpan={4} className="mk-muted">{kpiWait}</td></tr>}
            {kpi.data && kpi.data.pages.map(p => (
              <tr key={p.id}>
                <td>{p.name}</td>
                {['post', 'video', 'long'].map(k => (
                  <td key={k} className="n">
                    <MktNumCell
                      label={`KPI ${p.name} ${TYPES[k]}`} value={p[k]} disabled={!kpi.data.canEdit} say={say}
                      onSave={(value, was) => kpi.save({ kind: 'page_kpi', subject: p.id, type: k, value, was, month: kpi.data.month })}
                    />
                  </td>
                ))}
              </tr>
            ))}
            {kpi.data && !kpi.data.pages.length && <tr><td colSpan={4} className="mk-muted">Chưa có page nào.</td></tr>}
            <tr><td colSpan={4} className="mk-small mk-kp-hdr"><b>Buổi quay mỗi tháng</b> · theo team</td></tr>
            {kpi.data && kpi.data.shoots.map(x => (
              <tr key={x.team}>
                <td>{TEAMN[x.team]}</td>
                <td className="n">
                  <MktNumCell
                    label={`KPI buổi quay ${TEAMN[x.team]}`} value={x.kpi} disabled={!kpi.data.canEdit} say={say}
                    onSave={(value, was) => kpi.save({ kind: 'team_shoot', subject: x.team, value, was, month: kpi.data.month })}
                  />
                </td>
                <td colSpan={2} className="mk-small mk-muted">buổi / tháng</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      {kpi.stale && <p className="mk-small mk-late" role="status">Chưa cập nhật được KPI, điểm quy đổi, đang hiện số cũ: {kpi.stale}</p>}

      <fieldset className="mk-fs" disabled={locked}>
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
      </fieldset>
    </section>
  )
}
