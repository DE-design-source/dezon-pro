/* Tab Chi phí: chi phí nội bộ (nhân sự, thiết bị, phần mềm, phát sinh) và quảng cáo của kỳ theo từng page. Máy chủ tính và chia
   (GET /marketing/costs), chỉ tài khoản quản trị xem được. Thiết bị dùng khi quay chia cho các buổi Đã quay xong đã chọn thiết bị đó. */
import { useEffect, useState } from 'react'
import { getMktCosts } from '../api'
import { CK, TEAMN, fmt, fmtM } from '../lib/mktEngine'
import { perfRange, todayVN } from '../lib/perfRange'
import { useMktPerf } from '../lib/useMktPerf'
import { RangeBar } from './MktCommon'

const FIELD = { ns: 'staff', tb: 'equipment', pm: 'software', ps: 'extra', ads: 'ads' }
const MODES = [['in', 'Chi phí nội bộ'], ['ads', 'Chi phí ads'], ['all', 'Cả hai']]
const UNITS = [['Chi phí / post', 'post', 'post'], ['Chi phí / video', 'video', 'video ngắn'], ['Chi phí / podcast', 'long', 'podcast']]
const add = (rows, f) => rows.reduce((s, r) => s + f(r), 0)

export default function MktCostTab({ ui, scope, needCompany, accessError, onRetryAccess, onPatchUi }) {
  // trang để qua đêm: quay về cửa sổ thì kỳ tính lại theo ngày mới
  const [today, setToday] = useState(todayVN)
  useEffect(() => {
    const onFocus = () => setToday(todayVN())
    window.addEventListener('focus', onFocus)
    return () => window.removeEventListener('focus', onFocus)
  }, [])
  const R = perfRange(ui, today)
  const box = useMktPerf(needCompany || accessError ? '' : scope, R.from, R.to, getMktCosts)
  const d = box.data
  const mode = ui.cm || 'all'
  const page = d && d.rows.some(r => r.id === ui.cpg) ? ui.cpg : ''

  if (needCompany) return <div className="mk-card mk-empty">Chọn công ty (Xem như công ty) để xem chi phí Marketing.</div>

  const error = accessError ? `Không tải được phân quyền: ${accessError}` : box.status === 'error' ? `Không tải được chi phí: ${box.error}` : ''
  return (
    <section className="mk-view mk-qs">
      <div className="mk-row" style={{ marginBottom: 14 }}>
        <RangeBar ui={ui} range={R} onChangeRange={onPatchUi} />
        {d && (
          <select aria-label="Chọn page" value={page} onChange={e => onPatchUi({ cpg: e.target.value })}>
            <option value="">Tất cả page · trung bình</option>
            {Object.keys(TEAMN).map(t => <Options key={t} label={TEAMN[t]} rows={d.rows.filter(r => !r.source && r.team === t)} />)}
            <Options label="Nguồn riêng" rows={d.rows.filter(r => r.source)} />
          </select>
        )}
        <span className="mk-sp" />
        <div className="mk-seg">
          {MODES.map(([k, name]) => (
            <button key={k} type="button" className={mode === k ? 'on' : undefined} onClick={() => onPatchUi({ cm: k })}>{name}</button>
          ))}
        </div>
      </div>
      {error && (
        <div className="mk-card mk-empty" role="alert">
          <p className="mk-late" style={{ margin: '0 0 12px' }}>{error}</p>
          <button type="button" className="mk-btn" onClick={accessError ? onRetryAccess : () => box.reload(false)}>Thử lại</button>
        </div>
      )}
      {!error && !d && <div className="mk-card mk-empty" role="status">Đang tải chi phí…</div>}
      {!error && d && (
        <>
          {box.stale && (
            <p className="mk-cost-note" role="status">
              Chưa cập nhật được, đang hiện dữ liệu cũ: {box.stale}{' '}
              <button type="button" className="mk-btn sm" onClick={() => box.reload(true)}>Thử lại</button>
            </p>
          )}
          {mode !== 'ads' && d.noPay.length > 0 && (
            <p className="mk-cost-note" role="status">
              Chưa nhập đủ lương hoặc giá job trong kỳ: {d.noPay.join(', ')}. Tổng chi phí nhân sự đang thiếu phần này (nhập ở tab Nhân sự & thiết lập).
            </p>
          )}
          <Body d={d} mode={mode} page={page} />
        </>
      )}
      <Rules />
    </section>
  )
}

