import { useEffect, useId, useRef, useState } from 'react'
import { createPortal } from 'react-dom'
import { listLeads } from '../../KinhDoanh/api'
import { STAGE_LABEL } from '../../../data/kinhDoanhData'
import DatePicker from '../../../components/ui/DatePicker'
import { kenhCua, nguonKenh } from '../../KinhDoanh/nguon'
import { useKdMap } from '../../KinhDoanh/components/ShortlistSelect'

/* Hiệu quả kênh quảng cáo: ghép chi tiêu theo kênh (bảng nhập chi tiêu của tab này) với khách hàng tiềm năng tiếp nhận ở tab
   Kinh doanh (lead có "Nguồn khách hàng" = tên kênh). Có bộ lọc thời gian riêng và 3 chế độ xem:
   - Tổng quan: 5 ô tổng + bảng theo kênh (chi tiêu, lead, chi phí / lead, đã chốt, tỉ lệ chốt, giá trị cơ hội); Zalo, Hotline là kênh có ô tích, nguồn khác gộp 1 dòng
   - Biểu đồ: chi tiêu / lead / chi phí mỗi lead / tỉ lệ chốt theo kênh (mỗi biểu đồ 1 số đo) + lead và chi tiêu theo ngày
   - Từng page: chọn 1 kênh -> số tổng, từng ngày (chi tiêu, lead) và danh sách lead của kênh
   Props: data {kenh, ngay: [{d, v: [số theo kênh]}]}, kenh [tên kênh được xem], visible, access (khối người được xem, chỉ quản trị),
   Picker (ô Chọn kênh của AdsSpendTab), combo [{ten, kenh}], onSaveCombo(ks), onDelCombo(ten): bộ lọc kênh riêng của báo cáo này
   (MarkUp 2026-11-16 16:40) - chỉ lọc ở đây, không đổi lựa chọn của "Chi theo kênh" */
const KHAC_K = '__nguon_khac__'   // khoá ô tích dòng Nguồn khác (không trùng tên kênh)
const WON = ['chot-hd', 'bao-gia-thi-cong', 'thiet-ke', 'thi-cong']
const VIEWS = [['tong', 'Tổng quan'], ['bieudo', 'Biểu đồ'], ['page', 'Từng page']]
/* bộ lọc thời gian giống Bảng nhập chi tiêu hằng ngày (phiếu IT #76): Hôm nay · Hôm qua · Tháng (chuyển tháng trước / sau) · Tuần này · 7 ngày qua · Tuỳ chọn · Mọi lúc */
const KY = [['homnay', 'Hôm nay'], ['homqua', 'Hôm qua'], ['thang', 'Tháng'], ['tuan', 'Tuần này'], ['7n', '7 ngày qua'], ['tuy', 'Tuỳ chọn'], ['tat', 'Mọi lúc']]
/* Lọc lead theo sao đánh giá (kdOptions.rating) và giá trị ước tính, như bộ lọc của Kinh doanh (phiếu IT #75); chỉ lọc lead, không lọc chi tiêu.
   Mỗi ô chọn được nhiều mục: lead đạt nếu thuộc 1 trong các mục đã chọn của ô (hoặc), và đạt cả hai ô; không chọn mục nào = không lọc */
const SAO = [['5', '5 sao'], ['4', '4 sao'], ['3', '3 sao'], ['2', '2 sao'], ['1', '1 sao'], ['0', 'Chưa đánh giá']]
const GIA = [['0', 'Chưa có giá trị', v => !(v > 0)], ['lt1', 'Dưới 1 tỷ', v => v > 0 && v < 1], ['1-3', '1 - 3 tỷ', v => v >= 1 && v < 3],
  ['3-5', '3 - 5 tỷ', v => v >= 3 && v < 5], ['5-10', '5 - 10 tỷ', v => v >= 5 && v < 10], ['gt10', 'Từ 10 tỷ', v => v >= 10]]
const thangNay = () => { const d = new Date(); return d.getFullYear() + '-' + String(d.getMonth() + 1).padStart(2, '0') }
const thangCong = (k, n) => { const d = new Date(+k.slice(0, 4), +k.slice(5, 7) - 1 + n, 1); return d.getFullYear() + '-' + String(d.getMonth() + 1).padStart(2, '0') }
const nhanThang = k => 'Tháng ' + Number(k.slice(5, 7)) + '/' + k.slice(0, 4)
const vnd = n => (Math.round(Number(n) || 0)).toLocaleString('vi-VN')
const gon = n => {
  n = Number(n) || 0
  if (n >= 1e9) return (Math.round(n / 1e7) / 100).toLocaleString('vi-VN') + ' tỷ'
  if (n >= 1e6) return (Math.round(n / 1e4) / 100).toLocaleString('vi-VN') + ' tr'
  return vnd(n)
}
const pct = (a, b) => (b ? Math.round((a / b) * 100) + '%' : '—')
const pad = n => String(n).padStart(2, '0')
const iso = d => d.getFullYear() + '-' + pad(d.getMonth() + 1) + '-' + pad(d.getDate())
const addD = (s, n) => { const [y, m, d] = s.split('-').map(Number); return iso(new Date(y, m - 1, d + n)) }
const dm = s => s.slice(8, 10) + '/' + s.slice(5, 7)

