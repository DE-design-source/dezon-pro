import { useEffect, useRef, useState } from 'react'
import * as api from '../../api/qsApi'
import { isAbort } from '../../api/http'
import { mediaUrl } from '../../api/files'
import { fmtDate } from '../../lib/format'
import { useQs } from '../../state/QsData'
import { useQsSession } from '../../session/QsSession'
import { viewAsCtFromList_ } from '../../state/store'
import { qsToast, qsAsk, qsConfirm } from '../common/dialogs'
import QsIcon from '../common/QsIcon'
import CongTyForm from './CongTyForm'
import CongTyMatrix, { NONE, tenOf, ctStatus } from './CongTyMatrix'
import RoleDlg from './RoleDlg'
import PlatformCard from './PlatformCard'
import PlaceUserDlg from './PlaceUserDlg'
import ReportCard from './ReportCard'
import ExpiryCard from './ExpiryCard'
import ErrorBoundary from '../common/ErrorBoundary'
import LarkChannelsCard from './LarkChannelsCard'
import TypeTag from './TypeTag'
import { CT_GROUPS, ctType } from '../../lib/companyTypes'
import { CT_FEATURES, ROLE_LBL, ngayConLai } from '../admin/adminUtil'
import '../admin/admin.css'
import './congty.css'

/* Tab Công ty (chỉ super admin), hai mục Cài đặt dùng chung một tab của store (MarkUp 2026-12-15):
   view="platform" = Quản trị Dezon Pro (PlatformCard: admin hệ thống, Mod, mặc định cho mọi công ty);
   view="companies" = Quản lý công ty — cấp / khoá / gia hạn công ty, tính năng, logo, tài khoản của công ty, các thẻ báo cáo bên dưới.
   Port PUB/congty.js: renderCongTy 8-80, ctViewAs 82-87, ctCreate/ctEdit 88-89, ctDelete 259-267.
   Tải lại danh sách mỗi lần tab được mở (visibleSeq); "Xem dữ liệu" đổi công ty xem (x-view-company) qua setViewAs của phiên,
   phiên nạp lại dữ liệu rồi tăng visibleSeq nên danh sách tự tải lại.
   Hai mục luôn mount, ẩn bằng display: đổi qua lại không mất trạng thái. PlatformCard không chờ danh sách công ty (lỗi danh sách
   không chặn mục Quản trị Dezon Pro), có ErrorBoundary riêng để lỗi vẽ của mục này không lan sang mục kia; key = visibleSeq nên tải lại khi mở tab.
   Thẻ báo cáo sản phẩm nhập mới (ReportCard, M18.1), nhắc gia hạn (ExpiryCard, M17.3 - giả định), thông báo Lark theo lịch
   (LarkChannelsCard, N26, dùng lại danh sách công ty của tab) nằm ở vị trí cố định ngoài phần tải lại nên giữ kết quả chạy thử. */
