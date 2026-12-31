import { useRef, useState } from 'react'
import * as api from '../../api/qsApi'
import { accName, assignChanged, assignedOf, brandsKey, brandsOf, fitBrands, limitOf, pruneBrands, withBrands } from '../../lib/supplierAssign'
import { qsConfirm, qsToast } from '../common/dialogs'
import AdmDlg from '../admin/AdmDlg'
import SupplierPick, { assignErr, sameNames, splitSuppliers, useSupplierOptions } from './SupplierPick'

const keyOf = v => JSON.stringify(v.slice().sort())

/* Hộp Chỉ định sản phẩm: đổi nhà cung cấp trong kho Dezon mà MỘT tài khoản được thấy sản phẩm (chỉ xem, không sao chép); tài khoản khác
   cùng công ty không đổi. supplier = dòng của GET /supplier-accounts, account = một phần tử taiKhoan của dòng đó; onSaved(kết quả PUT) sau khi lưu. */
export default function SupplierAssignDlg({ supplier, account, onClose, onSaved }) {
  const opts = useSupplierOptions()
  const [sel, setSel] = useState(null)   // null = người dùng chưa đổi gì: theo danh sách đang lưu, chưa lưu gì thì theo gợi ý từ tên
  const [thSel, setThSel] = useState(null)   // giới hạn thương hiệu người dùng đã đổi; null = theo giới hạn đang lưu
  const [busy, setBusy] = useState(false)
  const [err, setErr] = useState('')
  const sending = useRef(false)
  const ten = accName(account)
  const saved = assignedOf(account)
  const ready = opts.phase === 'ready'
  const { ok, mat } = ready ? splitSuppliers(opts.list, saved) : { ok: saved, mat: [] }
  const base = saved.length ? ok : sameNames(opts.list, supplier.ten)
  const value = sel || base
  const savedTh = brandsOf(account)
  const { th: okTh, thMat, thThua } = ready ? fitBrands(opts.list, ok, savedTh) : { th: savedTh, thMat: [], thThua: [] }
  const brands = pruneBrands(thSel || okTh, value)
  // công ty còn chỉ định nhưng kho Dezon đã tắt ở form công ty: lưu có tên là bật lại cho cả công ty
  const tat = supplier.dungSpDezon === false && (saved.length > 0 || assignedOf(supplier).length > 0)
  const doi = ready && assignChanged({ value, ok, mat, tat, brands, okBrands: okTh, thMat, thThua })

  async function close() {
    if (sending.current) return
    if (((sel && keyOf(sel) !== keyOf(base)) || (thSel && brandsKey(brands) !== brandsKey(pruneBrands(okTh, value)))) && !(await qsConfirm({ title: 'Bỏ thay đổi?', note: 'Các nhà cung cấp, thương hiệu vừa chọn chưa được lưu.', ok: 'Bỏ', nguyHiem: true }))) return
    onClose()
  }

  async function save() {
    if (sending.current || !doi) return
    sending.current = true
    try {
      if (!value.length && !(await qsConfirm({
        title: 'Bỏ hết sản phẩm chỉ định', ok: 'Bỏ hết', nguyHiem: true,
        note: 'Tài khoản "' + ten + '" sẽ không còn thấy các sản phẩm có sẵn của ' + withBrands(saved, savedTh).join(', ') + '. Sản phẩm ở kho Dezon và tài khoản khác của ' + supplier.ten + ' vẫn giữ nguyên.',
      }))) return
      setBusy(true); setErr('')
      const r = await api.setSupplierAssign(supplier.id, account.id, value, brands)
      const n = Number(r && r.soChiDinh) || 0
      qsToast(value.length ? 'Tài khoản ' + ten + ' thấy ' + n.toLocaleString('vi-VN') + ' sản phẩm có sẵn ở kho Dezon' : 'Đã bỏ sản phẩm chỉ định của tài khoản ' + ten)
      onSaved(r || {})
    } catch (e) { setErr(assignErr(e)) }
    finally { sending.current = false; setBusy(false) }
  }

  return (
    <AdmDlg icon="tag" title={<span className="qsco-sa-tt" title={ten}>Chỉ định sản phẩm: {ten}</span>} className="qsco-pu" onClose={close}>
      <div className="qsco-pu-ctx qsco-sa-ctx">
        <span><i>Tài khoản</i><b title={account.username}>{account.username}</b></span>
        <span><i>Nhà cung cấp</i><b title={supplier.ten}>{supplier.ten}</b></span>
      </div>
      <div className="qsco-f">
        <label><span>Sản phẩm có sẵn ở kho Dezon</span></label>
        <SupplierPick opts={opts} value={value} onChange={setSel} brands={brands} onBrands={setThSel} ten={saved.length ? '' : supplier.ten} suggested={!sel && !thSel && !saved.length} disabled={busy} />
        {tat ? <div className="qsco-sa-warn" role="status">Kho Dezon của {supplier.ten} đang tắt nên mọi tài khoản của họ chưa thấy sản phẩm có sẵn nào. {!ready ? null : value.length ? 'Bấm Lưu để bật lại cho cả công ty.' : 'Chọn nhà cung cấp rồi bấm Lưu để bật lại cho cả công ty.'}</div> : null}
        {mat.length ? <div className="qsco-sa-warn" role="status">Nhà cung cấp {mat.join(', ')} không còn sản phẩm nào ở kho Dezon, sẽ bỏ khi lưu.</div> : null}
        {thMat.map(x => (
          <div key={x.ncc} className="qsco-sa-warn" role="status">Thương hiệu {x.ten.join(', ')} của {x.ncc} không còn sản phẩm nào ở kho Dezon, sẽ bỏ khi lưu{x.all ? '; khi đó tài khoản thấy mọi thương hiệu của ' + x.ncc + ', bỏ chọn thương hiệu hoặc nhà cung cấp nếu không muốn' : ''}.</div>
        ))}
        {thThua.filter(v => value.indexOf(v) >= 0 && !limitOf(brands, v)).map(v => (
          <div key={'thua-' + v} className="qsco-sa-warn" role="status">Giới hạn thương hiệu của {v} đã gồm mọi thương hiệu hiện có, lưu lại sẽ bỏ giới hạn (thấy cả sản phẩm không ghi thương hiệu, thương hiệu mới về sau).</div>
        ))}
      </div>
      <div className="qsco-rd-f">
        {err ? <span className="qsco-ferr qsco-rd-err" role="alert">{err}</span> : <span className="qsco-f-sp" />}
        <button type="button" className="qsa-btn sm" disabled={busy} onClick={close}>Huỷ</button>
        <button type="button" className="qsa-btn blue" disabled={busy || !doi} onClick={save}>{busy ? 'Đang lưu…' : 'Lưu'}</button>
      </div>
    </AdmDlg>
  )
}
