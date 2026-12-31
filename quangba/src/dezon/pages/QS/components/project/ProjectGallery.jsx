import { useEffect, useLayoutEffect, useMemo, useRef, useState } from 'react'
import Icon from '../../../../components/ui/Icon'
import WbPager from '../../../../../ui/WbPager'
import { useQs } from '../../state/QsData'
import { showTab, isSharedProj, isPeerProj, onList, sharedPart } from '../../state/store'
import { money, qbNorm_ } from '../../lib/format.js'
import { mediaUrl } from '../../api/files'
import { nenTangOf } from '../../lib/dashModel.js'
import ProjectDetail from './ProjectDetail'
import { statCache, loadStats_, onStatsReset, dropStat_, statErr_ } from './projectStats'
import StatFail from './StatFail'
import { useItemOff } from './itemAccess'
import { qsCanOwn } from '../../state/qsAccess'
import ProjectCreate from './ProjectCreate'
import './gallery.css'

/* Trang "Dự án": tiêu đề + số tổng, ô tìm, dải Lưới / Bảng / Danh sách, hàng lọc, phân trang số.
   Bấm dự án = trang chi tiết (ProjectDetail), quay lại vẫn ở trang số và chỗ cuộn cũ. Class wb-pj- ở styles/web/project.css.
   Khu vực = đoạn cuối của địa chỉ; Nền tảng: nenTangOf (giá trị đã chọn, chưa chọn thì theo link dezon.vn).
   Dự án của Dezon được chia sẻ cho công ty (dungChung): chip lọc "Dự án Dezon", chỉ xem
   (trang chi tiết không sửa được; phần không được chia sẻ như ảnh / giá thì không hiện).
   N63: chỉ hiện dự án đã duyệt (onList). Dự án của công ty chưa duyệt chỉ nằm ở Bảng điều khiển, nhưng trang chi tiết vẫn mở được
   (vừa nhập xong, bấm từ trang khác). Dự án chung của công ty khác (duAnChung): nhãn "Dự án chung", không có trạng thái, giá. */
const kv_ = x => { const a = String(x.diaChi || '').split(',').map(t => t.trim()).filter(Boolean); return a.length ? a[a.length - 1] : '' }
const nenTang_ = x => (isPeerProj(x) ? '' : nenTangOf(x))
const GROUPS = [
  ['nenTang', 'Nền tảng', nenTang_],
  ['loaiHinh', 'Loại dự án', x => String(x.loaiHinh || '').trim()],
  ['trangThai', 'Trạng thái', x => (isPeerProj(x) ? '' : String(x.trangThai || '').trim() || 'Bản nháp')],
  ['khuVuc', 'Khu vực', kv_],
  ['phanKhuc', 'Phân khúc', x => String(x.phanKhuc || '').trim()],
  /* Nhà cung cấp = thương hiệu các dòng báo giá của dự án (nhiều giá trị / dự án, đọc từ statCache sau khi đếm) */
  ['ncc', 'Nhà cung cấp', x => (statCache[x.maDA] && statCache[x.maDA].ncc) || [], { multi: true }],
]
/* Kiểu xem (nhớ trong máy) */
const PG_VIEWS = [['big', 'Lưới'], ['table', 'Bảng'], ['list', 'Danh sách']]
const PGV_LS = 'qs_pg_view'
const pgvGet = () => { try { const v = localStorage.getItem(PGV_LS); return PG_VIEWS.some(x => x[0] === v) ? v : 'big' } catch (e) { return 'big' } }
const PAGE = 24
const so_ = n => n.toLocaleString('vi-VN')
const cuon_ = () => document.querySelector('.qs-scroll')

const coAnh_ = x => (statCache[x.maDA] && statCache[x.maDA].cover && sharedPart(x, 'anh') ? 1 : 0)