function range(ky, tuy, thang) {
  const now = new Date()
  const today = iso(now)
  const khoang = (tu, den) => ({ tu, den, nhan: dm(tu) + ' – ' + dm(den) + '/' + den.slice(0, 4) })
  if (ky === 'thang') { const y = +thang.slice(0, 4), m = +thang.slice(5, 7) - 1; return { tu: iso(new Date(y, m, 1)), den: iso(new Date(y, m + 1, 0)), nhan: nhanThang(thang) } }
  if (ky === 'tuan') { const t2 = new Date(now); t2.setDate(now.getDate() - ((now.getDay() + 6) % 7)); const cn = new Date(t2); cn.setDate(t2.getDate() + 6); return khoang(iso(t2), iso(cn)) }
  if (ky === 'homnay') return { tu: today, den: today, nhan: 'Hôm nay ' + dm(today) + '/' + today.slice(0, 4) }
  if (ky === 'homqua') { const hq = addD(today, -1); return { tu: hq, den: hq, nhan: 'Hôm qua ' + dm(hq) + '/' + hq.slice(0, 4) } }
  if (ky === '7n') return khoang(addD(today, -6), today)
  if (ky === 'tuy') return tuy.tu && tuy.den && tuy.tu <= tuy.den ? { tu: tuy.tu, den: tuy.den, nhan: dm(tuy.tu) + ' – ' + dm(tuy.den) + '/' + tuy.den.slice(0, 4) } : { tu: null, den: null, nhan: 'Chọn khoảng ngày', chua: true }
  return { tu: null, den: null, nhan: 'Mọi lúc' }
}

/* Biểu đồ thanh ngang: 1 số đo / biểu đồ; best = thanh được nhấn mạnh */
function Bars({ title, rows, fmt, best, note }) {
  const max = Math.max(1, ...rows.map(r => r.v || 0))
  return (
    <div className="mk-ld-chart bars">
      <div className="ct"><b>{title}</b>{note && <span>{note}</span>}</div>
      {rows.map(r => (
        <div key={r.k} className={'br' + (best && best === r.k ? ' best' : '') + (r.v ? '' : ' zero')} title={r.k + ': ' + (r.v ? fmt(r.v) : '—')}>
          <span className="lb">{r.k}</span>
          <span className="tr"><i style={{ width: ((r.v || 0) / max) * 100 + '%' }} /></span>
          <span className="vl">{r.v ? fmt(r.v) : '—'}</span>
        </div>
      ))}
    </div>
  )
}

/* Cột theo ngày (số lead hoặc chi tiêu), hover = số của ngày */
function Days({ title, days, get, fmt, note }) {
  const max = Math.max(1, ...days.map(get))
  return (
    <div className="mk-ld-chart days">
      <div className="ct"><b>{title}</b>{note && <span>{note}</span>}</div>
      <div className="cols">
        {days.map(d => {
          const v = get(d)
          return (
            <div key={d.d} className={'col' + (v ? '' : ' zero')} title={dm(d.d) + ': ' + (v ? fmt(v) : '0')}>
              <i style={{ height: (v / max) * 100 + '%' }} />
            </div>
          )
        })}
      </div>
      <div className="ax"><span>{days.length ? dm(days[0].d) : ''}</span><span>{days.length ? dm(days[days.length - 1].d) : ''}</span></div>
    </div>
  )
}

/* Ô lọc chọn nhiều (cùng kiểu hộp "Chọn kênh" của AdsSpendTab: .mk-ads-kpick + .mk-ads-pick, hộp vẽ ra .mk-page);
   ds [[khoá, nhãn]], chon [khoá]; nhãn nút: không chọn = rong, 1 mục = tên mục, nhiều mục = tên nối dấu phẩy hoặc "nhom: n" khi dài */
