import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import * as api from '../../api/qsApi'
import { isAbort } from '../../api/http'
import { useQsSession } from '../../session/QsSession'
import { useSysDefaults, sysSection } from '../../../../services/systemDefaultsService'
import { qsToast, qsAsk, qsConfirm } from '../common/dialogs'
import QsIcon from '../common/QsIcon'
import UserModal from '../admin/UserModal'
import { CT_FEATURES } from '../admin/adminUtil'
import ModDlg from './ModDlg'
import PkgDlg from './PkgDlg'
import AccessDefDlg from './AccessDefDlg'
import { DEPARTMENTS, newCompanyPkg, hasTypePkg, staffRoles } from './platformUtil'
import { CT_TYPES } from '../../lib/companyTypes'

const MAX_CT = 3   // số tên công ty hiện trong ô "Công ty được giao", còn lại gom "+N"
const SYS_LINKS = [['appearance', 'Giao diện'], ['general', 'Cài đặt chung'], ['display', 'Hiển thị menu']]   // khoá mục = khoá tab Cài đặt
const ten = u => String(u.hoTen || u.username || '').trim()

/* Cấp 1 của tab Công ty (chỉ super): Quản trị Dezon Pro. Gồm admin hệ thống, Mod (nhân viên Dezon Pro làm việc ở các công ty được
   giao theo một nhóm quyền) và các mặc định dùng cho mọi công ty (nhóm quyền phòng ban, gói công ty mới, giao diện và cài đặt chung).
   companies = danh sách công ty; roles = {phase, list, err} vai trò tự tạo (CongTyTab tải, dùng chung với bảng vai trò);
   onRole(vai trò | null, phòng ban gợi ý) mở hộp vai trò; onRolesChanged() tải lại vai trò (số tài khoản) sau khi đổi Mod. */
