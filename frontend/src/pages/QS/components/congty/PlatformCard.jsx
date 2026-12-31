import { useEffect, useState } from 'react'
import * as api from '../../api/qsApi'
import { isAbort } from '../../api/http'
import { useQsSession } from '../../session/QsSession'
import { qsToast, qsConfirm } from '../common/dialogs'
import QsIcon from '../common/QsIcon'
import UserModal from '../admin/UserModal'
import ModDlg from './ModDlg'
import QuyenList from './QuyenList'
import TypeShareDlg from './TypeShareDlg'
import TypeTag from './TypeTag'
import Pop from '../breakdown/sheet/Pop'
import { staffRoles, roleTypes, roleTypeNames, resetPwAsk } from './platformUtil'
import { useCompanyTypes } from '../../lib/companyTypes'

const MAX_CT = 3   // số tên công ty hiện trong ô "Công ty được giao", còn lại gom "+N"
const ten = u => String(u.hoTen || u.username || '').trim()
/* MarkUp 2026-12-22: ba tab Tài khoản (Super Admin, Dev, Mod) · Quyền (trần quyền công ty mới) · Tuỳ chọn bổ sung (chia sẻ Dezon,
   quyền theo phòng ban); Tài khoản nhà cung cấp chuyển sang mục Công ty (CongTyTab) */
const PF_TABS = [['tk', 'Tài khoản', 'key'], ['quyen', 'Quyền', 'lock'], ['them', 'Tuỳ chọn bổ sung', 'sliders']]

/* Cấp 1 của tab Công ty (chỉ super): Quản trị Dezon Pro. Gồm admin hệ thống, Mod (nhân viên Dezon Pro làm việc ở các công ty được
   giao theo một nhóm quyền) và các mặc định dùng cho mọi công ty (trần quyền công ty mới, nhóm quyền phòng ban).
   companies = danh sách công ty; roles = {phase, list, err} vai trò tự tạo (CongTyTab tải, dùng chung với bảng vai trò);
   onRole(vai trò | null, phòng ban gợi ý) mở hộp vai trò; onRolesChanged() tải lại vai trò (số tài khoản) sau khi đổi Mod */