function LocPicker({ ds, chon, onChange, rong, nhom, ariaLabel, title }) {
  const [mo, setMo] = useState(null)
  const hop = useRef(null); const nut = useRef(null)
  const idHop = useId()
  useEffect(() => {
    if (!mo) return undefined
    const dong = e => { if (hop.current && !hop.current.contains(e.target) && nut.current && !nut.current.contains(e.target)) setMo(null) }
    const esc = e => { if (e.key === 'Escape') { setMo(null); if (nut.current) nut.current.focus() } }
    // focus chuyển ra ngoài hộp và nút (Tab, trình đọc màn hình) cũng đóng như bấm ngoài;
    // hộp đặt cố định theo vị trí nút lúc mở: cuộn trang (trừ cuộn trong hộp) hoặc đổi cỡ cửa sổ thì đóng, không để hộp lệch khỏi nút
    const cuon = e => { if (!(hop.current && hop.current.contains(e.target))) setMo(null) }
    const doiCo = () => setMo(null)
    document.addEventListener('mousedown', dong); document.addEventListener('keydown', esc); document.addEventListener('focusin', dong)
    window.addEventListener('scroll', cuon, true); window.addEventListener('resize', doiCo)
    const o = hop.current && hop.current.querySelector('input')
    if (o) o.focus({ preventScroll: true })
    return () => {
      document.removeEventListener('mousedown', dong); document.removeEventListener('keydown', esc); document.removeEventListener('focusin', dong)
      window.removeEventListener('scroll', cuon, true); window.removeEventListener('resize', doiCo)
    }
  }, [mo])
  const moHop = () => {
    if (mo) { setMo(null); return }
    // getBoundingClientRect trả px đã nhân zoom của app (html { zoom: var(--z-app) }), top / left của hộp fixed lại bị nhân zoom lần nữa: chia về px CSS
    const z = parseFloat(getComputedStyle(document.documentElement).zoom) || 1
    const r = nut.current.getBoundingClientRect()
    setMo({ top: r.bottom / z + 6, left: Math.max(8, Math.min(r.left / z, window.innerWidth / z - 238)) })
  }
  const boChon = () => { onChange([]); const o = hop.current && hop.current.querySelector('.ds input'); if (o) o.focus() }
  const doi = k => onChange(chon.indexOf(k) >= 0 ? chon.filter(x => x !== k) : ds.map(x => x[0]).filter(x => x === k || chon.indexOf(x) >= 0))
  const ten = ds.filter(x => chon.indexOf(x[0]) >= 0).map(x => x[1])
  const noi = ten.join(', ')
  const nhan = !ten.length ? rong : ten.length === 1 || noi.length <= 22 ? noi : nhom + ': ' + ten.length
  // mũi tên lên / xuống chuyển giữa các ô tích (đang ở nút chân hộp: xuống = ô đầu, lên = ô cuối);
  // Tab ra khỏi hộp (sau nút cuối, hoặc Shift+Tab trước ô đầu) thì đóng hộp, trả focus về nút
  const phim = e => {
    if (e.key === 'Tab') {
      const fs = [...hop.current.querySelectorAll('input, button')]
      const i = fs.indexOf(document.activeElement)
      if (i < 0 || (e.shiftKey ? i === 0 : i === fs.length - 1)) { e.preventDefault(); setMo(null); nut.current.focus() }
      return
    }
    if (e.key !== 'ArrowDown' && e.key !== 'ArrowUp') return
    const os = [...hop.current.querySelectorAll('.ds input')]
    const i = os.indexOf(document.activeElement)
    e.preventDefault()
    const j = i < 0 ? (e.key === 'ArrowDown' ? 0 : os.length - 1) : (i + (e.key === 'ArrowDown' ? 1 : os.length - 1)) % os.length
    os[j].focus()
  }
  return (
    <>
      <button type="button" ref={nut} className={'mk-ads-kpick' + (ten.length ? ' on' : '')} onClick={moHop} aria-label={ariaLabel} aria-haspopup="dialog" aria-expanded={!!mo} aria-controls={mo ? idHop : undefined} title={ten.length > 1 ? title + ': ' + noi : title}>
        <span className="nh">{nhan}</span> <span aria-hidden="true">▾</span>
      </button>
      {mo && createPortal(
        <div ref={hop} id={idHop} className="mk-ads-pick mk-ld-lpick" role="dialog" aria-label={ariaLabel} style={{ top: mo.top, left: mo.left }} onKeyDown={phim}>
          <div className="ds">
            <label className={ten.length ? '' : 'on'}>
              <input type="checkbox" checked={!ten.length} onChange={() => onChange([])} />
              <span className="t"><b>{rong}</b><i>Tất cả, không lọc</i></span>
            </label>
            {ds.map(([k, l]) => (
              <label key={k} className={chon.indexOf(k) >= 0 ? 'on' : ''}>
                <input type="checkbox" checked={chon.indexOf(k) >= 0} onChange={() => doi(k)} />
                <span className="t"><b>{l}</b></span>
              </label>
            ))}
          </div>
          <div className="ft"><span>Đã chọn {ten.length}</span>{ten.length > 0 && <button type="button" onClick={boChon}>Bỏ chọn</button>}<button type="button" className="xong" onClick={() => { setMo(null); nut.current.focus() }}>Xong</button></div>
        </div>, (nut.current && nut.current.closest('.mk-page')) || document.body
      )}
    </>
  )
}

