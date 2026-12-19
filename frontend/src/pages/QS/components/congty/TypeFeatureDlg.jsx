import { useState } from 'react'
import { qsConfirm } from '../common/dialogs'
import AdmDlg from '../admin/AdmDlg'
import { saveSysDefault, getSysDefaults, useSysDefaults } from '../../../../services/systemDefaultsService'
import { CT_GROUPS, ctType, ctTypeTen, useCompanyTypes } from '../../lib/companyTypes'
import { newCompanyPkg, newCompanySp, hasTypeFeat, patchTypeNc, typeNc, ncLimit } from './platformUtil'
import FeatureStep from './FeatureStep'
import TypePicker from './TypePicker'
import TypeAddDlg from './TypeAddDlg'

const LOAI_DAU = CT_GROUPS[0].items[0][0]

/* Bản đang lưu của hạng mục loai: own = có tính năng riêng (theoLoai[loai].tinhNang / .dungSpDezon); feats, sp = giá trị công ty mới loại đó nhận */
function stored(loai) {
  const sys = getSysDefaults()
  return { own: hasTypeFeat(sys, loai), feats: newCompanyPkg(sys, loai).tinhNang.slice(), sp: newCompanySp(sys, loai) }
}

/* Bỏ tính năng riêng của loai trong newCompany nc: patch xoá tinhNang, dungSpDezon (và giới hạn người dùng đã chép từ gói chung);
   feats = phân hệ công ty mới loại đó nhận sau khi bỏ (kho SP Dezon: không) */
function offOf(nc, loai) {
  const t = typeNc(nc, loai), lim = ncLimit(nc)
  const patch = { tinhNang: undefined, dungSpDezon: undefined }
  if (lim && Math.round(Number(t.gioiHanUser)) === lim) patch.gioiHanUser = undefined
  return { patch, feats: newCompanyPkg({ newCompany: patchTypeNc(nc, loai, patch) }, loai).tinhNang }
}

/* Hộp "Tính năng công ty mới" (khối Quyền truy cập mặc định, chỉ super): bước Tính năng của form Tạo công ty (phân hệ + kho SP Dezon)
   đặt riêng theo hạng mục, lưu ở newCompany.theoLoai[loai].tinhNang / .dungSpDezon. Form Tạo công ty tự điền khi chọn loại; công ty tự đăng ký
   nhận ở máy chủ; công ty đang có không đổi. Giữ nguyên các khoá khác (quyen, chiaSe...). Lưu xong hộp vẫn mở. onClose(), onSaved(msg). */
