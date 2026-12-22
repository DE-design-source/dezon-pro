import { useEffect, useMemo, useRef, useState } from 'react'
import { useQs } from '../state/QsData'
import { getState, isSharedProj, onDash } from '../state/store'
import { dashTotals_, cpTong_ } from '../lib/totals.js'
import { nodeName } from '../lib/tree.js'
import { projectGroups } from '../lib/dashModel.js'
import { statCache, statT_, loadStats_, lineChanged_, onStatsReset, retryStats_ } from './project/projectStats'
import ProjectList from './dashboard/ProjectList'
import DashSummary from './dashboard/DashSummary'
import QuickActions from './dashboard/QuickActions'
import ProjectDialogs from './project/ProjectDialogs'
import ProjectCreate from './project/ProjectCreate'
import { projCtx_, usePdState, pdRetry_ } from './project/projectShell'
import { useItemOff } from './project/itemAccess'
import './dashboard/dashboard.css'

/* Mặc định rộng bằng cột danh mục bên trái của Bóc tách (CATALOG_DEFAULT = 440, BreakdownTab); khoá lưu mới (_v2) để bỏ độ rộng 380 cũ đã nhớ */
const SIDE_LS = 'qs_dash_side_w_v2'
const SIDE_DEF = 440, SIDE_MIN = 300, SIDE_MAX = 760, SIDE_LEFT_MIN = 560
function readSide_() {
  try { const v = Number(localStorage.getItem(SIDE_LS)); return v >= SIDE_MIN && v <= SIDE_MAX ? v : SIDE_DEF } catch (e) { return SIDE_DEF }
}

/* Tab "Bảng điều khiển" (port renderDash, PUB/dash.js:142-195; shots tab-dash.png, tab-dash-emptyproject.png).
   Số liệu TOÀN DỰ ÁN của bản nháp đang mở (không theo hmNode): cpTong_(lines, '') = dòng + Phần thô - CK báo giá -> VAT.
   Props: onGoto (giữ để tương thích QS.jsx, không dùng: điều hướng qua useQs().navigate).
   Panel này luôn được mount nên cũng là nơi vẽ các hộp thoại của phần dự án (<ProjectDialogs/>).
   Danh sách dự án + hộp thoại giữ CÙNG vị trí trong cây ở mọi trạng thái (không mất ô tìm khi cur tạm null).
   Chưa có dữ liệu rời của bản nháp (projData) thì tạm dùng số đã đếm của nó (projectStats); chưa có số đó mới báo đang tải.
   Lỗi thì báo + "Thử lại" (usePdState). */
