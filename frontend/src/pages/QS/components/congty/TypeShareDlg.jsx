import { useEffect, useState } from 'react'
import { qsConfirm } from '../common/dialogs'
import AdmDlg from '../admin/AdmDlg'
import QsIcon from '../common/QsIcon'
import { saveSysDefault, getSysDefaults, useSysDefaults } from '../../../../services/systemDefaultsService'
import { CT_GROUPS, ctType, ctTypeTen, useCompanyTypes } from '../../lib/companyTypes'
import { newCompanyShare, newCompanySp, hasTypeShare, patchTypeNc } from './platformUtil'
import DezonShareSection, { useDezonShareDef } from './DezonShareSection'
import SpDezonSwitch from './SpDezonSwitch'
import TypePicker from './TypePicker'
import TypeAddDlg from './TypeAddDlg'

const LOAI_DAU = CT_GROUPS[0].items[0][0]

/* Hộp "Chia sẻ Dezon mặc định" (khối Quyền truy cập mặc định, chỉ super). Công tắc kho SP Dezon lưu ở newCompany.theoLoai[loai].dungSpDezon,
   không phụ thuộc "Đặt riêng", chỉ áp cho công ty tạo / đăng ký sau khi lưu. Phần còn lại là bước Chia sẻ Dezon của form công ty (dự án Dezon, phần được xem,
   mức thương hiệu nhà cung cấp Dezon theo từng nơi: tab Nhà cung cấp, Danh sách sản phẩm, Bóc tách) đặt riêng theo hạng mục, lưu ở newCompany.theoLoai[loai].chiaSe (cùng dạng thân PUT
   /companies/:id/dezon-share). Là trần áp ngay cho mọi công ty loại này, kể cả công ty đang có; từng công ty chỉ chỉnh hẹp hơn ở bước Chia sẻ Dezon.
   Giữ nguyên các khoá khác (quyen...). Danh sách dự án / thương hiệu Dezon: useDezonShareDef (GET /dezon-share/options).
   Lưu xong hộp vẫn mở. onClose(), onSaved(msg). */
