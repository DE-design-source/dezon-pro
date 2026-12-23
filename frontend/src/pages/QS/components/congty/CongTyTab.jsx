import { useEffect, useRef, useState } from 'react'
import * as api from '../../api/qsApi'
import { isAbort } from '../../api/http'
import { mediaUrl } from '../../api/files'
import { fmtDate, qbNorm_ } from '../../lib/format'
import { useQs } from '../../state/QsData'
import { useQsSession } from '../../session/QsSession'
import { viewAsCtFromList_ } from '../../state/store'
import { qsToast, qsAsk, qsConfirm } from '../common/dialogs'
import QsIcon from '../common/QsIcon'
import CongTyForm from './CongTyForm'
import CongTyMatrix, { NONE, tenOf, ctStatus, ctUser } from './CongTyMatrix'
import CompanyUsers from '../admin/CompanyUsers'
import RoleDlg from './RoleDlg'
import PlatformCard from './PlatformCard'
import { roleFits } from './platformUtil'
import PlaceUserDlg from './PlaceUserDlg'
import ReportCard from './ReportCard'
import ExpiryCard from './ExpiryCard'
import ErrorBoundary from '../common/ErrorBoundary'
import LarkChannelsCard from './LarkChannelsCard'
import TypeTag from './TypeTag'
import { useCtEdit, CtEditRow } from './CtEdit'
import { CT_GROUPS, ctType, useCompanyTypes } from '../../lib/companyTypes'
import { CT_FEATURES, ROLE_LBL, ngayConLai } from '../admin/adminUtil'
import '../admin/admin.css'
import './congty.css'
import './congty-users.css'

/* Tab Công ty (chỉ super admin), hai mục Cài đặt dùng chung một tab của store (MarkUp 2026-12-15):
   view="platform" = Quản trị Dezon Pro (PlatformCard: admin hệ thống, Mod, mặc định cho mọi công ty);
   view="companies" = Quản lý công ty — cấp / khoá / gia hạn công ty, tính năng, logo, tài khoản của công ty;
   view="lark" = Báo cáo & Lark (mục riêng của Cài đặt, MarkUp 2026-12-15): các thẻ báo cáo / nhắc / Lark bên dưới.
   Người dùng của công ty ở bước Người dùng của CongTyForm (nút ở dòng công ty và trang Phân quyền); tài khoản chưa thuộc công ty nào
   ở trang riêng (selId = NONE, NonePage), mở bằng nút "Chưa thuộc công ty (n)" ở đầu danh sách. Super Admin, Dev, Mod chỉ ở Quản trị Dezon Pro.
   Port PUB/congty.js: renderCongTy 8-80, ctViewAs 82-87, ctCreate/ctEdit 88-89, ctDelete 259-267.
   Tải lại danh sách mỗi lần tab được mở (visibleSeq); "Xem dữ liệu" đổi công ty xem (x-view-company) qua setViewAs của phiên,
   phiên nạp lại dữ liệu rồi tăng visibleSeq nên danh sách tự tải lại.
   Hai mục luôn mount, ẩn bằng display: đổi qua lại không mất trạng thái. PlatformCard không chờ danh sách công ty (lỗi danh sách
   không chặn mục Quản trị Dezon Pro), có ErrorBoundary riêng để lỗi vẽ của mục này không lan sang mục kia; key = visibleSeq nên tải lại khi mở tab.
   Thẻ báo cáo sản phẩm nhập mới (ReportCard, M18.1), nhắc gia hạn (ExpiryCard, M17.3 - giả định), thông báo Lark theo lịch
   (LarkChannelsCard, N26, dùng lại danh sách công ty của tab) nằm ở vị trí cố định ngoài phần tải lại nên giữ kết quả chạy thử. */
