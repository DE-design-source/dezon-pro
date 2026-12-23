import { useEffect, useState } from 'react'
import * as api from '../../api/qsApi'
import * as hrApi from '../../../ChamCong/api'
import { isAbort } from '../../api/http'
import { useQsSession } from '../../session/QsSession'
import { qsToast } from '../common/dialogs'
import StatusView from '../common/StatusView'
import UserModal from './UserModal'
import AppointModal from './AppointModal'
import UserDetail, { SUB_LBL } from './UserDetail'
import { hrPosOf, userActs } from './UsersCard'
import { ROLE_LBL, roleCls_, fmtDateTime_ } from './adminUtil'
import { GRANT_TABS } from '../../state/store'
import QsIcon from '../common/QsIcon'
import './admin.css'

/* Tài khoản của 1 công ty, chỉ super dùng: bước Người dùng của hộp sửa công ty (CongTyForm) và trang Chưa thuộc công ty (CongTyTab).
   Mọi request đọc / ghi theo công ty gửi kèm công ty đó (ct = x-view-company), không đổi chế độ "xem như" chung.
   Props: c = công ty | null (tài khoản chưa thuộc công ty nào: không Bổ nhiệm, không Thêm), seq (đổi = tải lại),
   onChanged() sau khi tạo / sửa / bổ nhiệm / khoá / xoá (nơi gọi cập nhật số người dùng). Đổi công ty = dựng lại từ đầu (key), kết quả về trễ bị huỷ. */
export default function CompanyUsers(props) {
  return <Inner key={props.c ? props.c.id : ''} {...props} />
}

// Super Admin, Dev (cũng là super) và Mod chỉ hiện ở Quản trị Dezon Pro, không tính vào tài khoản công ty (như soUser của máy chủ)
const ctUsers = us => (us || []).filter(u => u.role !== 'super' && !u.mod)

