/* Tab Chi phí: phân bổ chi phí nội bộ (nhân sự, thiết bị, phần mềm, phát sinh) và chi phí quảng cáo theo từng page */
import { CK, PAGES, TEAMN, XCH, calcCosts, dzSort, fmt, fmtM, getRange } from '../lib/mktEngine'
import { RangeBar } from './MktCommon'

export default function MktCostTab({ state, onPatchUi }) {
  const { ui } = state
  const R = getRange(ui)
  const { res, un } = calcCosts(state, R)
  const mode = ui.cm || 'all'
  const pg = ui.cpg || ''

  const ALL = [
    ...PAGES.map(p => ({ id: p.id, name: p.name, sub: TEAMN[p.team] })),
    ...XCH.map(c => ({ id: c.id, name: c.name, sub: c.cost ? 'Nguồn riêng · Head MKT chạy' : 'Nguồn riêng · không có chi phí', src: 1 })),
  ]
  const keys = CK.filter(k => mode === 'all' || (mode === 'ads' ? k[0] === 'ads' : k[0] !== 'ads'))
  const tot = r => keys.reduce((a, k) => a + r[k[0]], 0)
  const inn = r => r.ns + r.tb + r.pm + r.ps

  const PS = pg ? ALL.filter(p => p.id === pg) : ALL
  const PP = PAGES.filter(p => !pg || p.id === pg)
  const sm = {}
  CK.forEach(k => { sm[k[0]] = PS.reduce((a, p) => a + res[p.id][k[0]], 0) })
  const T = keys.reduce((a, k) => a + sm[k[0]], 0) + (mode !== 'ads' && !pg ? un.ns + un.tb : 0)
  const lead = PS.reduce((a, p) => a + res[p.id].lead, 0)
  const cnt = ty => PP.reduce((a, p) => a + res[p.id][ty], 0)
  const cty = ty => PP.reduce((a, p) => a + ((res[p.id].ty || {})[ty] || 0), 0)
  const pname = pg ? (ALL.find(p => p.id === pg) || {}).name : ''
  const mx = Math.max(1, ...ALL.map(p => tot(res[p.id])))
  const rows = ALL.map(p => ({ p, r: res[p.id] })).sort((a, b) => dzSort(a.p, b.p))

  const renderUnit = (lb, ty, sub) => {
    const n = cnt(ty)
    const c = cty(ty)
    return (
      <div key={ty}>
        <small>{lb}</small>
        <b>{n ? fmtM(c / n) : '—'}</b>
        <span>{n ? `${n} ${sub} · ${fmt(Math.round(c / n))} đ` : `chưa có ${sub} trong kỳ`}</span>
      </div>
    )
  }

  return (
    <section className="mk-view">
      <div className="mk-row" style={{ marginBottom: 14 }}>
        <RangeBar ui={ui} onChangeRange={onPatchUi} />
        <select aria-label="Chọn page" value={pg} onChange={e => onPatchUi({ cpg: e.target.value })}>
          <option value="">Tất cả page · trung bình</option>
          <optgroup label="Team BRANDS">
            {PAGES.filter(p => p.team === 'BRANDS').map(p => <option key={p.id} value={p.id}>{p.name}</option>)}
          </optgroup>
          <optgroup label="Team THẦU">
            {PAGES.filter(p => p.team === 'THAU').map(p => <option key={p.id} value={p.id}>{p.name}</option>)}
          </optgroup>
          <optgroup label="Nguồn riêng">
            {XCH.map(c => <option key={c.id} value={c.id}>{c.name}</option>)}
          </optgroup>
        </select>
        <span className="mk-sp" />
        <div className="mk-seg">
          <button type="button" className={mode === 'in' ? 'on' : undefined} onClick={() => onPatchUi({ cm: 'in' })}>Chi phí nội bộ</button>
          <button type="button" className={mode === 'ads' ? 'on' : undefined} onClick={() => onPatchUi({ cm: 'ads' })}>Chi phí ads</button>
          <button type="button" className={mode === 'all' ? 'on' : undefined} onClick={() => onPatchUi({ cm: 'all' })}>Cả hai</button>
        </div>
      </div>

      <div className="mk-kpis">
        <div>
          <small>Tổng chi phí {({ in: 'nội bộ', ads: 'ads', all: '(nội bộ + ads)' })[mode]}{pg ? ` · ${pname}` : ''}</small>
          <b>{fmtM(T)}</b>
          <span>{fmt(T)} đ</span>
        </div>
        {mode === 'all' && keys.filter(k => k[0] === 'ads').map(k => (
          <div key={k[0]}>
            <small>{k[1]}</small>
            <b>{fmtM(sm[k[0]])}</b>
            <span>{T ? Math.round(sm[k[0]] / T * 100) : 0}% tổng chi phí</span>
          </div>
        ))}
        <div>
          <small>Chi phí / lead</small>
          <b>{lead ? fmtM(T / lead) : '—'}</b>
          <span>{lead} lead</span>
        </div>
        {mode !== 'ads' && !(pg && XCH.find(c => c.id === pg)) && (
          <>
            {renderUnit('Chi phí / post', 'post', 'post')}
            {renderUnit('Chi phí / video', 'video', 'video ngắn')}
            {renderUnit('Chi phí / podcast', 'long', 'podcast')}
          </>
        )}
      </div>

      <p className="mk-small mk-muted" style={{ marginTop: -4, marginBottom: 14 }}>
        Chi phí / post, video, podcast tính trên chi phí nội bộ (nhân sự, thiết bị, phần mềm, phát sinh), không gồm ads. Chi phí của page chia cho từng bài theo điểm khối lượng; chi phí buổi quay dồn vào video và podcast của chính page đó. Không chọn page thì là trung bình mọi page.
      </p>

      <h2 className="mk-sec">Chi phí theo page</h2>
      <div className="mk-row mk-small mk-muted" style={{ marginBottom: 8 }}>
        {keys.map(k => (
          <span key={k[0]}>
            <i className="mk-leg-dot" style={{ background: k[2] }} />
            {k[1]}
          </span>
        ))}
      </div>

      <div className="mk-card mk-scroll">
        <table className="mk-tbl mk-stack">
          <thead>
            <tr>
              <th>Page / nguồn</th>
              <th style={{ minWidth: 160 }}>Cơ cấu</th>
              {keys.map(k => <th key={k[0]} className="n">{k[1]}</th>)}
              <th className="n">Tổng</th>
              <th className="n">Lead</th>
              <th className="n">Chi phí / lead</th>
              {mode !== 'ads' && <th className="n">Chi phí / post quy đổi</th>}
            </tr>
          </thead>
          <tbody>
            {rows.map(({ p, r }) => {
              const t = tot(r)
              return (
                <tr key={p.id} className={pg === p.id ? 'mk-selrow' : undefined}>
                  <td data-l="Page / nguồn">
                    <div className="mk-tt">
                      {p.name}
                      <small>{p.sub}</small>
                    </div>
                  </td>
                  <td data-l="Cơ cấu">
                    <div className="mk-bar" style={{ width: `${Math.max(4, (t / mx) * 100)}%` }}>
                      {keys.map(k => (
                        <i key={k[0]} style={{ width: `${t ? (r[k[0]] / t) * 100 : 0}%`, background: k[2] }} />
                      ))}
                    </div>
                  </td>
                  {keys.map(k => <td key={k[0]} data-l={k[1]} className="n">{fmt(r[k[0]])}</td>)}
                  <td data-l="Tổng" className="n"><b>{fmt(t)}</b></td>
                  <td data-l="Lead" className="n">{r.lead}</td>
                  <td data-l="Chi phí / lead" className="n">{r.lead && t ? fmt(t / r.lead) : '—'}</td>
                  {mode !== 'ads' && <td data-l="Chi phí / post quy đổi" className="n">{r.pts ? fmt(inn(r) / r.pts) : '—'}</td>}
                </tr>
              )
            })}
            {mode !== 'ads' && (un.ns + un.tb) > 0 && (
              <tr>
                <td data-l="Page / nguồn">
                  <div className="mk-tt">
                    Chưa phân bổ
                    <small>người chưa có task được duyệt, thiết bị chưa dùng</small>
                  </div>
                </td>
                <td />
                {keys.map(k => (
                  <td key={k[0]} data-l={k[1]} className="n">
                    {k[0] === 'ns' ? fmt(un.ns) : k[0] === 'tb' ? fmt(un.tb) : ''}
                  </td>
                ))}
                <td data-l="Tổng" className="n"><b>{fmt(un.ns + un.tb)}</b></td>
                <td />
                <td />
                {mode !== 'ads' && <td />}
              </tr>
            )}
          </tbody>
        </table>
      </div>

      <details className="mk-card mk-pad" style={{ marginTop: 16 }}>
        <summary><b>Cách phân bổ</b></summary>
        <ul className="mk-small">
          <li>Lương: chia theo ngày trong kỳ, rồi chia cho page theo điểm task mỗi người đã hoàn thành (được duyệt) trong kỳ. Content được tính mọi task của team mình.</li>
          <li>Head MKT: chia đôi cho 2 team, trong mỗi team chia theo điểm của từng page.</li>
          <li>Nhân sự Ads: lương cứng và thưởng KPI lũy tiến theo lead (tự tính), chia cho các page mình phụ trách theo chi tiêu ads.</li>
          <li>Thiết bị quay: khấu hao tháng của từng thiết bị chia đều cho các buổi quay đã chọn thiết bị đó. Máy dựng, ổ cứng và phần mềm chia theo điểm.</li>
          <li>Ads và lead tính theo nguồn: mỗi page chỉ nhận chi tiêu và lead từ kênh Facebook của chính nó. Google Ads, Zalo và Hotline là các nguồn riêng ở cuối bảng.</li>
          <li>Phát sinh (booking diễn viên, CTV, thuê địa điểm…) nhập trong task hoặc buổi quay và tính thẳng cho page đó.</li>
        </ul>
      </details>
    </section>
  )
}