function Options({ label, rows }) {
  if (!rows.length) return null
  return <optgroup label={label}>{rows.map(r => <option key={r.id} value={r.id}>{r.name}</option>)}</optgroup>
}

function Body({ d, mode, page }) {
  const keys = CK.filter(k => mode === 'all' || (mode === 'ads') === (k[0] === 'ads')).map(([k, name, color]) => ({ f: FIELD[k], name, color }))
  const totalOf = r => add(keys, k => r[k.f] || 0)
  const inner = r => r.staff + r.equipment + r.software + r.extra
  const un = d.unallocated
  const rest = mode === 'ads' ? 0 : totalOf(un)

  const shown = page ? d.rows.filter(r => r.id === page) : d.rows
  const one = page ? shown[0] : null
  const total = add(shown, totalOf) + (page ? 0 : rest)
  const ads = add(shown, r => r.ads)
  const leads = add(shown, r => r.leads)
  const max = Math.max(1, ...d.rows.map(totalOf))

  return (
    <>
      <div className="mk-kpis">
        <div>
          <small>Tổng chi phí {({ in: 'nội bộ', ads: 'ads', all: '(nội bộ + ads)' })[mode]}{one ? ` · ${one.name}` : ''}</small>
          <b>{fmtM(total)}</b>
          <span>{fmt(total)} đ</span>
        </div>
        {mode === 'all' && (
          <div>
            <small>Ads</small>
            <b>{fmtM(ads)}</b>
            <span>{total ? Math.round(ads / total * 100) : 0}% tổng chi phí</span>
          </div>
        )}
        <div>
          <small>Chi phí / lead</small>
          <b>{leads ? fmtM(total / leads) : '—'}</b>
          <span>{leads} lead</span>
        </div>
        {mode !== 'ads' && !(one && one.source) && UNITS.map(([label, kind, unit]) => {
          const n = add(shown, r => r.kinds[kind].count)
          const each = n ? add(shown, r => r.kinds[kind].cost) / n : 0
          return (
            <div key={kind}>
              <small>{label}</small>
              <b>{n ? fmtM(each) : '—'}</b>
              <span>{n ? `${n} ${unit} · ${fmt(each)} đ` : `chưa có ${unit} trong kỳ`}</span>
            </div>
          )
        })}
      </div>

      {mode !== 'ads' && (
        <p className="mk-small mk-muted" style={{ marginTop: -4, marginBottom: 14 }}>
          Chi phí / post, video, podcast tính trên chi phí nội bộ (nhân sự, thiết bị, phần mềm, phát sinh), không gồm ads. Chi phí của page chia cho từng bài theo điểm khối lượng. Không chọn page thì là trung bình mọi page.
        </p>
      )}

      <h2 className="mk-sec">Chi phí theo page</h2>
      <div className="mk-row mk-small mk-muted" style={{ marginBottom: 8 }}>
        {keys.map(k => <span key={k.f}><i className="mk-leg-dot" style={{ background: k.color }} />{k.name}</span>)}
      </div>
      <div className="mk-card mk-scroll">
        <table className="mk-tbl mk-stack mk-cost-tbl">
          <thead>
            <tr>
              <th>Page / nguồn</th>
              <th style={{ minWidth: 140 }}>Cơ cấu</th>
              {keys.map(k => <th key={k.f} className="n">{k.name}</th>)}
              <th className="n">Tổng</th>
              <th className="n">Lead</th>
              <th className="n">Chi phí / lead</th>
              {mode !== 'ads' && <th className="n">Chi phí / post quy đổi</th>}
            </tr>
          </thead>
          <tbody>
            {d.rows.map(r => {
              const t = totalOf(r)
              return (
                <tr key={r.id} className={page === r.id ? 'mk-selrow' : undefined}>
                  <td data-l="Page / nguồn"><div className="mk-tt">{r.name}<small>{r.source ? 'Nguồn riêng' : TEAMN[r.team]}</small></div></td>
                  <td data-l="Cơ cấu">
                    <div className="mk-bar" style={{ width: `${t ? Math.max(4, (t / max) * 100) : 0}%` }}>
                      {keys.map(k => <i key={k.f} style={{ width: `${t ? (r[k.f] / t) * 100 : 0}%`, background: k.color }} />)}
                    </div>
                  </td>
                  {keys.map(k => <td key={k.f} data-l={k.name} className="n">{fmt(r[k.f])}</td>)}
                  <td data-l="Tổng" className="n"><b>{fmt(t)}</b></td>
                  <td data-l="Lead" className="n">{r.leads}</td>
                  <td data-l="Chi phí / lead" className="n">{r.leads && t ? fmt(t / r.leads) : '—'}</td>
                  {mode !== 'ads' && <td data-l="Chi phí / post quy đổi" className="n">{r.points ? fmt(inner(r) / r.points) : '—'}</td>}
                </tr>
              )
            })}
            {rest > 0 && (
              <tr>
                <td data-l="Page / nguồn"><div className="mk-tt">Chưa phân bổ<small>người chưa có task được duyệt, thiết bị quay không có buổi Đã quay xong nào chọn trong kỳ</small></div></td>
                <td />
                {keys.map(k => <td key={k.f} data-l={k.name} className="n">{un[k.f] ? fmt(un[k.f]) : ''}</td>)}
                <td data-l="Tổng" className="n"><b>{fmt(rest)}</b></td>
                <td colSpan={3} />
              </tr>
            )}
          </tbody>
          <tfoot>
            <tr>
              <td data-l="Page / nguồn"><b>Tổng cộng</b></td>
              <td />
              {keys.map(k => <td key={k.f} data-l={k.name} className="n"><b>{fmt(add(d.rows, r => r[k.f]) + (un[k.f] || 0))}</b></td>)}
              <td data-l="Tổng" className="n"><b>{fmt(add(d.rows, totalOf) + rest)}</b></td>
              <td data-l="Lead" className="n"><b>{add(d.rows, r => r.leads)}</b></td>
              <td colSpan={mode === 'ads' ? 1 : 2} />
            </tr>
          </tfoot>
        </table>
      </div>
    </>
  )
}

