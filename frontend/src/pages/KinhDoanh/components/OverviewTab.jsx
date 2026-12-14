import { useEffect, useMemo, useState } from 'react'
import {
  STAGE_LABEL, OV_ITEM_DEFS, OV_ITEM_ORDER, OV_LAYOUT_KEY, OV_PERIODS,
  OV_TREND_CHART_OPTIONS, OV_FUNNEL_CHART_OPTIONS,
} from '../../../data/kinhDoanhData'
import { FONT_STACK, fmtTy, startOfWeek, srcFold, srcLabels } from '../utils'
import { kenhCua, laNguonKhac, nguonKenh, nguonRieng, NGUON_KHAC } from '../nguon'
import { DeptFilter, TimeFilter } from './Filters'
import OverviewGrid from './OverviewGrid'
import { useKdMap, useKdOptions, useMkChannels, useMkAliases } from './ShortlistSelect'
import { ovTrendData, TrendLine, TrendBar, FunnelBars, FunnelColumns, FunnelDonut } from './OverviewCharts'
import { NONE as STAFF_NONE, staffAsg, staffIndex, staffKeyIn } from './PipelineTab'
import { listStaff } from '../api'

/* ===================== Tab Tổng quan (Overview dashboard) ===================== */

function loadPeriod() {
  try { return localStorage.getItem('siteflow-ov-period') || 'month' } catch { return 'month' }
}
function loadChartType() {
  try { return Object.assign({ trend: 'line', funnel: 'donut' }, JSON.parse(localStorage.getItem('siteflow-ov-chart-type-v2'))) }
  catch { return { trend: 'line', funnel: 'donut' } }
}

function DragDots() {
  return (
    <span className="kd-ov-kpi-drag-dots">
      <svg width="14" height="14" viewBox="0 0 24 24" fill="currentColor"><circle cx="8" cy="6" r="1.6" /><circle cx="16" cy="6" r="1.6" /><circle cx="8" cy="12" r="1.6" /><circle cx="16" cy="12" r="1.6" /><circle cx="8" cy="18" r="1.6" /><circle cx="16" cy="18" r="1.6" /></svg>
    </span>
  )
}

function ChartTypeSelect({ value, options, onChange }) {
  return (
    <select
      title="Chọn dạng biểu đồ" value={value} onChange={e => onChange(e.target.value)}
      style={{ border: '1px solid var(--border)', borderRadius: 6, padding: '4px 6px', fontSize: 10.5, fontFamily: 'inherit', background: 'var(--surface)', color: 'var(--text-muted)', cursor: 'pointer' }}
    >
      {options.map(([val, label]) => <option key={val} value={val}>{label}</option>)}
    </select>
  )
}

function ovComputeStats(leads) {
  const total = leads.length
  const closedWon = leads.filter(l => l.stage === 'chot-hd' || l.stage === 'thiet-ke' || l.stage === 'thi-cong')
  const closedLost = leads.filter(l => l.stage === 'truot-thau')
  const pipelineValue = leads.reduce((s, l) => s + l.value, 0)
  const closedValue = closedWon.reduce((s, l) => s + l.value, 0)
  const closeRate = total ? (closedWon.length / total * 100) : 0
  const lostRate = total ? (closedLost.length / total * 100) : 0
  const partnerCount = closedWon.filter(l => l.partner).length
  const partnerRate = closedWon.length ? (partnerCount / closedWon.length * 100) : 0
  return { total, closedWon, closedLost, pipelineValue, closedValue, closeRate, lostRate, partnerRate }
}

const WON_ = { 'chot-hd': 1, 'thiet-ke': 1, 'thi-cong': 1 }