const HIDE = { display: 'none' }
export default function CongTyTab({ view = 'companies' }) {
  useCompanyTypes()
  const { visibleSeq, panelVisible } = useQs()
  const { isSuper, viewAs, setViewAs } = useQsSession()
  const seq = visibleSeq('congty')
  const vis = panelVisible('congty')
  const [st, setSt] = useState({ phase: 'idle', list: [], err: '' })
  const [reloadN, setReloadN] = useState(0)
  const [form, setForm] = useState(null)   // {c, tab} | null
  // công ty đang mở trang (bấm dòng ở danh sách) | NONE; giữ ở đây để không mất khi danh sách tải lại sau Sửa / Phân quyền
  const [selId, setSelId] = useState(null)
  const [sub, setSub] = useState('info')   // mục đang mở ở trang công ty: info | pq
  const [flt, setFlt] = useState('')       // lọc theo phân loại ở danh sách công ty (giữ qua lần tải lại)

  /* Phân hệ theo phân quyền (cột Phân hệ, thẻ công ty): tải cùng lúc với danh sách công ty, tải lại khi danh sách tải lại.
     Đang có dữ liệu thì giữ tới khi có bản mới; modsN bỏ kết quả của lượt cũ về trễ. Lỗi: dòng / thẻ quay về đếm gói tinhNang */
  const [mods, setMods] = useState({ phase: 'loading', modules: [], by: {} })
  const modsN = useRef(0)
  const loadMods = signal => {
    if (signal && signal.aborted) return   // lượt tải lặng chen vào lúc đang tải lại cả danh sách: không giành lượt của lượt chính
    const n = ++modsN.current
    setMods(m => (m.phase === 'ready' ? m : { phase: 'loading', modules: [], by: {} }))
    api.getCompanyModules(signal).then(r => { if (n === modsN.current) setMods(modsFrom(r)) },
      e => { if (n === modsN.current && !isAbort(e)) setMods({ phase: 'error', modules: [], by: {} }) })
  }

  // loadN tăng mỗi lần tải đủ danh sách (bảng vai trò x công ty tải lại hết); tải lặng sau kéo thả chỉ thay list, giữ loadN
  useEffect(() => {
    if (!vis || !isSuper) return undefined
    const ac = new AbortController()
    loadMods(ac.signal)
    setSt(s => ({ ...s, phase: 'loading', err: '' }))
    api.listCongTy(ac.signal).then(list => { setSt(s => ({ phase: 'ready', list: list || [], err: '', loadN: (s.loadN || 0) + 1 })); viewAsCtFromList_(list) },
      e => { if (!isAbort(e)) setSt({ phase: 'error', list: [], err: e.message }) })
    return () => ac.abort()
  }, [seq, reloadN, isSuper])   // eslint-disable-line react-hooks/exhaustive-deps

  const reload = () => setReloadN(n => n + 1)
  /* Sửa bảng (CtEdit.jsx) vừa lưu: áp ngay bản máy chủ trả về vào danh sách rồi tải lặng (không đưa bảng về trạng thái đang tải) */
  const edited = objs => {
    setSt(s => ({ ...s, list: (s.list || []).map(x => { const o = objs.filter(y => String(y.id) === String(x.id))[0]; return o ? { ...x, ...o } : x }) }))
    reloadListQuiet(false)
  }
  /* Cập nhật số người dùng của các công ty sau khi chuyển / tạo tài khoản, không vẽ lại cả bảng.
     withMods: tải lại cả phân hệ, chỉ khi thao tác có thể đổi trần quyền (vừa tạo công ty); chuyển / thêm tài khoản thì không */
  const reloadListQuiet = withMods => {
    const sig = usersAc.current && usersAc.current.signal
    if (withMods) loadMods(sig)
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
    return api.listCongTyUsers(id, signal).then(l => { if (latest()) setUsers(u => ({ ...u, [id]: { phase: 'ready', list: (l || []).filter(ctUser) } })) },
      e => { if (latest() && !isAbort(e)) setUsers(u => ({ ...u, [id]: { phase: 'error', list: [] } })) })
  }
  const loadUnassigned = (signal, quiet) => {
    const latest = nextReq(NONE)
    if (!quiet) setUnassigned(s => ({ phase: 'loading', list: s.list }))   // giữ list để nút "Chưa thuộc công ty (n)" không nháy
    return api.listUnassignedUsers(signal).then(r => { if (latest()) setUnassigned({ phase: 'ready', list: ((r && r.users) || []).filter(ctUser) }) },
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
  const [roleDlg, setRoleDlg] = useState(null)   // {role: null | vai trò, preset: phòng ban gợi ý, types: loại công ty chọn sẵn khi tạo} | null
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
    const toCt = to.col === NONE ? null : st.list.filter(c => String(c.id) === String(to.col))[0]
    if (toRole && toCt && !roleFits(toRole, toCt.phanLoai)) { qsToast('Vai trò "' + toRole.name + '" không dùng cho loại công ty này'); return }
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

  /* Trang Chưa thuộc công ty vừa thêm / sửa / xoá tài khoản: tài khoản có thể đã được xếp vào một công ty bất kỳ nên tải lại mọi cột, giữ dữ liệu đang hiện */
  function noneChanged() {
    loadUnassigned(curSig(), true)
    st.list.forEach(c => loadUsers(c.id, curSig(), true))
    loadRoles(curSig(), true)
    reloadListQuiet()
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
  const formEl = form ? <CongTyForm c={form.c} startTab={form.tab} soUser={form.c ? (st.list.filter(x => x.id === form.c.id)[0] || form.c).soUser : 0} onClose={() => setForm(null)} onSaved={reload} /> : null
  const mx = {
    users, unassigned, roles, busyIds,
    onRetry: id => loadUsers(id, curSig()), onRetryUnassigned: () => loadUnassigned(curSig()), onRetryRoles: () => loadRoles(curSig()),
    onMove: moveUser, onAdd: setPlaceDlg, onRole: (r, types) => setRoleDlg({ role: r, types: types || null }),
  }
  const pf = {
    roles, onRole: (r, preset) => setRoleDlg({ role: r, preset: preset || null }),
    onRetryRoles: () => loadRoles(curSig()), onRolesChanged: () => loadRoles(curSig(), true),
  }
  const plat = view === 'platform'
  const lark = view === 'lark'
  // tải lại (sau Sửa, Xoá, tạo tài khoản) vẫn giữ danh sách cũ trên màn hình tới khi có bản mới: không về danh sách, không mất bộ lọc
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
      <div style={plat || lark ? HIDE : undefined}>
        {showList ? <ListView list={st.list} mods={mods} viewAs={viewAs} canEdit={isSuper} onEdited={edited} onCreate={() => setForm({ c: null })} onReload={reload}
          mx={mx} openId={selId} setOpenId={setSelId} sub={sub} setSub={setSub} flt={flt} setFlt={setFlt}
          noneSeq={seq + reloadN} onNoneChanged={noneChanged}
          onView={ctViewAs} onEdit={(c, tab) => setForm({ c, tab })} onDelete={ctDelete} /> : (
          <div className="qsa-hd"><h2>Quản lý công ty</h2></div>
        )}
        {showList ? null : <div className="qsa-empty" style={{ padding: 26 }}>{st.phase === 'error' ? st.err : 'Đang tải…'}</div>}
        {/* 2026-12-22: bỏ thẻ Tài khoản nhà cung cấp khỏi trang này; chỉ định sản phẩm cho tài khoản làm ở QS (trang nhà cung cấp > Chỉ định) */}
      </div>
      {/* Mục riêng "Báo cáo & Lark" của Cài đặt (view="lark"): luôn mount, chỉ ẩn, nên giữ kết quả chạy thử khi đổi mục */}
      <div style={lark ? undefined : HIDE}>
        {isSuper ? <ReportCard /> : null}
        {isSuper ? <ExpiryCard /> : null}
        {isSuper ? <LarkChannelsCard companies={st.list} listPhase={st.phase} /> : null}
      </div>
      {formEl}
      {roleDlg ? <RoleDlg role={roleDlg.role} preset={roleDlg.preset} types={roleDlg.types} onClose={() => setRoleDlg(null)}
        onSaved={msg => { setRoleDlg(null); qsToast(msg); loadRoles(curSig(), true) }} /> : null}
      {placeDlg ? <PlaceUserDlg cell={placeDlg} onClose={() => setPlaceDlg(null)} onSaved={(u, msg) => placedSaved(placeDlg, msg)} /> : null}
    </div>
  )
}

/* Lọc theo phân loại (lib/companyTypes.js): '' = tất cả, 'g:<nhóm>', 't:<hạng mục>', 'none' = chưa phân loại, 'pending' = đăng ký chờ duyệt */
const loaiOf = c => (ctType(c.phanLoai) ? c.phanLoai : '')
const isPending = c => c.trangThaiDk === 'pending'
const fltHit = (flt, c) => {
  const k = loaiOf(c)
  if (!flt) return true
  if (flt === 'pending') return isPending(c)
  if (flt === 'none') return !k
  if (flt.indexOf('g:') === 0) return !!k && ctType(k).group === flt.slice(2)
  return k === flt.slice(2)
}

/* Luồng Quản lý công ty (MarkUp 2026-12-15): chọn công ty trước (danh sách dạng bảng như Danh sách dự án, có lọc theo phân loại) -> trang công ty (Thông tin)
   -> trang Phân quyền (vai trò x tài khoản của riêng công ty đó). openId = id công ty đang mở | NONE (trang Chưa thuộc công ty) | null.
   openId, sub giữ ở CongTyTab để danh sách tải lại (sau Sửa, chuyển tài khoản) không đưa về danh sách. */
function ListView({ list, mods, mx, openId, setOpenId, sub, setSub, flt, setFlt, noneSeq, onNoneChanged, canEdit, onEdited, onCreate, onReload, onView, onEdit, onDelete }) {
  const [q, setQ] = useState('')   // tìm trong danh sách công ty (tên, mã, email, điện thoại, khách hàng, người phụ trách)
  const ed = useCtEdit(list, onEdited)   // chế độ "Sửa bảng" (CtEdit.jsx)
  const [busy, setBusy] = useState({})   // công ty đang gửi Duyệt / Từ chối: {[id]: true}
  /* Duyệt / từ chối đăng ký (công ty trangThaiDk = pending): hỏi lại, gửi, báo, tải lại danh sách; khoá nút khi đang gửi */
  async function xetDuyet(c, duyet) {
    const ok = await qsConfirm(duyet
      ? { title: 'Duyệt đăng ký', note: 'Duyệt đăng ký công ty "' + c.ten + '" (' + c.ma + ')?', ok: 'Duyệt',
        dong: ['Công ty được mở, tài khoản quản trị đã đăng ký đăng nhập được ngay.', 'Bạn trở thành người phụ trách công ty này.'] }
      : { title: 'Từ chối đăng ký', note: 'Từ chối đăng ký công ty "' + c.ten + '" (' + c.ma + ')?', ok: 'Từ chối', nguyHiem: true,
        dong: ['Công ty giữ trạng thái khoá, tài khoản đã đăng ký không đăng nhập được.'] })
    if (!ok) return
    const id = String(c.id)
    setBusy(b => ({ ...b, [id]: true }))
    try {
      if (duyet) await api.approveCongTy(c.id)
      else await api.rejectCongTy(c.id)
      qsToast((duyet ? 'Đã duyệt' : 'Đã từ chối') + ' đăng ký công ty "' + c.ten + '"')
      onReload()
    } catch (e) { qsToast('Lỗi: ' + e.message) }
    finally { setBusy(b => { const n = { ...b }; delete n[id]; return n }) }
  }
  if (openId === NONE) return <NonePage n={mx.unassigned.phase === 'ready' ? mx.unassigned.list.length : null} seq={noneSeq} onChanged={onNoneChanged} onBack={() => setOpenId(null)} />
  const shown = list.filter(c => fltHit(flt, c))
  const open = list.filter(c => String(c.id) === String(openId))[0] || null
  if (open) return <CtPage c={open} mods={mods} mx={mx} sub={sub} setSub={setSub} onBack={() => setOpenId(null)} onView={() => onView(open.id)} onEdit={tab => onEdit(open, tab)} onDelete={() => onDelete(open)} />
  const n = key => list.filter(c => fltHit(key, c)).length
  const grpOn = flt.indexOf('g:') === 0 ? flt.slice(2) : flt.indexOf('t:') === 0 ? ctType(flt.slice(2)).group : ''
  const grp = CT_GROUPS.filter(g => g.key === grpOn)[0] || null
  const qn = qbNorm_(q.trim())
  const hit = c => !qn || qbNorm_([c.ten, c.ma, c.email, c.sdt, c.khachHang, c.nguoiPhuTrachTen, c.nguoiPhuTrach].join(' ')).indexOf(qn) >= 0
  // Đang sửa bảng: dòng có bản nháp / lỗi luôn hiện dù bộ lọc, ô tìm không khớp (Lưu gửi cả các dòng đó)
  const rows = list.filter(c => (fltHit(flt, c) && hit(c)) || ed.keep(c))
  const anDoi = rows.filter(c => ed.keep(c) && !(fltHit(flt, c) && hit(c))).length
  const nCho = list.filter(isPending).length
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
        <h2>Quản lý công ty</h2>
        {/* <span className="qsa-count">{list.length}</span>
        <span className="qsa-hd-note">Chọn công ty để xem thông tin và phân quyền.</span> */}
        <span className="qsa-sp" />
        <NoneBtn un={mx.unassigned} onOpen={() => setOpenId(NONE)} onRetry={mx.onRetryUnassigned} />
        <button type="button" className="qsa-btn blue sm" onClick={onCreate}><QsIcon name="plus" size={14} /> Tạo công ty</button>
      </div>
      {/* dải "Đang xem dữ liệu của ..." ở khung chung (components/layout/ViewAsBanner) */}
      <div className="qsco-stats">
        <Stat ic="building" v={shown.length} l={flt ? 'Công ty (đang lọc)' : 'Công ty'} />
        <Stat cls="ok" ic="check" v={dangHD} l="Đang hoạt động" />
        <Stat cls="warn" ic="clock" v={sapHet} l="Sắp hết hạn (30 ngày)" />
        {nCho ? <Stat cls="warn" ic="bell" v={nCho} l="Đăng ký chờ duyệt" /> : <Stat ic="list" v={tongUser} l="Tổng người dùng" />}
      </div>
      {list.length ? (
        <div className="qsco-flt" role="group" aria-label="Lọc theo phân loại">
          <button type="button" className={`qsco-chip${!flt ? ' on' : ''}`} aria-pressed={!flt} onClick={() => setFlt('')}>Tất cả <b>{list.length}</b></button>
          {nCho || flt === 'pending' ? (
            <button type="button" className={`qsco-chip wait${flt === 'pending' ? ' on' : ''}`} aria-pressed={flt === 'pending'}
              onClick={() => setFlt(flt === 'pending' ? '' : 'pending')}>Chờ duyệt <b>{nCho}</b></button>
          ) : null}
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
      {shown.length || !flt || ed.on ? (
        <div className="qsco-tb">
          <div className="qsco-tb-hd">
            <span className="qsco-tb-ic"><QsIcon name="building" size={16} /></span>
            <b>Danh sách công ty</b>
            <span className="qsco-tb-n">{rows.length}{q.trim() || anDoi ? ' / ' + shown.length : ''}</span>
            <span className="qsa-sp" />
            <label className="qsco-tb-q">
              <QsIcon name="search" size={14} />
              <input value={q} placeholder="Tìm tên, mã, khách hàng, phụ trách…" aria-label="Tìm công ty" onChange={e => setQ(e.target.value)} />
              {q ? <button type="button" title="Xoá ô tìm" aria-label="Xoá ô tìm" onClick={() => setQ('')}><QsIcon name="x" size={12} /></button> : null}
            </label>
            {canEdit && !ed.on ? (
              <button type="button" className="qsa-btn sm" title="Sửa tên, khách hàng, người phụ trách, phân loại, hạn dùng ngay trên bảng" onClick={ed.start}>
                <QsIcon name="edit" size={14} /> Sửa bảng</button>
            ) : null}
            {canEdit && ed.on ? <>
              <span className="qsco-er-n">{ed.n ? ed.n + ' công ty đã sửa' : 'Chưa sửa ô nào'}</span>
              <button type="button" className="qsa-btn sm" disabled={ed.saving} onClick={ed.stop}>Huỷ</button>
              <button type="button" className="qsa-btn sm blue" disabled={ed.saving || !ed.n} onClick={ed.save}>{ed.saving ? 'Đang lưu…' : 'Lưu thay đổi'}</button>
            </> : null}
          </div>
          {canEdit && ed.on ? <div className="qsco-er-note">Đang sửa trên bảng: Tên, Khách hàng, Người phụ trách, Phân loại, Hạn dùng. Mã, gói sử dụng, phân quyền: bấm Huỷ rồi Mở công ty.
            {anDoi ? ' ' + anDoi + ' dòng đã sửa không khớp bộ lọc vẫn được giữ trên bảng.' : ''}</div> : null}
          <div className="qsco-tb-body">
            <div className="qsco-rows" aria-label="Danh sách công ty">
              <div className="qsco-row qsco-th">
                <span />
                <span>Công ty</span>
                <span>Khách hàng</span>
                <span>Người phụ trách</span>
                <span>Phân loại</span>
                <span>Phân hệ</span>
                <span>Hạn dùng</span>
                <span>Ngày tạo</span>
                <span className="r">Thao tác</span>
              </div>
              {rows.map(c => (canEdit && ed.on
                ? <CtEditRow key={c.id} c={c} ed={ed} ini={<CtIni c={c} />} mods={<ModsCell c={c} pm={ctMods(mods, c)} />} />
                : <CtRow key={c.id} c={c} pm={ctMods(mods, c)} busy={!!busy[String(c.id)]} onOpen={() => onEdit(c, 'info')} onUsers={() => onEdit(c, 'users')} onPq={() => { setOpenId(c.id); setSub('pq') }}
                  onView={() => onView(c.id)} onDelete={() => onDelete(c)} onDuyet={duyet => xetDuyet(c, duyet)} />))}
              {q.trim() && !rows.length ? <div className="qsco-tb-nil">Không tìm thấy công ty khớp “{q.trim()}”.</div> : null}
            </div>
          </div>
        </div>
      ) : null}
    </>
  )
}

/* Nút mở trang Chưa thuộc công ty: chỉ có khi còn tài khoản; lỗi tải thì báo và cho Thử lại, không coi là 0 */
function NoneBtn({ un, onOpen, onRetry }) {
  if (un.phase === 'error') {
    return <span className="qsco-mx-err">Không tải được tài khoản chưa thuộc công ty <button type="button" className="qsa-btn xs" onClick={onRetry}>Thử lại</button></span>
  }
  const n = un.list.length
  return n ? (
    <button type="button" className="qsa-btn sm" title="Tài khoản chưa gắn công ty nào: không đăng nhập được cho tới khi được xếp vào một công ty" onClick={onOpen}>
      <QsIcon name="list" size={14} /> Chưa thuộc công ty ({n})
    </button>
  ) : null
}

/* Trang tài khoản chưa thuộc công ty nào; n = số tài khoản | null khi chưa đọc được */
function NonePage({ n, seq, onChanged, onBack }) {
  return (
    <>
      <PgHead onBack={onBack}>
        <h2>Chưa thuộc công ty</h2>
        {n === null ? null : <span className="qsa-count">{n}</span>}
        <span className="qsa-hd-note">Tài khoản không đăng nhập được cho tới khi được xếp vào một công ty.</span>
      </PgHead>
      <CompanyUsers c={null} seq={seq} onChanged={onChanged} />
    </>
  )
}

/* Thanh tiến độ nhỏ trong ô bảng (người dùng / tính năng) */
function Meter({ pct, warn }) {
  return <span className="qsco-meter"><i className={warn ? 'full' : undefined} style={{ width: Math.max(0, Math.min(100, pct)) + '%' }} /></span>
}

/* Kết quả GET /access/company-modules -> {phase, modules: [{key, label}] theo thứ tự catalog, by: {[id công ty]: {keys, custom}}} */
function modsFrom(r) {
  const by = {}
  ;((r && r.companies) || []).forEach(x => { by[String(x.id)] = { keys: x.modules || [], custom: !!x.custom } })
  return { phase: 'ready', modules: (r && r.modules) || [], by }
}

/* Phân hệ của công ty c theo trần phân quyền hiệu lực: 'loading' | {all, on, custom} | null (lỗi tải: dùng cách cũ đếm tinhNang).
   Công ty chưa có trong kết quả (vừa tạo, danh sách về trước phân hệ) coi là đang tải */
function ctMods(mods, c) {
  if (!mods || mods.phase === 'error') return null
  if (mods.phase !== 'ready') return 'loading'
  const x = mods.by[String(c.id)]
  if (!x) return 'loading'
  if (!mods.modules.length) return null
  return { all: mods.modules, on: mods.modules.filter(m => x.keys.indexOf(m.key) >= 0), custom: x.custom }
}

const MODS_ERR = 'Chưa tải được phân hệ theo phân quyền, đang đếm theo gói sử dụng'
const modsNote = pm => (pm.custom ? 'Theo phân quyền riêng của công ty' : 'Theo gói sử dụng (công ty chưa đặt phân quyền riêng)')

/* Một dòng công ty ở danh sách dạng bảng (như Danh sách dự án ở Bảng điều khiển): bấm dòng mở hộp thông tin công ty
   (CongTyForm: Thông tin, Gói sử dụng, Phân quyền, Chia sẻ Dezon, Người dùng); nút Người dùng mở thẳng bước Người dùng của hộp đó; nút khoá mở trang vai trò và tài khoản (kéo thả) */
/* Ô logo / chữ đầu của dòng công ty (CtRow, CtEditRow) */
function CtIni({ c }) {
  const [badUrl, setBadUrl] = useState('')   // logo lỗi theo từng URL: đổi logo mới thì thử lại
  return c.logoUrl && badUrl !== c.logoUrl
    ? <span className="qsco-ini lg"><img src={mediaUrl(c.logoUrl)} alt="" onError={() => setBadUrl(c.logoUrl)} /></span>
    : <span className="qsco-ini">{(c.ten || '?').trim().charAt(0).toUpperCase()}</span>
}

/* Ô Phân hệ của dòng công ty: theo phân quyền (pm), đang tải, hoặc đếm gói tinhNang khi lỗi tải */
function ModsCell({ c, pm }) {
  if (pm === 'loading') return <span className="qsco-r2 qsco-mt" title="Đang tải phân hệ theo phân quyền…"><span className="qsco-mt-h"><b>…</b></span></span>
  if (pm) {
    return (
      <span className="qsco-r2 qsco-mt" title={(pm.on.length ? pm.on.map(m => m.label).join(', ') : 'Chưa được dùng phân hệ nào') + '\n' + modsNote(pm)}>
        <span className="qsco-mt-h"><b>{pm.on.length}</b><small>/ {pm.all.length}</small></span>
        <Meter pct={pm.on.length / pm.all.length * 100} />
      </span>
    )
  }
  const tn = c.tinhNang || []
  const on = CT_FEATURES.filter(f => tn.indexOf(f[0]) >= 0)
  return (
    <span className="qsco-r2 qsco-mt" title={MODS_ERR + ': ' + (on.length ? on.map(f => f[1]).join(', ') : 'chưa bật tính năng nào')}>
      <span className="qsco-mt-h"><b>{on.length}</b><small>/ {CT_FEATURES.length}</small></span>
      <Meter pct={on.length / CT_FEATURES.length * 100} />
    </span>
  )
}

function CtRow({ c, pm, busy, onOpen, onUsers, onPq, onView, onDelete, onDuyet }) {
  const cho = isPending(c)
  const stt = ctStatus(c)   // pending = Chờ duyệt, rejected = Đã từ chối (CongTyMatrix)
  const lienHe = [c.email, c.sdt].filter(Boolean).join(' · ')
  const pt = c.nguoiPhuTrachTen || c.nguoiPhuTrach || ''
  const d = ngayConLai(c.hanDung), het = d !== null && d < 0
  const stop = e => e.stopPropagation()
  return (
    <div className={`qsco-row${c.active || cho ? '' : ' off'}`} tabIndex={0} onClick={onOpen} onKeyDown={e => { if (e.key === 'Enter' && e.target === e.currentTarget) onOpen() }}
      title={'Mở thông tin công ty ' + c.ten}>
      <CtIni c={c} />
      <span className="qsco-r2 nm" title={c.ten}><b>{c.ten}</b><small><em>{c.ma}</em>{stt[0] !== 'ok' ? <span className={`qsco-badge ${stt[0]}`}>{stt[1]}</span> : null}</small></span>
      <span className="qsco-r2" title={[c.khachHang, lienHe].filter(Boolean).join(' - ')}>
        {c.khachHang ? <b>{c.khachHang}</b> : <b className="mu">Chưa có</b>}
      </span>
      <span className="qsco-pt" title={pt ? pt + (c.nguoiPhuTrach && c.nguoiPhuTrach !== pt ? ' (' + c.nguoiPhuTrach + ')' : '') : 'Chưa giao người phụ trách'}>
        {pt ? <><span className="qsco-av">{pt.trim().charAt(0).toUpperCase()}</span><span className="qsco-pt-nm">{pt}</span></>
          : <span className="qsco-pt-nil">Chưa giao</span>}
      </span>
      <span className="qsco-r2 qsco-r-ty"><TypeTag loai={c.phanLoai} /></span>
      <ModsCell c={c} pm={pm} />
      <span className="qsco-r2">
        {!c.hanDung ? <b className="mu">Không giới hạn</b>
          : het ? <><b className="qsco-han expired">{fmtDate(c.hanDung)}</b><small className="qsco-han expired">Đã hết hạn</small></>
            : <><b>{fmtDate(c.hanDung)}</b><small className={d <= 30 ? 'qsco-han warn' : undefined}>Còn {d} ngày</small></>}
      </span>
      <span className="qsco-dt">{c.ngayTao ? fmtDate(c.ngayTao) : '-'}</span>
      {cho ? (
        <span className="qsco-ra">
          <button type="button" className="qsco-open no" disabled={busy} title={'Từ chối đăng ký công ty ' + c.ten} onClick={e => { stop(e); onDuyet(false) }}>Từ chối</button>
          <button type="button" className="qsco-open pri" disabled={busy} title={'Duyệt đăng ký công ty ' + c.ten} onClick={e => { stop(e); onDuyet(true) }}>{busy ? 'Đang gửi…' : 'Duyệt'}</button>
        </span>
      ) : <span className="qsco-ra">
        <button type="button" className="qsco-ib" title={'Xem dữ liệu của ' + c.ten} aria-label={'Xem dữ liệu của ' + c.ten} onClick={e => { stop(e); onView() }}><QsIcon name="eye" size={16} /></button>
        <button type="button" className="qsco-ib" title={'Người dùng của ' + c.ten} aria-label={'Người dùng của ' + c.ten} onClick={e => { stop(e); onUsers() }}><QsIcon name="list" size={16} /></button>
        <button type="button" className="qsco-ib" title={'Vai trò và tài khoản của ' + c.ten} aria-label={'Vai trò và tài khoản của ' + c.ten} onClick={e => { stop(e); onPq() }}><QsIcon name="lock" size={16} /></button>
        <button type="button" className="qsco-ib del" title={'Xoá công ty ' + c.ten + ' và toàn bộ dữ liệu'} aria-label={'Xoá công ty ' + c.ten} onClick={e => { stop(e); onDelete() }}><QsIcon name="trash" size={16} /></button>
        <button type="button" className="qsco-open" title={'Mở thông tin công ty ' + c.ten} onClick={e => { stop(e); onOpen() }}>Mở</button>
      </span>}
    </div>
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
function CtPage({ c, mods, mx, sub, setSub, onBack, onView, onEdit, onDelete }) {
  const stt = ctStatus(c)
  const t = ctType(c.phanLoai)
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
            <span>Vai trò và tài khoản của <b>{c.ten}</b>. Kéo thẻ sang hàng khác để đổi vai trò; bấm + để tạo tài khoản.</span>
            <button type="button" className="qsa-btn sm" title={'Người dùng của ' + c.ten} onClick={() => onEdit('users')}><QsIcon name="list" size={13} /> Người dùng</button>
            <button type="button" className="qsa-btn sm" title="Phân hệ, tab, thao tác cả công ty được dùng" onClick={() => onEdit('pq')}><QsIcon name="layers" size={13} /> Phân hệ được dùng</button>
          </div>
          {/* "+ Thêm vai trò" ở trang một công ty: chọn sẵn loại của công ty (nếu đã phân loại) */}
          <CongTyMatrix list={[c]} {...mx} showNone={false} selId={null} onRole={r => mx.onRole(r, !r && t ? [c.phanLoai] : null)} />
        </>
      ) : (
        <div className="qsco-pg-info">
          <CtCard key={c.id} c={c} pm={ctMods(mods, c)} onView={onView} onEdit={onEdit} onDelete={onDelete} onPq={() => setSub('pq')} />
        </div>
      )}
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

function CtCard({ c, pm, onView, onEdit, onDelete, onPq }) {
  const [logoBad, setLogoBad] = useState(false)
  const tn = c.tinhNang || []
  // chip phân hệ: theo phân quyền (pm) khi tải được, lỗi thì theo gói tinhNang như cũ, đang tải thì chưa hiện
  const chips = pm === 'loading' ? []
    : pm ? pm.all.map(m => [m.key, m.label, pm.on.indexOf(m) >= 0])
      : CT_FEATURES.map(f => [f[0], f[1], tn.indexOf(f[0]) >= 0])
  const nOn = chips.filter(x => x[2]).length
  const mTip = pm === 'loading' ? 'Đang tải phân hệ theo phân quyền…' : pm ? modsNote(pm) : MODS_ERR
  const d = ngayConLai(c.hanDung), het = (d !== null && d < 0)
  const stt = !c.active ? ['locked', 'Tạm khoá'] : (het ? ['expired', 'Hết hạn'] : ['ok', 'Đang hoạt động'])
  const pct = c.gioiHanUser > 0 ? Math.min(100, Math.round((c.soUser || 0) / c.gioiHanUser * 100)) : 0
  const fullUser = c.gioiHanUser > 0 && (c.soUser || 0) >= c.gioiHanUser
  const fpct = chips.length ? Math.round((nOn / chips.length) * 100) : 0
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
        <div className="qsco-metric" title={mTip}>
          <div className="qsco-mh"><span>Phân hệ</span><b>{pm === 'loading' ? '…' : nOn + ' / ' + chips.length}</b></div>
          <div className="qsco-bar"><i style={{ width: fpct + '%' }} /></div>
        </div>
        <div className="qsco-metric"><div className="qsco-mh"><span>Hạn dùng</span>{hanTxt}</div></div>
      </div>
      <div className="qsco-chips">
        {chips.map(([k, l, on]) => <span key={k} className={`qsco-fc${on ? ' on' : ''}`} title={l + (on ? ' - đã bật' : ' - chưa bật')}>{l}</span>)}
      </div>
      <div className="qsco-card-f">
        <button type="button" className="qsco-b" title="Xem dữ liệu của công ty này" onClick={onView}><QsIcon name="eye" size={13} /> Xem dữ liệu</button>
        <button type="button" className="qsco-b" title="Sửa tên, logo, liên hệ, gói sử dụng" onClick={() => onEdit('info')}><QsIcon name="edit" size={13} /> Sửa</button>
        <button type="button" className="qsco-b" title="Bật / tắt phân hệ của công ty" onClick={() => onEdit('pq')}><QsIcon name="layers" size={13} /> Phân hệ</button>
        {onPq ? <button type="button" className="qsco-b" title="Vai trò và tài khoản của công ty" onClick={onPq}><QsIcon name="lock" size={13} /> Phân quyền</button> : null}
      </div>
    </div>
  )
}