export default function TypeFeatureDlg({ onClose, onSaved }) {
  useCompanyTypes()
  const sys = useSysDefaults()
  const [sel, setSel] = useState(LOAI_DAU)
  const [base, setBase] = useState(() => stored(LOAI_DAU))
  const [own, setOwn] = useState(base.own)
  const [feats, setFeats] = useState(base.feats)
  const [sp, setSp] = useState(base.sp)
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState('')
  const [add, setAdd] = useState(null)
  const [edit, setEdit] = useState(null)
  const load = loai => { const b = stored(loai); setBase(b); setOwn(b.own); setFeats(b.feats); setSp(b.sp) }
  const dirty = own !== base.own || (own && (feats.join() !== base.feats.join() || sp !== base.sp))
  const tenSel = ctTypeTen(sel)
  const off = offOf(sys && sys.newCompany, sel)
  const shown = own ? { feats, sp } : { feats: off.feats, sp: false }
  const askDrop = () => qsConfirm({ title: 'Bỏ thay đổi?', note: 'Tính năng vừa chọn chưa được lưu.', ok: 'Bỏ thay đổi', nguyHiem: true })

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
  function startOwn() {
    if (!base.own) { setFeats(off.feats.slice()); setSp(false) }
    setOwn(true)
  }
  async function save() {
    if (busy || !dirty) return
    if (own && !feats.length) { setErr('Chọn ít nhất một phân hệ'); return }
    const nc = getSysDefaults().newCompany
    const t = typeNc(nc, sel), lim = ncLimit(nc)
    let patch = offOf(nc, sel).patch
    if (own) {
      patch = { tinhNang: feats.slice(), dungSpDezon: !!sp }
      // Có tinhNang là gói riêng (máy chủ lấy cả giới hạn người dùng từ loại): chép giới hạn của gói chung để giới hạn không đổi
      if (t.gioiHanUser == null && lim) patch.gioiHanUser = lim
    }
    setBusy(true); setErr('')
    try {
      await saveSysDefault('newCompany', patchTypeNc(nc, sel, patch))
      load(sel); setBusy(false)
      onSaved(own ? 'Đã lưu tính năng riêng cho ' + tenSel : tenSel + ' dùng tính năng của gói chung')
    } catch (e) { setErr(e.message); setBusy(false) }
  }

  return (
    <AdmDlg icon="layers" title="Tính năng mặc định của công ty mới" wide className="qsco-adw" onClose={close}>
      <div className="qsco-ad-bar">
        <div className="qsco-f">
          <label><span>Áp cho</span><i className="qsco-fhint">Loại chưa đặt riêng dùng tính năng của gói chung</i></label>
          <TypePicker value={sel} disabled={busy} onPick={pick} note={k => (hasTypeFeat(sys, k) ? 'tính năng riêng' : '')}
            onAdd={nhom => { setErr(''); setAdd(nhom) }} onEdit={editType} />
        </div>
        {own ? <>
            <span className="qsco-fnote">Tính năng riêng cho <b>{tenSel}</b>{base.own ? '' : ' (chưa lưu)'}. Công ty loại này đăng ký hoặc được tạo mới nhận các phân hệ dưới đây.</span>
            <button type="button" className="qsa-btn sm" disabled={busy} title={'Bỏ tính năng riêng của ' + tenSel + ', dùng gói chung'} onClick={() => { setOwn(false); setErr('') }}>Bỏ đặt riêng</button>
          </> : <>
            <span className="qsco-fnote"><b>{tenSel}</b> đang dùng tính năng của gói chung{base.own ? ' (chưa lưu)' : ''}: {off.feats.length} phân hệ, không dùng kho SP Dezon.</span>
            <button type="button" className="qsa-btn sm" disabled={busy} title={'Đặt tính năng riêng cho ' + tenSel} onClick={startOwn}>Đặt riêng</button>
          </>}
      </div>
      <div className="qsco-tdb">
        <FeatureStep share={shown.sp} onShare={setSp} feats={shown.feats} setFeats={setFeats} bad={own && !feats.length} disabled={!own || busy}
          spNote="Công ty loại này thấy thêm kho SP mẫu của Dezon (chỉ xem, không sửa/xoá được). Vẫn nhập được SP riêng." />
      </div>
      <div className="qsco-rd-f">
        {err ? <span className="qsco-ferr qsco-rd-err">{err}</span> : <span className="qsco-f-sp" />}
        <button type="button" className="qsa-btn sm" disabled={busy} onClick={close}>{dirty ? 'Huỷ' : 'Đóng'}</button>
        <button type="button" className="qsa-btn sm blue" disabled={busy || !dirty} onClick={save}>{busy ? 'Đang lưu…' : 'Lưu tính năng'}</button>
      </div>
      {add ? <TypeAddDlg nhom={add} onClose={() => setAdd(null)}
        onSaved={(key, ten) => { setAdd(null); onSaved('Đã thêm loại "' + ten + '": hiện ở trang Đăng ký và form Tạo công ty'); pick(key) }} /> : null}
      {edit ? <TypeAddDlg type={edit} onClose={() => setEdit(null)}
        onSaved={(key, ten) => { setEdit(null); onSaved('Đã lưu loại "' + ten + '"') }} /> : null}
    </AdmDlg>
  )
}