export default function PlatformCard({ companies, roles, onRole, onRetryRoles, onRolesChanged }) {
  const { me, congTy } = useQsSession()
  const sys = useSysDefaults()
  const [st, setSt] = useState({ phase: 'loading', admins: [], mods: [], err: '' })
  const [n, setN] = useState(0)
  const [modDlg, setModDlg] = useState(null)     // {mod: null | Mod} | null
  const [admDlg, setAdmDlg] = useState(null)     // {user: null | tài khoản, dev: tạo Dev} | null
  const [pkgDlg, setPkgDlg] = useState(false)
  const [accDlg, setAccDlg] = useState(false)
  const [busy, setBusy] = useState('')           // id tài khoản đang khoá / mở / xoá
  useEffect(() => {
    const ac = new AbortController()
    setSt(s => (s.phase === 'error' ? { ...s, phase: 'loading', err: '' } : s))
    api.listPlatformUsers(ac.signal).then(r => setSt({ phase: 'ready', admins: (r && r.admins) || [], mods: (r && r.mods) || [], err: '' }),
      e => { if (!isAbort(e)) setSt({ phase: 'error', admins: [], mods: [], err: e.message }) })
    return () => ac.abort()
  }, [n])
  const reload = () => setN(x => x + 1)
  const saved = msg => { setModDlg(null); setAdmDlg(null); qsToast(msg); reload(); onRolesChanged() }

  const groups = staffRoles(roles.list)
  const roleTen = id => (roles.list.filter(r => String(r.id) === String(id))[0] || {}).name || ''
  const missing = roles.phase === 'ready' ? DEPARTMENTS.filter(d => !roles.list.some(r => String(r.name).trim().toLowerCase() === d.name.toLowerCase())) : []
  const pkg = newCompanyPkg(sys)
  const nTypePkg = CT_TYPES.filter(t => hasTypePkg(sys, t.key)).length
  const quyen = sys && sys.newCompany && sys.newCompany.quyen

  async function resetPw(u) {
    const np = await qsAsk({ title: 'Đặt lại mật khẩu', note: 'Tài khoản ' + u.username, label: 'Mật khẩu mới (≥4 ký tự)', type: 'password', confirmText: 'Đặt lại' })
    if (!np) return
    if (String(np).length < 4) { qsToast('Mật khẩu phải từ 4 ký tự'); return }
    api.adminSetPassword(u.id, np).then(() => qsToast('Đã đặt lại mật khẩu của ' + u.username), e => qsToast('Lỗi: ' + e.message))
  }
  async function act(u, fn, msg) {
    setBusy(String(u.id))
    try { await fn(); qsToast(msg); reload(); onRolesChanged() } catch (e) { qsToast('Lỗi: ' + e.message) } finally { setBusy('') }
  }
  async function toggle(u) {
    if (u.active && !(await qsConfirm({ title: 'Khoá tài khoản', note: 'Khoá "' + ten(u) + '" (' + u.username + ')? Tài khoản bị đăng xuất và không đăng nhập được cho tới khi mở lại.', ok: 'Khoá', nguyHiem: true }))) return
    act(u, () => api.adminSetActive(u.id, !u.active), (u.active ? 'Đã khoá ' : 'Đã mở khoá ') + u.username)
  }
  async function remove(u) {
    if (!(await qsConfirm({ title: 'Xoá tài khoản', note: 'Xoá "' + ten(u) + '" (' + u.username + ')? Không thể hoàn tác.', ok: 'Xoá', nguyHiem: true }))) return
    act(u, () => api.adminDeleteUser(u.id), 'Đã xoá ' + u.username)
  }
  /* Bảng phân cấp (2026-12-15): Super Admin (super) và Dev (super có cờ dev) cùng nằm trong admins của /users/platform.
     Dev tạo được mọi tài khoản trừ Super Admin và không sửa / đặt MK / khoá / xoá Super Admin; Super làm được với Dev */
  const meDev = !!(me && me.dev)
  const supers = st.admins.filter(u => !u.dev), devs = st.admins.filter(u => u.dev)
  const acts = (u, onEdit) => {
    const self = me && String(me.id) === String(u.id), off = busy === String(u.id)
    const t = ' tài khoản ' + u.username
    if (meDev && !u.dev && u.role === 'super') return <div className="qsa-act"><span className="qsco-pf-me">Chỉ Super Admin sửa được</span></div>
    return (
      <div className="qsa-act">
        <button type="button" className="qsa-btn ghost xs" disabled={off} title={'Sửa' + t} onClick={onEdit}>Sửa</button>
        <button type="button" className="qsa-btn ghost xs" disabled={off} title={'Đặt mật khẩu cho' + t} onClick={() => resetPw(u)}>Đặt MK</button>
        {self ? <span className="qsco-pf-me">Đang dùng</span> : <>
          <button type="button" className="qsa-btn ghost xs" disabled={off} title={(u.active ? 'Khoá' : 'Mở khoá') + t} onClick={() => toggle(u)}>{u.active ? 'Khoá' : 'Mở'}</button>
          <button type="button" className="qsa-btn ghost xs danger" disabled={off} title={'Xoá' + t} onClick={() => remove(u)}>Xoá</button>
        </>}
      </div>
    )
  }
  const nameCell = u => <td><b>{ten(u)}</b><span className="qsa-mail">{u.username}{u.active ? '' : ' · đã khoá'}</span></td>
  const ctCell = u => {
    if (u.allCompanies) return <span className="qsco-pf-all">Tất cả công ty</span>
    const names = (u.companyIds || []).map(id => (companies.filter(c => String(c.id) === String(id))[0] || {}).ten).filter(Boolean)
    if (!names.length) return <span className="qsa-st-lk">Chưa giao</span>
    return (
      <span className="qsco-pf-cts" title={names.join(', ')}>
        {names.slice(0, MAX_CT).map((x, i) => <span key={i} className="qsco-mx-u">{x}</span>)}
        {names.length > MAX_CT ? <span className="qsco-mx-u">+{names.length - MAX_CT}</span> : null}
      </span>
    )
  }
  const body = rows => {
    if (st.phase === 'loading') return <div className="qsco-pf-st">Đang tải…</div>
    if (st.phase === 'error') return <div className="qsco-pf-st"><span className="qsco-mx-err">Không tải được tài khoản: {st.err} <button type="button" className="qsa-btn xs" onClick={reload}>Thử lại</button></span></div>
    return rows
  }
  const supTbl = (list, empty) => (list.length ? (
    <div className="qsco-pf-tw"><table className="qsa-tbl">
      <thead><tr><th>Tài khoản</th><th /></tr></thead>
      <tbody>{list.map(u => <tr key={u.id} className={u.active ? undefined : 'locked'}>{nameCell(u)}<td className="qsco-pf-a">{acts(u, () => setAdmDlg({ user: u, dev: !!u.dev }))}</td></tr>)}</tbody>
    </table></div>
  ) : <div className="qsco-pf-st">{empty}</div>)
  const cnt = n => <span className="qsco-cnt">{st.phase === 'ready' ? n : '…'}</span>
  const editMod = u => { if (roles.phase === 'ready') setModDlg({ mod: u }); else qsToast('Chưa tải được nhóm quyền, thử lại sau') }

  return (
    <section className="qsco-pf">
      <div className="qsa-hd">
        <h2>Quản trị Dezon Pro</h2>
        <span className="qsa-hd-note">Super Admin, Dev, Mod và quyền truy cập mặc định.</span>
      </div>
      {/* MarkUp 2026-12-15: Super Admin, Dev, Mod cùng một hàng 3 cột; phía dưới là khối Quyền truy cập mặc định */}
      <div className="qsco-pf-g c3">
        <div className="qsco-pf-c">
          <div className="qsco-pf-h">
            <span className="qsa-card-ic"><QsIcon name="lock" size={16} /></span>
            <div className="qsco-pf-t"><h3>Super Admin {cnt(supers.length)}</h3><i>Quản lý toàn bộ hệ thống, tạo được mọi tài khoản</i></div>
            {meDev ? null : <button type="button" className="qsa-btn sm" onClick={() => setAdmDlg({ user: null, dev: false })}><QsIcon name="plus" size={13} /> Thêm Super Admin</button>}
          </div>
          {body(supTbl(supers, 'Chưa có Super Admin.'))}
        </div>
        <div className="qsco-pf-c">
          <div className="qsco-pf-h">
            <span className="qsa-card-ic"><QsIcon name="wrench" size={16} /></span>
            <div className="qsco-pf-t"><h3>Dev {cnt(devs.length)}</h3><i>Quản lý toàn bộ hệ thống, tạo được mọi tài khoản trừ Super Admin</i></div>
            <button type="button" className="qsa-btn sm" onClick={() => setAdmDlg({ user: null, dev: true })}><QsIcon name="plus" size={13} /> Thêm Dev</button>
          </div>
          {body(supTbl(devs, <>Chưa có Dev nào. Bấm <b>Thêm Dev</b> để tạo tài khoản cho người phát triển hệ thống.</>))}
        </div>
        <div className="qsco-pf-c">
          <div className="qsco-pf-h">
            <span className="qsa-card-ic"><QsIcon name="navAdmin" size={16} /></span>
            <div className="qsco-pf-t"><h3>Mod {cnt(st.mods.length)}</h3><i>Quản lý phần hệ thống được giao: tạo Admin, Nhân viên ở các công ty được giao</i></div>
            <button type="button" className="qsa-btn blue sm" disabled={roles.phase !== 'ready'} onClick={() => setModDlg({ mod: null })}><QsIcon name="plus" size={13} /> Thêm Mod</button>
          </div>
          {body(st.mods.length ? (
            <div className="qsco-pf-tw"><table className="qsa-tbl">
              <thead><tr><th>Tài khoản</th><th /></tr></thead>
              <tbody>
                {st.mods.map(u => (
                  <tr key={u.id} className={u.active ? undefined : 'locked'}>
                    <td><b>{ten(u)}</b><span className="qsa-mail">{u.username}{u.active ? '' : ' · đã khoá'}</span>
                      <span className="qsco-pf-sub" title="Nhóm quyền">{roleTen(u.roleId) || (roles.phase === 'ready' ? 'Chưa có nhóm quyền' : '…')}</span>
                      <span className="qsco-pf-sub">{ctCell(u)}</span></td>
                    <td className="qsco-pf-a">{acts(u, () => editMod(u))}</td>
                  </tr>
                ))}
              </tbody>
            </table></div>
          ) : <div className="qsco-pf-st">Chưa có Mod nào. Bấm <b>Thêm Mod</b> để tạo tài khoản cho từng nhân viên Dezon Pro.</div>)}
        </div>
      </div>

      <div className="qsco-pf-c">
        <div className="qsco-pf-h">
          <span className="qsa-card-ic"><QsIcon name="sliders" size={16} /></span>
          <div className="qsco-pf-t"><h3>Quyền truy cập mặc định</h3><i>Đặt một lần ở đây, công ty và tài khoản mới tự nhận</i></div>
        </div>
        <div className="qsco-pf-d c4">
          <div className="qsco-pf-i">
            <h4>Trần quyền công ty mới</h4>
            <p>Phân hệ, tab, thao tác công ty mới được dùng. Điền sẵn ở bước Phân quyền khi tạo công ty, công ty đang có không đổi.</p>
            <div className="qsco-pf-kv"><span>Đang áp dụng</span>{quyen ? <b>Tuỳ chỉnh</b> : <em>Theo gói tính năng</em>}</div>
            <button type="button" className="qsa-btn xs" onClick={() => setAccDlg(true)}><QsIcon name="lock" size={12} /> Đặt quyền</button>
          </div>
          <div className="qsco-pf-i">
            <h4>Quyền theo phòng ban</h4>
            <p>Admin công ty xếp nhân viên vào nhóm quyền. Sửa nhóm là đổi ngay ở mọi công ty.</p>
            {roles.phase === 'error' ? (
              <span className="qsco-mx-err">Không tải được nhóm quyền <button type="button" className="qsa-btn xs" onClick={onRetryRoles}>Thử lại</button></span>
            ) : roles.phase !== 'ready' ? <span className="qsco-mx-muted">Đang tải…</span> : (
              <div className="qsco-pf-chips">
                {groups.map(r => (
                  <button key={r.id} type="button" className="qsco-chip on" title={'Sửa quyền của nhóm ' + r.name} onClick={() => onRole(r)}>{r.name} · {(r.userIds || []).length} tài khoản</button>
                ))}
                {missing.map(d => (
                  <button key={d.name} type="button" className="qsco-chip add" title={'Tạo nhóm quyền ' + d.name + ' với quyền gợi ý'} onClick={() => onRole(null, d)}><QsIcon name="plus" size={10} /> {d.name}</button>
                ))}
                <button type="button" className="qsco-chip add" title="Tạo nhóm quyền khác" onClick={() => onRole(null)}><QsIcon name="plus" size={10} /> Nhóm khác</button>
              </div>
            )}
          </div>
          <div className="qsco-pf-i">
            <h4>Gói tính năng công ty mới</h4>
            <p>Điền sẵn khi tạo công ty. Công ty đang có không đổi.</p>
            <div className="qsco-pf-kv"><span>Tính năng</span><b>{pkg.tinhNang.length} / {CT_FEATURES.length}</b></div>
            <div className="qsco-pf-kv"><span>Người dùng tối đa</span><b>{pkg.gioiHanUser}</b></div>
            <div className="qsco-pf-kv" title="Loại công ty có gói riêng; loại khác dùng gói chung"><span>Gói riêng theo loại</span><b>{nTypePkg} / {CT_TYPES.length}</b></div>
            <button type="button" className="qsa-btn xs" onClick={() => setPkgDlg(true)}><QsIcon name="edit" size={12} /> Đặt gói</button>
          </div>
          <div className="qsco-pf-i">
            <h4>Giao diện và cài đặt chung</h4>
            <p>Áp cho người dùng chưa tự chỉnh. Mở mục rồi bấm Lưu làm mặc định toàn hệ thống.</p>
            {SYS_LINKS.map(([k, label]) => {
              const on = !!sysSection(k, sys)
              return (
                <div key={k} className="qsco-pf-kv"><span>{label}</span><em className={on ? 'on' : undefined}>{on ? 'Đã đặt' : 'Chưa đặt'}</em>
                  <Link to={'/cai-dat?tab=' + k} title={'Mở mục ' + label}>Mở</Link></div>
              )
            })}
          </div>
        </div>
      </div>

      {modDlg ? <ModDlg mod={modDlg.mod} roles={roles.list} companies={companies} onClose={() => setModDlg(null)} onSaved={saved} /> : null}
      {admDlg ? <UserModal user={admDlg.user} superMode dev={!!admDlg.dev} isSuper viewer={me} companies={companies} defaultCt={(congTy && congTy.id) || (me && me.congTyId) || ''}
        onClose={() => setAdmDlg(null)} onSaved={saved} /> : null}
      {accDlg ? <AccessDefDlg onClose={() => setAccDlg(false)} onSaved={msg => { setAccDlg(false); qsToast(msg) }} /> : null}
      {pkgDlg ? <PkgDlg onClose={() => setPkgDlg(false)} onSaved={msg => { setPkgDlg(false); qsToast(msg) }} /> : null}
    </section>
  )
}