function Inner({ c, seq, onChanged }) {
  const { me } = useQsSession()
  const ct = c ? c.id : undefined
  const [st, setSt] = useState({ phase: 'loading', us: null, err: '' })
  // Nguồn phụ tải riêng, không chặn danh sách: undefined = đang tải, null = lỗi
  const [aux, setAux] = useState({ cts: c ? [c] : [] })
  const [hrPos, setHrPos] = useState(null)   // null = công ty không có HR / không đọc được -> ẩn cột Bổ nhiệm
  const [n, setN] = useState(0)
  const [userDlg, setUserDlg] = useState(null)   // {user, back, approved} | null; back() = mở lại hộp Chi tiết tài khoản khi Huỷ
  const [aptUser, setAptUser] = useState(null)
  const [openId, setOpenId] = useState(null)   // dòng đang mở: đủ quyền + thao tác
  const [detail, setDetail] = useState(null)   // tài khoản đang mở hộp Chi tiết

  useEffect(() => {
    const ac = new AbortController(), sig = ac.signal
    // tải lại (sau khi sửa) giữ danh sách đang hiện tới khi có bản mới
    setSt(s => (s.us ? s : { phase: 'loading', us: null, err: '' }))
    ;(c ? api.listCongTyUsers(ct, sig) : api.listUnassignedUsers(sig).then(r => r && r.users)).then(
      us => { if (!sig.aborted) setSt({ phase: 'ready', us: ctUsers(us), err: '' }) },
      e => { if (!isAbort(e) && !sig.aborted) setSt({ phase: 'error', us: null, err: e.message }) })
    const side = (p, k, map) => p.then(r => { if (!sig.aborted) setAux(s => ({ ...s, [k]: map ? map(r) : r || [] })) },
      e => { if (!isAbort(e) && !sig.aborted) setAux(s => ({ ...s, [k]: null })) })
    api.listCongTy(sig).then(l => { if (!sig.aborted) setAux(s => ({ ...s, cts: l || [] })) },
      e => { if (!isAbort(e) && !sig.aborted) qsToast('Lỗi tải danh sách công ty: ' + e.message) })
    if (c) {
      side(api.listProductApprovers(sig, ct), 'approvers', l => {
        const m = {}
        ;(l || []).forEach(a => { if (a && a.id != null) m[String(a.id)] = !!a.duocDuyetSp })
        return m
      })
      side(api.getSpApprovalRights(sig, ct), 'rights', r => ({ duyet: !!(r && r.duyet), giaoDuyet: !!(r && r.giaoDuyet) }))
      hrApi.load(ct).then(r => { if (!sig.aborted) setHrPos(hrPosOf(r)) }, () => { if (!sig.aborted) setHrPos(null) })
    }
    return () => ac.abort()
  }, [seq, n])   // eslint-disable-line react-hooks/exhaustive-deps

  const changed = () => { setN(x => x + 1); if (onChanged) onChanged() }
  const acts = userActs(ct, changed)
  const saved = close => msg => { qsToast(msg); close(null); changed() }

  const apr = u => u.role === 'admin' && !!(aux.approvers && aux.approvers[String(u.id)])
  // chốt "được giao duyệt SP" lúc mở hộp: số liệu về sau khi hộp đã mở không được biến thành thu quyền khi lưu
  const edit = (u, back) => setUserDlg({ user: u, back, approved: apr(u) })
  const du = detail != null && st.us ? st.us.filter(x => x.id === detail)[0] : null

  let body
  if (st.phase === 'error') body = <StatusView kind="error" title="Không tải được danh sách tài khoản" message={st.err} onRetry={() => setN(x => x + 1)} />
  else if (!st.us) body = <StatusView kind="loading" />
  else {
    const nil = c ? 'Công ty chưa có tài khoản nào.' : 'Không còn tài khoản nào chưa thuộc công ty.'
    body = (
      <>
        <div className="qsco-uhead"><span>{st.us.length}{c ? ' / ' + (c.gioiHanUser || '∞') : ''} tài khoản</span>
          {c ? <button type="button" className="qsa-btn blue xs" onClick={() => setUserDlg({ user: null })}><QsIcon name="plus" size={13} /> Thêm tài khoản</button> : null}</div>
        {st.us.length ? (
          <div className="qsco-ulist">
            {st.us.map(u => <Row key={u.id} u={u} open={openId === u.id} onOpen={() => setOpenId(openId === u.id ? null : u.id)} apr={apr(u)}
              apt={hrPos ? hrPos[u.id] || {} : null} onDetail={() => setDetail(u.id)} onEdit={() => edit(u)} onAppoint={() => setAptUser(u)} acts={acts} />)}
          </div>
        ) : <div className="qsa-empty" style={{ padding: 18 }}>{nil}</div>}
        {du ? (
          <UserDetail u={du} approved={apr(du)} ctName={c ? c.ten : 'Chưa thuộc công ty'} apt={hrPos ? hrPos[du.id] || null : null} aptKnown={!!hrPos} canAppoint={!!hrPos}
            scopeCt={ct} onClose={() => setDetail(null)} onEdit={x => edit(x, () => setDetail(x.id))} onAppoint={setAptUser}
            onResetPw={acts.resetPw} onToggle={acts.toggle} onDelete={acts.del} />
        ) : null}
      </>
    )
  }
  return (
    <div className="qsa-cu">
      {body}
      {userDlg ? (
        <UserModal user={userDlg.user} isSuper viewer={me} companies={aux.cts} defaultCt={ct || ''} scopeCt={ct}
          rights={aux.rights || { duyet: true, giaoDuyet: true }} approved={!!userDlg.approved} users={st.us || []}
          onClose={() => { const b = userDlg.back; setUserDlg(null); if (b) b() }} onSaved={saved(setUserDlg)} />
      ) : null}
      {aptUser ? <AppointModal user={aptUser} scopeCt={ct} onClose={() => setAptUser(null)} onSaved={saved(setAptUser)} /> : null}
    </div>
  )
}

const PERM_LBL = Object.fromEntries(GRANT_TABS.map(t => [t[0], t[1]]))
const permName = k => PERM_LBL[k] || SUB_LBL[k] || k

