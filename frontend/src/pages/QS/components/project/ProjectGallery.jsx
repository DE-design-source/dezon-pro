import { useEffect, useMemo, useRef, useState } from 'react'
import Icon from '../../../../components/ui/Icon'
import { useQs } from '../../state/QsData'
import { showTab, isSharedProj, isPeerProj, onList, sharedPart } from '../../state/store'
import { safeUrl_, money, qbNorm_ } from '../../lib/format.js'
import { mediaUrl } from '../../api/files'
import { dezonUrl_, nenTangOf } from '../../lib/dashModel.js'
import ProjectDetail from './ProjectDetail'
import { statCache, loadStats_, onStatsReset, dropStat_, statErr_ } from './projectStats'
import StatFail from './StatFail'
import { useMoreOnScroll } from '../common/useMoreOnScroll'
import { useFitLevel } from '../common/useFitLevel'
import { useItemOff } from './itemAccess'
import { qsCanOwn, useQsCan } from '../../state/qsAccess'
import ProjectCreate from './ProjectCreate'
import DezonImportButton from './DezonImport'
import ExcelImportButton from './ExcelImport'
import './gallery.css'

/* Trang "Danh sách dự án" (tham khảo dezon.vn/du-an): ô tìm lớn, hàng lọc (Nền tảng · Trạng thái · Khu vực · Phân khúc),
   lưới thẻ dự án 3 cột. Bấm thẻ = trang chi tiết dự án (ProjectDetail). Dự án chưa có ảnh bìa nên thẻ dùng nền màu theo tên + chữ cái đầu.
   Khu vực = đoạn cuối của địa chỉ; Nền tảng: nenTangOf (giá trị đã chọn, chưa chọn thì theo link dezon.vn).
   Dự án của Dezon được chia sẻ cho công ty (dungChung): nhãn "Dezon" trên ảnh bìa, chip lọc "Dự án Dezon", chỉ xem
   (trang chi tiết không sửa được; phần không được chia sẻ như ảnh / giá thì không hiện).
   N63: chỉ hiện dự án đã duyệt (onList). Dự án của công ty chưa duyệt chỉ nằm ở Bảng điều khiển, nhưng trang chi tiết vẫn mở được
   (vừa nhập xong, bấm từ trang khác). Dự án chung của công ty khác (duAnChung): nhãn "Dự án chung", không có trạng thái, giá, link Dezon. */
const kv_ = x => { const a = String(x.diaChi || '').split(',').map(t => t.trim()).filter(Boolean); return a.length ? a[a.length - 1] : '' }
const nenTang_ = x => (isPeerProj(x) ? '' : nenTangOf(x))
/* nhãn ngắn của ô lọc khi băng thiếu chỗ (data-fit >= 4) */
const NHAN_GON = { loaiHinh: 'Loại', ncc: 'NCC' }
const GROUPS = [
  ['nenTang', 'Nền tảng', nenTang_],
  ['loaiHinh', 'Loại dự án', x => String(x.loaiHinh || '').trim()],
  ['trangThai', 'Trạng thái', x => (isPeerProj(x) ? '' : String(x.trangThai || '').trim() || 'Bản nháp')],
  ['khuVuc', 'Khu vực', kv_],
  ['phanKhuc', 'Phân khúc', x => String(x.phanKhuc || '').trim()],
  /* Nhà cung cấp = thương hiệu các dòng báo giá của dự án (nhiều giá trị / dự án, đọc từ statCache sau khi đếm) */
  ['ncc', 'Nhà cung cấp', x => (statCache[x.maDA] && statCache[x.maDA].ncc) || [], { multi: true }],
]
/* Chế độ xem (nhớ trong máy): Lưới lớn 3 cột · Lưới nhỏ (thẻ gọn, nhiều cột) · Danh sách (mỗi dự án 1 hàng) */
const PG_VIEWS = [['big', 'Lưới lớn', 'grid'], ['small', 'Lưới nhỏ', 'table'], ['list', 'Danh sách', 'listLines']]
const PGV_LS = 'qs_pg_view'
const pgvGet = () => { try { const v = localStorage.getItem(PGV_LS); return PG_VIEWS.some(x => x[0] === v) ? v : 'big' } catch (e) { return 'big' } }
const HUES = [212, 196, 168, 28, 262, 340, 145, 18]
const hue_ = s => { let h = 0; for (const c of String(s || '')) h = (h * 31 + c.charCodeAt(0)) >>> 0; return HUES[h % HUES.length] }
const initials_ = s => String(s || '?').trim().split(/\s+/).slice(0, 2).map(w => w[0]).join('').toUpperCase()

