import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import * as api from '../../api/qsApi'
import { isAbort } from '../../api/http'
import { useQsSession } from '../../session/QsSession'
import { useSysDefaults, sysSection } from '../../../../services/systemDefaultsService'
import { qsToast, qsAsk, qsConfirm } from '../common/dialogs'
import QsIcon from '../common/QsIcon'
import UserModal from '../admin/UserModal'
import ModDlg from './ModDlg'
import AccessDefDlg from './AccessDefDlg'
import TypeFeatureDlg from './TypeFeatureDlg'
import TypeShareDlg from './TypeShareDlg'
import TypeTag from './TypeTag'
import { hasTypeQuyen, hasTypeFeat, hasTypeShare, staffRoles, roleTypes, roleTypeNames } from './platformUtil'
import { CT_TYPES, useCompanyTypes } from '../../lib/companyTypes'

const MAX_CT = 3   // số tên công ty hiện trong ô "Công ty được giao", còn lại gom "+N"
const SYS_LINKS = [['appearance', 'Giao diện'], ['general', 'Cài đặt chung'], ['display', 'Hiển thị menu']]   // khoá mục = khoá tab Cài đặt
const ten = u => String(u.hoTen || u.username || '').trim()

/* Cấp 1 của tab Công ty (chỉ super): Quản trị Dezon Pro. Gồm admin hệ thống, Mod (nhân viên Dezon Pro làm việc ở các công ty được
   giao theo một nhóm quyền) và các mặc định dùng cho mọi công ty (trần quyền công ty mới, nhóm quyền phòng ban, giao diện và cài đặt chung).
   companies = danh sách công ty; roles = {phase, list, err} vai trò tự tạo (CongTyTab tải, dùng chung với bảng vai trò);
   onRole(vai trò | null, phòng ban gợi ý) mở hộp vai trò; onRolesChanged() tải lại vai trò (số tài khoản) sau khi đổi Mod. */