/* 1 tài khoản = 1 dòng gọn (quyền chỉ hiện 2 mục đầu + "+N"); bấm dòng: đủ quyền, bổ nhiệm, lần đăng nhập gần nhất và các thao tác.
   apt = vị trí trong cơ cấu HR ({} = chưa bổ nhiệm) | null = công ty không có HR */
function Row({ u, open, onOpen, apr, apt, onDetail, onEdit, onAppoint, acts }) {
  const p = u.perms || []
  const full = u.role === 'admin'   // Admin phụ (subadmin) có quyền như nhân viên -> hiện quyền đã cấp
  const av = (u.hoTen || u.username || '?').trim().charAt(0).toUpperCase()
  return (
    <div className={`qsco-urow${open ? ' open' : ''}${u.active ? '' : ' off'}`}>
      <button type="button" className="qsco-urow-h" aria-expanded={open} title={open ? 'Thu gọn' : 'Bấm để sửa, bổ nhiệm, đặt mật khẩu, khoá hoặc xoá'} onClick={onOpen}>
        <span className={`qsco-uav${full ? ' adm' : ''}`}>{av}</span>
        <span className="qsco-un"><b>{u.hoTen || u.username}</b><i>@{u.username}{u.email ? ' · ' + u.email : ''}</i></span>
        <span className={`qsa-role ${roleCls_(u.role)}`}>{ROLE_LBL[u.role] || u.role}</span>
        <span className="qsco-up">{full ? <span className="qsa-muted">Toàn quyền</span>
          : p.length ? <>{p.slice(0, 2).map(k => <span key={k} className="qsa-permchip">{permName(k)}</span>)}{p.length > 2 ? <span className="qsa-permmore">+{p.length - 2}</span> : null}</>
            : <span className="qsa-st-lk">Chưa cấp</span>}</span>
        <span className={`qsco-badge ${u.active ? 'ok' : 'locked'}`}>{u.active ? 'Hoạt động' : 'Khoá'}</span>
        <svg className="qsco-ucar" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.2" strokeLinecap="round" strokeLinejoin="round"><path d={open ? 'M18 15l-6-6-6 6' : 'M6 9l6 6 6-6'} /></svg>
      </button>
      {open ? (
        <div className="qsco-urow-b">
          {full ? <span className="qsa-muted">{ROLE_LBL[u.role]} dùng được mọi trang và tính năng của công ty.</span>
            : p.length ? p.map(k => <span key={k} className="qsa-permchip">{permName(k)}</span>) : <span className="qsa-st-lk">Chưa cấp quyền nào.</span>}
          {apr ? <span className="qsa-apr" title="Được quản trị hệ thống giao quyền duyệt sản phẩm">Duyệt SP</span> : null}
          <div className="qsco-urow-m">
            {apt ? <span>Bổ nhiệm: <b>{apt.unit ? apt.unit + (apt.position ? ' · ' + apt.position : '') + (apt.head ? ' (Trưởng)' : '') : 'Chưa bổ nhiệm'}</b></span> : null}
            <span>Đăng nhập gần nhất: <b>{u.lastLogin ? fmtDateTime_(u.lastLogin) : 'Chưa đăng nhập'}</b></span>
          </div>
          <div className="qsco-urow-a">
            <button type="button" className="qsa-btn blue xs" onClick={onEdit}>Sửa và phân quyền</button>
            <button type="button" className="qsa-btn ghost xs" onClick={onDetail}>Chi tiết</button>
            {apt ? <button type="button" className="qsa-btn ghost xs" title="Bổ nhiệm vào phòng ban / cơ cấu tổ chức (HR)" onClick={onAppoint}>Bổ nhiệm</button> : null}
            <button type="button" className="qsa-btn ghost xs" onClick={() => acts.resetPw(u.id, u.username)}>Đặt MK</button>
            <button type="button" className="qsa-btn ghost xs" onClick={() => acts.toggle(u.id, !u.active)}>{u.active ? 'Khóa' : 'Mở khóa'}</button>
            <button type="button" className="qsa-btn ghost xs danger" onClick={() => acts.del(u)}>Xóa</button>
          </div>
        </div>
      ) : null}
    </div>
  )
}
