import { useEffect, useState } from 'react'
import * as api from '../../api/qsApi'
import { isAbort } from '../../api/http'
import { qsConfirm } from '../common/dialogs'
import QsIcon from '../common/QsIcon'
import AdmDlg from '../admin/AdmDlg'
import AccessMatrix from '../admin/AccessMatrix'
import { expandGrants, toGrants } from '../admin/accessUtil'
import { ROLE_LBL, roleCls_ } from '../admin/adminUtil'
import { loadAccessCatalog } from '../../../../services/accessService'
import { CT_GROUPS, CT_TYPES, typesLoaded, useCompanyTypes } from '../../lib/companyTypes'
import { roleTypes } from './platformUtil'

/* Hộp Thêm / Sửa vai trò tự tạo (tab Công ty, chỉ super). Vai trò áp cho các loại công ty đã chọn (companyTypes; không chọn = mọi loại,
   kể cả công ty chưa phân loại): chỉ công ty thuộc loại đó gắn được tài khoản vào vai trò. Tài khoản theo vai trò nhận
   quyền = trần quyền công ty ∩ quyền của vai trò; sửa quyền ở đây áp ngay cho mọi tài khoản đang theo vai trò.
   Cấp (Admin / Nhân viên) chỉ chọn lúc tạo, sau đó cố định.
   Props: role (null = tạo mới), preset ({name, modules}: phòng ban gợi ý, chỉ khi tạo mới - điền sẵn tên và các phân hệ của phòng),
   types (khoá loại chọn sẵn khi tạo mới, vd loại của công ty đang mở), onClose(), onSaved(msg). */
export const BASE_ROLES = ['admin', 'staff']   // chỉ cấp trong bảng phân cấp; vai trò cũ cấp 'subadmin' vẫn sửa được (cấp cố định)

/* Quyền gợi ý của phòng ban: xem, tạo, sửa ở các phân hệ / tab của phòng ({qs: ['boc', ...]} hoặc {marketing: '*'}); xoá, duyệt, xuất tự bật */
function presetGrants(preset, cat) {
  const out = {}
  cat.modules.forEach(m => {
    const want = (preset.modules || {})[m.key]
    if (!want) return
    out[m.key] = {}
    m.tabs.forEach(t => { if (want === '*' || want.indexOf(t.key) >= 0) out[m.key][t.key] = ['view', 'create', 'edit'] })
  })
  return out
}

/* Giữ thứ tự danh mục loại; khoá không còn trong danh mục (loại tự thêm đã bỏ) để cuối */
const sortTypes = list => CT_TYPES.map(t => t.key).filter(k => list.indexOf(k) >= 0).concat(list.filter(k => !CT_TYPES.some(t => t.key === k)))