export default function ProjectGallery() {
  const { projects: tatCa, cur, selectProject, visibleSeq, consumeIntent, panelVisible } = useQs()
  // dự án của mình đã duyệt, rồi dự án chung mới duyệt, rồi kho dự án Dezon (hàng nghìn dự án: để cuối thì không ai thấy)
  const projects = useMemo(() => {
    const bac = x => (isPeerProj(x) ? 1 : x.duyetDS ? 0 : 2)
    return (tatCa || []).filter(onList).sort((x, y) => bac(x) - bac(y))
  }, [tatCa])
  const nChua = (tatCa || []).length - projects.length   // dự án của công ty chưa duyệt lên danh sách
  const dashOn = useQsCan()('dash', 'view'), guiOk = qsCanOwn('duan', 'edit')
  const [q, setQ] = useState('')
  /* Phân quyền N21 cấp 4: Bộ lọc, Nhà cung cấp tham gia (thẻ + bộ lọc), Tổng tiền báo giá */
  const off = useItemOff()
  const fltOn = !off('dsduan', 'filters'), nccOn = !off('dsduan', 'ncc'), tongOn = !off('dsduan', 'tong')
  const FLT_GROUPS = useMemo(() => (!fltOn ? [] : nccOn ? GROUPS : GROUPS.filter(g => g[0] !== 'ncc')), [fltOn, nccOn])
  const [flt, setFlt] = useState({})
  const [open, setOpen] = useState('')       // nhóm lọc đang mở danh sách
  const [coBG0, setCoBG] = useState(false)    // chip "Dự án có báo giá"
  const coBG = fltOn && coBG0
  const nDz = projects.filter(x => isSharedProj(x) && !isPeerProj(x)).length
  const [dz0, setDz] = useState(false)        // chip "Dự án Dezon" (chỉ hiện khi có dự án Dezon được chia sẻ)
  const dzOnly = fltOn && nDz > 0 && dz0
  const [pgv, setPgvSt] = useState(pgvGet)
  const setPgv = v => { setPgvSt(v); try { localStorage.setItem(PGV_LS, v) } catch (e) { /* bỏ qua */ } }
  /* Số cột của lưới (kéo thanh trượt 2-9, mốc 3 · 6 · 9; nhớ trong máy theo từng chế độ lưới). Mặc định: Lưới lớn 4, Lưới nhỏ 6 */
  const COLS_DEF = { big: 4, small: 6 }
  const [cols, setColsSt] = useState(() => { try { return { ...COLS_DEF, ...JSON.parse(localStorage.getItem('qs_pg_cols') || '{}') } } catch (e) { return COLS_DEF } })
  const setCols = n => setColsSt(c => { const x = { ...c, [pgv]: n }; try { localStorage.setItem('qs_pg_cols', JSON.stringify(x)) } catch (e) { /* bỏ qua */ } return x })
  const nCol = cols[pgv] || COLS_DEF[pgv] || 4
  /* Số liệu thẻ (statCache) của mọi dự án chỉ đọc khi trang đang hiện (1 lần gọi gộp); rời trang thì thôi chờ */
  const PAGE = 60
  const vis = panelVisible('dsduan')
  const [statVer, setStatVer] = useState(0)
  const [rv, setRv] = useState(0)   // tăng khi số đã đếm bị xoá (resetStats, về từ trang chi tiết) -> đếm lại
  useEffect(() => onStatsReset(() => { setStatVer(v => v + 1); setRv(v => v + 1) }), [])
  useEffect(() => {
    if (!vis) return undefined
    setStatVer(v => v + 1)   // số đã do trang khác đếm xong (loadStats_ không báo): bộ lọc theo số tính lại
    const ctl = new AbortController()
    loadStats_(projects || [], () => { if (!ctl.signal.aborted) setStatVer(v => v + 1) }, { signal: ctl.signal })
    return () => ctl.abort()
  }, [projects, vis, rv])
  const nErr = statErr_(projects)   // đọc lỗi: chưa biết dự án có gì, không coi là 0
  const statDone = !nErr && projects.every(x => statCache[x.maDA])
  const chuaTxt = nErr ? 'Chưa tải được số liệu của ' + nErr + ' dự án.' : 'Đang đếm dòng báo giá của các dự án…'
  const nCoBG = projects.filter(x => statCache[x.maDA] && statCache[x.maDA].n > 0).length
  const qq = q.trim().toLowerCase()
  const val_ = (g, x) => { const v = g[2](x); return Array.isArray(v) ? v : (v ? [v] : []) }
  const sel_ = k => (FLT_GROUPS.some(g => g[0] === k) ? Object.keys(flt[k] || {}) : [])
  const pass = (x, skip) => FLT_GROUPS.every(g => { if (g[0] === skip) return true; const m = flt[g[0]]; if (!m || !Object.keys(m).length) return true; return val_(g, x).some(v => m[v]) })
  const passQ = x => !qq || [x.ten, x.kienTrucSu, x.khachHang, x.diaChi, x.phanKhuc, x.nhuCau, x.quyMo, x.trangThai].some(v => String(v || '').toLowerCase().indexOf(qq) >= 0)
  const shown = useMemo(() => projects.filter(x => passQ(x) && pass(x) && (!dzOnly || (isSharedProj(x) && !isPeerProj(x))) && (!coBG || (statCache[x.maDA] && statCache[x.maDA].n > 0))), [projects, qq, flt, coBG, dzOnly, statVer, FLT_GROUPS])   // eslint-disable-line react-hooks/exhaustive-deps
  const nFlt = Object.values(flt).reduce((n, m) => n + Object.keys(m || {}).length, 0) + (coBG ? 1 : 0) + (dzOnly ? 1 : 0)
  const togVal = (k, v) => setFlt(f => { const m = { ...(f[k] || {}) }; if (m[v]) delete m[v]; else m[v] = 1; return { ...f, [k]: m } })
  const setAll = (k, vals) => setFlt(f => { const m = { ...(f[k] || {}) }; vals.forEach(v => { m[v] = 1 }); return { ...f, [k]: m } })
  const [ddq, setDdq] = useState('')            // ô tìm trong danh sách đang mở
  const ddRef = useRef(null)
  useEffect(() => {
    if (!open) return undefined
    setDdq('')
    const down = e => { if (ddRef.current && !ddRef.current.contains(e.target)) setOpen('') }
    const key = e => { if (e.key === 'Escape') setOpen('') }
    document.addEventListener('mousedown', down); document.addEventListener('keydown', key)
    return () => { document.removeEventListener('mousedown', down); document.removeEventListener('keydown', key) }
  }, [open])
  /* Vẽ dần: lim thẻ đầu, mốc cuối lưới vào gần khung nhìn (hoặc bấm "Xem thêm") thì vẽ thêm PAGE thẻ; đổi tìm / lọc về lại đầu */
  const [lim, setLim] = useState(PAGE)
  useEffect(() => { setLim(PAGE) }, [qq, flt, coBG, dzOnly])
  const page = shown.length > lim ? shown.slice(0, lim) : shown

  /* Bấm thẻ = trang chi tiết dự án (ProjectDetail); nút "Mở ở Bóc tách" trong trang chi tiết mới chuyển dự án + tab */
  const [detail, setDetail] = useState('')
  const [detailLocate, setDetailLocate] = useState(null)
  const dp = detail ? (tatCa || []).find(x => x.maDA === detail) : null
  const showDetail = ma => { setDetail(ma); const sc = document.querySelector('.qs-scroll'); if (sc) sc.scrollTop = 0 }
  // Trang khác (Nhà cung cấp > Dự án đang dùng) / Dezbot mở thẳng chi tiết 1 dự án: showTab('dsduan', { detail: maDA, locateFields?, pending?, seq? })
  const dsVis = visibleSeq('dsduan')
  useEffect(() => {
    const it = consumeIntent('dsduan')
    if (it && it.detail) {
      showDetail(String(it.detail))
      if ((it.locateFields && it.locateFields.length) || it.pending || it.ycId) {
        setDetailLocate({ fields: it.locateFields || [], pending: !!(it.pending || it.ycId), ycId: it.ycId ? String(it.ycId) : '', seq: it.seq || Date.now() })
      } else {
        setDetailLocate(null)
      }
    }
  }, [dsVis]) // eslint-disable-line react-hooks/exhaustive-deps
  async function openProject(x) {
    if (!sharedPart(x, 'boc')) return   // dự án Dezon không chia sẻ bảng bóc tách: chỉ xem trang chi tiết
    if (!cur || cur.maDA !== x.maDA) { const ok = await selectProject(x.maDA); if (ok === false) return }
    showTab('boc')
  }
  /* Nút "Nhập dự án" mở trang nhập (ProjectCreate); lưu xong vào thẳng trang chi tiết của dự án vừa nhập */
  const [creating, setCreating] = useState(false)
  const moreRef = useRef(null)
  useMoreOnScroll(moreRef, () => setLim(l => l + PAGE), [lim, shown.length > lim, vis, detail, creating])
  /* Băng đầu trang luôn 1 hàng: thiếu chỗ thì gọn dần theo mức data-fit 0..5 (gallery.css) */
  const headRef = useRef(null)
  useFitLevel(headRef, 5, '.qs-pg-flt', [detail, creating, vis])
  if (creating) return <ProjectCreate onBack={() => setCreating(false)} onCreated={p => { setCreating(false); showDetail(p.maDA) }} onOpen={ma => { setCreating(false); showDetail(ma) }} />
  if (dp) return <ProjectDetail p={dp} projects={tatCa} locate={detailLocate} onLocateDone={() => setDetailLocate(null)} onBack={() => { setDetailLocate(null); dropStat_(detail); setDetail(''); setRv(v => v + 1) }} onOpenBoc={openProject} onOpen={x => { setDetailLocate(null); showDetail(x.maDA) }} />
  return (
    <div className="qs-pg">
      <div className="qs-pg-head qs-pg-one" ref={headRef}>
      <span className="qs-pg-total" style={{ minWidth: 'calc(' + String(projects.length).length + 'ch + 20px)' }} title={shown.length + ' dự án đang hiện' + (nChua ? ' · ' + nChua + ' dự án của công ty chưa duyệt, đang ở Bảng điều khiển' : '')}>{shown.length}</span>
      {fltOn && <div className="qs-pg-flt qs-pg-mod">
        {/* Đang đếm hiện "…" (ô số rộng cố định) để chip không đổi bề ngang, thanh công cụ không nhảy dòng (phiếu #111) */}
        <button type="button" className={`qs-pg-chip${coBG ? ' on' : ''}`} disabled={!statDone && !coBG} aria-pressed={coBG}
          title={statDone ? 'Chỉ hiện dự án đã có dòng báo giá' : chuaTxt}
          onClick={() => setCoBG(v => !v)}>
          {coBG && <Icon name="check" size={14} />}<span className="lg">Dự án có báo giá</span><span className="sm">Có báo giá</span><small>{statDone ? nCoBG : '…'}</small>
        </button>
        {nDz > 0 && <button type="button" className={`qs-pg-chip${dzOnly ? ' on' : ''}`} aria-pressed={dzOnly}
          title="Chỉ hiện dự án của Dezon được chia sẻ cho công ty (chỉ xem)" onClick={() => setDz(v => !v)}>
          {dzOnly && <Icon name="check" size={14} />}<span className="lg">Dự án Dezon</span><span className="sm">Dezon</span><small>{nDz}</small>
        </button>}
        {FLT_GROUPS.map(g => {
          const cnt = {}
          ;projects.forEach(x => { if (!passQ(x) || !pass(x, g[0])) return; val_(g, x).forEach(v => { cnt[v] = (cnt[v] || 0) + 1 }) })
          const keys = Object.keys(cnt).sort((a, b) => a.localeCompare(b, 'vi'))
          const picked = sel_(g[0])
          picked.forEach(v => { if (keys.indexOf(v) < 0) keys.push(v) })
          // Nhà cung cấp lấy từ số đã đếm: chưa đếm xong vẫn hiện nút
          const counting = g[0] === 'ncc' && !statDone
          if (!keys.length && !counting) return null
          const isOpen = open === g[0]
          const dq = qbNorm_(ddq.trim())   // không phân biệt dấu
          const list = isOpen ? keys.filter(k => !dq || qbNorm_(k).indexOf(dq) >= 0) : []
          return (
            <div key={g[0]} className="qs-pg-dd" ref={isOpen ? ddRef : null}>
              <button type="button" className={`qs-pg-ddb${picked.length ? ' on' : ''}`} title={g[1] + (picked.length ? ': ' + picked.join(', ') : '')} aria-expanded={isOpen} onClick={() => setOpen(o => (o === g[0] ? '' : g[0]))}>
                {picked.length === 1 ? <><span className="lb">{g[1]}:</span> {picked[0]}</> : picked.length > 1 ? <><span className="lb">{g[1]}:</span> {picked.length} đã chọn</> : NHAN_GON[g[0]] ? <><span className="lg">{g[1]}</span><span className="sm">{NHAN_GON[g[0]]}</span></> : g[1]}
                <Icon name="chevronDown" size={14} />
              </button>
              {isOpen && (
                <div className="qs-pg-ddm multi" role="listbox" aria-multiselectable="true">
                  {keys.length > 6 && (
                    <div className="qs-pg-ddq"><Icon name="search" size={14} /><input autoFocus placeholder={'Tìm ' + g[1].toLowerCase() + '…'} value={ddq} onChange={e => setDdq(e.target.value)} /></div>
                  )}
                  {counting && <div className="qs-pg-ddnone">{nErr ? chuaTxt : 'Đang đếm nhà cung cấp…'}</div>}
                  <div className="qs-pg-ddl">
                    {list.map(k => (
                      <label key={k} className={`qs-pg-ddi${(flt[g[0]] || {})[k] ? ' on' : ''}`}>
                        <input type="checkbox" checked={!!(flt[g[0]] || {})[k]} onChange={() => togVal(g[0], k)} />
                        <span>{k}</span><small>{cnt[k] || 0}</small>
                      </label>
                    ))}
                    {!list.length && !counting && <div className="qs-pg-ddnone">Không có kết quả.</div>}
                  </div>
                  <div className="qs-pg-ddf">
                    <button type="button" onClick={() => setAll(g[0], list)}>Chọn {dq ? 'kết quả' : 'tất cả'} ({list.length})</button>
                    <button type="button" disabled={!picked.length} onClick={() => setFlt(f => ({ ...f, [g[0]]: {} }))}>Bỏ chọn</button>
                    <button type="button" className="ok" onClick={() => setOpen('')}>Xong</button>
                  </div>
                </div>
              )}
            </div>
          )
        })}
        {nFlt > 0 && <button type="button" className="qs-pg-clear" onClick={() => { setFlt({}); setCoBG(false); setDz(false) }}>Xoá lọc ({nFlt})</button>}
      </div>}
      <div className="qs-pg-mod qs-pg-views" role="group" aria-label="Chế độ xem">
        {PG_VIEWS.map(v => (
          <button type="button" key={v[0]} className={pgv === v[0] ? 'on' : ''} title={'Xem dạng ' + v[1]} onClick={() => setPgv(v[0])}><Icon name={v[2]} size={15} /><span>{v[1]}</span></button>
        ))}
      </div>
      {pgv !== 'list' && (
        <label className="qs-pg-mod qs-pg-cols" title="Kéo để đổi số cột của lưới">
          <span>Cột</span>
          <input type="range" min="2" max="9" step="1" value={nCol} list="qs-pg-colmarks" onChange={e => setCols(Number(e.target.value))} />
          <datalist id="qs-pg-colmarks"><option value="3" /><option value="6" /><option value="9" /></datalist>
          <b>{nCol}</b>
        </label>
      )}
      {/* cụm nút nhập: không tách dòng giữa "Nhập dự án" và "Dezon.vn" */}
      <div className="qs-pg-acts">
        <button type="button" className="qs-pg-new" title="Nhập dự án: nhập thông tin một dự án vào danh sách" aria-label="Nhập dự án" onClick={() => { setCreating(true); const sc = document.querySelector('.qs-scroll'); if (sc) sc.scrollTop = 0 }}><Icon name="plus" size={15} stroke={3} /><span className="t">Nhập dự án</span></button>
        <ExcelImportButton />
        <DezonImportButton />
      </div>
      <div className="qs-pg-search qs-pg-mod">
        <Icon name="search" size={16} />
        <input placeholder="Tìm kiếm dự án, khách hàng, khu vực, phân khúc…" value={q} onChange={e => setQ(e.target.value)} />
        {q && <button type="button" className="qs-pg-x" title="Xoá" onClick={() => setQ('')}><Icon name="x" size={16} /></button>}
      </div>
      </div>
      <StatFail n={nErr} />
      {shown.length ? (
        <div className={'qs-pg-grid ' + pgv} style={pgv !== 'list' ? { '--cols': nCol } : undefined}>
          {page.map(x => {
            const link = String(x.linkDezon || '').trim()
            const isCur = cur && cur.maDA === x.maDA
            const st0 = statCache[x.maDA]
            const loi = !!(st0 && st0.err)
            const st = loi ? null : st0
            const sh = isSharedProj(x), peer = isPeerProj(x)
            const anhOk = sharedPart(x, 'anh'), tienOk = tongOn && sharedPart(x, 'gia')
            return (
              <div key={x.maDA} className="qs-pg-card" onClick={() => showDetail(x.maDA)} title={'Xem chi tiết dự án ' + x.ten}>
                <div className="qs-pg-cover" style={{ '--h': hue_(x.ten) }}>
                  {st && st.cover && anhOk ? <img className="cv" src={mediaUrl(st.cover)} alt="" loading="lazy" /> : <span className="ini">{initials_(x.ten)}</span>}
                  {!peer && <span className="st">{x.trangThai || 'Bản nháp'}</span>}
                  {isCur && <span className="cur">Đang mở</span>}
                  {sh && <span className="sh" title={peer ? 'Dự án của công ty khác đã được duyệt vào danh sách chung - chỉ xem' : 'Dự án của Dezon được chia sẻ cho công ty bạn - chỉ xem'}><Icon name="lock" size={11} /><span className={peer ? 't' : undefined}>{peer ? 'Dự án chung' : 'Dezon'}</span></span>}
                  {link && !peer && (
                    <a className="dz" href={safeUrl_(dezonUrl_(link))} target="_blank" rel="noopener noreferrer" title="Mở bài dự án trên dezon.vn"
                      onClick={e => e.stopPropagation()}><Icon name="link" size={13} /><span className="t">Dezon.vn</span></a>
                  )}
                </div>
                {/* khung thông tin: tên · nhà cung cấp · SKU + tiền (bỏ dòng khách hàng / khu vực cho gọn; xem ở trang chi tiết) */}
                <div className="qs-pg-info">
                <div className="qs-pg-name">{x.ten}</div>
                {/* luôn đủ 3 dòng (tên · [n] nhà cung cấp · [n SKU] tiền) để mọi thẻ cao bằng nhau */}
                {nccOn && <div className="qs-pg-ncc" title={st && st.ncc && st.ncc.length ? 'Nhà cung cấp tham gia: ' + st.ncc.join(', ') : undefined}>
                  <b className="lb" title="Số nhà cung cấp tham gia">[{st ? (st.ncc || []).length : loi ? '?' : '…'}]</b>
                  {st && st.ncc && st.ncc.length
                    ? <>{st.ncc.slice(0, 4).map(n => <span key={n}>{n}</span>)}{st.ncc.length > 4 && <span className="more">+{st.ncc.length - 4}</span>}</>
                    : <i className="nil">{st ? 'Chưa có nhà cung cấp' : loi ? 'Chưa tải được' : 'Đang đếm…'}</i>}
                </div>}
                <div className="qs-pg-bg">
                  <b>[{st ? st.n : loi ? '?' : '…'} SKU]</b>
                  {!tienOk || (st && st.n && st.an) ? null : st && st.n && st.tong > 0 ? <> · <b>{money(st.tong)} VND</b></> : st ? <i className="nil"> · Chưa có báo giá</i> : null}
                </div>
                </div>
              </div>
            )
          })}
        </div>
      ) : !projects.length ? (
        <div className="qs-pg-empty">
          {nChua ? (
            <>
              <p><b>Chưa có dự án nào được duyệt lên Danh sách dự án.</b></p>
              <p>{nChua} dự án của công ty vẫn còn nguyên ở Bảng điều khiển. {guiOk ? <>Mở Bảng điều khiển rồi bấm <b>Gửi duyệt</b> ở từng bản nháp</> : 'Người có quyền sửa dự án của công ty cần gửi duyệt'}, quản trị Dezon Pro duyệt xong thì dự án hiện ở đây.</p>
              {dashOn && <button type="button" className="qsc-btn" onClick={() => showTab('dash')}><Icon name="arrowRight" size={14} />Mở Bảng điều khiển</button>}
            </>
          ) : 'Chưa có dự án nào.'}
        </div>
      ) : <div className="qs-pg-empty">{(coBG || sel_('ncc').length > 0) && !statDone ? (nErr ? 'Chưa lọc được vì chưa tải đủ số liệu dự án.' : 'Đang đếm…') : 'Không có dự án khớp tìm kiếm / bộ lọc.'}</div>}
      {shown.length > lim && (
        <div ref={moreRef} style={{ display: 'flex', justifyContent: 'center', padding: '16px 0' }}>
          <button type="button" className="qs-pg-chip" onClick={() => setLim(l => l + PAGE)}>Xem thêm ({shown.length - lim} dự án)</button>
        </div>
      )}
    </div>
  )
}
