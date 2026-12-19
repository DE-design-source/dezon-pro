import { useEffect, useState } from 'react'
import { qsConfirm } from '../common/dialogs'
import AdmDlg from '../admin/AdmDlg'
import AccessMatrix from '../admin/AccessMatrix'
import { expandGrants, legacyCompanySet, sameSet, toGrants } from '../admin/accessUtil'
import { loadAccessCatalog } from '../../../../services/accessService'
import { saveSysDefault, getSysDefaults, useSysDefaults } from '../../../../services/systemDefaultsService'
import { CT_GROUPS, ctType, ctTypeTen, useCompanyTypes, customTypes, saveCompanyTypes, typeOverrides } from '../../lib/companyTypes'
import { newCompanyPkg, newCompanyQuyen, hasTypeQuyen } from './platformUtil'
import TypePicker from './TypePicker'
import TypeAddDlg from './TypeAddDlg'

const isObj = x => !!x && typeof x === 'object' && !Array.isArray(x)

/* Bản đang lưu của hạng mục loai: own = có trần riêng; không có thì công ty loại đó nhận quyền theo gói tính năng */
function stored(loai, cat) {
  const sys = getSysDefaults()
  if (!hasTypeQuyen(sys, loai)) return { own: false, acc: null }
  return { own: true, acc: expandGrants(newCompanyQuyen(sys, loai), cat) }
}

const LOAI_DAU = CT_GROUPS[0].items[0][0]

/* Hộp "Trần quyền công ty mới" (khối Quyền truy cập mặc định, chỉ super): tập quyền điền sẵn ở bước Phân quyền của form Tạo công ty
   và áp cho công ty tự đăng ký. Trần quyền đặt riêng theo hạng mục (lib/companyTypes.js), lưu ở newCompany.theoLoai[loai].quyen (dạng grants
   như PUT /companies/:id/access); loại chưa đặt riêng nhận quyền theo gói tính năng. Trần quyền chung (newCompany.quyen) đã bỏ: lưu thì xoá khoá đó.
   Giữ nguyên các khoá khác của newCompany (gói tính năng, gói theo loại). Lưu xong hộp vẫn mở để đặt loại khác. onClose(), onSaved(msg). */