/* nhớ giao diện của khối trong phiên (rời trang / Back / F5 trả về đúng chỗ cũ); đọc hỏng hoặc giá trị không hợp lệ -> mặc định phần đó */
const NAV_KEY = 'mk-nav-hq'
const readHqNav = () => { try { const v = JSON.parse(sessionStorage.getItem(NAV_KEY) || 'null'); return v && typeof v === 'object' && !Array.isArray(v) ? v : {} } catch { return {} } }
const writeHqNav = v => { try { sessionStorage.setItem(NAV_KEY, JSON.stringify(v)) } catch { /* bỏ qua */ } }
const khoaOf = (v, ds) => (Array.isArray(v) ? [...new Set(v.map(String))].filter(k => ds.some(x => x[0] === k)) : [])
const ngayOk = s => (typeof s === 'string' && /^\d{4}-(0[1-9]|1[0-2])-(0[1-9]|[12]\d|3[01])$/.test(s) ? s : '')
const tuyOf = v => { const tu = ngayOk(v && v.tu), den = ngayOk(v && v.den); return tu && den && tu > den ? { tu: '', den: '' } : { tu, den } }
const tatOf = v => (v && typeof v === 'object' && !Array.isArray(v) ? Object.fromEntries(Object.keys(v).filter(k => k && v[k] === 1).map(k => [k, 1])) : {})