const HIDE = { display: 'none' }
export default function CongTyTab({ view = 'companies' }) {
  const { visibleSeq, panelVisible } = useQs()
  const { isSuper, viewAs, setViewAs } = useQsSession()
  const seq = visibleSeq('congty')
  const vis = panelVisible('congty')
  const [st, setSt] = useState({ phase: 'idle', list: [], err: '' })
  const [reloadN, setReloadN] = useState(0)
  const [form, setForm] = useState(null)   // {c, tab} | null
  // công ty đang mở trang (bấm thẻ ở danh sách) | NONE; giữ ở đây để không mất khi danh sách tải lại sau Sửa / Phân quyền
  const [selId, setSelId] = useState(null)
  const [sub, setSub] = useState('info')   // mục đang mở ở trang công ty: info | pq
  const [flt, setFlt] = useState('')       // lọc theo phân loại ở lưới công ty (giữ qua lần tải lại)

  // loadN tăng mỗi lần tải đủ danh sách (bảng vai trò x công ty tải lại hết); tải lặng sau kéo thả chỉ thay list, giữ loadN
  useEffect(() => {
    if (!vis || !isSuper) return undefined
    const ac = new AbortController()
    setSt(s => ({ ...s, phase: 'loading', err: '' }))
    api.listCongTy(ac.signal).then(list => { setSt(s => ({ phase: 'ready', list: list || [], err: '', loadN: (s.loadN || 0) + 1 })); viewAsCtFromList_(list) },
      e => { if (!isAbort(e)) setSt({ phase: 'error', list: [], err: e.message }) })
    return () => ac.abort()
  }, [seq, reloadN, isSuper])   // eslint-disable-line react-hooks/exhaustive-deps

  const reload = () => setReloadN(n => n + 1)
  // Cập nhật số người dùng của các công ty sau khi chuyển / tạo tài khoản, không vẽ lại cả bảng
  const reloadListQuiet = () => {
    const sig = usersAc.current && usersAc.current.signal
    api.listCongTy(sig).then(list => { setSt(s => (s.phase === 'ready' ? { ...s, list: list || [] } : s)); viewAsCtFromList_(list) },
      e => { if (!isAbort(e)) qsToast('Không tải lại được danh sách công ty: ' + e.message) })
  }

  /* Bảng vai trò x công ty: users = tài khoản từng công ty {[id]: {phase: 'loading' | 'ready' | 'error', list}},
     unassigned = tài khoản chưa thuộc công ty, roles = vai trò tự tạo ({id, name, baseRole, grants, userIds}).
     quiet = tải lại sau kéo thả / tạo: giữ dữ liệu đang hiện tới khi có kết quả mới.
     Mỗi hàm tải trả về Promise (không bao giờ lỗi) để kéo thả chờ tải lại xong; reqN đếm lượt tải theo cột (id công ty, NONE)
     và 'roles': chỉ kết quả của lượt mới nhất được dùng, lượt cũ về trễ bị bỏ */
  const [users, setUsers] = useState({})
  const [unassigned, setUnassigned] = useState({ phase: 'loading', list: [] })
  const [roles, setRoles] = useState({ phase: 'loading', list: [], err: '' })
  const usersAc = useRef(null)
  const reqN = useRef({})
  const curSig = () => usersAc.current && usersAc.current.signal
  const nextReq = k => { const n = (reqN.current[k] || 0) + 1; reqN.current[k] = n; return () => reqN.current[k] === n }
  const loadUsers = (id, signal, quiet) => {
    const latest = nextReq(String(id))
    if (!quiet) setUsers(u => ({ ...u, [id]: { phase: 'loading', list: [] } }))
    return api.listCongTyUsers(id, signal).then(l => { if (latest()) setUsers(u => ({ ...u, [id]: { phase: 'ready', list: l || [] } })) },
      e => { if (latest() && !isAbort(e)) setUsers(u => ({ ...u, [id]: { phase: 'error', list: [] } })) })
  }
  const loadUnassigned = (signal, quiet) => {
    const latest = nextReq(NONE)
    if (!quiet) setUnassigned({ phase: 'loading', list: [] })
    return api.listUnassignedUsers(signal).then(r => { if (latest()) setUnassigned({ phase: 'ready', list: (r && r.users) || [] }) },
      e => { if (latest() && !isAbort(e)) setUnassigned({ phase: 'error', list: [] }) })
  }
  const loadRoles = (signal, quiet) => {
    const latest = nextReq('roles')
    if (!quiet) setRoles({ phase: 'loading', list: [], err: '' })
    return api.listRoles(signal).then(r => { if (latest()) setRoles({ phase: 'ready', list: (r && r.roles) || [], err: '' }) },
      e => { if (latest() && !isAbort(e)) setRoles({ phase: 'error', list: [], err: e.message }) })
  }
  useEffect(() => {
    if (st.phase !== 'ready') return undefined
    const ac = new AbortController()
    usersAc.current = ac
    setUsers({})
    st.list.forEach(c => loadUsers(c.id, ac.signal))
    loadUnassigned(ac.signal)
    return () => ac.abort()
  }, [st.phase, st.loadN])   // eslint-disable-line react-hooks/exhaustive-deps
  // vai trò tự tạo tải riêng, không chờ danh sách công ty (mục Quản trị Dezon Pro cần ngay)
  useEffect(() => {
    if (!vis || !isSuper) return undefined
    const ac = new AbortController()
    loadRoles(ac.signal)
    return () => ac.abort()
  }, [seq, reloadN, isSuper])   // eslint-disable-line react-hooks/exhaustive-deps

  const [busyIds, setBusyIds] = useState({})   // tài khoản đang chuyển: {[id]: true}
  const [roleDlg, setRoleDlg] = useState(null)   // {role: null | vai trò, preset: phòng ban gợi ý} | null
  const [placeDlg, setPlaceDlg] = useState(null) // ô đang thêm tài khoản (PlaceUserDlg) | null
  const reloadCol = col => (col === NONE ? loadUnassigned(curSig(), true) : loadUsers(col, curSig(), true))
  const colTen = col => (col === NONE ? 'Chưa thuộc công ty' : ((st.list.filter(c => String(c.id) === String(col))[0] || {}).ten || '?'))
  const colMa = col => (col === NONE ? '' : ((st.list.filter(c => String(c.id) === String(col))[0] || {}).ma || ''))
  const roleById = id => roles.list.filter(r => String(r.id) === String(id))[0] || null
  const rowTen = row => {
    if (row.indexOf('r:') === 0) return ROLE_LBL[row.slice(2)] || row.slice(2)
    const r = roleById(row.slice(2))
    return r ? r.name + ' (cấp ' + (ROLE_LBL[r.baseRole] || r.baseRole) + ')' : '?'
  }

  /* Kéo thẻ tài khoản sang ô khác: hỏi lại (từ -> sang, hệ quả) rồi PUT /users/:id/placement; tải lại 2 cột, vai trò, số người dùng.
     Chưa tải được vai trò tự tạo thì không chuyển: không biết tài khoản đang theo vai trò nào nên có thể mất liên kết vai trò.
     Thẻ giữ trạng thái "đang chuyển" (không kéo được) tới khi cột nguồn, cột đích và vai trò tải lại xong */
  async function moveUser(u, from, to) {
    if (roles.phase !== 'ready') { qsToast('Chưa tải được danh sách vai trò tự tạo - bấm Thử lại rồi kéo lại'); return }
    const ctDoi = from.col !== to.col
    const toRole = to.row.indexOf('c:') === 0 ? roleById(to.row.slice(2)) : null
    if (to.row.indexOf('c:') === 0 && !toRole) return
    const body = { congTyId: to.col === NONE ? null : to.col, role: toRole ? toRole.baseRole : to.row.slice(2), roleId: toRole ? toRole.id : null }
    const dong = ['Từ: ' + colTen(from.col) + ' - ' + rowTen(from.row), 'Sang: ' + colTen(to.col) + ' - ' + rowTen(to.row)]
    if (ctDoi && to.col !== NONE) dong.push('Tên đăng nhập đổi đuôi theo mã công ty mới (.' + colMa(to.col) + ').')
    if (ctDoi && to.col === NONE && from.col !== NONE) dong.push('Tên đăng nhập bỏ đuôi mã công ty cũ (.' + colMa(from.col) + ').')
    if (ctDoi && from.col !== NONE) dong.push('Quyền riêng của tài khoản ở công ty cũ bị xoá.')
    if (to.col === NONE) dong.push('Tài khoản chưa thuộc công ty không đăng nhập được cho tới khi được xếp vào một công ty.')
    if (toRole) dong.push('Tài khoản dùng quyền của vai trò "' + toRole.name + '" trong phạm vi quyền của công ty.')
    const ok = await qsConfirm({ title: 'Chuyển tài khoản', note: 'Chuyển tài khoản "' + tenOf(u) + '" (' + u.username + ')?', dong, ok: 'Chuyển' })
    if (!ok) return
    const id = String(u.id)
    setBusyIds(b => ({ ...b, [id]: true }))
    try {
      const r = await api.placeUser(u.id, body)
      const nu = (r && r.user) || null
      qsToast('Đã chuyển "' + tenOf(u) + '" sang ' + colTen(to.col) + ' - ' + rowTen(to.row) + (nu && nu.username && nu.username !== u.username ? ' (tên đăng nhập: ' + nu.username + ')' : ''))
      const jobs = [reloadCol(from.col), loadRoles(curSig(), true)]
      if (ctDoi) { jobs.push(reloadCol(to.col)); reloadListQuiet() }
      await Promise.all(jobs)
    } catch (e) { qsToast('Lỗi: ' + e.message) }
    finally { setBusyIds(b => { const n = { ...b }; delete n[id]; return n }) }
  }

  function placedSaved(cell, msg) {
    setPlaceDlg(null)
    qsToast(msg)
    reloadCol(cell.congTyId ? String(cell.congTyId) : NONE)
    if (cell.roleId) loadRoles(curSig(), true)
    if (cell.congTyId) reloadListQuiet()
  }

  function ctViewAs(id) {
    // gửi kèm công ty (có tinhNang) để thanh bên / trang ẩn ngay những tính năng công ty này đã tắt
    setViewAs(id || null, (st.list || []).filter(x => String(x.id) === String(id))[0] || null)
  }

  async function ctDelete(c) {
    const ok = await qsAsk({
      title: 'Xoá công ty', note: 'Xoá VĨNH VIỄN công ty "' + c.ten + '" và TOÀN BỘ dữ liệu (dự án, sản phẩm, đơn hàng, tài khoản). Không thể hoàn tác.',
      label: 'Gõ đúng mã công ty để xác nhận: ' + c.ma, placeholder: c.ma, confirmText: 'Xoá vĩnh viễn',
    })
    if (ok == null) return
    if (String(ok).trim() !== c.ma) { qsToast('Mã xác nhận không đúng — đã huỷ'); return }
    try { const r = await api.deleteCongTy(c.id); qsToast('Đã xoá công ty "' + ((r && r.ten) || c.ten) + '"'); reload() }
    catch (e) { qsToast('Lỗi: ' + e.message) }
  }

  // hộp sửa nằm ngoài phần vẽ lại danh sách (bản gốc gắn #ctOv vào body) nên không mất khi danh sách tải lại
  const formEl = form ? <CongTyForm c={form.c} startTab={form.tab} onClose={() => setForm(null)} onSaved={reload} /> : null
  const mx = {
    users, unassigned, roles, busyIds,
    onRetry: id => loadUsers(id, curSig()), onRetryUnassigned: () => loadUnassigned(curSig()), onRetryRoles: () => loadRoles(curSig()),
    onMove: moveUser, onAdd: setPlaceDlg, onRole: r => setRoleDlg({ role: r }),
  }
  const pf = {
    roles, onRole: (r, preset) => setRoleDlg({ role: r, preset: preset || null }),
    onRetryRoles: () => loadRoles(curSig()), onRolesChanged: () => loadRoles(curSig(), true),
  }
  const plat = view === 'platform'
  // đang mở trang một công ty (hoặc trang Chưa thuộc công ty): ẩn các thẻ báo cáo / nhắc / Lark của cả hệ thống
  const pgOpen = selId === NONE || st.list.some(c => String(c.id) === String(selId))
  // tải lại (sau Sửa, Xoá, tạo tài khoản) vẫn giữ danh sách cũ trên màn hình tới khi có bản mới: không về lưới, không mất bộ lọc
  const showList = st.phase === 'ready' || (st.phase === 'loading' && !!st.loadN)
  return (
    <div className="qsa-root">
      <div style={plat ? undefined : HIDE}>
        {st.phase !== 'idle' ? (
          <ErrorBoundary resetKey={seq} title="Có lỗi khi hiển thị Quản trị Dezon Pro">
            <PlatformCard key={seq} companies={st.list} {...pf} />
          </ErrorBoundary>
        ) : null}
      </div>
      <div style={plat ? HIDE : undefined}>
        {showList ? <ListView list={st.list} viewAs={viewAs} onCreate={() => setForm({ c: null })}
          mx={mx} openId={selId} setOpenId={setSelId} sub={sub} setSub={setSub} flt={flt} setFlt={setFlt}
          onView={ctViewAs} onEdit={(c, tab) => setForm({ c, tab })} onDelete={ctDelete} /> : (
          <div className="qsa-hd"><h2>Quản lý công ty</h2></div>
        )}
        {showList ? null : <div className="qsa-empty" style={{ padding: 26 }}>{st.phase === 'error' ? st.err : 'Đang tải…'}</div>}
        <div style={pgOpen ? HIDE : undefined}>
          {isSuper ? <ReportCard /> : null}
          {isSuper ? <ExpiryCard /> : null}
          {isSuper ? <LarkChannelsCard companies={st.list} listPhase={st.phase} /> : null}
        </div>
      </div>
      {formEl}
      {roleDlg ? <RoleDlg role={roleDlg.role} preset={roleDlg.preset} onClose={() => setRoleDlg(null)}
        onSaved={msg => { setRoleDlg(null); qsToast(msg); loadRoles(curSig(), true) }} /> : null}
      {placeDlg ? <PlaceUserDlg cell={placeDlg} onClose={() => setPlaceDlg(null)} onSaved={(u, msg) => placedSaved(placeDlg, msg)} /> : null}
    </div>
  )
}

