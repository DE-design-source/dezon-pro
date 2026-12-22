import { useEffect, useState } from 'react'
import * as api from '../../api/qsApi'
import { GRANT_TABS as PERM_TABS } from '../../state/store'
import { qsToast, qsConfirm, qsAsk } from '../common/dialogs'
import QsIcon from '../common/QsIcon'
import UserDetail, { SUB_LBL } from './UserDetail'
import UserColPicker from './UserColPicker'
import { fmtDateTime_, roleLbl_, roleCls_ } from './adminUtil'
import './admin.css'

/* Khối tài khoản dùng chung của Cài đặt > Công ty: AdminTab (quản trị công ty xem công ty của mình) và CompanyUsers (super, bước Người dùng
   của hộp công ty): dải số liệu Stats, thẻ Card / FoldCard, bảng UsersCard, thao tác userActs, cột Bổ nhiệm hrPosOf */

/* Cột bảng Tài khoản: [key, nhãn, luôn hiện]. Cột chọn được nhớ theo trình duyệt (localStorage) */
const UCOLS = [['user', 'Tên đăng nhập', true], ['hoTen', 'Họ tên'], ['role', 'Vai trò'], ['perms', 'Quyền truy cập'], ['apt', 'Bổ nhiệm'],
  ['ct', 'Công ty'], ['st', 'Trạng thái'], ['last', 'Đăng nhập gần nhất'], ['act', 'Thao tác', true]]
const UCOL_KEY = 'qsa.users.cols'
const UCOL_PRESETS = [['Đầy đủ', UCOLS.map(c => c[0])], ['Cơ bản', ['user', 'hoTen', 'role', 'ct', 'st', 'act']], ['Gọn', ['user', 'hoTen', 'st', 'act']]]
function readUCols() {
  try { const a = JSON.parse(localStorage.getItem(UCOL_KEY) || 'null'); if (Array.isArray(a)) return new Set(a) } catch (e) { /* bỏ qua */ }
  return new Set(UCOLS.map(c => c[0]))
}

/* Vị trí trong cơ cấu HR của từng tài khoản (cột Bổ nhiệm) từ GET /hr: {userId: {unit, position, head}} */
export function hrPosOf(st) {
  const un = {}; (st.units || []).forEach(u => { un[u.key] = u.name || u.label })
  const m = {}
  ;(st.employees || []).forEach(e => { if (e.userId) m[e.userId] = { unit: un[e.dept] || e.dept || '', position: e.position || '', head: !!(st.heads && String(st.heads[e.dept]) === String(e.id)) } })
  return m
}

/* Đặt mật khẩu / khoá, mở / xoá tài khoản. ct = công ty xem riêng cho request (x-view-company, chỉ super); reload() sau khi khoá / xoá */
export function userActs(ct, reload) {
  return {
    async resetPw(id) {
      const np = await qsAsk({ title: 'Đặt lại mật khẩu', label: 'Mật khẩu mới (≥4 ký tự)', type: 'password', confirmText: 'Đặt lại' })
      if (!np) return
      if (String(np).length < 4) { qsToast('Mật khẩu phải từ 4 ký tự'); return }
      api.adminSetPassword(id, np, undefined, ct).then(() => qsToast('Đã đặt lại mật khẩu'), e => qsToast('Lỗi: ' + e.message))
    },
    toggle(id, active) {
      api.adminSetActive(id, active, undefined, ct).then(() => { qsToast(active ? 'Đã mở khóa' : 'Đã khóa'); reload() }, e => qsToast('Lỗi: ' + e.message))
    },
    async del(u) {
      if (!await qsConfirm('Xóa tài khoản "' + (u ? u.username : '') + '"? Không thể hoàn tác.')) return
      api.adminDeleteUser(u.id, undefined, ct).then(() => { qsToast('Đã xóa'); reload() }, e => qsToast('Lỗi: ' + e.message))
    },
  }
}

/* d.reqs / purs / dxs: undefined = đang tải ('…'), null = không tải được ('—'), không hiện 0 */
export function Stats({ d, nUsers, usersOnly = false }) {
  const pend = (list, st) => (list ? list.filter(r => r.status === st).length : list === null ? '—' : '…')
  const pendDel = pend(d.reqs, 'pending')
  const pendPur = pend(d.purs, 'Chờ duyệt')
  const pendDx = pend(d.dxs, 'Chờ duyệt')
  const tile = (ic, val, label, warn) => (
    <div className={`qsa-stat${warn && val > 0 ? ' warn' : ''}`} title={val === '—' ? 'Không tải được số liệu' : undefined}>
      <span className="qsa-stat-ic"><QsIcon name={ic} size={18} /></span>
      <div><div className="qsa-stat-v">{val}</div><div className="qsa-stat-l">{label}</div></div>
    </div>
  )
  return (
    <div className="qsa-stats">
      {tile('lock', nUsers, 'Tài khoản', false)}
      {/* Admin (subadmin) không duyệt yêu cầu / đơn / đề xuất: chỉ ô Tài khoản */}
      {usersOnly ? null : <>
        {tile('trash', pendDel, 'Yêu cầu xóa chờ duyệt', true)}
        {tile('cart', pendPur, 'Đơn mua hàng chờ duyệt', true)}
        {tile('gauge', pendDx, 'Đề xuất chờ duyệt', true)}
      </>}
    </div>
  )
}

