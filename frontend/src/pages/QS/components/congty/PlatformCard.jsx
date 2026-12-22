import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import * as api from '../../api/qsApi'
import { isAbort } from '../../api/http'
import { useQsSession } from '../../session/QsSession'
import { useSysDefaults, sysSection } from '../../../../services/systemDefaultsService'
import { qsToast, qsConfirm } from '../common/dialogs'
import QsIcon from '../common/QsIcon'
import UserModal from '../admin/UserModal'
import ModDlg from './ModDlg'
import AccessDefDlg from './AccessDefDlg'
import TypeShareDlg from './TypeShareDlg'
import TypeTag from './TypeTag'
import { staffRoles, roleTypes, roleTypeNames, resetPwAsk } from './platformUtil'
import { useCompanyTypes } from '../../lib/companyTypes'

const MAX_CT = 3   // số tên công ty hiện trong ô "Công ty được giao", còn lại gom "+N"
const SYS_LINKS = [['appearance', 'Giao diện', 'eye'], ['general', 'Cài đặt chung', 'sliders'], ['display', 'Hiển thị menu', 'list']]   // khoá mục = khoá tab Cài đặt
const ten = u => String(u.hoTen || u.username || '').trim()
/* MarkUp 2026-12-22: ba tab Tài khoản (Super Admin, Dev, Mod) · Quyền (trần quyền công ty mới) · Tuỳ chọn bổ sung (chia sẻ Dezon,
   giao diện và cài đặt chung, quyền theo phòng ban); Tài khoản nhà cung cấp chuyển sang mục Công ty (CongTyTab) */
const PF_TABS = [['tk', 'Tài khoản', 'key'], ['quyen', 'Quyền', 'lock'], ['them', 'Tuỳ chọn bổ sung', 'sliders']]

/* Cấp 1 của tab Công ty (chỉ super): Quản trị Dezon Pro. Gồm admin hệ thống, Mod (nhân viên Dezon Pro làm việc ở các công ty được
   giao theo một nhóm quyền) và các mặc định dùng cho mọi công ty (trần quyền công ty mới, nhóm quyền phòng ban, giao diện và cài đặt chung).
   companies = danh sách công ty; roles = {phase, list, err} vai trò tự tạo (CongTyTab tải, dùng chung với bảng vai trò);
   onRole(vai trò | null, phòng ban gợi ý) mở hộp vai trò; onRolesChanged() tải lại vai trò (số tài khoản) sau khi đổi Mod */
