import { useEffect, useLayoutEffect, useMemo, useRef, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import './importer.css'
import { useQs } from '../../state/QsData'
import { useQsStore, viewAsNcc_ } from '../../state/store'
import { leaveImport } from '../../lib/openImport'
import { loadSpecs, specsNow } from '../../api/specs'
import NganhSel, { ptLibrary_, ctHangMucList_ } from './NganhSel'
import ProductForm from './ProductForm'
import RecentPanel from './RecentPanel'
import ImportStats from './ImportStats'
import ImportPt from './pt/index'
import { useImp, impGet } from './importStore'
import { impSetLoai_ } from './importActions'
import { useSpItems, impDeny } from '../products/list/spItems'

/* Tab Nhập dữ liệu (port renderImport / impStatBar / renderImportPT_ phần thanh số liệu, PUB/nhap.js:460-470, 808-870, 896-905).
   Props: {} (cố định từ Batch 0). Form, danh sách chờ và danh sách vừa nhập ở importStore: rời tab / rời /qs vẫn còn;
   hiện lại tab không vẽ lại form (PUB/app.js:359-360). Ngành "Xây dựng · công tác phần thô": thanh số liệu vẽ ở đây (để luôn đổi
   được ngành), phần form + danh sách chờ công tác là importer/pt/index.jsx (Batch 3B). */
function Stat({ label, val }) {
  return <div className="qsi-stat"><div className="qsi-stat-v">{val}</div><div className="qsi-stat-l">{label}</div></div>
}

/* Super đang nhập hộ 1 nhà cung cấp (mở từ Quản trị Dezon Pro): dải chung ViewAsBanner chỉ nói đang xem công ty nào */
function NccNote({ ten }) {
  const navigate = useNavigate()
  return (
    <div className="qsi-ncc-note" role="note">
      <span>Đang nhập sản phẩm cho nhà cung cấp <b>{ten}</b>. Sản phẩm lưu vào kho riêng của {ten}, chờ Dezon Pro duyệt.</span>
      <button type="button" className="qsi-btn qsi-sm" onClick={() => leaveImport(navigate)}>Về Quản trị Dezon Pro</button>
    </div>
  )
}

export default function ImportTab() {
  const { congTac } = useQs()
  useSpItems()
  const noStats = impDeny('stats')   // mục nhỏ của quyền: Số liệu nhập
  const loai = useImp(s => s.loai)
  const ncc = useQsStore(viewAsNcc_), nccTen = ncc ? ncc.ten : ''
  const [specs, setSpecs] = useState(specsNow)
  const [specErr, setSpecErr] = useState('')
  const [specTry, setSpecTry] = useState(0)
  const rootRef = useRef(null)
  const [kpi, setKpi] = useState(null)   // số tổng theo kỳ của "Ghi nhận dữ liệu nhập" (ImportStats báo lên)
  // thu gọn cột "Ghi nhận dữ liệu nhập" cho form rộng hơn (phiếu IT #49), nhớ trên máy
  const [gon, setGonSt] = useState(() => { try { return localStorage.getItem('qs_imp_gon') === '1' } catch (e) { return false } })
  const setGon = v => { setGonSt(v); setFly(f => (f === 'chart' ? null : f)); try { localStorage.setItem('qs_imp_gon', v ? '1' : '0') } catch (e) { /* bỏ qua */ } }
  const [fly, setFly] = useState(null)   // khung mở sang phải cột trái: 'chart' (biểu đồ lớn) / 'recent' (Sản phẩm vừa nhập) - mỗi lúc 1 khung

  useEffect(() => {
    if (specs) return undefined
    let on = true
    setSpecErr('')
    loadSpecs().then(s => { if (on) setSpecs(s) }, e => { if (on) setSpecErr(e.message || String(e)) })
    return () => { on = false }
  }, [specs, specTry])

  // Còn sản phẩm / công tác chưa lưu vào Database -> trình duyệt hỏi trước khi rời trang (nhap.js:584-586)
  useEffect(() => {
    const h = e => {
      const st = impGet()
      if ((st.pending || []).length || st.ctPendingN) { e.preventDefault(); e.returnValue = 'Còn dữ liệu chưa lưu vào Database'; return e.returnValue }
      return undefined
    }
    window.addEventListener('beforeunload', h)
    return () => window.removeEventListener('beforeunload', h)
  }, [])

  const pt = useMemo(() => {
    if (loai !== 'pt') return null
    const ds = congTac || []
    return { n: ds.length, chuaDuyet: ds.filter(c => !c.daDuyet).length, hm: ctHangMucList_(ptLibrary_(ds), ds).length }
  }, [loai, congTac])
  const sel = <NganhSel loai={loai} specs={specs} onPick={v => impSetLoai_(v, specs)} />
  const toTop = () => {
    const el = rootRef.current; if (el && el.scrollIntoView) el.scrollIntoView({ behavior: 'smooth', block: 'start' })
    const f = layRef.current && layRef.current.lastElementChild; if (f && f.scrollTo) f.scrollTo({ top: 0, behavior: 'smooth' })
  }
  /* 3 cột (cột trái · khung mở rộng · form) cao vừa khít phần còn lại của khung cuộn trang, mỗi cột tự có thanh kéo.
     Đo theo đơn vị trong khung cuộn (đã tính zoom của .qs-page) và đo lại khi đổi cỡ cửa sổ. */
  const layRef = useRef(null)
  useLayoutEffect(() => {
    const el = layRef.current; if (!el) return undefined
    const fit = () => {
      const cont = el.closest('.qs-scroll'); if (!cont) return
      const cr = cont.getBoundingClientRect(), z = cr.height / (cont.clientHeight || 1) || 1
      const top = el.getBoundingClientRect().top + cont.scrollTop * z   // mép trên khi khung cuộn ở đầu (px màn hình)
      const h = Math.floor((Math.min(cr.bottom, window.innerHeight) - top) / z - 12)   // đáy = đáy khung cuộn, không quá đáy cửa sổ
      el.style.setProperty('--qsi-h', Math.max(420, h) + 'px')
    }
    fit()
    window.addEventListener('resize', fit)
    return () => window.removeEventListener('resize', fit)
  }, [loai, nccTen])

  return (
    <div className="qsi-root" ref={rootRef}>
      {nccTen && <NccNote ten={nccTen} />}
      {pt ? (
        <>
          <div className="qsi-statbar">{sel}{!noStats && <><Stat label="Công tác trong CSDL" val={pt.n} /><Stat label="Chờ duyệt" val={pt.chuaDuyet} /><Stat label="Hạng mục" val={pt.hm} /></>}</div>
          <ImportPt />
        </>
      ) : (
        <>
          <div className="qsi-statbar">{sel}
            {/* dữ liệu báo cáo theo kỳ + bộ lọc đang chọn ở cột trái */}
            {kpi && !noStats && <>
              <div className="qsi-stat qsi-stat-per"><div className="qsi-stat-v">{kpi.perTx}</div><div className="qsi-stat-l">{kpi.rangeTx}</div></div>
              <Stat label="SKU đã nhập" val={kpi.n} />
              <Stat label="Đã duyệt" val={kpi.nDuyet} />
              <Stat label="Chưa duyệt" val={kpi.n - kpi.nDuyet} />
              <Stat label="Thương hiệu" val={kpi.nBrand} />
            </>}
          </div>
          <div className={'qsi-layout' + (gon ? ' gon' : '')} ref={layRef}>
            {/* panel "Sản phẩm vừa nhập" bên trái, rộng bằng cột trái của các tab khác (Bóc tách / Danh sách SP: 440px, màn <= 1280px: 340px) */}
            <div className="qsi-left">
              <button type="button" className="qsi-gon-btn" aria-expanded={!gon} onClick={() => setGon(!gon)} title={gon ? 'Mở rộng phần ghi nhận dữ liệu nhập' : 'Thu gọn phần ghi nhận dữ liệu nhập'}>
                <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.4" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true"><path d={gon ? 'm9 18 6-6-6-6' : 'm15 18-6-6 6-6'} /></svg>
                {gon ? 'Mở rộng ghi nhận' : 'Thu gọn'}
              </button>
              {!noStats && <ImportStats onKpi={setKpi} open={fly === 'chart'} onOpen={b => setFly(b ? 'chart' : null)} />}
              <RecentPanel specs={specs} onEditOpen={toTop} open={fly === 'recent'} onOpen={b => setFly(b ? 'recent' : null)} />
            </div>
            <ProductForm specs={specs} specErr={specErr} onRetrySpecs={() => setSpecTry(t => t + 1)} />
          </div>
        </>
      )}
    </div>
  )
}