/* Ảnh bìa; chưa có ảnh hoặc ảnh hỏng thì hiện ô giữ chỗ */
function Cover({ x, st }) {
  const [hong, setHong] = useState('')
  const src = st && st.cover && sharedPart(x, 'anh') ? mediaUrl(st.cover) : ''
  return (
    <div className="wb-ph wb-pj-cover">
      {src && hong !== src ? <img src={src} alt="" loading="lazy" onError={() => setHong(src)} /> : st ? 'Ảnh dự án' : null}
      {isPeerProj(x) && <span className="wb-pj-lock" title="Dự án của công ty khác đã được duyệt vào danh sách chung - chỉ xem"><Icon name="lock" size={11} /><span>Dự án chung</span></span>}
    </div>
  )
}

/* Viên giá. Không được xem giá, giá bị ẩn một phần hoặc chưa đếm xong: không hiện gì */
function Gia({ x, st, on }) {
  if (!on || !st || !sharedPart(x, 'gia') || (st.n && st.an)) return null
  if (st.n && st.tong > 0) return <span className="wb-pj-gia">{money(st.tong)} đ</span>
  return <span className="wb-pj-gia nil">{st.n ? 'Chưa có giá' : 'Chưa có báo giá'}</span>
}

export default function ProjectGallery() {
  const { projects: tatCa, cur, selectProject, visibleSeq, consumeIntent, panelVisible } = useQs()
  // dự án của mình đã duyệt, rồi dự án chung mới duyệt, rồi kho dự án Dezon (hàng nghìn dự án: để cuối thì không ai thấy)
  const projects = useMemo(() => {
    const bac = x => (isPeerProj(x) ? 1 : x.duyetDS ? 0 : 2)
    return (tatCa || []).filter(onList).sort((x, y) => bac(x) - bac(y))
  }, [tatCa])
  const nChua = (tatCa || []).length - projects.length   // dự án của công ty chưa duyệt lên danh sách
  const guiOk = qsCanOwn('duan', 'edit')
  const [q, setQ] = useState('')
  /* Phân quyền N21 cấp 4: Bộ lọc, Nhà cung cấp tham gia (thẻ + bộ lọc), Tổng tiền báo giá */
  const off = useItemOff()
  const themOk = qsCanOwn('duan', 'create')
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
  /* Số liệu thẻ (statCache) của mọi dự án chỉ đọc khi trang đang hiện (1 lần gọi gộp); rời trang thì thôi chờ */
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
  // dự án có ảnh bìa lên trước, giữ thứ tự cũ trong từng nhóm (sort ổn định)
  const shown = useMemo(() => projects.filter(x => passQ(x) && pass(x) && (!dzOnly || (isSharedProj(x) && !isPeerProj(x))) && (!coBG || (statCache[x.maDA] && statCache[x.maDA].n > 0))).sort((x, y) => coAnh_(y) - coAnh_(x)), [projects, qq, flt, coBG, dzOnly, statVer, FLT_GROUPS])   // eslint-disable-line react-hooks/exhaustive-deps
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
  /* Danh sách thả xuống tràn mép phải màn hình thì dịch sang trái */
  useLayoutEffect(() => {
    const m = open && ddRef.current && ddRef.current.querySelector('.wb-pj-ddm')
    if (!m) return
    const r = m.getBoundingClientRect(), du = r.right - document.documentElement.clientWidth + 16
    if (du > 0) m.style.left = -du / (r.width / m.offsetWidth || 1) + 'px'
  }, [open])
  /* Phân trang: đổi tìm / lọc về trang 1 */
  const [trang, setTrang] = useState(1)
  useEffect(() => { setTrang(1) }, [qq, flt, coBG, dzOnly])
  const pages = Math.max(1, Math.ceil(shown.length / PAGE))
  const so = Math.min(trang, pages)
  const page = shown.slice((so - 1) * PAGE, so * PAGE)
  const sangTrang = n => { setTrang(n); const sc = cuon_(); if (sc) sc.scrollTop = 0 }

  /* Bấm thẻ = trang chi tiết dự án (ProjectDetail); nút "Mở ở Bóc tách" trong trang chi tiết mới chuyển dự án + tab */
  const [detail, setDetail] = useState('')
  const [detailLocate, setDetailLocate] = useState(null)
  const dp = detail ? (tatCa || []).find(x => x.maDA === detail) : null
  const cuonCu = useRef(0)   // chỗ cuộn của danh sách trước khi mở chi tiết
  const moThe = ma => { const sc = cuon_(); cuonCu.current = sc ? sc.scrollTop : 0; showDetail(ma) }
  useLayoutEffect(() => { const sc = cuon_(); if (!detail && cuonCu.current && sc) { sc.scrollTop = cuonCu.current; cuonCu.current = 0 } }, [detail])
  const showDetail = ma => { setDetail(ma); const sc = cuon_(); if (sc) sc.scrollTop = 0 }
  // Trang khác (Nhà cung cấp > Dự án đang dùng) / Dezbot mở thẳng chi tiết 1 dự án: showTab('dsduan', { detail: maDA, locateFields?, pending?, seq? })
  const dsVis = visibleSeq('dsduan')
  useEffect(() => {
    const it = consumeIntent('dsduan')
    if (it && it.detail) {
      cuonCu.current = 0
      showDetail(String(it.detail))
      if ((it.locateFields && it.locateFields.length) || it.pending) {
        setDetailLocate({ fields: it.locateFields || [], pending: !!it.pending, seq: it.seq || Date.now() })
      } else {
        setDetailLocate(null)
      }
    }
  }, [dsVis]) // eslint-disable-line react-hooks/exhaustive-deps
  /* App Báo giá không có Bóc tách: thêm sản phẩm cho dự án ở khung "Sản phẩm trong dự án" của Danh sách sản phẩm */
  async function openProject(x) {
    if (!sharedPart(x, 'boc')) return   // dự án Dezon không chia sẻ bảng bóc tách: chỉ xem trang chi tiết
    if (!cur || cur.maDA !== x.maDA) { const ok = await selectProject(x.maDA); if (ok === false) return }
    showTab('sanpham')
  }
  /* Nút "Thêm dự án" mở trang nhập (ProjectCreate); lưu xong vào thẳng trang chi tiết của dự án vừa nhập */
  const [creating, setCreating] = useState(false)
  if (creating) return <ProjectCreate onBack={() => setCreating(false)} onCreated={p => { setCreating(false); showDetail(p.maDA) }} onOpen={ma => { setCreating(false); showDetail(ma) }} />
  if (dp) return <ProjectDetail p={dp} projects={tatCa} locate={detailLocate} onLocateDone={() => setDetailLocate(null)} onBack={() => { setDetailLocate(null); dropStat_(detail); setDetail(''); setRv(v => v + 1) }} onAddSp={openProject} onOpen={x => { setDetailLocate(null); showDetail(x.maDA) }} />
  const coGT = f => projects.some(x => f(x))   // cột không dự án nào có giá trị thì bỏ hẳn
  const advOn = !off('dsduan', 'infoAdv')
  const giaOn = tongOn && coGT(x => sharedPart(x, 'gia'))
  const cotTT = [
    ['Khu vực', kv_, 1],
    ['Loại dự án', x => String(x.loaiHinh || '').trim(), 1],
    ['Phân khúc', x => String(x.phanKhuc || '').trim(), advOn],
    ['Trạng thái', x => (isPeerProj(x) ? '' : String(x.trangThai || '').trim() || 'Bản nháp'), advOn],
  ].filter(c => c[2] && coGT(c[1]))
  const stat_ = x => { const st = statCache[x.maDA]; return st && !st.err ? st : null }
  const sku_ = x => { const st = statCache[x.maDA]; return !st ? '…' : st.err ? '?' : so_(st.n) }
  const bam = x => ({
    role: 'button', tabIndex: 0, title: 'Xem chi tiết dự án ' + x.ten, onClick: () => moThe(x.maDA),
    onKeyDown: e => { if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); moThe(x.maDA) } },
  })
  return (
    <div className="wb-page">
      <section className="wb-head">
        <div className="wb-title">
          <h1 title={nChua ? nChua + ' dự án của công ty chưa duyệt, đang ở Bảng điều khiển của Dezon Pro' : undefined}>Danh sách dự án kiến trúc và nội thất</h1>
          {themOk && <button type="button" className="wb-btn ink" title="Nhập thông tin một dự án vào danh sách" onClick={() => { setCreating(true); const sc = cuon_(); if (sc) sc.scrollTop = 0 }}>+ Thêm dự án</button>}
        </div>
        <div className="wb-row wb-pj-find">
          <div className="wb-seg" role="group" aria-label="Kiểu xem">
            {PG_VIEWS.map(v => <button type="button" key={v[0]} className={pgv === v[0] ? 'on' : ''} aria-pressed={pgv === v[0]} onClick={() => setPgv(v[0])}>{v[1]}</button>)}
          </div>
        </div>
        {(fltOn || qq) && <div className="wb-row">
          {fltOn && <button type="button" className={'wb-btn' + (coBG ? ' on' : '')} disabled={!statDone && !coBG} aria-pressed={coBG}
            title={statDone ? 'Chỉ hiện dự án đã có dòng báo giá' : chuaTxt} onClick={() => setCoBG(v => !v)}>Có báo giá · {statDone ? so_(nCoBG) : '…'}</button>}
          {fltOn && nDz > 0 && <button type="button" className={'wb-btn' + (dzOnly ? ' on' : '')} aria-pressed={dzOnly}
            title="Chỉ hiện dự án của Dezon được chia sẻ cho công ty (chỉ xem)" onClick={() => setDz(v => !v)}>Dự án Dezon · {so_(nDz)}</button>}
          {FLT_GROUPS.map(g => {
            const cnt = {}
            projects.forEach(x => { if (!passQ(x) || !pass(x, g[0])) return; val_(g, x).forEach(v => { cnt[v] = (cnt[v] || 0) + 1 }) })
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
              <div key={g[0]} className="wb-pj-dd" ref={isOpen ? ddRef : null}>
                <button type="button" className={'wb-btn' + (picked.length ? ' on' : '')} title={g[1] + (picked.length ? ': ' + picked.join(', ') : '')} aria-expanded={isOpen} onClick={() => setOpen(o => (o === g[0] ? '' : g[0]))}>
                  <span className="tx">{g[1]}{picked.length === 1 ? ': ' + picked[0] : picked.length ? ' · ' + picked.length : ''}</span><Icon name="chevronDown" size={14} stroke={2.4} />
                </button>
                {isOpen && (
                  <div className="wb-pj-ddm" role="group" aria-label={'Lọc theo ' + g[1].toLowerCase()}>
                    {keys.length > 6 && <input className="q" autoFocus aria-label={'Tìm ' + g[1].toLowerCase()} placeholder={'Tìm ' + g[1].toLowerCase() + '…'} value={ddq} onChange={e => setDdq(e.target.value)} />}
                    {counting && <div className="none">{nErr ? chuaTxt : 'Đang đếm nhà cung cấp…'}</div>}
                    <div className="ls">
                      {list.map(k => (
                        <label key={k}>
                          <input type="checkbox" checked={!!(flt[g[0]] || {})[k]} onChange={() => togVal(g[0], k)} />
                          <span>{k}</span><small>{so_(cnt[k] || 0)}</small>
                        </label>
                      ))}
                      {!list.length && !counting && <div className="none">Không có kết quả.</div>}
                    </div>
                    <div className="ft">
                      <button type="button" className="wb-btn" disabled={!list.length} onClick={() => setAll(g[0], list)}>Chọn {dq ? 'kết quả' : 'tất cả'} ({list.length})</button>
                      <button type="button" className="wb-btn" disabled={!picked.length} onClick={() => setFlt(f => ({ ...f, [g[0]]: {} }))}>Bỏ chọn</button>
                      <button type="button" className="wb-btn ink" onClick={() => setOpen('')}>Xong</button>
                    </div>
                  </div>
                )}
              </div>
            )
          })}
          {nFlt > 0 && <button type="button" className="wb-pj-clear" onClick={() => { setFlt({}); setCoBG(false); setDz(false) }}>Xoá lọc ({nFlt})</button>}
          {(nFlt > 0 || qq) && <span className="wb-pj-n" role="status">{so_(shown.length)} dự án khớp</span>}
        </div>}
        <div className="wb-search">
          <Icon name="search" size={16} />
          <input aria-label="Tìm dự án, khách hàng, khu vực" placeholder="Tìm dự án, khách hàng, khu vực" value={q} onChange={e => setQ(e.target.value)} />
          {q && <button type="button" title="Xoá chữ đang tìm" aria-label="Xoá chữ đang tìm" onClick={() => setQ('')}><Icon name="x" size={16} /></button>}
        </div>
        <StatFail n={nErr} />
      </section>
      <main className="wb-main">
        {shown.length ? (pgv === 'table' ? (
          <div className="wb-pj-tblw">
            <table className="wb-pj-tbl">
              <thead><tr><th>Dự án</th>{cotTT.map(c => <th key={c[0]}>{c[0]}</th>)}<th className="r">SKU</th>{giaOn && <th className="r">Báo giá</th>}</tr></thead>
              <tbody>
                {page.map(x => (
                  <tr key={x.maDA} {...bam(x)} role={undefined}>
                    <td><div className="ten"><Cover x={x} st={stat_(x)} /><b>{x.ten}</b></div></td>
                    {cotTT.map(c => <td key={c[0]}>{c[1](x)}</td>)}
                    <td className="r">{sku_(x)}</td>
                    {giaOn && <td className="r"><Gia x={x} st={stat_(x)} on={tongOn} /></td>}
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        ) : (
          <div className={pgv === 'list' ? 'wb-pj-list' : 'wb-pj-grid'}>
            {page.map(x => (
              <article key={x.maDA} {...bam(x)}>
                <Cover x={x} st={stat_(x)} />
                <div className="inf">
                  <div className="nm">{x.ten}</div>
                  {pgv === 'list' && <div className="mt">{cotTT.map(c => c[1](x)).filter(Boolean).join(' · ')}</div>}
                  <div className="ft"><span>{sku_(x)} SKU</span><Gia x={x} st={stat_(x)} on={tongOn} /></div>
                </div>
              </article>
            ))}
          </div>
        )) : !projects.length ? (
          <div className="wb-empty">
            {nChua ? (
              <>
                <p><b>Chưa có dự án nào được duyệt lên Danh sách dự án.</b></p>
                <p>{nChua} dự án của công ty vẫn còn nguyên ở Bảng điều khiển của Dezon Pro. {guiOk ? <>Mở Dezon Pro rồi bấm <b>Gửi duyệt</b> ở từng bản nháp</> : 'Người có quyền sửa dự án của công ty cần gửi duyệt'}, quản trị Dezon Pro duyệt xong thì dự án hiện ở đây.</p>
              </>
            ) : 'Chưa có dự án nào.'}
          </div>
        ) : <div className="wb-empty">{(coBG || sel_('ncc').length > 0) && !statDone ? (nErr ? 'Chưa lọc được vì chưa tải đủ số liệu dự án.' : 'Đang đếm…') : 'Không có dự án khớp tìm kiếm / bộ lọc.'}</div>}
        <WbPager page={so} pages={pages} onGo={sangTrang} />
      </main>
    </div>
  )
}