/* Lọc theo phân loại (lib/companyTypes.js): '' = tất cả, 'g:<nhóm>', 't:<hạng mục>', 'none' = chưa phân loại */
const loaiOf = c => (ctType(c.phanLoai) ? c.phanLoai : '')
const fltHit = (flt, c) => {
  const k = loaiOf(c)
  if (!flt) return true
  if (flt === 'none') return !k
  if (flt.indexOf('g:') === 0) return !!k && ctType(k).group === flt.slice(2)
  return k === flt.slice(2)
}

/* Luồng Quản lý công ty (MarkUp 2026-12-15): chọn công ty trước (lưới thẻ, có lọc theo phân loại) -> trang công ty (Thông tin)
   -> trang Phân quyền (vai trò x tài khoản của riêng công ty đó). openId = id công ty đang mở | NONE (tài khoản chưa thuộc công ty) | null.
   openId, sub giữ ở CongTyTab để danh sách tải lại (sau Sửa, chuyển tài khoản) không đưa về lưới. */
function ListView({ list, mx, openId, setOpenId, sub, setSub, flt, setFlt, onCreate, onView, onEdit, onDelete }) {
  const shown = list.filter(c => fltHit(flt, c))
  const open = openId === NONE ? null : list.filter(c => String(c.id) === String(openId))[0] || null
  const go = id => { setOpenId(id); setSub('info') }
  if (openId === NONE) return <NonePage mx={mx} onBack={() => setOpenId(null)} />
  if (open) return <CtPage c={open} mx={mx} sub={sub} setSub={setSub} onBack={() => setOpenId(null)} onView={() => onView(open.id)} onEdit={tab => onEdit(open, tab)} onDelete={() => onDelete(open)} />
  const n = key => list.filter(c => fltHit(key, c)).length
  const grpOn = flt.indexOf('g:') === 0 ? flt.slice(2) : flt.indexOf('t:') === 0 ? ctType(flt.slice(2)).group : ''
  const grp = CT_GROUPS.filter(g => g.key === grpOn)[0] || null
  const un = mx.unassigned
  // ---- thống kê nhanh (theo bộ lọc đang chọn) ----
  let dangHD = 0, sapHet = 0, tongUser = 0
  shown.forEach(c => {
    const d = ngayConLai(c.hanDung)
    if (c.active && !(d !== null && d < 0)) dangHD++
    if (d !== null && d >= 0 && d <= 30) sapHet++
    tongUser += c.soUser || 0
  })
  return (
    <>
      <div className="qsa-hd">
        <h2>Quản lý công ty</h2><span className="qsa-count">{list.length}</span>
        <span className="qsa-hd-note">Chọn công ty để xem thông tin và phân quyền.</span>
        <span className="qsa-sp" />
        <button type="button" className="qsa-btn blue sm" onClick={onCreate}><QsIcon name="plus" size={14} /> Tạo công ty</button>
      </div>
      {/* dải "Đang xem dữ liệu của ..." ở khung chung (components/layout/ViewAsBanner) */}
      <div className="qsco-stats">
        <Stat ic="building" v={shown.length} l={flt ? 'Công ty (đang lọc)' : 'Công ty'} />
        <Stat cls="ok" ic="check" v={dangHD} l="Đang hoạt động" />
        <Stat cls="warn" ic="clock" v={sapHet} l="Sắp hết hạn (30 ngày)" />
        <Stat ic="list" v={tongUser} l="Tổng người dùng" />
      </div>
      {list.length ? (
        <div className="qsco-flt" role="group" aria-label="Lọc theo phân loại">
          <button type="button" className={`qsco-chip${!flt ? ' on' : ''}`} aria-pressed={!flt} onClick={() => setFlt('')}>Tất cả <b>{list.length}</b></button>
          {CT_GROUPS.map(g => (
            <button key={g.key} type="button" className={`qsco-chip${grpOn === g.key ? ' on' : ''}`} aria-pressed={flt === 'g:' + g.key}
              onClick={() => setFlt('g:' + g.key)}>{g.ten} <b>{n('g:' + g.key)}</b></button>
          ))}
          <button type="button" className={`qsco-chip${flt === 'none' ? ' on' : ''}`} aria-pressed={flt === 'none'} onClick={() => setFlt('none')}>Chưa phân loại <b>{n('none')}</b></button>
          {grp && grp.items.length > 1 ? (
            <div className="qsco-flt-sub">
              {grp.items.map(([k, ten]) => (
                <button key={k} type="button" className={`qsco-chip${flt === 't:' + k ? ' on' : ''}`} aria-pressed={flt === 't:' + k}
                  onClick={() => setFlt(flt === 't:' + k ? 'g:' + grp.key : 't:' + k)}>{ten} <b>{n('t:' + k)}</b></button>
              ))}
            </div>
          ) : null}
        </div>
      ) : null}
      {list.length && !shown.length ? (
        <div className="qsa-empty" style={{ padding: 30, textAlign: 'center' }}>Không có công ty nào thuộc loại này. <button type="button" className="qsco-all" onClick={() => setFlt('')}>Xem tất cả</button></div>
      ) : !list.length ? (
        <div className="qsa-empty" style={{ padding: 40, textAlign: 'center' }}>Chưa có công ty nào. Bấm <b>Tạo công ty</b> để bắt đầu.</div>
      ) : null}
      <div className="qsco-cl">
        {shown.map(c => <CtTile key={c.id} c={c} onOpen={() => go(c.id)} />)}
        {!flt ? (
          <button type="button" className="qsco-cl-i none" onClick={() => go(NONE)} title="Tài khoản chưa gắn công ty nào: không đăng nhập được cho tới khi được xếp vào một công ty">
            <span className="qsco-cl-h">
              <span className="qsco-ini"><QsIcon name="building" size={18} /></span>
              <span className="qsco-cl-t"><b>Chưa thuộc công ty</b><i>Không đăng nhập được</i></span>
            </span>
            <span className="qsco-cl-r"><span>Tài khoản</span><b>{un.phase === 'ready' ? un.list.length : un.phase === 'error' ? 'Lỗi tải' : '…'}</b></span>
          </button>
        ) : null}
      </div>
    </>
  )
}