export default function AccessDefDlg({ onClose, onSaved }) {
  useCompanyTypes()
  const sys = useSysDefaults()
  const [st, setSt] = useState({ phase: 'loading', cat: null, err: '' })
  const [sel, setSel] = useState(LOAI_DAU)
  const [base, setBase] = useState({ own: false, acc: null })
  const [own, setOwn] = useState(false)
  const [acc, setAcc] = useState(null)
  const [n, setN] = useState(0)
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState('')
  const [add, setAdd] = useState(null)   // khoá nhóm đang mở hộp thêm loại
  const [edit, setEdit] = useState(null) // loại đang mở hộp sửa: {key, ten, nhom, custom}
  const load = (loai, cat) => { const b = stored(loai, cat); setBase(b); setOwn(b.own); setAcc(b.acc) }
  useEffect(() => {
    let alive = true
    setSt(s => ({ ...s, phase: 'loading', err: '' }))
    loadAccessCatalog().then(cat => {
      if (!alive) return
      setSt({ phase: 'ready', cat, err: '' }); load(sel, cat)
    }, e => { if (alive) setSt(s => ({ ...s, phase: 'error', err: e.message })) })
    return () => { alive = false }
  }, [n])   // eslint-disable-line react-hooks/exhaustive-deps
  const ready = st.phase === 'ready'
  const dirty = ready && (own !== base.own || (own && !sameSet(acc, base.acc, st.cat)))
  const feats = newCompanyPkg(sys, sel).tinhNang
  const tenSel = ctTypeTen(sel)
  const askDrop = () => qsConfirm({ title: 'Bỏ thay đổi?', note: 'Trần quyền vừa chọn chưa được lưu.', ok: 'Bỏ thay đổi', nguyHiem: true })

  async function close() {
    if (busy) return
    if (dirty && !(await askDrop())) return
    onClose()
  }
  async function pick(k) {
    if (busy || k === sel) return
    if (dirty && !(await askDrop())) return
    setSel(k); setErr('')
    if (ready) load(k, st.cat)
  }
  function startOwn() {
    setOwn(true)
    setAcc(base.own ? base.acc : legacyCompanySet(feats, st.cat))
  }
  /* Xoá loại tự thêm theo khoá bất kỳ (nút xoá ở dòng loại trong TypePicker); xoá đúng loại đang chọn thì về loại đầu */
  async function delType(key) {
    const t = ctType(key)
    if (busy || !t || !t.custom) return
    const isSel = key === sel
    if (isSel && dirty && !(await askDrop())) return
    if (!(await qsConfirm({ title: 'Xoá loại "' + t.ten + '"?', note: 'Loại này biến mất khỏi trang Đăng ký và form Tạo công ty; trần quyền / gói riêng của loại cũng bỏ. Công ty đang mang loại này hiện thành "Chưa phân loại".', ok: 'Xoá loại', nguyHiem: true }))) return
    setBusy(true); setErr('')
    try {
      const nc = getSysDefaults().newCompany
      if (isObj(nc) && isObj(nc.theoLoai) && nc.theoLoai[key]) {
        const tl = { ...nc.theoLoai }
        delete tl[key]
        const v = { ...nc }
        if (Object.keys(tl).length) v.theoLoai = tl
        else delete v.theoLoai
        await saveSysDefault('newCompany', Object.keys(v).length ? v : null)
      }
      await saveCompanyTypes(customTypes().filter(x => x.key !== key), typeOverrides())
      if (isSel) { setSel(LOAI_DAU); load(LOAI_DAU, st.cat) }
      setBusy(false)
      onSaved('Đã xoá loại "' + t.ten + '"')
    } catch (e) { setErr(e.message); setBusy(false) }
  }
  function editType(key) {
    const t = ctType(key)
    if (busy || !t) return
    setErr(''); setEdit({ key: t.key, ten: t.ten, nhom: t.group, custom: t.custom })
  }
  async function save() {
    if (!ready || busy) return
    const nc = getSysDefaults().newCompany
    const v = { ...(isObj(nc) ? nc : {}) }
    const g = own && acc != null ? toGrants(acc, st.cat, true) : null
    delete v.quyen
    const tl = { ...(isObj(v.theoLoai) ? v.theoLoai : {}) }
    const t = { ...(isObj(tl[sel]) ? tl[sel] : {}) }
    if (g) t.quyen = g
    else delete t.quyen
    if (Object.keys(t).length) tl[sel] = t
    else delete tl[sel]
    if (Object.keys(tl).length) v.theoLoai = tl
    else delete v.theoLoai
    setBusy(true); setErr('')
    try {
      await saveSysDefault('newCompany', Object.keys(v).length ? v : null)
      load(sel, st.cat); setBusy(false)
      onSaved(g ? 'Đã lưu trần quyền riêng cho ' + tenSel : tenSel + ' dùng quyền theo gói tính năng')
    } catch (e) { setErr(e.message); setBusy(false) }
  }

  const defaultText = 'Chưa đặt trần riêng: công ty loại ' + tenSel + ' nhận trần quyền suy từ gói tính năng của loại (' + feats.length + ' tính năng). Bấm "Đặt trần riêng" để giới hạn riêng cho loại này.'

  return (
    <AdmDlg icon="lock" title="Trần quyền mặc định của công ty mới" wide className="qsco-adw" onClose={close}>
      <div className="qsco-ad-bar">
        <div className="qsco-f">
          <label><span>Áp cho</span><i className="qsco-fhint">Loại chưa đặt riêng dùng quyền theo gói tính năng</i></label>
          <TypePicker value={sel} disabled={!ready || busy} onPick={pick} note={k => (hasTypeQuyen(sys, k) ? 'trần riêng' : '')}
            onAdd={nhom => { setErr(''); setAdd(nhom) }} onEdit={editType} onDel={delType} />
        </div>
        {own ? <>
            <span className="qsco-fnote">Trần quyền riêng cho <b>{tenSel}</b>{base.own ? '' : ' (chưa lưu)'}. Công ty loại này đăng ký hoặc được tạo mới chỉ có các quyền này.</span>
            <button type="button" className="qsa-btn sm" disabled={!ready || busy} title={'Bỏ trần quyền riêng của ' + tenSel + ', dùng quyền theo gói tính năng'} onClick={() => setOwn(false)}>Bỏ trần riêng</button>
          </> : <>
            <span className="qsco-fnote"><b>{tenSel}</b> đang dùng quyền theo gói tính năng{base.own ? ' (chưa lưu)' : ''}.</span>
            <button type="button" className="qsa-btn sm" disabled={!ready || busy} title={'Đặt trần quyền riêng cho ' + tenSel} onClick={startOwn}>Đặt trần riêng</button>
          </>}
      </div>
      {ready ? (
        <AccessMatrix catalog={st.cat} value={own ? acc : null} onChange={setAcc} fallback={legacyCompanySet(feats, st.cat)}
          allowDefault={false} readOnly={!own} defaultText={defaultText} />
      ) : st.phase === 'error' ? (
        <div className="qsa-am-err">Không tải được danh mục quyền: {st.err}
          <button type="button" className="qsa-btn sm" onClick={() => setN(x => x + 1)}>Thử lại</button></div>
      ) : <div className="qsa-empty" style={{ padding: 20 }}>Đang tải…</div>}
      <div className="qsco-rd-f">
        {err ? <span className="qsco-ferr qsco-rd-err">{err}</span> : <span className="qsco-f-sp" />}
        <button type="button" className="qsa-btn sm" disabled={busy} onClick={close}>{dirty ? 'Huỷ' : 'Đóng'}</button>
        <button type="button" className="qsa-btn sm blue" disabled={busy || !dirty} onClick={save}>{busy ? 'Đang lưu…' : 'Lưu trần quyền'}</button>
      </div>
      {add ? <TypeAddDlg nhom={add} onClose={() => setAdd(null)}
        onSaved={(key, ten) => { setAdd(null); onSaved('Đã thêm loại "' + ten + '": hiện ở trang Đăng ký và form Tạo công ty'); pick(key) }} /> : null}
      {edit ? <TypeAddDlg type={edit} onClose={() => setEdit(null)}
        onSaved={(key, ten) => { setEdit(null); onSaved('Đã lưu loại "' + ten + '"') }} /> : null}
    </AdmDlg>
  )
}