function Rules() {
  return (
    <details className="mk-card mk-pad" style={{ marginTop: 16 }}>
      <summary><b>Cách phân bổ</b></summary>
      <ul className="mk-small">
        <li>Lương: chia theo ngày trong kỳ, rồi chia cho page theo điểm task mỗi người đã hoàn thành (được duyệt) trong kỳ. Content được tính mọi task của team mình.</li>
        <li>Head MKT: chia đôi cho 2 team, trong mỗi team chia theo điểm của từng page.</li>
        <li>Nhân sự Ads: lương cứng và thưởng KPI lũy tiến theo lead (tự tính), chia cho các page mình phụ trách theo chi tiêu ads.</li>
        <li>Thiết bị quay: khấu hao của cả kỳ chia đều cho các buổi Đã quay xong có ngày quay trong kỳ và đã chọn thiết bị đó, tính cho page của buổi. Kỳ không có buổi nào chọn thì nằm ở dòng Chưa phân bổ. Máy dựng, ổ cứng và phần mềm chia theo điểm (gồm điểm buổi quay).</li>
        <li>Chi phí / post, video, podcast: phần chi phí theo điểm buổi quay của page dồn vào video và podcast; page không có cả hai thì dồn vào post.</li>
        <li>Ads và lead tính theo nguồn: mỗi page chỉ nhận chi tiêu và lead từ kênh Facebook của chính nó. Google Ads, Zalo và Hotline là các nguồn riêng ở cuối bảng. Chi tiêu lấy từ tab Chi tiêu quảng cáo.</li>
        <li>Phát sinh (booking diễn viên, CTV, thuê địa điểm…) nhập trong task hoặc buổi quay và tính thẳng cho page đó. CTV trả theo job tự cộng theo giá job.</li>
      </ul>
    </details>
  )
}
