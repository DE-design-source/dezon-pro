import QsIcon from '../common/QsIcon'
import { countModules, countCats, itemDenied, setHas } from './accessUtil'
import './userAccess.css'

/* Phần "Quyền truy cập" của hộp Chi tiết tài khoản (UserDetail.jsx), đủ chữ không cắt: mỗi phân hệ một khối, mỗi tab một dòng
   ghi rõ thao tác được phép, mục bị ẩn / chỉ xem, hạng mục bị giới hạn; tab chưa có quyền hiện mờ.
   acc = {cat, eff, custom} (eff đã expandGrants), role = vai trò tài khoản (không dùng cho super). */
export default function UserAccessView({ acc, role }) {
  const { cat, eff, custom } = acc
  const actLbl = {}
  cat.actions.forEach(a => { actLbl[a.key] = a.label })
  const seeTab = (m, t) => setHas(eff, m.key, t.key, 'view')   // như countModules: tab có quyền = có "view"
  const mods = cat.modules.filter(m => m.tabs.some(t => seeTab(m, t)))
  const none = cat.modules.filter(m => !m.tabs.some(t => seeTab(m, t)))
  /* Mục ẩn / chỉ xem của một tab; tên mục trùng giữa các nhóm thì ghi kèm tên nhóm */
  const itemsOf = (m, t) => {
    const its = Array.isArray(t.items) ? t.items : []
    const n = {}
    its.forEach(it => { n[it.label] = (n[it.label] || 0) + 1 })
    const lbl = it => (n[it.label] > 1 && it.group ? it.group + ': ' + it.label : it.label)
    const hid = its.filter(it => itemDenied(eff, m.key, t.key, it.key))
    const ro = setHas(eff, m.key, t.key, 'edit') ? its.filter(it => hid.indexOf(it) < 0 && (it.actions || []).indexOf('edit') >= 0 && itemDenied(eff, m.key, t.key, it.key, 'edit')) : []
    return { hidden: hid.map(lbl), readonly: ro.map(lbl) }
  }
  return (
    <>
      <div className="qsco-sec-h"><h4>Quyền truy cập <span className="qsa-ud-cnt">{countModules(eff)} / {cat.modules.length} phân hệ</span>
        <span className="qsa-ud-mode">{custom ? 'Tuỳ chỉnh' : 'Theo mặc định cũ'}</span></h4>
        <p>{role === 'admin' ? 'Admin: quyền trong trần của công ty' + (custom ? ', đã giới hạn riêng.' : '.')
          : role === 'subadmin' ? 'Quyền thực = trần công ty ∩ quyền được cấp. Admin phụ cấp quyền cho nhân viên trong phạm vi các quyền này.'
          : 'Quyền thực = trần công ty ∩ quyền được cấp. Mỗi tab ghi rõ thao tác được phép và các mục bị ẩn hoặc chỉ xem.'}</p></div>
      {mods.map(m => {
        const on = m.tabs.filter(t => seeTab(m, t))
        return (
          <div key={m.key} className="qsa-uav-mod">
            <div className="qsa-uav-mh"><b>{m.label}</b><span>{on.length} / {m.tabs.length} tab</span></div>
            {m.tabs.map(t => {
              const a = (eff[m.key] && eff[m.key][t.key]) || []
              if (!seeTab(m, t)) {
                return (
                  <div key={t.key} className="qsa-uav-row off">
                    <span className="qsa-uav-tn">{t.label}</span>
                    <div className="qsa-uav-rd"><span className="qsa-uav-no">Chưa có quyền</span></div>
                  </div>
                )
              }
              const ci = itemsOf(m, t)
              const cc = countCats(eff, cat, m.key, t.key)
              return (
                <div key={t.key} className="qsa-uav-row">
                  <span className="qsa-uav-tn"><QsIcon name="check" size={11} />{t.label}</span>
                  <div className="qsa-uav-rd">
                    <div className="qsa-uav-acts">
                      <span className="qsa-uav-act">{a.map(x => actLbl[x] || x).join(' · ')}</span>
                      {a.length === t.actions.length ? <span className="qsa-uav-full">Đủ thao tác</span> : null}
                    </div>
                    {ci.hidden.length ? <div className="qsa-uav-it hid"><i>Ẩn {ci.hidden.length} mục:</i> {ci.hidden.join(', ')}</div> : null}
                    {ci.readonly.length ? <div className="qsa-uav-it ro"><i>Chỉ xem {ci.readonly.length} mục:</i> {ci.readonly.join(', ')}</div> : null}
                    {cc.limited ? <div className="qsa-uav-it hid"><i>Giới hạn {cc.limited} hạng mục:</i> {cc.codes.join(', ')}
                      {cc.hidden ? ' (' + cc.hidden + ' hạng mục bị ẩn)' : ''}</div> : null}
                  </div>
                </div>
              )
            })}
          </div>
        )
      })}
      {none.length ? (
        <div className="qsa-ud-grp">
          <span className="qsa-ud-gt">Chưa có quyền</span>
          <div className="qsa-ud-chips">{none.map(m => <span key={m.key} className="qsa-ud-chip">{m.label}</span>)}</div>
        </div>
      ) : null}
    </>
  )
}