export default function PlatformCard({ companies, roles, onRole, onRetryRoles, onRolesChanged }) {
  useCompanyTypes()
  const { me, congTy } = useQsSession()
  const [st, setSt] = useState({ phase: 'loading', admins: [], mods: [], err: '' })
  const [n, setN] = useState(0)
  const [modDlg, setModDlg] = useState(null)     // {mod: null | Mod} | null
  const [admDlg, setAdmDlg] = useState(null)     // {user: null | tài khoản, dev: tạo Dev} | null
  const [shareDlg, setShareDlg] = useState(false)
  const [busy, setBusy] = useState('')           // id tài khoản đang khoá / mở / xoá
  const [delRole, setDelRole] = useState('')     // id nhóm quyền đang xoá
  const [pt, setPt] = useState('tk')             // tab đang mở (PF_TABS)
  const [addPop, setAddPop] = useState(null)     // nút "Thêm tài khoản" đang mở menu chọn loại | null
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
  /* Dev không sửa / đặt MK / khoá / xoá Super Admin */
  const chanDev = u => meDev && !u.dev && u.role === 'super'
  /* Nút thao tác của dòng (Sửa: bấm vào dòng). Bấm nút không mở hộp sửa của dòng */
  const acts = u => {
    const self = me && String(me.id) === String(u.id), off = busy === String(u.id)
    const t = ' tài khoản ' + u.username
    if (chanDev(u)) return <div className="qsa-act"><span className="qsco-pf-me">Chỉ Super Admin sửa được</span></div>
    return (
      <div className="qsa-act" onClick={e => e.stopPropagation()} onKeyDown={e => e.stopPropagation()}>
        <button type="button" className="qsa-btn ghost xs" disabled={off} title={'Đặt mật khẩu cho' + t} onClick={() => resetPwAsk(u)}>Đặt MK</button>
        {self ? null : <>
          <button type="button" className="qsa-btn ghost xs" disabled={off} title={(u.active ? 'Khoá' : 'Mở khoá') + t} onClick={() => toggle(u)}>{u.active ? 'Khoá' : 'Mở'}</button>
          <button type="button" className="qsa-btn ghost xs danger" disabled={off} title={'Xoá' + t} onClick={() => remove(u)}>Xoá</button>
        </>}
      </div>
    )
  }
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
  const editMod = u => { if (roles.phase === 'ready') setModDlg({ mod: u }); else qsToast('Chưa tải được nhóm quyền, thử lại sau') }
  /* Tab Tài khoản (MarkUp 2026-12-22, giống Danh sách quyền): một bảng, nhóm Super Admin / Dev / Mod; một nút "Thêm tài khoản" mở menu chọn loại */
  const TK_GROUPS = [
    { key: 'super', ten: 'Super Admin', note: 'Quản lý toàn bộ hệ thống, tạo được mọi tài khoản', list: supers, pham: 'Toàn hệ thống',
      add: meDev ? null : [() => setAdmDlg({ user: null, dev: false })], icon: 'lock', edit: u => setAdmDlg({ user: u, dev: false }), empty: 'Chưa có Super Admin.' },
    { key: 'dev', ten: 'Dev', note: 'Quản lý toàn bộ hệ thống, tạo được mọi tài khoản trừ Super Admin', list: devs, pham: 'Toàn hệ thống, trừ Super Admin',
      add: [() => setAdmDlg({ user: null, dev: true })], icon: 'wrench', edit: u => setAdmDlg({ user: u, dev: true }), empty: 'Chưa có Dev nào.' },
    { key: 'mod', ten: 'Mod', note: 'Tạo Admin, Nhân viên ở các công ty được giao', list: st.mods, pham: null,
      add: [() => setModDlg({ mod: null }), roles.phase !== 'ready' ? 'Đang tải nhóm quyền…' : ''], icon: 'navAdmin', edit: editMod, empty: 'Chưa có Mod nào.' },
  ]
  const tkRow = (g, u) => {
    const self = me && String(me.id) === String(u.id)
    const sua = !chanDev(u)
    const open = () => { if (sua && busy !== String(u.id)) g.edit(u) }
    return (
      <tr key={u.id} className={(u.active ? '' : 'locked') + (sua ? ' qsco-tk-row' : '')}
        title={sua ? 'Bấm để sửa thông tin ' + ten(u) : undefined} onClick={sua ? open : undefined}>
        <td className="qsco-ql-l">{sua
          ? <button type="button" className="qsco-tk-nm" title={'Sửa tài khoản ' + ten(u)} onClick={e => { e.stopPropagation(); open() }}><b>{ten(u)}</b><i>{u.username}</i></button>
          : <span className="qsco-tk-nm"><b>{ten(u)}</b><i>{u.username}</i></span>}</td>
        <td>{g.pham ? <span className="qsco-tk-mu">{g.pham}</span> : ctCell(u)}</td>
        <td>{g.key === 'mod' ? (roleTen(u.roleId) || <span className="qsco-tk-mu">{roles.phase === 'ready' ? 'Chưa có' : '…'}</span>) : <span className="qsco-tk-mu">-</span>}</td>
        <td>{self ? <span className="qsco-badge ok" title="Tài khoản bạn đang đăng nhập">Bạn đang dùng</span>
          : u.active ? <span className="qsco-badge ok">Hoạt động</span> : <span className="qsco-badge locked">Đã khoá</span>}</td>
        <td className="qsco-pf-a">{acts(u)}</td>
      </tr>
    )
  }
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
        {/* <span className="qsa-hd-note">Super Admin, Dev, Mod và quyền truy cập mặc định.</span> */}
      </div>
      <div className="qs-bd-seg qsco-pg-seg qsco-pf-tabs" role="tablist" aria-label="Quản trị Dezon Pro">
        {PF_TABS.map(([k, t, ic]) => (
          <button key={k} type="button" role="tab" aria-selected={pt === k} className={pt === k ? 'on' : ''} onClick={() => setPt(k)}><QsIcon name={ic} size={13} /> {t}</button>
        ))}
      </div>
      {pt === 'tk' && (
        <div className="qsco-pf-c">
          <div className="qsco-pf-h">
            <span className="qsa-card-ic"><QsIcon name="key" size={16} /></span>
            <div className="qsco-pf-t"><h3>Danh sách tài khoản</h3><i>Tài khoản quản trị Dezon Pro: Super Admin, Dev và Mod (nhân viên Dezon Pro làm ở các công ty được giao).</i></div>
            <button type="button" className="qsa-btn sm blue" aria-haspopup="menu" aria-expanded={!!addPop}
              onClick={e => { const el = e.currentTarget; setAddPop(a => (a ? null : el)) }}><QsIcon name="plus" size={13} /> Thêm tài khoản</button>
          </div>
          {addPop ? (
            <Pop anchor={addPop} width={340} onClose={() => setAddPop(null)}>
              <div className="qsco-tk-mn" role="menu" aria-label="Chọn loại tài khoản">
                <div className="qsco-tk-mh">Chọn loại tài khoản cần tạo</div>
                {TK_GROUPS.filter(g => g.add).map(g => (
                  <button key={g.key} type="button" role="menuitem" disabled={!!g.add[1]} title={g.add[1] || undefined}
                    onClick={() => { setAddPop(null); g.add[0]() }}>
                    <span className={'qsco-tk-mi ' + g.key}><QsIcon name={g.icon} size={15} /></span>
                    <span className="qsco-tk-mt"><b>{g.ten}</b><i>{g.add[1] || g.note}</i></span>
                  </button>
                ))}
              </div>
            </Pop>
          ) : null}
          {st.phase === 'loading' ? <div className="qsco-pf-st">Đang tải…</div>
            : st.phase === 'error' ? <div className="qsco-pf-st"><span className="qsco-mx-err">Không tải được tài khoản: {st.err} <button type="button" className="qsa-btn xs" onClick={reload}>Thử lại</button></span></div>
              : (
                <div className="qsco-ql-tw"><table className="qsa-tbl qsco-ql qsco-tk">
                  <thead><tr><th>Tài khoản</th><th>Phạm vi</th><th>Nhóm quyền</th><th>Trạng thái</th><th /></tr></thead>
                  <tbody>
                    {TK_GROUPS.map(g => [
                      <tr key={'g-' + g.key} className="qsco-ql-grp"><td colSpan={5}>{g.ten}<i>{g.list.length} tài khoản · {g.note}</i></td></tr>,
                      ...(g.list.length ? g.list.map(u => tkRow(g, u))
                        : [<tr key={'e-' + g.key}><td colSpan={5} className="qsco-ql-l qsco-tk-mu">{g.empty}</td></tr>]),
                    ])}
                  </tbody>
                </table></div>
              )}
        </div>
      )}

      {pt === 'quyen' && <QuyenList />}

      {pt === 'them' && (
        <div className="qsco-pf-c">
          <div className="qsco-pf-h">
            <span className="qsa-card-ic"><QsIcon name="sliders" size={16} /></span>
            <div className="qsco-pf-t"><h3>Tuỳ chọn bổ sung</h3><i>Chia sẻ Dezon và nhóm quyền phòng ban dùng chung cho mọi công ty</i></div>
          </div>
          <div className="qsco-pf-d">
            <div className="qsco-pf-i">
              <h4>Chia sẻ Dezon mặc định</h4>
              <p>Kho sản phẩm, dự án, nhà cung cấp Dezon, đặt riêng theo loại công ty. Trừ kho sản phẩm, áp ngay cho cả công ty đang có.</p>
              <div className="qsco-pf-bt"><button type="button" className="qsa-btn xs" onClick={() => setShareDlg(true)}><QsIcon name="eye" size={12} /> Đặt chia sẻ</button></div>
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
      {shareDlg ? <TypeShareDlg onClose={() => setShareDlg(false)} onSaved={msg => qsToast(msg)} /> : null}
    </section>
  )
}