/* Thẻ "Khách hàng theo tỉnh thành": kỳ đếm = khách TẠO trong tuần / tháng / năm này (theo giờ máy), hoặc tất cả */
const PROV_PERIODS = [['week', 'Tuần'], ['month', 'Tháng'], ['year', 'Năm'], ['all', 'Tất cả']]
const PROV_NONE = 'Chưa có tỉnh thành'
const PROV_TOP = 12
function loadProvPeriod() {
  try { const v = localStorage.getItem('siteflow-ov-prov-period'); return PROV_PERIODS.some(p => p[0] === v) ? v : 'month' } catch { return 'month' }
}
const isoDay_ = d => d.getFullYear() + '-' + String(d.getMonth() + 1).padStart(2, '0') + '-' + String(d.getDate()).padStart(2, '0')
/* [từ ngày, đến ngày] dạng yyyy-mm-dd của kỳ đang xem; null = tất cả */
function provRange(period) {
  const now = new Date()
  if (period === 'week') { const mon = startOfWeek(now); const sun = new Date(mon); sun.setDate(sun.getDate() + 6); return [isoDay_(mon), isoDay_(sun)] }
  if (period === 'month') return [isoDay_(new Date(now.getFullYear(), now.getMonth(), 1)), isoDay_(new Date(now.getFullYear(), now.getMonth() + 1, 0))]
  if (period === 'year') return [now.getFullYear() + '-01-01', now.getFullYear() + '-12-31']
  return null
}