export default function OverviewTab() {
  const { cur, lines, projects, projData, status, selectProject, panelVisible } = useQs()
  const vis = panelVisible('dash')
  /* Phân quyền N21 cấp 4: khối / số liệu bị bỏ thì không vẽ (DashSummary, QuickActions, ProjectList tự ẩn phần của mình) */
  const off = useItemOff()
  const listOn = !off('dash', 'projectList')
  const sideOn = ['kpiBien', 'kpiLn', 'kpiVon', 'kpiBan', 'kpiTotal', 'kpiN', 'groups', 'quick'].some(k => !off('dash', k))
  const pd = usePdState(cur, status)
  const T = useMemo(() => {
    if (!cur) return null
    const ctx = projCtx_(cur, projData)
    const r = dashTotals_(lines || [], ctx)
    r.ptErr = cpTong_(lines || [], '', ctx).ptErr || ''
    return r
  }, [cur, lines, projData])
  // Dự án Dezon được chia sẻ (chỉ xem) mặc định chỉ nằm ở Danh sách dự án (ProjectGallery), bật ở Chia sẻ Dezon mới hiện ở đây
  const groups = useMemo(() => projectGroups((projects || []).filter(onDash)), [projects])
  const has = !!(cur && T)
  const ok = has && pd.ready

  /* Cột trái cộng số của các dự án ĐANG HIỆN sau bộ lọc của Danh sách dự án (nguồn, thời gian, ô tìm).
     Mỗi dự án lấy 1 bản: bản đang mở (số trực tiếp T) hoặc bản nháp mới nhất (projectStats, đọc gộp 1 lần / phiên) */
  const [flt0, setFlt] = useState(null)   // {groups, label} do ProjectList báo lên
  const flt = listOn ? flt0 : null
  const [, setStatVer] = useState(0)
  const fGroups = flt ? flt.groups : groups
  // Dự án Dezon được chia sẻ (chỉ xem) không phải số của công ty: không cộng vào cột trái
  const sGroups = useMemo(() => fGroups.filter(g => !g.drafts.some(isSharedProj)), [fGroups])
  const curMa = cur ? cur.maDA : ''
  // sửa dòng của bản đang mở / rời bản đang mở -> bỏ số cũ trong bộ nhớ, trang cần (Danh sách dự án, Nhà cung cấp...) đọc lại.
  // Chỉ gỡ trang (hoặc StrictMode gỡ rồi gắn lại) mà dòng, dự án vẫn vậy thì số còn đúng: giữ
  useEffect(() => () => {
    const s = getState()
    if (s.lines !== lines || (s.cur ? s.cur.maDA : '') !== curMa) lineChanged_(curMa)
  }, [curMa, lines])
  /* Chỉ đọc khi Bảng điều khiển đang hiện (các tab luôn được mount); rời tab / đổi bộ lọc thì thôi chờ
     (lần đọc gộp đang chạy vẫn xong và lần lọc mới vẫn được báo - loadStats_ dùng chung việc đang đọc) */
  const [rv, setRv] = useState(0)   // tăng khi số đã đếm bị xoá (resetStats, Thử lại) -> đếm lại
  useEffect(() => onStatsReset(() => setRv(v => v + 1)), [])
  useEffect(() => {
    if (!vis) return undefined
    const ctl = new AbortController()
    loadStats_(sGroups.filter(g => !g.drafts.some(d => d.maDA === curMa)).map(g => g.drafts[g.drafts.length - 1]), () => { if (!ctl.signal.aborted) setStatVer(v => v + 1) }, { signal: ctl.signal })
    return () => ctl.abort()
  }, [sGroups, curMa, vis, rv])
  // VAT lấy từ danh sách mới nhất: fGroups chỉ đổi khi tập dự án đổi nên có thể còn giữ bản ghi cũ
  const byMa = useMemo(() => new Map((projects || []).map(x => [x.maDA, x])), [projects])
  /* Bản đang mở chưa có dữ liệu rời: dùng số đã đếm (tải lỗi mà dòng vừa sửa thì số đó không còn đúng, không dùng) */
  const curSt = statCache[curMa]
  const curT = ok ? T : has && !(pd.err && curSt && curSt.cu) ? statT_(cur) : null
  const A = (() => {
    const r = { n: 0, von: 0, ban: 0, total: 0, ln: 0, done: 0, fail: 0, vats: new Set() }
    const gm = {}
    sGroups.forEach(g => {
      const isCur = g.drafts.some(d => d.maDA === curMa)
      const x = g.drafts[g.drafts.length - 1]
      const st = isCur ? null : statCache[x.maDA]
      const t = isCur ? curT : statT_(byMa.get(x.maDA) || x)
      if (!t) { if (isCur ? pd.err : st && st.err) r.fail++; return }
      r.done++; r.n += t.n; r.von += t.von; r.ban += t.ban; r.total += t.total; r.ln += t.ln; r.vats.add(t.vatPct)
      t.groups.forEach(x => { gm[x.k] = (gm[x.k] || 0) + x.ban })
    })
    const byG = Object.keys(gm).map(k => ({ key: k, name: nodeName(k), value: gm[k] })).sort((a, b) => b.value - a.value)
    const max = byG.reduce((mx, x) => Math.max(mx, x.value), 1)
    byG.forEach(x => { x.pct = Math.round(x.value / max * 100) })
    r.groups = byG
    r.bien = r.ban > 0 ? r.ln / r.ban * 100 : 0
    const het = r.done + r.fail >= sGroups.length
    r.loi = het && r.fail > 0 && r.fail * 2 >= sGroups.length   // hỏng từ nửa số dự án (lần đọc gộp lỗi): tổng không còn nghĩa, không hiện
    r.ready = het && !r.loi
    return r
  })()
  const nDa = sGroups.length

  /* Độ rộng cột phải (px của vùng QS), kéo vạch giữa 2 cột; nhớ ở localStorage qs_dash_side_w */
  const [sideW, setSideW] = useState(readSide_)
  const saveSide = w => { setSideW(w); try { localStorage.setItem(SIDE_LS, String(w)) } catch (e) { /* bỏ qua */ } }
  const mainRef = useRef(null)
  const drag = useRef(null)
  function splitDown(e) {
    const main = mainRef.current
    if (!main) return
    e.preventDefault()
    // vùng QS bị zoom: đổi px màn hình -> px CSS; cột danh sách dự án giữ tối thiểu SIDE_LEFT_MIN
    const z = (main.getBoundingClientRect().width / main.offsetWidth) || 1
    drag.current = { x: e.clientX, w: sideW, z, max: Math.max(SIDE_MIN, Math.min(SIDE_MAX, main.offsetWidth - SIDE_LEFT_MIN)) }
    e.currentTarget.setPointerCapture(e.pointerId)
  }
  function splitMove(e) {
    const d = drag.current
    if (d) setSideW(Math.min(d.max, Math.max(SIDE_MIN, Math.round(d.w + (e.clientX - d.x) / d.z))))
  }
  function splitUp() {
    if (!drag.current) return
    drag.current = null
    setSideW(w => { try { localStorage.setItem(SIDE_LS, String(w)) } catch (e) { /* bỏ qua */ } return w })
  }

  /* Nút "Tạo dự án": trang nhập đủ trường như "Nhập dự án" của Danh sách dự án; Lưu = tạo + mở thành dự án đang làm */
  const [creating, setCreating] = useState(false)
  const toCreate = v => { setCreating(v); const sc = document.querySelector('.qs-scroll'); if (sc) sc.scrollTop = 0 }
  if (creating) {
    return (
      <>
        <ProjectCreate openOnSave onBack={() => toCreate(false)} onCreated={() => toCreate(false)}
          onOpen={async ma => { await selectProject(ma); toCreate(false) }} />
        <ProjectDialogs />
      </>
    )
  }

  return (
    <>
      {!listOn && !sideOn && <div className="qs-card qs-dash-empty" style={{ flex: 'none' }}>Tài khoản chưa được cấp quyền xem mục nào của Bảng điều khiển.</div>}
      {/* chưa chọn bản nháp: không chèn thẻ báo trống to (đẩy cả trang xuống); thẻ Tổng quan + Danh sách dự án bên dưới tự đủ */}
      {/* tải bình thường thì thẻ tổng đã tự báo chờ, không chèn thêm băng đẩy trang xuống */}
      {has && !pd.ready && (pd.err || (pd.slow && !curT)) && (
        <div className={`qsc-note qs-dash-pd${pd.err ? ' err' : ''}`} role={pd.err ? 'alert' : 'status'}>
          <span>{pd.err
            ? pd.err + (curT ? ' Dự án đang mở tạm dùng số đã đếm trước đó.' : ' Số tiền chưa hiện vì sẽ thiếu Phần thô và chiết khấu báo giá.')
            : 'Đang tải dữ liệu dự án (Phần thô, chiết khấu báo giá)… Lâu hơn bình thường.'}</span>
          <button type="button" className="qsc-btn blue" onClick={() => pdRetry_(cur.maDA)}>Thử lại</button>
        </div>
      )}
      {ok && T.ptErr && <div className="qsc-note err qs-dash-pd" role="alert">Phần thô lỗi, chưa tính vào tổng: {T.ptErr}</div>}
      {/* Lưới 2 cột (cột trái rộng --dash-side-w, kéo vạch giữa để đổi): cột trái = thẻ Tổng quan (cộng theo bộ lọc
          của Danh sách dự án) + Thao tác nhanh | Danh sách dự án */}
      <div className="qs-dash-main" ref={mainRef} style={listOn ? { '--dash-side-w': sideW + 'px' } : { gridTemplateColumns: 'minmax(0, 1fr)' }}>
        {listOn && <span className="qs-dash-split" role="separator" aria-orientation="vertical" aria-label="Độ rộng cột phải"
          title="Kéo để đổi độ rộng 2 cột · nhấp đúp: mặc định"
          onPointerDown={splitDown} onPointerMove={splitMove} onPointerUp={splitUp} onPointerCancel={splitUp}
          onDoubleClick={() => saveSide(SIDE_DEF)} />}
        <div className="qs-dash-side">
          <DashSummary A={A} nDa={nDa} label={flt ? flt.label : ''} tt={flt ? flt.tt : ''} ttCount={flt ? flt.ttCount : null} onTt={flt ? flt.setTt : null} onRetry={() => { if (pd.err) pdRetry_(curMa); retryStats_() }} />
          <QuickActions />
        </div>
        {listOn && <ProjectList groups={groups} curMa={has ? cur.maDA : ''} onCreate={() => toCreate(true)} onFilter={setFlt} />}
      </div>
      <ProjectDialogs />
    </>
  )
}