/* Thẻ công ty ở bước 1: bấm để mở trang công ty */
function CtTile({ c, onOpen }) {
  const [logoBad, setLogoBad] = useState(false)
  const stt = ctStatus(c)
  return (
    <button type="button" className={`qsco-cl-i${c.active ? '' : ' off'}`} onClick={onOpen} title={'Mở trang công ty ' + c.ten}>
      <span className="qsco-cl-h">
        {c.logoUrl && !logoBad
          ? <img className="qsco-lg" src={mediaUrl(c.logoUrl)} alt="" onError={() => setLogoBad(true)} />
          : <span className="qsco-ini">{(c.ten || '?').trim().charAt(0).toUpperCase()}</span>}
        <span className="qsco-cl-t"><b>{c.ten}</b><i>{c.ma}</i></span>
      </span>
      <span className="qsco-cl-tags"><TypeTag loai={c.phanLoai} /><span className={`qsco-badge ${stt[0]}`}>{stt[1]}</span></span>
      <span className="qsco-cl-r"><span>Người dùng</span><b>{c.soUser || 0} / {c.gioiHanUser || '∞'}</b></span>
    </button>
  )
}

/* Đầu trang công ty / trang chưa thuộc công ty: nút về danh sách + tên */
function PgHead({ onBack, children }) {
  return (
    <div className="qsa-hd qsco-pg-hd">
      <button type="button" className="qsa-btn sm" onClick={onBack} title="Về danh sách công ty"><QsIcon name="left" size={14} /> Danh sách công ty</button>
      {children}
    </div>
  )
}