let cache = null
export default function AdsLeadDash({ data, kenh: kenhQc, visible, access, Picker, combo = [], onSaveCombo, onDelCombo, onRange }) {
  /* Kênh = kênh quảng cáo đang xem + Zalo, Hotline (có ô tích như kênh quảng cáo, chi tiêu = 0 nếu bảng nhập không có cột cùng tên).
     Lead thuộc kênh nào: cùng quy tắc với Nguồn khách hàng ở Kinh doanh (KinhDoanh/nguon.js, có tên cũ khi đổi tên kênh) */
  const kenhAll = kenhQc.concat(nguonKenh(data.kenh, data.biDanh).slice(data.kenh.length))
  const kenhOf = l => kenhCua(l.source, data.kenh, data.biDanh)
  const [nav0] = useState(readHqNav)
  const [tat, setTat] = useState(() => tatOf(nav0.tat))   // kênh bỏ khỏi báo cáo {tên: 1}
  const kenh = kenhAll.filter(k => !tat[k])
  // dòng Nguồn khác cũng có ô tích (MarkUp 2026-12-03: tổng gồm cả nguồn khác); Chọn kênh / combo không đổi ô này
  const khacOn = !tat[KHAC_K]
  const datChon = ks => { const m = {}; kenhAll.forEach(k => { if (ks.indexOf(k) < 0) m[k] = 1 }); if (!khacOn) m[KHAC_K] = 1; setTat(m) }
  // ô tích ở bảng Tổng quan: bỏ tích = không tính tiền / lead của kênh đó (MarkUp 2026-11-17)
  const tich = k => setTat(m => { const n = { ...m }; if (n[k]) delete n[k]; else n[k] = 1; return n })
  const hetOn = kenh.length === kenhAll.length && khacOn
  const tichHet = () => setTat(hetOn ? Object.fromEntries([...kenhAll, KHAC_K].map(k => [k, 1])) : {})
  const [leads, setLeads] = useState(cache)
  const [loi, setLoi] = useState('')
  const [view, setView] = useState(() => (VIEWS.some(x => x[0] === nav0.view) ? nav0.view : 'tong'))
  const [ky, setKy] = useState(() => (KY.some(x => x[0] === nav0.ky) ? nav0.ky : 'thang'))
  const [tuy, setTuy] = useState(() => tuyOf(nav0.tuy))
  const [thang, setThangS] = useState(() => (typeof nav0.thang === 'string' && /^\d{4}-(0[1-9]|1[0-2])$/.test(nav0.thang) ? nav0.thang : thangNay()))
  const setThang = k => { setKy('thang'); setThangS(k) }
  const [sao, setSao] = useState(() => khoaOf(nav0.sao, SAO))   // các mức sao đã chọn (rỗng = không lọc)
  const [gia, setGia] = useState(() => khoaOf(nav0.gia, GIA))   // các khoảng giá trị đã chọn
  const rating = useKdMap('rating')
  const giaFn = GIA.filter(x => gia.indexOf(x[0]) >= 0).map(x => x[2])
  const okLoc = l => (!sao.length || sao.indexOf(String(Number(rating[String(l.id)]) || 0)) >= 0)
    && (!giaFn.length || giaFn.some(f => f((Number(l.valueVnd) || 0) / 1e9)))
  const [page, setPage] = useState(() => (typeof nav0.page === 'string' ? nav0.page : ''))
  // ghi lại mỗi khi đổi; phụ thuộc là chuỗi / giá trị nguyên thuỷ, effect không đặt state nên không lặp
  const tatKhoa = Object.keys(tat).sort().join('\n')
  useEffect(() => {
    writeHqNav({ view, ky, thang, tuy: { tu: tuy.tu, den: tuy.den }, sao, gia, page, tat: Object.fromEntries(tatKhoa ? tatKhoa.split('\n').map(k => [k, 1]) : []) })
  }, [view, ky, thang, tuy.tu, tuy.den, sao.join(','), gia.join(','), page, tatKhoa]) // eslint-disable-line react-hooks/exhaustive-deps
  useEffect(() => {
    if (!visible) return undefined
    let live = true
    listLeads().then(ls => { cache = ls; if (live) { setLeads(ls); setLoi('') } }, e => { if (live) setLoi((e && e.message) || 'Không tải được khách hàng tiềm năng') })
    return () => { live = false }
  }, [visible])

  const r = range(ky, tuy, thang)
  // báo kỳ đang chọn ra ngoài: ô số đầu tab Chi tiêu quảng cáo tính theo cùng bộ lọc này (MarkUp 2026-11-17)
  // kèm các kênh đang tích: ô số chỉ tính tiền / lead của các kênh này
  const kenhKhoa = kenh.join('\n')
  useEffect(() => { if (onRange) onRange({ ky, tu: r.tu, den: r.den, nhan: r.nhan, chua: !!r.chua, kenh }) }, [ky, r.tu, r.den, r.nhan, kenhKhoa]) // eslint-disable-line react-hooks/exhaustive-deps
  const inR = d => d && (!r.tu || d >= r.tu) && (!r.den || d <= r.den)
  const ds = (leads || []).filter(l => inR(String(l.createdAt || '').slice(0, 10)) && okLoc(l))
  const ngay = (data.ngay || []).filter(x => inR(x.d))
  const chiK = k => { const i = data.kenh.indexOf(k); return i < 0 ? 0 : ngay.reduce((a, x) => a + (Number(x.v[i]) || 0), 0) }
  const sum = list => ({
    lead: list.length,
    won: list.filter(l => WON.indexOf(l.stage) >= 0).length,
    val: list.reduce((a, l) => a + (Number(l.valueVnd) || 0), 0),
  })
  const rowsAll = kenhAll.map(k => ({ k, on: !tat[k], chi: chiK(k), list: ds.filter(l => kenhOf(l) === k) })).map(x => ({ ...x, ...sum(x.list) }))
  const rows = rowsAll.filter(x => x.on)
  const khac = sum(ds.filter(l => kenhAll.indexOf(kenhOf(l)) < 0))   // lead ngoài mọi kênh (kể cả kênh đang bỏ tích)
  const t = [...rows, ...(khacOn ? [{ chi: 0, ...khac }] : [])].reduce((a, x) => ({ chi: a.chi + x.chi, lead: a.lead + x.lead, won: a.won + x.won, val: a.val + x.val }), { chi: 0, lead: 0, won: 0, val: 0 })
  const maxLead = Math.max(1, ...rowsAll.map(x => x.lead))
  // chưa có chi tiêu hoặc chưa có lead = 0 -> hiện "—" (dòng kênh, dòng tổng, ô số dùng chung)
  const cpl = x => (x.lead && x.chi ? x.chi / x.lead : 0)
  const best = rows.filter(x => cpl(x)).sort((a, b) => cpl(a) - cpl(b))[0]

  /* các ngày của kỳ (Mọi lúc: từ ngày sớm nhất có số / có lead, tối đa 120 ngày gần nhất) */
  const days = (() => {
    let tu = r.tu
    let den = r.den
    if (!tu || !den) {
      const all = [...(data.ngay || []).map(x => x.d), ...(leads || []).map(l => String(l.createdAt || '').slice(0, 10)).filter(Boolean)].sort()
      if (!all.length) return []
      den = all[all.length - 1]; tu = all[0]
      if (addD(den, -119) > tu) tu = addD(den, -119)
    }
    const out = []
    for (let d = tu, n = 0; d <= den && n < 400; d = addD(d, 1), n++) out.push(d)
    return out
  })()
  const dayRows = (pick, list) => days.map(d => {
    const x = (data.ngay || []).find(y => y.d === d)
    const i = pick ? data.kenh.indexOf(pick) : -1
    const chi = !x ? 0 : pick ? (i < 0 ? 0 : Number(x.v[i]) || 0) : kenh.reduce((a, k) => { const j = data.kenh.indexOf(k); return a + (j < 0 ? 0 : Number(x.v[j]) || 0) }, 0)
    return { d, chi, lead: list.filter(l => String(l.createdAt || '').slice(0, 10) === d).length }
  })

  const pg = page && kenh.indexOf(page) >= 0 ? page : (rows.slice().sort((a, b) => b.chi - a.chi || b.lead - a.lead)[0] || {}).k || ''
  const pr = rows.find(x => x.k === pg)

  return (
    <div className="mk-ads-card mk-ld">
      <div className="mk-ads-h mk-ld-h">
        <span className="mk-ads-ht">
          <span className="ic" aria-hidden="true">
            <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><path d="M3 3v18h18" /><path d="m7 15 4-4 3 3 5-6" /></svg>
          </span>
          <b>Hiệu quả kênh: chi tiêu ↔ khách hàng tiềm năng</b>
        </span>
        <div className="mk-ld-seg" role="tablist" aria-label="Chế độ xem">
          {VIEWS.map(([k, l]) => <button key={k} type="button" role="tab" aria-selected={view === k} className={view === k ? 'on' : ''} onClick={() => setView(k)}>{l}</button>)}
        </div>
        {/* bộ lọc kênh: Chọn kênh + combo đã lưu + Lưu combo */}
        {Picker && (
          <div className="mk-ld-kloc">
            <Picker ds={kenhAll} chon={kenh} onChange={datChon} />
            {combo.map(c => {
              const co = c.kenh.filter(k => kenhAll.indexOf(k) >= 0)
              const dang = co.length && co.length === kenh.length && co.every(k => kenh.indexOf(k) >= 0)
              return (
                <span key={c.ten} className={'mk-ads-cb' + (dang ? ' on' : '')} title={c.ten + ': ' + c.kenh.join(' + ')}>
                  <button type="button" onClick={() => datChon(co)}>{c.ten}<i>{co.length}</i></button>
                  {onDelCombo && <button type="button" className="x" title={'Xoá combo ' + c.ten} onClick={() => onDelCombo(c.ten)}>×</button>}
                </span>
              )
            })}
            {onSaveCombo && <button type="button" className="mk-ads-cbmoi" onClick={() => onSaveCombo(kenh)} title="Lưu các kênh đang chọn thành 1 combo (phím tắt) - vd Nhà thầu = HM Cons + Dezon">+ Lưu combo</button>}
          </div>
        )}
        {/* lọc lead theo sao / giá trị (phiếu IT #75) */}
        <div className="mk-ld-loc">
          <LocPicker ds={SAO} chon={sao} onChange={setSao} rong="Mọi mức sao" nhom="Mức sao" ariaLabel="Lọc lead theo sao đánh giá" title="Chỉ tính lead có các mức sao đã chọn" />
          <LocPicker ds={GIA} chon={gia} onChange={setGia} rong="Mọi giá trị" nhom="Giá trị" ariaLabel="Lọc lead theo giá trị ước tính" title="Chỉ tính lead có giá trị ước tính trong các khoảng đã chọn" />
        </div>
        {/* chọn thời gian cùng kiểu Bảng nhập chi tiêu hằng ngày (phiếu IT #76) */}
        <div className="mk-ld-ky mk-ads-loc">
          <div className="mk-ads-seg" role="radiogroup" aria-label="Thời gian">
            {KY.map(([k, l]) => <button key={k} type="button" role="radio" aria-checked={ky === k} className={ky === k ? 'on' : ''} onClick={() => setKy(k)}>{l}</button>)}
          </div>
          {ky === 'thang' && (
            <div className="mk-ads-thang">
              <button type="button" title="Tháng trước" onClick={() => setThang(thangCong(thang, -1))}>‹</button>
              <label title="Chọn tháng"><b>{nhanThang(thang)}</b><input type="month" value={thang} onChange={e => { if (e.target.value) setThang(e.target.value) }} /></label>
              <button type="button" title="Tháng sau" onClick={() => setThang(thangCong(thang, 1))}>›</button>
              {thang !== thangNay() && <button type="button" className="nay" onClick={() => setThang(thangNay())}>Tháng này</button>}
            </div>
          )}
          {ky === 'tuy' && (
            <div className="mk-ads-thang">
              <DatePicker value={tuy.tu} max={tuy.den || undefined} clearable onChange={v => setTuy(x => ({ ...x, tu: v }))} ariaLabel="Từ ngày" />
              <span>–</span>
              <DatePicker value={tuy.den} min={tuy.tu || undefined} clearable onChange={v => setTuy(x => ({ ...x, den: v }))} ariaLabel="Đến ngày" />
            </div>
          )}
          {ky !== 'thang' && ky !== 'tuy' && <span className="mk-ads-kyn">{r.nhan}</span>}
        </div>
        {access}
      </div>

      {loi && <div className="mk-ld-err">Chưa xem được số lead: {loi}. Cần quyền tab Kinh doanh.</div>}
      {!loi && r.chua && <div className="mk-ld-hint">Chọn ngày bắt đầu và ngày kết thúc để xem.</div>}
      {!loi && !r.chua && (
        <>
          <div className="mk-ld-kpi">
            <div><span>Chi tiêu quảng cáo · {r.nhan}</span><b>{gon(t.chi)}</b><em>{vnd(t.chi)} đ</em></div>
            <div><span>Lead từ các kênh</span><b>{leads ? t.lead : '…'}</b><em>{!khac.lead ? 'trong kỳ' : khacOn ? 'gồm ' + khac.lead + ' lead nguồn khác' : '+ ' + khac.lead + ' lead nguồn khác (chưa tính)'}</em></div>
            <div><span>Chi phí / lead</span><b>{cpl(t) ? gon(cpl(t)) : '—'}</b><em>{best ? 'Rẻ nhất: ' + best.k : 'chưa đủ số liệu'}</em></div>
            <div><span>Đã chốt</span><b>{t.won}</b><em>Tỉ lệ chốt {pct(t.won, t.lead)}</em></div>
            <div><span>Giá trị cơ hội</span><b>{gon(t.val)}</b><em>{t.chi ? 'Gấp ' + (Math.round((t.val / t.chi) * 10) / 10).toLocaleString('vi-VN') + ' lần chi tiêu' : '—'}</em></div>
          </div>

          {view === 'tong' && (
            <div className="mk-ld-wrap">
              <table className="mk-ld-t">
                <thead>
                  <tr>
                    <th className="ck"><input type="checkbox" checked={hetOn} ref={el => { if (el) el.indeterminate = !hetOn && (kenh.length > 0 || khacOn) }} onChange={tichHet} title="Tích / bỏ tích tất cả kênh" aria-label="Tích tất cả kênh" /></th>
                    <th>Kênh (page)</th><th className="n">Chi tiêu</th><th>Lead</th><th className="n">Chi phí / lead</th><th className="n">Đã chốt</th><th className="n">Tỉ lệ chốt</th><th className="n">Giá trị cơ hội</th></tr>
                </thead>
                <tbody>
                  {rowsAll.map(x => (
                    <tr key={x.k} className={(x.on ? (x.chi || x.lead ? '' : 'mute') : 'off') + ' click'} onClick={() => { if (x.on) { setPage(x.k); setView('page') } else tich(x.k) }}
                      title={x.on ? 'Bấm để xem chi tiết page này' : 'Đang bỏ khỏi tổng - bấm để tích lại'}>
                      <td className="ck" onClick={e => e.stopPropagation()}><input type="checkbox" checked={x.on} onChange={() => tich(x.k)} aria-label={'Tính kênh ' + x.k} /></td>
                      <td className="k">{x.k}</td>
                      <td className="n">{x.chi ? vnd(x.chi) : '—'}</td>
                      <td className="bar"><div><span className="b"><i style={{ width: (x.lead / maxLead) * 100 + '%' }} /></span><b>{x.lead}</b></div></td>
                      <td className={'n' + (best && best.k === x.k ? ' best' : '')}>{cpl(x) ? vnd(cpl(x)) : '—'}</td>
                      <td className="n">{x.won || '—'}</td>
                      <td className="n">{pct(x.won, x.lead)}</td>
                      <td className="n">{x.val ? gon(x.val) : '—'}</td>
                    </tr>
                  ))}
                  {khac.lead > 0 && (
                    <tr className={'other' + (khacOn ? '' : ' off')} title={khacOn ? 'Lead ngoài các kênh: đang tính vào tổng' : 'Đang bỏ khỏi tổng - tích để tính lại'}>
                      <td className="ck"><input type="checkbox" checked={khacOn} onChange={() => tich(KHAC_K)} aria-label="Tính lead nguồn khác" /></td>
                      <td className="k">Nguồn khác <em>(giới thiệu, email…)</em></td>
                      <td className="n">—</td>
                      <td className="bar"><div><span className="b"><i style={{ width: Math.min(100, (khac.lead / maxLead) * 100) + '%' }} /></span><b>{khac.lead}</b></div></td>
                      <td className="n">—</td>
                      <td className="n">{khac.won || '—'}</td>
                      <td className="n">{pct(khac.won, khac.lead)}</td>
                      <td className="n">{khac.val ? gon(khac.val) : '—'}</td>
                    </tr>
                  )}
                </tbody>
                <tfoot>
                  <tr><td className="ck" /><td>Tổng các kênh{kenh.length < kenhAll.length ? ' (' + kenh.length + '/' + kenhAll.length + ' kênh đã tích)' : ''}{khac.lead && !khacOn ? ' · chưa tính nguồn khác' : ''}</td><td className="n">{vnd(t.chi)}</td><td className="bar"><div><b>{t.lead}</b></div></td><td className="n">{cpl(t) ? vnd(cpl(t)) : '—'}</td><td className="n">{t.won}</td><td className="n">{pct(t.won, t.lead)}</td><td className="n">{gon(t.val)}</td></tr>
                </tfoot>
              </table>
            </div>
          )}

          {view === 'bieudo' && (
            <div className="mk-ld-charts">
              <Bars title="Chi tiêu theo kênh" note="đ" rows={rows.map(x => ({ k: x.k, v: x.chi }))} fmt={gon} />
              <Bars title="Lead theo kênh" note="lead" rows={rows.map(x => ({ k: x.k, v: x.lead }))} fmt={v => String(v)} />
              <Bars title="Chi phí mỗi lead" note="thấp hơn là tốt" rows={rows.map(x => ({ k: x.k, v: cpl(x) }))} fmt={gon} best={best && best.k} />
              <Bars title="Tỉ lệ chốt" note="% lead đã chốt" rows={rows.map(x => ({ k: x.k, v: x.lead ? (x.won / x.lead) * 100 : 0 }))} fmt={v => Math.round(v) + '%'} />
              <Days title="Lead theo ngày" note={r.nhan} days={dayRows(null, ds.filter(l => { const k = kenhOf(l); return kenh.indexOf(k) >= 0 || (khacOn && kenhAll.indexOf(k) < 0) }))} get={d => d.lead} fmt={v => v + ' lead'} />
              <Days title="Chi tiêu theo ngày" note={r.nhan} days={dayRows(null, [])} get={d => d.chi} fmt={v => vnd(v) + ' đ'} />
            </div>
          )}

          {view === 'page' && (
            <div className="mk-ld-page">
              <div className="mk-ld-pages">
                {rows.map(x => (
                  <button key={x.k} type="button" className={x.k === pg ? 'on' : ''} onClick={() => setPage(x.k)}>
                    <b>{x.k}</b><span>{x.lead} lead · {x.chi ? gon(x.chi) : '0'}</span>
                  </button>
                ))}
              </div>
              {pr && (
                <div className="mk-ld-pd">
                  <div className="mk-ld-kpi sm">
                    <div><span>Chi tiêu</span><b>{gon(pr.chi)}</b><em>{vnd(pr.chi)} đ</em></div>
                    <div><span>Lead</span><b>{pr.lead}</b><em>{pct(pr.lead, t.lead + (khacOn ? 0 : khac.lead))} tổng lead</em></div>
                    <div><span>Chi phí / lead</span><b>{cpl(pr) ? gon(cpl(pr)) : '—'}</b><em>{cpl(t) ? 'TB các kênh ' + gon(cpl(t)) : '—'}</em></div>
                    <div><span>Đã chốt</span><b>{pr.won}</b><em>Tỉ lệ chốt {pct(pr.won, pr.lead)}</em></div>
                    <div><span>Giá trị cơ hội</span><b>{gon(pr.val)}</b><em>{pr.chi ? 'Gấp ' + (Math.round((pr.val / pr.chi) * 10) / 10).toLocaleString('vi-VN') + ' lần chi tiêu' : '—'}</em></div>
                  </div>
                  <div className="mk-ld-charts two">
                    <Days title={'Chi tiêu theo ngày · ' + pr.k} note={r.nhan} days={dayRows(pr.k, [])} get={d => d.chi} fmt={v => vnd(v) + ' đ'} />
                    <Days title={'Lead theo ngày · ' + pr.k} note={r.nhan} days={dayRows(pr.k, pr.list)} get={d => d.lead} fmt={v => v + ' lead'} />
                  </div>
                  <div className="mk-ld-leads">
                    <div className="ct"><b>Khách hàng tiềm năng từ {pr.k}</b><span>{pr.list.length} lead</span></div>
                    {pr.list.length ? (
                      <table className="mk-ld-t">
                        <thead><tr><th>Ngày</th><th>Khách hàng</th><th>Giai đoạn</th><th className="n">Giá trị ước tính</th></tr></thead>
                        <tbody>
                          {pr.list.slice().sort((a, b) => String(b.createdAt).localeCompare(String(a.createdAt))).map(l => (
                            <tr key={l.id}>
                              <td>{dm(String(l.createdAt || '').slice(0, 10))}</td>
                              <td className="k">{l.name || '—'}</td>
                              <td><span className={'mk-ld-stg' + (WON.indexOf(l.stage) >= 0 ? ' won' : '')}>{STAGE_LABEL[l.stage] || l.stage || '—'}</span></td>
                              <td className="n">{Number(l.valueVnd) ? gon(l.valueVnd) : '—'}</td>
                            </tr>
                          ))}
                        </tbody>
                      </table>
                    ) : <div className="mk-ld-hint">Chưa có lead nào chọn nguồn "{pr.k}" trong kỳ này.</div>}
                  </div>
                </div>
              )}
            </div>
          )}

          {!rows.some(x => x.lead) && leads && view !== 'page' && <div className="mk-ld-hint">Chưa có lead nào trùng tên kênh trong kỳ. Ở tab Kinh doanh, chọn "Nguồn khách hàng" trong nhóm Marketing để lead được tính vào kênh.</div>}
        </>
      )}
    </div>
  )
}