export default function OverviewTab({ allLeads, leads: leadsDept, dept, onDeptChange, timeFilter, onTimeFilterChange }) {
  /* Bộ lọc nguồn khách hàng (riêng tab Tổng quan): 'all' hoặc tên nguồn; áp cho ô số, phễu, doanh số, cơ hội sắp chốt.
     Thẻ "Nguồn khách hàng" luôn tính mọi nguồn (theo phòng ban + thời gian) để so sánh, nguồn đang lọc được tô đậm */
  const [source, setSource] = useState('all')
  /* Nguồn = kênh ở Marketing ▸ Chi tiêu quảng cáo (+ Zalo, Hotline, kể cả tên cũ của kênh); nguồn Kinh doanh tự thêm / nguồn khác giữ tên riêng
     (gộp cách viết chỉ khác hoa thường); khách chưa có nguồn / "Khác" = Nguồn khác. Bên Marketing mọi nguồn ngoài kênh mới tính là Nguồn khác */
  const mkKenh = useMkChannels()
  const mkBd = useMkAliases()
  const srcTu = useKdOptions('srcKenh')
  const srcNames = useMemo(() => {
    const m = srcLabels(allLeads)
    srcTu.forEach(x => { const k = srcFold(x); if (k) m.set(k, x) })   // nguồn tự thêm: dùng đúng cách viết trong danh sách
    return m
  }, [allLeads, srcTu])
  const srcOf_ = l => kenhCua(l.source, mkKenh, mkBd) || (laNguonKhac(l.source) ? NGUON_KHAC : srcNames.get(srcFold(l.source)) || NGUON_KHAC)
  const srcList = [...new Set([...nguonKenh(mkKenh, mkBd), ...nguonRieng(srcTu, mkKenh, mkBd).map(x => srcNames.get(srcFold(x)) || x), ...leadsDept.map(srcOf_), NGUON_KHAC])]
  const srcKey = srcList.join('\n')
  // kênh đang lọc bị đổi tên / bỏ ở Marketing (tải lại danh sách): bỏ lọc, không để số về 0 mà ô chọn hiện "Tất cả nguồn"
  useEffect(() => { if (source !== 'all' && srcList.indexOf(source) < 0) setSource('all') }, [srcKey, source]) // eslint-disable-line react-hooks/exhaustive-deps
  /* Bộ lọc nhân sự phụ trách (riêng tab Tổng quan, cùng cách khớp với bộ lọc nhân sự ở Pipeline): khoá = tài khoản (username);
     người có tên trong khách = ô Quản lý + người phụ trách (trừ Admin Kinh doanh). Chưa tải xong danh sách tài khoản thì khoá ô chọn
     (khoá theo tên lúc chưa tải sẽ lệch khoá tài khoản sau khi tải); tải lỗi thì khớp theo tên như Pipeline */
  const [staff, setStaff] = useState('all')
  const [users, setUsers] = useState(null)
  const [staffReady, setStaffReady] = useState(false)
  useEffect(() => {
    let off = false
    listStaff().then(list => { if (!off) { setUsers(staffIndex(list)); setStaffReady(true) } }, () => { if (!off) setStaffReady(true) })
    return () => { off = true }
  }, [])
  const staffOf_ = l => [...new Set(staffAsg(l).map(a => staffKeyIn(users, a)).filter(Boolean))]
  const okStaff_ = l => { if (staff === 'all') return true; const ks = staffOf_(l); return ks.length ? ks.indexOf(staff) >= 0 : staff === STAFF_NONE }
  const staffLabel_ = k => {
    if (k === STAFF_NONE) return 'Chưa có người phụ trách'
    if (!users) return k
    if (k[0] === '~') {   // tên trùng nhiều tài khoản: nhãn = tên gốc đã lưu ở người phụ trách
      for (const l of allLeads) { const a = staffAsg(l).find(x => '~' + String(x.name).trim().toLowerCase() === k); if (a) return String(a.name).trim() }
      return k.slice(1)
    }
    const u = users.byU.get(k.toLowerCase())
    if (!u) return k
    return users.nameCnt.get(u.name.toLowerCase()) > 1 ? u.name + ' (@' + u.username + ')' : u.name
  }
  const leadsSrc = source === 'all' ? leadsDept : leadsDept.filter(l => srcOf_(l) === source)
  /* danh sách người + số khách tính theo phòng ban, thời gian, nguồn đang lọc; người đang chọn luôn có trong danh sách (kể cả 0 khách) */
  const staffCnt = new Map(staff !== 'all' ? [[staff, 0]] : [])
  leadsSrc.forEach(l => { const ks = staffOf_(l); (ks.length ? ks : [STAFF_NONE]).forEach(k => staffCnt.set(k, (staffCnt.get(k) || 0) + 1)) })
  const staffOpts = [...staffCnt.entries()].map(([v, n]) => ({ v, n, label: staffLabel_(v) }))
    .sort((a, b) => (a.v === STAFF_NONE) - (b.v === STAFF_NONE) || b.n - a.n || a.label.localeCompare(b.label, 'vi'))
  const leadsStaff = staff === 'all' ? leadsDept : leadsDept.filter(okStaff_)
  const leads = staff === 'all' ? leadsSrc : leadsSrc.filter(okStaff_)
  const allLeadsSrc = allLeads.filter(l => (source === 'all' || srcOf_(l) === source) && okStaff_(l))
  const [ovPeriod, setOvPeriod] = useState(loadPeriod)
  const [ovChartType, setOvChartType] = useState(loadChartType)
  const [provPeriod, setProvPeriodRaw] = useState(loadProvPeriod)
  const setProvPeriod = v => { setProvPeriodRaw(v); try { localStorage.setItem('siteflow-ov-prov-period', v) } catch { /* bỏ qua */ } }
  const geoMap = useKdMap('geo')
  const provOf = l => { const g = geoMap[String(l.id)] || {}; return String(g.tinh || g.kv || '').trim() || PROV_NONE }

  function changePeriod(key) {
    setOvPeriod(key)
    try { localStorage.setItem('siteflow-ov-period', key) } catch { /* bỏ qua */ }
  }
  function changeChartType(widget, value) {
    const next = { ...ovChartType, [widget]: value }
    setOvChartType(next)
    try { localStorage.setItem('siteflow-ov-chart-type-v2', JSON.stringify(next)) } catch { /* bỏ qua */ }
  }

  const s = ovComputeStats(leads)
  const now = new Date()
  const thisMonth = now.getFullYear() + '-' + String(now.getMonth() + 1).padStart(2, '0') // tháng theo giờ máy (VN), không UTC
  const newThisMonth = leads.filter(l => (l.createdAt || '').slice(0, 7) === thisMonth).length
  /* [nhãn, giá trị, chú thích, màu] */
  const kpis = {
    'kpi-pipeline': ['Tổng giá trị pipeline', fmtTy(s.pipelineValue), `${s.total} cơ hội đang theo dõi`, 'var(--sales)'],
    'kpi-leads': ['Khách hàng tiềm năng', s.total, `+${newThisMonth} trong tháng này`],
    'kpi-close-rate': ['Tỷ lệ chốt hợp đồng', s.closeRate.toFixed(0) + '%', 'Trên tổng số cơ hội', 'var(--success)'],
    'kpi-closed-value': ['Đã chốt tháng này', fmtTy(s.closedValue), `${s.closedWon.length} hợp đồng`, 'var(--success)'],
    'kpi-lost-rate': ['Tỷ lệ hợp đồng rớt', s.lostRate.toFixed(0) + '%', `${s.closedLost.length} cơ hội trượt thầu`, 'var(--danger)'],
    'kpi-partner-rate': ['Chuyển giao cho đối tác', s.partnerRate.toFixed(0) + '%', 'Trên các hợp đồng đã chốt', 'var(--primary)'],
  }

  function widgetHeader(id) {
    if (id === 'trend') {
      return (
        <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
          <div style={{ display: 'flex', border: '1px solid var(--border)', borderRadius: 8, overflow: 'hidden', flex: 'none' }}>
            {OV_PERIODS.map(([key, label]) => (
              <button
                key={key} draggable={false} onClick={() => changePeriod(key)}
                style={{ border: 'none', cursor: 'pointer', padding: '6px 11px', fontSize: 11.5, fontWeight: 600, fontFamily: 'inherit', background: ovPeriod === key ? 'var(--primary-tint)' : 'none', color: ovPeriod === key ? 'var(--primary)' : 'var(--text-muted)' }}
              >{label}</button>
            ))}
          </div>
          <ChartTypeSelect value={ovChartType.trend} options={OV_TREND_CHART_OPTIONS} onChange={v => changeChartType('trend', v)} />
        </div>
      )
    }
    if (id === 'provinces') {
      return (
        <div style={{ display: 'flex', border: '1px solid var(--border)', borderRadius: 8, overflow: 'hidden', flex: 'none' }}>
          {PROV_PERIODS.map(([key, label]) => (
            <button
              key={key} type="button" draggable={false} onClick={() => setProvPeriod(key)}
              style={{ border: 'none', cursor: 'pointer', padding: '6px 11px', fontSize: 11.5, fontWeight: 600, fontFamily: 'inherit', background: provPeriod === key ? 'var(--primary-tint)' : 'none', color: provPeriod === key ? 'var(--primary)' : 'var(--text-muted)' }}
            >{label}</button>
          ))}
        </div>
      )
    }
    if (id === 'funnel') return <ChartTypeSelect value={ovChartType.funnel} options={OV_FUNNEL_CHART_OPTIONS} onChange={v => changeChartType('funnel', v)} />
    return null
  }

  function widgetBody(id) {
    if (id === 'trend') {
      const data = ovTrendData(allLeadsSrc, ovPeriod)
      return ovChartType.trend === 'bar' ? <TrendBar {...data} /> : <TrendLine {...data} />
    }
    if (id === 'funnel') {
      if (ovChartType.funnel === 'columns') return <FunnelColumns leads={leads} />
      if (ovChartType.funnel === 'donut') return <FunnelDonut leads={leads} />
      return <FunnelBars leads={leads} />
    }
    if (id === 'provinces') {
      /* đếm khách tạo trong kỳ theo tỉnh (cùng bộ lọc nguồn / phòng ban / thời gian ở đầu trang); 12 tỉnh nhiều nhất, còn lại gộp "Tỉnh khác" */
      const r = provRange(provPeriod)
      const inP = r ? leads.filter(l => { const d = String(l.createdAt || '').slice(0, 10); return d && d >= r[0] && d <= r[1] }) : leads
      const m = new Map()
      inP.forEach(l => { const k = provOf(l); m.set(k, (m.get(k) || 0) + 1) })
      let rows = [...m.entries()].map(([k, n]) => ({ k, n })).sort((a, b) => (a.k === PROV_NONE) - (b.k === PROV_NONE) || b.n - a.n || a.k.localeCompare(b.k, 'vi'))
      const named = rows.filter(x => x.k !== PROV_NONE), none = rows.find(x => x.k === PROV_NONE)
      if (named.length > PROV_TOP) {
        const rest = named.slice(PROV_TOP)
        rows = [...named.slice(0, PROV_TOP), { k: 'Tỉnh khác (' + rest.length + ')', n: rest.reduce((t, x) => t + x.n, 0), other: true, title: rest.map(x => x.k + ': ' + x.n).join(', ') }, ...(none ? [none] : [])]
      }
      const max = rows.reduce((mx, x) => Math.max(mx, x.n), 0) || 1
      const label = (PROV_PERIODS.find(p => p[0] === provPeriod) || [, ''])[1].toLowerCase()
      if (!inP.length) return <div style={{ fontSize: 12.5, color: 'var(--text-muted)', padding: '12px 0' }}>{provPeriod === 'all' ? 'Chưa có khách hàng nào.' : 'Chưa có khách hàng nào được tạo trong ' + label + ' này.'}</div>
      return (
        <div className="kd-prov">
          <div className="kd-prov-sum">{inP.length} khách {provPeriod === 'all' ? '' : 'tạo trong ' + label + ' này '}· {named.length} tỉnh thành</div>
          {rows.map(x => (
            <div key={x.k} className={'kd-prov-r' + (x.k === PROV_NONE ? ' none' : '') + (x.other ? ' other' : '')} title={x.title || x.k + ': ' + x.n + ' khách'}>
              <span className="nm">{x.k}</span>
              <span className="bar"><em style={{ width: Math.max(2, x.n / max * 100) + '%' }} /></span>
              <span className="mono n">{x.n}</span>
            </div>
          ))}
        </div>
      )
    }
    if (id === 'sources') {
      /* mỗi nguồn: số cơ hội, giá trị pipeline, tỷ lệ chốt; thanh dài theo nguồn nhiều cơ hội nhất; bấm dòng = lọc theo nguồn đó */
      const rows = srcList.map(k => {
        const ls = leadsStaff.filter(l => srcOf_(l) === k)
        const won = ls.filter(l => WON_[l.stage]).length
        return { k, n: ls.length, val: ls.reduce((t, l) => t + (Number(l.value) || 0), 0), rate: ls.length ? won / ls.length * 100 : 0 }
      }).filter(r => r.n > 0).sort((a, b) => b.n - a.n || b.val - a.val)
      const max = rows.reduce((m, r) => Math.max(m, r.n), 0) || 1
      if (!rows.length) return <div style={{ fontSize: 12.5, color: 'var(--text-muted)', padding: '12px 0' }}>Chưa có khách hàng nào.</div>
      return (
        <div className="kd-src">
          <div className="kd-src-h"><span>Nguồn</span><span>Cơ hội</span><span>Pipeline</span><span>Tỷ lệ chốt</span></div>
          {rows.map(r => (
            <button type="button" key={r.k} className={'kd-src-r' + (source === r.k ? ' on' : '')} title={source === r.k ? 'Bỏ lọc nguồn' : 'Lọc theo nguồn ' + r.k}
              onClick={() => setSource(source === r.k ? 'all' : r.k)}>
              <span className="nm"><b>{r.k}</b><i><em style={{ width: Math.max(3, r.n / max * 100) + '%' }} /></i></span>
              <span className="mono n">{r.n}</span>
              <span className="mono">{fmtTy(r.val)}</span>
              <span className="mono rt">{r.rate.toFixed(0)}%</span>
            </button>
          ))}
        </div>
      )
    }
    /* Cơ hội sắp chốt */
    const items = leads.filter(l => l.stage === 'bao-gia' || l.stage === 'dam-phan').sort((a, b) => b.value - a.value).slice(0, 4)
    if (!items.length) return <div style={{ fontSize: 12.5, color: 'var(--text-muted)', padding: '12px 0' }}>Chưa có cơ hội nào sắp chốt.</div>
    return items.map((l, i) => (
      <div key={l.id} style={{ display: 'flex', alignItems: 'center', gap: 12, padding: '9px 0', ...(i < items.length - 1 ? { borderBottom: '1px solid var(--border)' } : null) }}>
        <span style={{ flex: 1, fontSize: 13, fontWeight: 600 }}>{l.name}{l.type ? ' — ' + l.type : ''}</span>
        <span style={{ fontSize: 12, color: 'var(--text-muted)' }}>{STAGE_LABEL[l.stage]}</span>
        <span className="mono" style={{ fontSize: 13, fontWeight: 700, color: 'var(--sales)' }}>{fmtTy(l.value)}</span>
      </div>
    ))
  }

  function renderItem(id) {
    const def = OV_ITEM_DEFS[id]
    if (def.kind === 'kpi') {
      const [label, value, caption, color] = kpis[id]
      return (
        <div className="kd-ov-kpi-card kd-grid-drag-handle" title="Kéo để di chuyển">
          <DragDots />
          <div style={{ fontFamily: FONT_STACK, fontSize: 11, letterSpacing: '.06em', textTransform: 'uppercase', color: 'var(--text-muted)' }}>{label}</div>
          <div className="mono" style={{ fontFamily: FONT_STACK, fontWeight: 800, fontSize: 24, ...(color ? { color } : null) }}>{value}</div>
          <div style={{ fontSize: 12, color: 'var(--text-muted)' }}>{caption}</div>
        </div>
      )
    }
    return (
      <div className="kd-ov-widget-card">
        {/* Khung hẹp: tiêu đề cắt bằng dấu …, cụm nút tự xuống dòng thay vì tràn ra ngoài */}
        <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', flexWrap: 'wrap', gap: 10, marginBottom: 14, flex: 'none' }}>
          <div className="kd-grid-drag-handle kd-ov-widget-title-handle" title="Kéo để di chuyển" style={{ minWidth: 0, maxWidth: '100%' }}>
            <DragDots />
            <h3 style={{ fontSize: 14.5, fontWeight: 700, minWidth: 0, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>{def.title}</h3>
          </div>
          {widgetHeader(id)}
        </div>
        <div className="kd-ov-widget-body">{widgetBody(id)}</div>
      </div>
    )
  }

  return (
    <>
      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 14, flexWrap: 'wrap' }}>
        <div style={{ display: 'flex', alignItems: 'center', gap: 10, flexWrap: 'wrap' }}>
          <label className={'kd-src-flt' + (source !== 'all' ? ' on' : '')} title="Lọc theo nguồn khách hàng">
            <span>Nguồn</span>
            <select value={source} onChange={e => setSource(e.target.value)}>
              <option value="all">Tất cả nguồn</option>
              {srcList.map(k => <option key={k} value={k}>{k}</option>)}
            </select>
          </label>
          <label className={'kd-src-flt' + (staff !== 'all' ? ' on' : '')} title={staffReady ? 'Lọc theo nhân sự phụ trách' : 'Đang tải danh sách nhân sự…'}>
            <span>Phụ trách</span>
            <select value={staff} onChange={e => setStaff(e.target.value)} disabled={!staffReady}>
              <option value="all">Tất cả nhân sự</option>
              {staffOpts.map(o => <option key={o.v} value={o.v}>{o.label + ' (' + o.n + ')'}</option>)}
            </select>
          </label>
        </div>
        <div style={{ display: 'flex', alignItems: 'center', gap: 8, flexWrap: 'wrap' }}>
          <DeptFilter dept={dept} onChange={onDeptChange} />
          <TimeFilter filter={timeFilter} onChange={onTimeFilterChange} />
        </div>
      </div>
      <OverviewGrid order={OV_ITEM_ORDER} defs={OV_ITEM_DEFS} storageKey={OV_LAYOUT_KEY} renderItem={renderItem} />
    </>
  )
}