export default function PlatformCard({ companies, roles, onRole, onRetryRoles, onRolesChanged }) {
  useCompanyTypes()
  const { me, congTy } = useQsSession()
  const sys = useSysDefaults()
  const [st, setSt] = useState({ phase: 'loading', admins: [], mods: [], err: '' })
  const [n, setN] = useState(0)
  const [modDlg, setModDlg] = useState(null)     // {mod: null | Mod} | null
  const [admDlg, setAdmDlg] = useState(null)     // {user: null | tài khoản, dev: tạo Dev} | null
  const [accDlg, setAccDlg] = useState(false)
  const [featDlg, setFeatDlg] = useState(false)
  const [shareDlg, setShareDlg] = useState(false)
  const [busy, setBusy] = useState('')           // id tài khoản đang khoá / mở / xoá
  const [delRole, setDelRole] = useState('')     // id nhóm quyền đang xoá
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
  const nTypeQuyen = CT_TYPES.filter(t => hasTypeQuyen(sys, t.key)).length
  const nTypeFeat = CT_TYPES.filter(t => hasTypeFeat(sys, t.key)).length
  const nTypeShare = CT_TYPES.filter(t => hasTypeShare(sys, t.key)).length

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
  async function removeRole(r) {
    if (delRole || (r.userIds || []).length) return
    if (!(await qsConfirm({ title: 'Xoá nhóm quyền "' + r.name + '"?', note: 'Nhóm biến mất khỏi mọi công ty và Admin công ty không xếp nhân viên vào nhóm này được nữa. Không thể hoàn tác.', ok: 'Xoá', nguyHiem: true }))) return
    setDelRole(String(r.id))
    try { await api.deleteRole(r.id); qsToast('Đã xoá nhóm quyền "' + r.name + '"'); onRolesChanged() }
    catch (e) { qsToast('Lỗi: ' + e.message) }
    finally { setDelRole('') }
  }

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
            <p>Phân hệ, tab, thao tác công ty mới được dùng, đặt riêng theo loại; loại chưa đặt dùng quyền theo gói tính năng. Áp khi tạo hoặc tự đăng ký công ty, công ty đang có không đổi.</p>
            <div className="qsco-pf-kv" title="Loại công ty có trần quyền riêng; loại khác dùng quyền theo gói tính năng"><span>Trần quyền riêng theo loại</span><b>{nTypeQuyen} / {CT_TYPES.length}</b></div>
            <button type="button" className="qsa-btn xs" onClick={() => setAccDlg(true)}><QsIcon name="lock" size={12} /> Đặt quyền</button>
          </div>
          <div className="qsco-pf-i">
            <h4>Tính năng công ty mới</h4>
            <p>Phân hệ được dùng và kho sản phẩm Dezon, đặt riêng theo loại; loại chưa đặt dùng gói chung. Áp khi tạo hoặc tự đăng ký công ty, công ty đang có không đổi.</p>
            <div className="qsco-pf-kv" title="Loại công ty có tính năng riêng; loại khác dùng gói chung"><span>Loại có tính năng riêng</span><b>{nTypeFeat} / {CT_TYPES.length}</b></div>
            <button type="button" className="qsa-btn xs" onClick={() => setFeatDlg(true)}><QsIcon name="layers" size={12} /> Đặt tính năng</button>
          </div>
          <div className="qsco-pf-i">
            <h4>Chia sẻ Dezon mặc định</h4>
            <p>Dự án Dezon, phần được xem và mức thương hiệu nhà cung cấp Dezon, đặt riêng theo loại. Áp ngay cho mọi công ty loại này, kể cả công ty đang có. Từng công ty chỉ chỉnh hẹp hơn ở bước Chia sẻ Dezon.</p>
            <div className="qsco-pf-kv" title="Loại công ty có chia sẻ Dezon riêng; loại khác dùng chia sẻ mặc định của hệ thống"><span>Loại có chia sẻ riêng</span><b>{nTypeShare} / {CT_TYPES.length}</b></div>
            <button type="button" className="qsa-btn xs" onClick={() => setShareDlg(true)}><QsIcon name="eye" size={12} /> Đặt chia sẻ</button>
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
          <div className="qsco-pf-i wide">
            <div className="qsco-dr-h">
              <div>
                <h4>Quyền theo phòng ban</h4>
                <p>Admin công ty xếp nhân viên vào nhóm quyền. Mỗi nhóm chỉ hiện ở công ty thuộc loại đã chọn; sửa quyền của nhóm là đổi ngay cho mọi tài khoản trong nhóm.</p>
              </div>
              <button type="button" className="qsa-btn sm blue" disabled={roles.phase !== 'ready'} onClick={() => onRole(null)}><QsIcon name="plus" size={13} /> Thêm nhóm quyền</button>
            </div>
            {roles.phase === 'error' ? (
              <span className="qsco-mx-err">Không tải được nhóm quyền <button type="button" className="qsa-btn xs" onClick={onRetryRoles}>Thử lại</button></span>
            ) : roles.phase !== 'ready' ? <span className="qsco-mx-muted">Đang tải…</span> : <>
              {groups.length ? (
                <div className="qsco-dr-tw"><table className="qsa-tbl qsco-dr">
                  <thead><tr><th>Nhóm quyền</th><th>Áp cho loại công ty</th><th className="r">Tài khoản</th><th /></tr></thead>
                  <tbody>
                    {groups.map(r => {
                      const loai = roleTypes(r)
                      const nU = (r.userIds || []).length
                      return (
                        <tr key={r.id}>
                          <td><b>{r.name}</b></td>
                          <td><div className="qsco-dr-ty" title={loai.length ? roleTypeNames(r).join(', ') : 'Dùng cho mọi loại công ty'}>
                            {loai.length ? loai.map(k => <TypeTag key={k} loai={k} />) : <span className="qsco-rtt all">Mọi loại công ty</span>}
                          </div></td>
                          <td className="r">{nU}</td>
                          <td className="qsco-pf-a"><div className="qsa-act">
                            <button type="button" className="qsa-btn xs" disabled={!!delRole} title={'Sửa quyền và loại công ty của nhóm ' + r.name} onClick={() => onRole(r)}><QsIcon name="edit" size={12} /> Sửa</button>
                            <button type="button" className="qsa-btn ghost xs danger" disabled={!!delRole || nU > 0}
                              title={nU > 0 ? 'Nhóm còn ' + nU + ' tài khoản - chuyển tài khoản sang nhóm khác rồi xoá' : 'Xoá nhóm quyền ' + r.name}
                              aria-label={'Xoá nhóm quyền ' + r.name} onClick={() => removeRole(r)}>
                              <QsIcon name="trash" size={12} /> {delRole === String(r.id) ? 'Đang xoá…' : 'Xoá'}</button>
                          </div></td>
                        </tr>
                      )
                    })}
                  </tbody>
                </table></div>
              ) : <div className="qsco-pf-st">Chưa có nhóm quyền nào. Bấm <b>Thêm nhóm quyền</b> để tạo.</div>}
            </>}
          </div>
        </div>
      </div>

      {modDlg ? <ModDlg mod={modDlg.mod} roles={roles.list} companies={companies} onClose={() => setModDlg(null)} onSaved={saved} /> : null}
      {admDlg ? <UserModal user={admDlg.user} superMode dev={!!admDlg.dev} isSuper viewer={me} companies={companies} defaultCt={(congTy && congTy.id) || (me && me.congTyId) || ''}
        onClose={() => setAdmDlg(null)} onSaved={saved} /> : null}
      {accDlg ? <AccessDefDlg onClose={() => setAccDlg(false)} onSaved={msg => qsToast(msg)} /> : null}
      {featDlg ? <TypeFeatureDlg onClose={() => setFeatDlg(false)} onSaved={msg => qsToast(msg)} /> : null}
      {shareDlg ? <TypeShareDlg onClose={() => setShareDlg(false)} onSaved={msg => qsToast(msg)} /> : null}
    </section>
  )
}
