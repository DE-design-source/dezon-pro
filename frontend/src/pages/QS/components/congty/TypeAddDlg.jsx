import { useState } from 'react'
import AdmDlg from '../admin/AdmDlg'
import { CT_GROUPS, baseType, customTypes, newTypeKey, saveCompanyTypes, typeOverrides } from '../../lib/companyTypes'

/* Hộp thêm / sửa loại công ty (bấm + cạnh nhóm, hoặc nút sửa ở dòng loại trong TypePicker). Lưu vào mục companyTypes của mặc định
   hệ thống (giữ đủ them + sua) rồi nạp lại danh sách. Sửa không đổi khoá loại: công ty, vai trò, gói đang trỏ khoá cũ vẫn đúng.
   Props: nhom (khoá nhóm khi thêm), type ({key, ten, nhom, custom} khi sửa), onClose, onSaved(key, ten). */
export default function TypeAddDlg({ nhom: nhom0, type, onClose, onSaved }) {
  const edit = !!type
  const def = edit && !type.custom ? baseType(type.key) : null
  const [nhom, setNhom] = useState((edit ? type.nhom : nhom0) || CT_GROUPS[0].key)
  const [ten, setTen] = useState(edit ? type.ten : '')
  const [err, setErr] = useState('')
  const [busy, setBusy] = useState(false)
  const changed = !!def && !!typeOverrides()[def.key]

  function close() { if (!busy) onClose() }
  async function persist(t, n) {
    const key = edit ? type.key : newTypeKey(t)
    let them = customTypes(), sua = { ...typeOverrides() }
    if (!edit) them = [...them, { key, ten: t, nhom: n }]
    else if (type.custom) them = them.map(x => (x.key === key ? { ...x, ten: t, nhom: n } : x))
    else if (t === def.ten && n === def.nhom) delete sua[key]
    else sua[key] = { ten: t, nhom: n }
    setBusy(true); setErr('')
    try {
      await saveCompanyTypes(them, sua)
      setBusy(false)
      onSaved(key, t)
    } catch (e) { setErr(e.message); setBusy(false) }
  }
  function save() {
    if (busy) return
    const t = ten.trim().replace(/\s+/g, ' ')
    if (!t) { setErr(edit ? 'Nhập tên loại' : 'Nhập tên loại mới'); return }
    if (CT_GROUPS.some(g => g.items.some(x => x[1].toLowerCase() === t.toLowerCase() && !(edit && x[0] === type.key)))) { setErr('Đã có loại "' + t + '"'); return }
    persist(t, nhom)
  }
  function reset() {
    if (busy || !def) return
    if (CT_GROUPS.some(g => g.items.some(x => x[1].toLowerCase() === def.ten.toLowerCase() && x[0] !== def.key))) { setErr('Đã có loại khác tên "' + def.ten + '"'); return }
    persist(def.ten, def.nhom)
  }

  return (
    <AdmDlg icon={edit ? 'edit' : 'plus'} title={edit ? 'Sửa loại công ty' : 'Thêm loại công ty'} className="qsco-ta" onClose={close}>
      <div className="qsco-ta-body">
        <div className="qsco-f">
          <label><span>Nhóm</span></label>
          <select value={nhom} disabled={busy} onChange={e => { setNhom(e.target.value); setErr('') }}>
            {CT_GROUPS.map(g => <option key={g.key} value={g.key}>{g.ten}</option>)}
          </select>
        </div>
        <div className="qsco-f">
          <label><span>Tên loại<em className="qsco-req">*</em></span><i className="qsco-fhint">Hiện ở trang Đăng ký và form Tạo công ty</i></label>
          <input value={ten} maxLength={60} disabled={busy} placeholder="VD: Đại lý, Thầu phụ…" autoFocus
            onChange={e => { setTen(e.target.value); setErr('') }} onKeyDown={e => { if (e.key === 'Enter') save() }} />
        </div>
        {def ? (
          <div className="qsco-ta-def">
            <span>Loại có sẵn. Mặc định: <b>{def.ten}</b> ({(CT_GROUPS.filter(g => g.key === def.nhom)[0] || {}).ten})</span>
            {changed ? <button type="button" className="qsa-btn xs" disabled={busy} title={'Đưa loại về tên "' + def.ten + '" và nhóm mặc định'} onClick={reset}>Về tên mặc định</button> : null}
          </div>
        ) : null}
      </div>
      <div className="qsco-rd-f">
        {err ? <span className="qsco-ferr qsco-rd-err">{err}</span> : <span className="qsco-f-sp" />}
        <button type="button" className="qsa-btn sm" disabled={busy} onClick={close}>Huỷ</button>
        <button type="button" className="qsa-btn sm blue" disabled={busy || !ten.trim()} onClick={save}>{busy ? 'Đang lưu…' : edit ? 'Lưu' : 'Lưu loại'}</button>
      </div>
    </AdmDlg>
  )
}