/* Bước 2 + 3: trang công ty, hai mục Thông tin / Phân quyền */
function CtPage({ c, mx, sub, setSub, onBack, onView, onEdit, onDelete }) {
  const stt = ctStatus(c)
  return (
    <>
      <PgHead onBack={onBack}>
        <h2>{c.ten}</h2>
        <TypeTag loai={c.phanLoai} />
        <span className={`qsco-badge ${stt[0]}`}>{stt[1]}</span>
        <span className="qsa-sp" />
        <div className="qs-bd-seg qsco-pg-seg" role="tablist" aria-label={'Trang công ty ' + c.ten}>
          {[['info', 'Thông tin', 'building'], ['pq', 'Phân quyền', 'lock']].map(([k, t, ic]) => (
            <button key={k} type="button" role="tab" aria-selected={sub === k} className={sub === k ? 'on' : ''} onClick={() => setSub(k)}><QsIcon name={ic} size={13} /> {t}</button>
          ))}
        </div>
      </PgHead>
      {sub === 'pq' ? (
        <>
          <div className="qsco-pg-bar">
            <span>Vai trò và tài khoản của <b>{c.ten}</b>. Kéo thẻ sang hàng khác để đổi vai trò, sang cột Chưa thuộc công ty để rút khỏi công ty; bấm + để tạo tài khoản.</span>
            <button type="button" className="qsa-btn sm" title="Phân hệ được bật và trần quyền của cả công ty" onClick={() => onEdit('pq')}><QsIcon name="layers" size={13} /> Tính năng và trần quyền</button>
          </div>
          <CongTyMatrix list={[c]} {...mx} selId={null}
            note="Vai trò tự tạo dùng chung cho mọi công ty: tài khoản theo vai trò nhận quyền của vai trò trong phạm vi quyền của công ty. Chuyển tài khoản sang công ty khác: kéo sang cột Chưa thuộc công ty, rồi mở trang Phân quyền của công ty mới và kéo từ cột đó vào." />
        </>
      ) : (
        <div className="qsco-pg-info">
          <CtCard key={c.id} c={c} onView={onView} onEdit={onEdit} onDelete={onDelete} onPq={() => setSub('pq')} />
        </div>
      )}
    </>
  )
}