export default function PlatformCard({ companies, roles, onRole, onRetryRoles, onRolesChanged }) {
  useCompanyTypes()
  const { me, congTy } = useQsSession()
  const sys = useSysDefaults()
  const [st, setSt] = useState({ phase: 'loading', admins: [], mods: [], err: '' })
  const [n, setN] = useState(0)
  const [modDlg, setModDlg] = useState(null)     // {mod: null | Mod} | null
  const [admDlg, setAdmDlg] = useState(null)     // {user: null | tài khoản, dev: tạo Dev} | null
  const [accDlg, setAccDlg] = useState(false)
  const [shareDlg, setShareDlg] = useState(false)
  const [busy, setBusy] = useState('')           // id tài khoản đang khoá / mở / xoá
  const [delRole, setDelRole] = useState('')     // id nhóm quyền đang xoá
  const [pt, setPt] = useState('tk')             // tab đang mở (PF_TABS)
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
        <button type="button" className="qsa-btn ghost xs" disabled={off} title={'Đặt mật khẩu cho' + t} onClick={() => resetPwAsk(u)}>Đặt MK</button>
        {self ? <span className="qsco-badge ok" title="Tài khoản bạn đang đăng nhập">Đang dùng</span> : <>
          <button type="button" className="qsa-btn ghost xs" disabled={off} title={(u.active ? 'Khoá' : 'Mở khoá') + t} onClick={() => toggle(u)}>{u.active ? 'Khoá' : 'Mở'}</button>
          <button type="button" className="qsa-btn ghost xs danger" disabled={off} title={'Xoá' + t} onClick={() => remove(u)}>Xoá</button>
        </>}
      </div>
    )
  }
  // chỉ hiện tên; tên đăng nhập xem khi rê chuột
  const nameOf = u => <><b title={'Tên đăng nhập: ' + u.username}>{ten(u)}</b>{u.active ? null : <span className="qsco-badge locked qsco-pf-lk">Đã khoá</span>}</>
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
      <tbody>{list.map(u => <tr key={u.id} className={u.active ? undefined : 'locked'}><td>{nameOf(u)}</td><td className="qsco-pf-a">{acts(u, () => setAdmDlg({ user: u, dev: !!u.dev }))}</td></tr>)}</tbody>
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
      <div className="qs-bd-seg qsco-pg-seg qsco-pf-tabs" role="tablist" aria-label="Quản trị Dezon Pro">
        {PF_TABS.map(([k, t, ic]) => (
          <button key={k} type="button" role="tab" aria-selected={pt === k} className={pt === k ? 'on' : ''} onClick={() => setPt(k)}><QsIcon name={ic} size={13} /> {t}</button>
        ))}
      </div>
      {/* MarkUp 2026-12-15: Super Admin, Dev, Mod cùng một hàng 3 cột */}
      {pt === 'tk' && <div className="qsco-pf-g c3">
        <div className="qsco-pf-c">
          <div className="qsco-pf-h">
            <span className="qsa-card-ic"><QsIcon name="lock" size={16} /></span>
            <div className="qsco-pf-t"><h3>Super Admin {cnt(supers.length)}</h3><i>Quản lý toàn bộ hệ thống, tạo được mọi tài khoản</i></div>
            {meDev ? null : <button type="button" className="qsa-btn sm" onClick={() => setAdmDlg({ user: null, dev: false })}><QsIcon name="plus" size={13} /> Thêm Super Admin</button>}
          </div>
          {body(supTbl(supers, 'Chưa có Super Admin.'))}
        </div>
        <div className="qsco-pf-c dev">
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
                    <td>{nameOf(u)}
                      <span className="qsco-pf-sub" title={'Nhóm quyền: ' + (roleTen(u.roleId) || (roles.phase === 'ready' ? 'chưa có' : '…'))}>{ctCell(u)}</span></td>
                    <td className="qsco-pf-a">{acts(u, () => editMod(u))}</td>
                  </tr>
                ))}
              </tbody>
            </table></div>
          ) : <div className="qsco-pf-st">Chưa có Mod nào. Bấm <b>Thêm Mod</b> để tạo tài khoản cho từng nhân viên Dezon Pro.</div>)}
        </div>
      </div>}

      {pt === 'quyen' && (
        <div className="qsco-pf-c">
          <div className="qsco-pf-h">
            <span className="qsa-card-ic"><QsIcon name="lock" size={16} /></span>
            <div className="qsco-pf-t"><h3>Quyền truy cập mặc định</h3><i>Đặt một lần ở đây, công ty và tài khoản mới tự nhận</i></div>
          </div>
          <div className="qsco-pf-d">
            <div className="qsco-pf-i">
              <h4>Trần quyền công ty mới</h4>
              <p>Phân hệ, tab, thao tác công ty mới được dùng, đặt riêng theo loại công ty. Công ty đang có không đổi.</p>
              <div className="qsco-pf-bt"><button type="button" className="qsa-btn xs" onClick={() => setAccDlg(true)}><QsIcon name="lock" size={12} /> Đặt quyền</button></div>
            </div>
          </div>
        </div>
      )}

      {pt === 'them' && (
        <div className="qsco-pf-c">
          <div className="qsco-pf-h">
            <span className="qsa-card-ic"><QsIcon name="sliders" size={16} /></span>
            <div className="qsco-pf-t"><h3>Tuỳ chọn bổ sung</h3><i>Chia sẻ Dezon, giao diện và nhóm quyền phòng ban dùng chung cho mọi công ty</i></div>
          </div>
          <div className="qsco-pf-d">
            <div className="qsco-pf-i">
              <h4>Chia sẻ Dezon mặc định</h4>
              <p>Kho sản phẩm, dự án, nhà cung cấp Dezon, đặt riêng theo loại công ty. Trừ kho sản phẩm, áp ngay cho cả công ty đang có.</p>
              <div className="qsco-pf-bt"><button type="button" className="qsa-btn xs" onClick={() => setShareDlg(true)}><QsIcon name="eye" size={12} /> Đặt chia sẻ</button></div>
            </div>
            <div className="qsco-pf-i">
              <h4>Giao diện và cài đặt chung</h4>
              <p>Áp cho người dùng chưa tự chỉnh. Mở mục cần đặt rồi bấm "Lưu làm mặc định toàn hệ thống".</p>
              <div className="qsco-pf-bt">
                {SYS_LINKS.map(([k, label, icon]) => {
                  const on = !!sysSection(k, sys)
                  return (
                    <Link key={k} className="qsa-btn xs" to={'/cai-dat?tab=' + k} title={'Mở mục ' + label + (on ? ' (đã đặt mặc định)' : ' (chưa đặt mặc định)')}>
                      <QsIcon name={on ? 'check' : icon} size={12} /> {label}</Link>
                  )
                })}
              </div>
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
      )}

      {modDlg ? <ModDlg mod={modDlg.mod} roles={roles.list} companies={companies} onClose={() => setModDlg(null)} onSaved={saved} /> : null}
      {admDlg ? <UserModal user={admDlg.user} superMode dev={!!admDlg.dev} isSuper viewer={me} companies={companies} defaultCt={(congTy && congTy.id) || (me && me.congTyId) || ''}
        onClose={() => setAdmDlg(null)} onSaved={saved} /> : null}
      {accDlg ? <AccessDefDlg onClose={() => setAccDlg(false)} onSaved={msg => qsToast(msg)} /> : null}
      {shareDlg ? <TypeShareDlg onClose={() => setShareDlg(false)} onSaved={msg => qsToast(msg)} /> : null}
    </section>
  )
}