export default function TypeShareDlg({ onClose, onSaved }) {
  useCompanyTypes()
  const sys = useSysDefaults()
  const dz = useDezonShareDef(true)
  const [sel, setSel] = useState(LOAI_DAU)
  const [base, setBase] = useState({ own: false, sp: false })
  const [own, setOwn] = useState(false)
  const [sp, setSp] = useState(false)
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState('')
  const [add, setAdd] = useState(null)
  const [edit, setEdit] = useState(null)
  const load = loai => {
    const d = getSysDefaults(), body = newCompanyShare(d, loai), sp0 = newCompanySp(d, loai)
    setBase({ own: !!body, sp: sp0 }); setOwn(!!body); setSp(sp0); dz.reset(body)
  }
  useEffect(() => { load(LOAI_DAU) }, [])   // eslint-disable-line react-hooks/exhaustive-deps
  const shareDirty = own !== base.own || (own && dz.dirty)
  const dirty = shareDirty || sp !== base.sp
  const tenSel = ctTypeTen(sel)
  const askDrop = () => qsConfirm({ title: 'Bỏ thay đổi?', note: 'Chia sẻ dữ liệu Dezon vừa chọn chưa được lưu.', ok: 'Bỏ thay đổi', nguyHiem: true })

  async function close() {
    if (busy) return
    if (dirty && !(await askDrop())) return
    onClose()
  }
  async function pick(k) {
    if (busy || k === sel) return
    if (dirty && !(await askDrop())) return
    setSel(k); setErr(''); load(k)
  }
  function editType(key) {
    const t = ctType(key)
    if (busy || !t) return
    setErr(''); setEdit({ key: t.key, ten: t.ten, nhom: t.group, custom: t.custom })
  }
  async function save() {
    if (busy || !dirty) return
    const body = own ? dz.body() : null
    if (own && !body) return
    const patch = {}
    if (shareDirty) patch.chiaSe = body || undefined
    if (sp !== base.sp) patch.dungSpDezon = sp
    setBusy(true); setErr('')
    try {
      await saveSysDefault('newCompany', patchTypeNc(getSysDefaults().newCompany, sel, patch))
      load(sel); setBusy(false)
      onSaved(!shareDirty ? 'Đã ' + (sp ? 'bật' : 'tắt') + ' kho sản phẩm Dezon cho công ty mới loại ' + tenSel : body ? 'Đã lưu chia sẻ Dezon riêng cho ' + tenSel : tenSel + ' dùng chia sẻ mặc định của hệ thống')
    } catch (e) { setErr(e.message); setBusy(false) }
  }

  return (
    <AdmDlg icon="eye" title="Chia sẻ dữ liệu Dezon mặc định của công ty mới" wide className="qsco-adw" onClose={close}>
      <div className="qsco-ad-bar">
        <div className="qsco-f">
          <label><span>Áp cho</span><i className="qsco-fhint">Loại chưa đặt riêng dùng mặc định chung</i></label>
          <TypePicker value={sel} disabled={busy} onPick={pick} note={k => (hasTypeShare(sys, k) ? 'chia sẻ riêng' : '')}
            onAdd={nhom => { setErr(''); setAdd(nhom) }} onEdit={editType} />
        </div>
        {own ? <>
            <span className="qsco-fnote">Chia sẻ riêng cho <b>{tenSel}</b>{base.own ? '' : ' (chưa lưu)'}. Áp ngay cho mọi công ty loại này, kể cả công ty đang có. Từng công ty chỉ chỉnh hẹp hơn ở bước Chia sẻ Dezon.</span>
            <button type="button" className="qsa-btn sm" disabled={busy} title={'Bỏ chia sẻ riêng của ' + tenSel + ', dùng chia sẻ mặc định'} onClick={() => { setOwn(false); setErr('') }}>Bỏ đặt riêng</button>
          </> : <>
            <span className="qsco-fnote"><b>{tenSel}</b> đang dùng chia sẻ mặc định của hệ thống{base.own ? ' (chưa lưu)' : ''}.</span>
            <button type="button" className="qsa-btn sm" disabled={busy} title={'Đặt chia sẻ riêng cho ' + tenSel} onClick={() => setOwn(true)}>Đặt riêng</button>
          </>}
      </div>
      <div className="qsco-tdb">
        <SpDezonSwitch share={sp} onShare={setSp} disabled={busy}
          note="Công ty loại này thấy thêm kho SP mẫu của Dezon (chỉ xem), vẫn nhập được SP riêng. Chỉ áp cho công ty tạo hoặc đăng ký sau khi lưu; công ty đang có bật, tắt ở bước Chia sẻ Dezon của từng công ty." />
        {own ? <DezonShareSection dz={dz} spOn={sp} def /> : (
          <div className="qsco-callout">
            <span className="qsco-callout-ic"><QsIcon name="eye" size={15} /></span>
            <span>Chưa đặt riêng: công ty loại <b>{tenSel}</b> dùng chia sẻ mặc định của hệ thống làm trần (nếu có); không có thì mỗi công ty
              xem theo cấu hình riêng ở bước Chia sẻ Dezon. Bấm "Đặt riêng" để chọn dự án,
              phần được xem và nhà cung cấp Dezon hiện, ẩn ở từng nơi (Nhà cung cấp, Danh sách sản phẩm, Bóc tách) cho loại này.</span>
          </div>
        )}
      </div>
      <div className="qsco-rd-f">
        {err ? <span className="qsco-ferr qsco-rd-err">{err}</span> : <span className="qsco-f-sp" />}
        <button type="button" className="qsa-btn sm" disabled={busy} onClick={close}>{dirty ? 'Huỷ' : 'Đóng'}</button>
        <button type="button" className="qsa-btn sm blue" disabled={busy || !dirty} onClick={save}>{busy ? 'Đang lưu…' : 'Lưu chia sẻ'}</button>
      </div>
      {add ? <TypeAddDlg nhom={add} onClose={() => setAdd(null)}
        onSaved={(key, ten) => { setAdd(null); onSaved('Đã thêm loại "' + ten + '": hiện ở trang Đăng ký và form Tạo công ty'); pick(key) }} /> : null}
      {edit ? <TypeAddDlg type={edit} onClose={() => setEdit(null)}
        onSaved={(key, ten) => { setEdit(null); onSaved('Đã lưu loại "' + ten + '"') }} /> : null}
    </AdmDlg>
  )
}