export default function RoleDlg({ role, preset = null, types = null, onClose, onSaved }) {
  useCompanyTypes()
  const isNew = !role
  const types0 = role ? roleTypes(role) : Array.isArray(types) ? types : []
  const [loai, setLoai] = useState(types0)
  const [name, setName] = useState(role ? role.name || '' : (preset && preset.name) || '')
  const [base, setBase] = useState(role ? role.baseRole || 'staff' : 'staff')
  const [pq, setPq] = useState({ phase: 'loading', cat: null, g0: '', err: '' })
  const [acc, setAcc] = useState({})
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState('')
  const [tried, setTried] = useState(false)
  const [loadN, setLoadN] = useState(0)
  const soTK = role && Array.isArray(role.userIds) ? role.userIds.length : 0
  const loaiNow = () => sortTypes(loai)
  const khac = !typesLoaded() ? [] : loai.filter(k => !CT_TYPES.some(t => t.key === k))   // khoá loại không còn trong danh mục: vẫn hiện để bỏ chọn được
  const togLoai = k => setLoai(l => (l.indexOf(k) >= 0 ? l.filter(x => x !== k) : l.concat(k)))

  useEffect(() => {
    let off = false
    setPq(s => ({ ...s, phase: 'loading', err: '' }))
    loadAccessCatalog().then(cat => {
      if (off) return
      const a0 = role ? expandGrants(role.grants || {}, cat) : preset ? expandGrants(presetGrants(preset, cat), cat) : {}
      setAcc(a0)
      setPq({ phase: 'ready', cat, g0: JSON.stringify(toGrants(a0, cat)), err: '' })
    }, e => { if (!off && !isAbort(e)) setPq(s => ({ ...s, phase: 'error', err: e.message })) })
    return () => { off = true }
  }, [loadN])   // eslint-disable-line react-hooks/exhaustive-deps

  const grantsNow = () => toGrants(acc || {}, pq.cat)
  const dirty = name.trim() !== (role ? role.name || '' : (preset && preset.name) || '') || (isNew && base !== 'staff')
    || (pq.phase === 'ready' && JSON.stringify(grantsNow()) !== pq.g0) || loaiNow().join(',') !== sortTypes(types0).join(',')
  const nameBad = tried && !name.trim()

  async function close() {
    if (busy) return
    if (dirty && !(await qsConfirm({ title: 'Bỏ thay đổi?', note: 'Các thay đổi của vai trò chưa được lưu sẽ mất.', ok: 'Bỏ thay đổi', nguyHiem: true }))) return
    onClose()
  }

  async function save() {
    setTried(true)
    if (!name.trim()) { setErr('Chưa nhập tên vai trò'); return }
    if (pq.phase !== 'ready') { setErr('Chưa tải được danh mục quyền'); return }
    setBusy(true); setErr('')
    try {
      if (isNew) await api.createRole({ name: name.trim(), baseRole: base, grants: grantsNow(), companyTypes: loaiNow() })
      else await api.updateRole(role.id, { name: name.trim(), grants: grantsNow(), companyTypes: loaiNow() })
      onSaved(isNew ? 'Đã tạo vai trò "' + name.trim() + '"' : 'Đã lưu vai trò "' + name.trim() + '"')
    } catch (e) { setErr(e.message); setBusy(false) }
  }

  async function remove() {
    if (busy || isNew) return
    // còn tài khoản thì chỉ báo, không gọi máy chủ
    if (soTK) {
      await qsConfirm({ title: 'Không xoá được vai trò', note: 'Vai trò "' + role.name + '" còn ' + soTK + ' tài khoản - kéo các tài khoản này sang vai trò khác rồi xoá lại.', chiBao: true })
      return
    }
    const ok = await qsConfirm({
      title: 'Xoá vai trò',
      note: 'Xoá vai trò "' + role.name + '"? Vai trò không còn tài khoản nào. Không thể hoàn tác.',
      ok: 'Xoá vai trò', nguyHiem: true,
    })
    if (!ok) return
    setBusy(true); setErr('')
    try { await api.deleteRole(role.id); onSaved('Đã xoá vai trò "' + role.name + '"') }
    catch (e) { setErr(e.message); setBusy(false) }
  }

  return (
    <AdmDlg icon="lock" title={isNew ? 'Thêm vai trò' : 'Sửa vai trò: ' + role.name} className="qsco-rd" onClose={close}>
      <div className="qsco-rd-b">
        <div className="qsco-form">
          <div className={`qsco-f${nameBad ? ' bad' : ''}`}>
            <label><span>Tên vai trò<em className="qsco-req">*</em></span><i className="qsco-fhint">Không trùng vai trò khác</i></label>
            <input value={name} onChange={e => setName(e.target.value)} placeholder="vd: Kế toán, Thiết kế viên" autoFocus={isNew} maxLength={100} />
            {nameBad ? <i className="qsco-ferr">Chưa nhập tên vai trò</i> : null}
          </div>
          <div className="qsco-f">
            <label><span>Cấp tài khoản{isNew ? <em className="qsco-req">*</em> : null}</span><i className="qsco-fhint">{isNew ? 'Không đổi được sau khi tạo' : 'Cố định'}</i></label>
            {isNew ? (
              <div className="qsco-seg" role="radiogroup" aria-label="Cấp tài khoản của vai trò">
                {BASE_ROLES.map(r => (
                  <button key={r} type="button" role="radio" aria-checked={base === r} className={`qsco-seg-b${base === r ? ' on' : ''}`} onClick={() => setBase(r)}>{ROLE_LBL[r]}</button>
                ))}
              </div>
            ) : (
              <div className="qsco-rd-base"><span className={`qsa-role ${roleCls_(base)}`}>{ROLE_LBL[base] || base}</span>
                <i>{soTK ? soTK + ' tài khoản đang theo vai trò này' : 'Chưa có tài khoản nào'}</i></div>
            )}
          </div>
        </div>
        <div className="qsco-f">
          <label><span>Áp dụng cho loại công ty</span><i className="qsco-fhint">{loai.length ? loai.length + ' loại đã chọn' : 'Mọi loại công ty'}</i></label>
          <div className="qsco-ty qsco-rd-ty" role="group" aria-label="Loại công ty dùng được vai trò">
            <div className="qsco-ty-r">
              <span className="qsco-ty-g">Tất cả</span>
              <div className="qsco-ty-c">
                <button type="button" aria-pressed={!loai.length} className={`qsco-chip${!loai.length ? ' on' : ''}`} onClick={() => setLoai([])}
                  title="Vai trò dùng được ở mọi công ty, kể cả công ty chưa phân loại">Mọi loại công ty</button>
              </div>
            </div>
            {CT_GROUPS.map(g => (
              <div key={g.key} className="qsco-ty-r">
                <span className="qsco-ty-g">{g.ten}</span>
                <div className="qsco-ty-c">
                  {g.items.map(([k, ten]) => {
                    const on = loai.indexOf(k) >= 0
                    return <button key={k} type="button" aria-pressed={on} className={`qsco-chip${on ? ' on' : ''}`} onClick={() => togLoai(k)}>{ten}</button>
                  })}
                </div>
              </div>
            ))}
            {khac.length ? (
              <div className="qsco-ty-r">
                <span className="qsco-ty-g">Không còn trong danh mục</span>
                <div className="qsco-ty-c">
                  {khac.map(k => <button key={k} type="button" aria-pressed className="qsco-chip on" title={'Bỏ chọn loại ' + k} onClick={() => togLoai(k)}>{k}</button>)}
                </div>
              </div>
            ) : null}
          </div>
          <span className="qsco-fnote">Không chọn loại nào = dùng cho mọi loại công ty (cả công ty chưa phân loại). Chỉ công ty thuộc loại đã chọn mới xếp được tài khoản vào vai trò;
            bỏ bớt loại không gỡ tài khoản đang theo vai trò.</span>
        </div>
        <div className="qsco-rd-note"><QsIcon name="lock" size={13} />
          <span>Tài khoản theo vai trò dùng quyền của vai trò, giới hạn trong phần công ty được cấp (bước Phân quyền của công ty). Quyền riêng của tài khoản không áp dụng; sửa quyền ở đây áp ngay cho mọi tài khoản đang theo vai trò.</span>
        </div>
        <div className="qsco-rd-pq">
          {pq.phase === 'ready' ? <AccessMatrix catalog={pq.cat} value={acc} onChange={v => setAcc(v || {})} allowDefault={false} />
            : pq.phase === 'error' ? (
              <div className="qsco-mx-err">Không tải được danh mục quyền: {pq.err}
                <button type="button" className="qsa-btn xs" onClick={() => setLoadN(n => n + 1)}>Thử lại</button></div>
            ) : <div className="qsco-mx-muted">Đang tải danh mục quyền…</div>}
        </div>
      </div>
      <div className="qsco-rd-f">
        {!isNew ? <button type="button" className="qsa-btn sm danger" disabled={busy} title={'Xoá vai trò ' + role.name} onClick={remove}><QsIcon name="trash" size={13} /> Xoá vai trò</button> : null}
        {err ? <span className="qsco-ferr qsco-rd-err">{err}</span> : <span className="qsco-f-sp" />}
        <button type="button" className="qsa-btn sm" disabled={busy} onClick={close}>Huỷ</button>
        <button type="button" className="qsa-btn sm blue" disabled={busy || pq.phase !== 'ready'} onClick={save}>{busy ? 'Đang lưu…' : isNew ? 'Tạo vai trò' : 'Lưu vai trò'}</button>
      </div>
    </AdmDlg>
  )
}
