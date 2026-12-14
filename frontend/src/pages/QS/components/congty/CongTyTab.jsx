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
import CongTyMatrix, { NONE, tenOf } from './CongTyMatrix'
import RoleDlg from './RoleDlg'
import PlaceUserDlg from './PlaceUserDlg'
import ReportCard from './ReportCard'
import ExpiryCard from './ExpiryCard'
import LarkChannelsCard from './LarkChannelsCard'
import { CT_FEATURES, ROLE_LBL, ngayConLai } from '../admin/adminUtil'
import '../admin/admin.css'
import './congty.css'

/* Tab Công ty (chỉ super admin) — cấp / khoá / gia hạn công ty, tính năng, logo, tài khoản của công ty.
   Port PUB/congty.js: renderCongTy 8-80, ctViewAs 82-87, ctCreate/ctEdit 88-89, ctDelete 259-267.
   Tải lại danh sách mỗi lần tab được mở (visibleSeq); "Xem dữ liệu" đổi công ty xem (x-view-company) qua setViewAs của phiên,
   phiên nạp lại dữ liệu rồi tăng visibleSeq nên danh sách tự tải lại.
   Thẻ báo cáo sản phẩm nhập mới (ReportCard, M18.1) là con thứ 4, nằm ngoài phần tải lại nên giữ kết quả chạy thử.
   Thẻ nhắc gia hạn (ExpiryCard, M17.3 - giả định) là con thứ 5, cũng nằm ngoài phần tải lại.
   Thẻ thông báo Lark theo lịch (LarkChannelsCard, N26) là con thứ 6, dùng lại danh sách công ty của tab (prop companies). */
export default function CongTyTab() {
  const { visibleSeq, panelVisible } = useQs()
  const { isSuper, viewAs, setViewAs } = useQsSession()
  const seq = visibleSeq('congty')
  const vis = panelVisible('congty')
  const [st, setSt] = useState({ phase: 'idle', list: [], err: '' })
  const [reloadN, setReloadN] = useState(0)
  const [form, setForm] = useState(null)   // {c, tab} | null
  // công ty đang mở thẻ thông tin (bấm tên ở đầu cột); giữ ở đây để không mất khi danh sách tải lại sau Sửa / Phân quyền
  const [selId, setSelId] = useState(null)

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
    loadRoles(ac.signal)
    return () => ac.abort()
  }, [st.phase, st.loadN])   // eslint-disable-line react-hooks/exhaustive-deps

  const [busyIds, setBusyIds] = useState({})   // tài khoản đang chuyển: {[id]: true}
  const [roleDlg, setRoleDlg] = useState(null)   // {role: null | vai trò} | null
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

  // hộp sửa nằm ngoài phần vẽ lại danh sách (bản gốc gắn #ctOv vào body) nên không mất khi danh sách tải lại;
  // luôn là con thứ 3 của .qsa-root để React không gắn lại nó khi đổi giữa "Đang tải…" và danh sách
  const formEl = form ? <CongTyForm c={form.c} startTab={form.tab} onClose={() => setForm(null)} onSaved={reload} /> : null
  const mx = {
    users, unassigned, roles, busyIds,
    onRetry: id => loadUsers(id, curSig()), onRetryUnassigned: () => loadUnassigned(curSig()), onRetryRoles: () => loadRoles(curSig()),
    onMove: moveUser, onAdd: setPlaceDlg, onRole: r => setRoleDlg({ role: r }),
  }
  return (
    <div className="qsa-root">
      {st.phase === 'ready' ? <ListView list={st.list} viewAs={viewAs} onCreate={() => setForm({ c: null })}
        mx={mx} selId={selId} setSelId={setSelId}
        onView={ctViewAs} onEdit={(c, tab) => setForm({ c, tab })} onDelete={ctDelete} /> : (
        <div className="qsa-hd"><h2>Quản lý công ty</h2></div>
      )}
      {st.phase === 'ready' ? null : <div className="qsa-empty" style={{ padding: 26 }}>{st.phase === 'error' ? st.err : 'Đang tải…'}</div>}
      {formEl}
      {isSuper ? <ReportCard /> : null}
      {isSuper ? <ExpiryCard /> : null}
      {isSuper ? <LarkChannelsCard companies={st.list} listPhase={st.phase} /> : null}
      {roleDlg ? <RoleDlg role={roleDlg.role} onClose={() => setRoleDlg(null)}
        onSaved={msg => { setRoleDlg(null); qsToast(msg); loadRoles(curSig(), true) }} /> : null}
      {placeDlg ? <PlaceUserDlg cell={placeDlg} onClose={() => setPlaceDlg(null)} onSaved={(u, msg) => placedSaved(placeDlg, msg)} /> : null}
    </div>
  )
}

function ListView({ list, mx, selId, setSelId, onCreate, onView, onEdit, onDelete }) {
  const sel = list.filter(c => String(c.id) === String(selId))[0] || null
  // ---- thống kê nhanh ----
  let dangHD = 0, sapHet = 0, tongUser = 0
  list.forEach(c => {
    const d = ngayConLai(c.hanDung)
    if (c.active && !(d !== null && d < 0)) dangHD++
    if (d !== null && d >= 0 && d <= 30) sapHet++
    tongUser += c.soUser || 0
  })
  return (
    <>
      <div className="qsa-hd">
        <h2>Quản lý công ty</h2><span className="qsa-count">{list.length}</span>
        <span className="qsa-sp" />
        <button type="button" className="qsa-btn blue sm" onClick={onCreate}><QsIcon name="plus" size={14} /> Tạo công ty</button>
      </div>
      {/* dải "Đang xem dữ liệu của ..." ở khung chung (components/layout/ViewAsBanner) */}
      <div className="qsco-stats">
        <Stat ic="building" v={list.length} l="Công ty" />
        <Stat cls="ok" ic="check" v={dangHD} l="Đang hoạt động" />
        <Stat cls="warn" ic="clock" v={sapHet} l="Sắp hết hạn (30 ngày)" />
        <Stat ic="list" v={tongUser} l="Tổng người dùng" />
      </div>
      {list.length ? (
        <>
          <CongTyMatrix list={list} {...mx} selId={sel ? sel.id : null}
            onPick={id => setSelId(s => (String(s) === String(id) ? null : id))} />
          {sel ? (
            <div className="qsco-mx-detail">
              <CtCard key={sel.id} c={sel} onView={() => onView(sel.id)} onEdit={tab => onEdit(sel, tab)} onDelete={() => onDelete(sel)} />
            </div>
          ) : <div className="qsco-mx-hint">Bấm tên công ty ở đầu cột để xem thông tin, xem dữ liệu, sửa hoặc phân quyền.</div>}
        </>
      ) : <div className="qsa-empty" style={{ padding: 40, textAlign: 'center' }}>Chưa có công ty nào. Bấm <b>Tạo công ty</b> để bắt đầu.</div>}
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

function CtCard({ c, onView, onEdit, onDelete }) {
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
        <button type="button" className="qsco-b" title="Bật / tắt tính năng của công ty" onClick={() => onEdit('tn')}><QsIcon name="lock" size={13} /> Phân quyền</button>
      </div>
    </div>
  )
}
