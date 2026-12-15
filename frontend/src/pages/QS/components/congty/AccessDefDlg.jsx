import { useEffect, useState } from 'react'
import { qsConfirm } from '../common/dialogs'
import AdmDlg from '../admin/AdmDlg'
import AccessMatrix from '../admin/AccessMatrix'
import { expandGrants, legacyCompanySet, sameSet, toGrants } from '../admin/accessUtil'
import { loadAccessCatalog } from '../../../../services/accessService'
import { saveSysDefault, getSysDefaults } from '../../../../services/systemDefaultsService'
import { newCompanyPkg } from './platformUtil'

/* Hộp "Trần quyền công ty mới" (khối Quyền truy cập mặc định, MarkUp 2026-12-15, chỉ super): tập quyền điền sẵn ở bước Phân quyền
   của form Tạo công ty. Lưu trong mục newCompany của mặc định hệ thống, khoá quyen (dạng grants như PUT /companies/:id/access);
   null = theo bước Tính năng như cũ. Giữ nguyên các khoá khác của newCompany (gói tính năng, gói theo loại). onClose(), onSaved(msg). */
export default function AccessDefDlg({ onClose, onSaved }) {
  const [st, setSt] = useState({ phase: 'loading', cat: null, acc0: null, err: '' })
  const [acc, setAcc] = useState(null)
  const [n, setN] = useState(0)
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState('')
  useEffect(() => {
    let alive = true
    setSt(s => ({ ...s, phase: 'loading', err: '' }))
    loadAccessCatalog().then(cat => {
      if (!alive) return
      const nc = getSysDefaults().newCompany
      const a0 = nc && nc.quyen ? expandGrants(nc.quyen, cat) : null
      setSt({ phase: 'ready', cat, acc0: a0, err: '' }); setAcc(a0)
    }, e => { if (alive) setSt(s => ({ ...s, phase: 'error', err: e.message })) })
    return () => { alive = false }
  }, [n])
  const ready = st.phase === 'ready'
  const dirty = ready && !sameSet(acc, st.acc0, st.cat)
  const feats = newCompanyPkg(getSysDefaults()).tinhNang

  async function close() {
    if (busy) return
    if (dirty && !(await qsConfirm({ title: 'Bỏ thay đổi?', note: 'Trần quyền vừa chọn chưa được lưu.', ok: 'Bỏ thay đổi', nguyHiem: true }))) return
    onClose()
  }
  async function save() {
    if (!ready || busy) return
    const nc = getSysDefaults().newCompany
    const v = { ...(nc && typeof nc === 'object' ? nc : {}) }
    if (acc == null) delete v.quyen
    else v.quyen = toGrants(acc, st.cat, true)
    setBusy(true); setErr('')
    try {
      await saveSysDefault('newCompany', Object.keys(v).length ? v : null)
      onSaved(acc == null ? 'Công ty mới dùng trần quyền theo tính năng' : 'Đã lưu trần quyền mặc định cho công ty mới')
    } catch (e) { setErr(e.message); setBusy(false) }
  }

  return (
    <AdmDlg icon="lock" title="Trần quyền mặc định của công ty mới" wide onClose={close}>
      {ready ? (
        <AccessMatrix catalog={st.cat} value={acc} onChange={setAcc} fallback={legacyCompanySet(feats, st.cat)}
          defaultText={'Chưa đặt riêng: công ty mới nhận trần quyền suy từ gói tính năng mặc định (' + feats.length + ' tính năng). Chọn "Tuỳ chỉnh" để giới hạn đến từng tab và thao tác; form Tạo công ty điền sẵn, sửa được cho từng công ty.'} />
      ) : st.phase === 'error' ? (
        <div className="qsa-am-err">Không tải được danh mục quyền: {st.err}
          <button type="button" className="qsa-btn sm" onClick={() => setN(x => x + 1)}>Thử lại</button></div>
      ) : <div className="qsa-empty" style={{ padding: 20 }}>Đang tải…</div>}
      <div className="qsco-rd-f">
        {err ? <span className="qsco-ferr qsco-rd-err">{err}</span> : <span className="qsco-f-sp" />}
        <button type="button" className="qsa-btn sm" disabled={busy} onClick={close}>Huỷ</button>
        <button type="button" className="qsa-btn sm blue" disabled={busy || !dirty} onClick={save}>{busy ? 'Đang lưu…' : 'Lưu trần quyền'}</button>
      </div>
    </AdmDlg>
  )
}