/* Thẻ .dbcard (dbCard_, PUB/nhap.js:456-459) */
/* Nút thu gọn ở đầu mỗi thẻ (MarkUp 2026-11-12 17:07): nhớ theo thẻ trong localStorage; thân thẻ vẫn mount (ẩn bằng CSS)
   để thông báo "làm nổi yêu cầu xoá" tìm được dòng, sự kiện QSA_EXPAND mở lại thẻ trước khi cuộn tới */
const QSA_FOLD_LS = 'qsa-folded'
export const QSA_EXPAND = 'qsa-expand'
function readFolded() { try { return JSON.parse(localStorage.getItem(QSA_FOLD_LS) || '{}') || {} } catch { return {} } }
export function Card({ title, icon, note, badge, hint, card, bodyCls = '', bare = false, children }) {
  if (bare) {
    return (
      <div className="qsa-card bare" data-card={card}>
        <div className={`qsa-card-b${bodyCls ? ' ' + bodyCls : ''}`}>{note ? <p className="qsa-note">{note}</p> : null}{children}</div>
      </div>
    )
  }
  return <FoldCard {...{ title, icon, note, badge, hint, card, bodyCls, children }} />
}
export function FoldCard({ title, icon, note, badge, hint, card, bodyCls, children }) {
  const [folded, setFolded] = useState(() => !!(card && readFolded()[card]))
  const setF = v => {
    setFolded(v)
    if (!card) return
    try { const m = readFolded(); if (v) m[card] = 1; else delete m[card]; localStorage.setItem(QSA_FOLD_LS, JSON.stringify(m)) } catch { /* bỏ qua */ }
  }
  useEffect(() => {
    if (!card) return undefined
    const on = e => { if (e.detail === card) setFolded(false) }
    window.addEventListener(QSA_EXPAND, on)
    return () => window.removeEventListener(QSA_EXPAND, on)
  }, [card])
  return (
    <div className={`qsa-card${folded ? ' folded' : ''}`} data-card={card}>
      <div className="qsa-card-h">
        <span className="qsa-card-ic"><QsIcon name={icon} size={18} /></span>
        <h3>{title}</h3>
        {hint ? <span className="qsa-hint">{hint}</span> : null}
        {badge ? <span className="qsa-pend">{badge} chờ duyệt</span> : null}
        <button type="button" className="qsa-fold" title={folded ? 'Mở rộng' : 'Thu gọn'} aria-expanded={!folded} onClick={() => setF(!folded)}>
          <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.2" strokeLinecap="round" strokeLinejoin="round"><path d="m6 9 6 6 6-6" /></svg>
        </button>
      </div>
      <div className={`qsa-card-b${bodyCls ? ' ' + bodyCls : ''}`}>
        {note ? <p className="qsa-note">{note}</p> : null}
        {children}
      </div>
    </div>
  )
}