/* Trang tài khoản chưa thuộc công ty */
function NonePage({ mx, onBack }) {
  return (
    <>
      <PgHead onBack={onBack}><h2>Chưa thuộc công ty</h2><span className="qsa-hd-note">Tài khoản ở đây không đăng nhập được cho tới khi được xếp vào một công ty.</span></PgHead>
      <CongTyMatrix list={[]} {...mx} selId={null}
        note="Muốn xếp tài khoản vào công ty: mở trang Phân quyền của công ty đó, kéo thẻ từ cột Chưa thuộc công ty sang ô vai trò của công ty." />
    </>
  )
}

function Stat({ cls = '', ic, v, l }) {
  return (
    <div className={`qsco-stat${cls ? ' ' + cls : ''}`}>
      <span className="qsco-stat-ic"><QsIcon name={ic} size={17} /></span>
      <div><b>{v}</b><i>{l}</i></div>
    </div>
  )
}

function CtCard({ c, onView, onEdit, onDelete, onPq }) {
  const [logoBad, setLogoBad] = useState(false)
  const tn = c.tinhNang || []
  const d = ngayConLai(c.hanDung), het = (d !== null && d < 0)
  const stt = !c.active ? ['locked', 'Tạm khoá'] : (het ? ['expired', 'Hết hạn'] : ['ok', 'Đang hoạt động'])
  const pct = c.gioiHanUser > 0 ? Math.min(100, Math.round((c.soUser || 0) / c.gioiHanUser * 100)) : 0
  const fullUser = c.gioiHanUser > 0 && (c.soUser || 0) >= c.gioiHanUser
  const fpct = Math.round((tn.length / CT_FEATURES.length) * 100)
  const ini = (c.ten || '?').trim().charAt(0).toUpperCase()
  const hanTxt = c.hanDung
    ? (het ? <span className="qsco-han expired">Hết hạn {fmtDate(c.hanDung)}</span>
      : (d <= 30 ? <span className="qsco-han warn">Còn {d} ngày · {fmtDate(c.hanDung)}</span>
        : <span className="qsco-han">Đến {fmtDate(c.hanDung)}</span>))
    : <span className="qsco-han muted">Không giới hạn</span>
  return (
    <div className={`qsco-card${c.active ? '' : ' off'}`}>
      <div className="qsco-card-h">
        {c.logoUrl && !logoBad
          ? <img className="qsco-lg" src={mediaUrl(c.logoUrl)} alt="" onError={() => setLogoBad(true)} />
          : <span className="qsco-ini">{ini}</span>}
        <div className="qsco-card-t">
          <div className="qsco-nm">{c.ten}</div>
          <div className="qsco-sub">{c.ma}{c.email ? (' · ' + c.email) : ''}{c.sdt ? (' · ' + c.sdt) : ''}</div>
        </div>
        <TypeTag loai={c.phanLoai} />
        <span className={`qsco-badge ${stt[0]}`}>{stt[1]}</span>
        <button type="button" className="qsco-del" title="Xoá công ty và toàn bộ dữ liệu" aria-label="Xoá công ty" onClick={onDelete}><QsIcon name="trash" size={14} /></button>
      </div>
      {c.dungSpDezon ? (
        <div className="qsco-sharerow"><span className="qsco-sharetag" title="Được dùng kho sản phẩm của Dezon"><QsIcon name="layers" size={11} /> Kho SP Dezon</span></div>
      ) : null}
      <div className="qsco-card-b">
        <div className="qsco-metric">
          <div className="qsco-mh"><span>Người dùng</span><b className={fullUser ? 'full' : undefined}>{c.soUser || 0} / {c.gioiHanUser || '∞'}</b></div>
          <div className="qsco-bar"><i className={fullUser ? 'full' : undefined} style={{ width: pct + '%' }} /></div>
        </div>
        <div className="qsco-metric">
          <div className="qsco-mh"><span>Tính năng</span><b>{tn.length} / {CT_FEATURES.length}</b></div>
          <div className="qsco-bar"><i style={{ width: fpct + '%' }} /></div>
        </div>
        <div className="qsco-metric"><div className="qsco-mh"><span>Hạn dùng</span>{hanTxt}</div></div>
      </div>
      <div className="qsco-chips">
        {CT_FEATURES.map(f => {
          const on = tn.indexOf(f[0]) >= 0
          return <span key={f[0]} className={`qsco-fc${on ? ' on' : ''}`} title={f[1] + (on ? ' — đã bật' : ' — chưa bật')}>{f[1]}</span>
        })}
      </div>
      <div className="qsco-card-f">
        <button type="button" className="qsco-b" title="Xem dữ liệu của công ty này" onClick={onView}><QsIcon name="eye" size={13} /> Xem dữ liệu</button>
        <button type="button" className="qsco-b" title="Sửa tên, logo, liên hệ, gói sử dụng" onClick={() => onEdit('info')}><QsIcon name="edit" size={13} /> Sửa</button>
        <button type="button" className="qsco-b" title="Bật / tắt tính năng của công ty" onClick={() => onEdit('tn')}><QsIcon name="layers" size={13} /> Tính năng</button>
        {onPq ? <button type="button" className="qsco-b" title="Vai trò và tài khoản của công ty" onClick={onPq}><QsIcon name="lock" size={13} /> Phân quyền</button> : null}
      </div>
    </div>
  )
}