export default function UsersCard({ meId, mePerms = [], users, isSuper, isMod = false, isSubAdmin = false, cts, approvers, hrPos, hrCt, onAppoint, addLabel = 'Thêm tài khoản', onCreate, onCreateMod = null, modBusy = false, onEdit, onResetPw, onToggle, onDelete }) {
  const lbl = {}
  PERM_TABS.forEach(t => { lbl[t[0]] = t[1] })
  // congTyId rỗng = tài khoản chưa được xếp vào công ty nào (không phải công ty đã xoá); super không thuộc công ty -> '—'
  const ctTen = (id, role) => { if (!id) return role === 'super' ? '—' : 'Chưa thuộc công ty'; const c = (cts || []).filter(x => x.id === id)[0]; return c ? (c.ten || c.ma || id) : '(công ty đã xoá)' }
  const [detail, setDetail] = useState(null)   // id tài khoản đang mở hộp chi tiết
  const [vis, setVisRaw] = useState(readUCols)
  const setVis = s => { setVisRaw(s); try { localStorage.setItem(UCOL_KEY, JSON.stringify([...s])) } catch (e) { /* bỏ qua */ } }
  const cols = UCOLS.filter(c => (c[0] !== 'apt' || hrPos) && (c[0] !== 'ct' || isSuper))
  const sh = k => cols.some(c => c[0] === k && (c[2] || vis.has(k)))
  // Ô quyền gọn 1 dòng: 2 quyền đầu + "+N"; đủ danh sách ở hộp chi tiết (bấm vào dòng)
  const permCell = u => {
    if (u.role === 'admin' || u.role === 'super') return <span className="qsa-muted">Toàn quyền</span>
    const p = u.perms || []
    if (!p.length) return <span className="qsa-st-lk">Chưa cấp</span>
    const name = k => lbl[k] || SUB_LBL[k] || k
    return (
      <span className="qsa-permsum" title={p.map(name).join(', ')}>
        {p.slice(0, 2).map(k => <span key={k} className="qsa-permchip">{name(k)}</span>)}
        {p.length > 2 ? <span className="qsa-permmore">+{p.length - 2}</span> : null}
      </span>
    )
  }
  const canApt = u => !!hrPos && u.role !== 'super' && String(u.congTyId || '') === String(hrCt || '')
  // Không phải super: tài khoản quản trị công ty KHÁC mình chỉ xem, không sửa / đặt MK / khoá / xoá (máy chủ cũng chặn).
  // Admin (subadmin, M14.7): chỉ quản lý tài khoản nhân viên -> mọi tài khoản không phải nhân viên (trừ chính mình) chỉ xem
  // Admin (subadmin) cũng không quản lý nhân viên giữ quyền duyệt / mức sửa SP mà mình không có (máy chủ: subTargetGate)
  const has = (p, k) => (p || []).indexOf(k) >= 0
  const subLock = u => {
    if (!isSubAdmin || u.role !== 'staff' || String(u.id) === String(meId)) return ''
    const p = u.perms || []
    if ((has(p, 'sp_duyet') && !has(mePerms, 'sp_duyet')) || (has(p, 'da_duyet') && !has(mePerms, 'da_duyet'))) return 'Nhân viên này có quyền duyệt mà bạn không có'
    if (!has(p, 'sp_duyet') && !has(p, 'sp_edit') && !has(mePerms, 'sp_duyet') && has(mePerms, 'sp_edit')) return 'Nhân viên này được sửa sản phẩm không cần duyệt, bạn chỉ được sửa chờ duyệt'
    return ''
  }
  // Mod ở công ty được giao sửa được cả tài khoản Admin (như super, trong phạm vi công ty), nhưng không đụng Super Admin, Dev, Mod
  // Dev không sửa / đặt MK / khoá / xoá tài khoản Super Admin (Super có cờ dev thì là Dev)
  const modLock = u => isMod && String(u.id) !== String(meId) && (u.role === 'super' || !!u.dev || !!u.mod)
  const ro = u => (!isSuper && !isMod && (isSubAdmin ? u.role !== 'staff' : u.role === 'admin') && String(u.id) !== String(meId)) || !!subLock(u) || modLock(u)
  const apr = u => u.role === 'admin' && !!(approvers && approvers[String(u.id)])
  const du = detail != null ? users.filter(x => x.id === detail)[0] : null
  return (
    /* không có đầu thẻ: số tài khoản ở thanh thống kê, ghi chú quyền ở cạnh tiêu đề trang (MarkUp 2026-11-12 17:13) */
    <Card title="Tài khoản" icon="lock" card="users" bare>
      <div className="qsa-ubar">
        <div className="qsa-act">
          <button type="button" className="qsa-btn blue sm" onClick={onCreate}><QsIcon name="plus" size={14} /> {addLabel}</button>
          {onCreateMod ? <button type="button" className="qsa-btn sm" disabled={modBusy} title="Tạo tài khoản Mod cho nhân viên Dezon Pro, giao trong các công ty bạn được giao" onClick={onCreateMod}>
            <QsIcon name="plus" size={14} /> {modBusy ? 'Đang tải…' : 'Thêm Mod'}</button> : null}
        </div>
        <UserColPicker cols={cols} vis={vis} onChange={setVis} presets={UCOL_PRESETS.map(p => [p[0], p[1].filter(k => cols.some(c => c[0] === k))])} />
      </div>
      <div className="qsa-tblwrap">
        <table className="qsa-tbl">
          <thead><tr>
            <th>Tên đăng nhập</th>{sh('hoTen') ? <th>Họ tên</th> : null}{sh('role') ? <th>Vai trò</th> : null}{sh('perms') ? <th>Quyền truy cập</th> : null}
            {sh('apt') ? <th>Bổ nhiệm</th> : null}{sh('ct') ? <th>Công ty</th> : null}{sh('st') ? <th>Trạng thái</th> : null}{sh('last') ? <th>Đăng nhập gần nhất</th> : null}<th />
          </tr></thead>
          <tbody>
            {users.map(u => {
              const av = (u.hoTen || u.username || '?').trim().charAt(0).toUpperCase()
              return (
                <tr key={u.id} className={`qsa-urow${u.active ? '' : ' locked'}`} onClick={() => setDetail(u.id)} title="Bấm để xem chi tiết tài khoản"
                  tabIndex={0} onKeyDown={e => { if (e.target === e.currentTarget && (e.key === 'Enter' || e.key === ' ')) { e.preventDefault(); setDetail(u.id) } }}>
                  <td><span className={`qsa-uav${u.role !== 'staff' ? ' adm' : ''}`}>{av}</span><b>{u.username}</b>
                    {u.email ? <span className="qsa-mail">{u.email}</span> : null}</td>
                  {sh('hoTen') ? <td>{u.hoTen || ''}</td> : null}
                  {sh('role') ? <td><span className={`qsa-role ${roleCls_(u.role)}`}>{roleLbl_(u)}</span>
                    {apr(u) ? <span className="qsa-apr" title="Được quản trị hệ thống giao quyền duyệt sản phẩm">Duyệt SP</span> : null}</td> : null}
                  {sh('perms') ? <td className="qsa-permcol">{permCell(u)}</td> : null}
                  {sh('apt') ? (
                    <td className="qsa-aptcol">{String(u.congTyId || '') !== String(hrCt || '') ? <span className="qsa-muted" title="Chỉ bổ nhiệm được tài khoản của công ty đang làm việc">—</span> : hrPos[u.id]
                      ? <button type="button" className="qsa-apt-cell" title="Đổi vị trí trong cơ cấu tổ chức" onClick={e => { e.stopPropagation(); onAppoint(u) }}>
                          <b>{hrPos[u.id].unit || '—'}</b>{hrPos[u.id].head ? <span className="qsa-apt-head">Trưởng</span> : null}
                          {hrPos[u.id].position ? <small>{hrPos[u.id].position}</small> : null}</button>
                      : <span className="qsa-muted">Chưa bổ nhiệm</span>}</td>
                  ) : null}
                  {sh('ct') ? <td className={u.congTyId ? undefined : 'qsa-muted'} title={u.congTyId || u.role === 'super' ? undefined : 'Chưa đăng nhập được cho tới khi được xếp vào công ty (kéo vào công ty ở Cài đặt > Quản lý công ty)'}>{ctTen(u.congTyId, u.role)}</td> : null}
                  {sh('st') ? <td>{u.active ? <span className="qsa-st-ok">● Hoạt động</span> : <span className="qsa-st-lk">● Đã khóa</span>}</td> : null}
                  {sh('last') ? <td className="qsa-muted">{u.lastLogin ? fmtDateTime_(u.lastLogin) : '—'}</td> : null}
                  <td title="" onClick={e => e.stopPropagation()}>{ro(u) ? <span className="qsa-muted qsa-ro" title={subLock(u) || undefined}>{isSubAdmin ? 'Chỉ Admin' : 'Chỉ Siêu quản trị viên'}</span> : <div className="qsa-act">
                    <button type="button" className="qsa-btn ghost xs" onClick={() => onEdit(u)}>Sửa</button>
                    {hrPos && u.role !== 'super' && String(u.congTyId || '') === String(hrCt || '') ? <button type="button" className="qsa-btn ghost xs" title="Bổ nhiệm vào phòng ban / cơ cấu tổ chức (HR)" onClick={() => onAppoint(u)}>Bổ nhiệm</button> : null}
                    <button type="button" className="qsa-btn ghost xs" onClick={() => onResetPw(u.id)}>Đặt MK</button>
                    <button type="button" className="qsa-btn ghost xs" onClick={() => onToggle(u.id, !u.active)}>{u.active ? 'Khóa' : 'Mở'}</button>
                    <button type="button" className="qsa-btn ghost xs danger" onClick={() => onDelete(u)}>Xóa</button>
                  </div>}</td>
                </tr>
              )
            })}
          </tbody>
        </table>
      </div>
      {du ? (
        <UserDetail u={du} approved={apr(du)} ctName={ctTen(du.congTyId, du.role)} apt={hrPos ? hrPos[du.id] || null : null} aptKnown={canApt(du)} canAppoint={canApt(du)} readOnly={ro(du)} roWhy={subLock(du)} viewerSub={isSubAdmin}
          onClose={() => setDetail(null)} onEdit={x => onEdit(x, () => setDetail(x.id))} onAppoint={onAppoint} onResetPw={onResetPw} onToggle={onToggle} onDelete={onDelete} />
      ) : null}
    </Card>
  )
}
