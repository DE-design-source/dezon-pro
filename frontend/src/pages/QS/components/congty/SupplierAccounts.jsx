import { useEffect, useRef, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import * as api from '../../api/qsApi'
import { isAbort } from '../../api/http'
import { openImportFor } from '../../lib/openImport'
import { accName, assignBrief, patchAssign, storeCount, syncStoreFlag } from '../../lib/supplierAssign'
import { qsAsk, qsConfirm, qsToast } from '../common/dialogs'
import QsIcon from '../common/QsIcon'
import SupplierAccountDlg from './SupplierAccountDlg'
import SupplierAssignDlg from './SupplierAssignDlg'

const isPending = s => s.trangThaiDk === 'pending'
const status = s => (isPending(s) ? ['pending', 'Chờ duyệt đăng ký'] : s.trangThaiDk === 'rejected' ? ['rejected', 'Đã từ chối'] : s.active ? ['ok', 'Đang dùng'] : ['locked', 'Đã khoá'])
const num = n => (Number(n) || 0).toLocaleString('vi-VN')

/* Thẻ Tài khoản nhà cung cấp ở Quản trị Dezon Pro (chỉ super): mỗi nhà cung cấp là một công ty loại 'ncc' riêng, có kho sản phẩm
   của mình; "Chỉ định" ở từng tài khoản cho riêng tài khoản đó thấy sản phẩm có sẵn trong kho Dezon ghi tên nhà cung cấp đã chọn (chỉ xem); "Nhập sản phẩm" mở tab Nhập dữ liệu của QS ở chế độ xem như công ty đó.
   Khoá / Mở là khoá cả công ty: nhà cung cấp thường chỉ có 1 Admin, mà máy chủ không cho khoá Admin cuối cùng của công ty.
   open = mục đang hiện (thẻ luôn mount): mở lại thì tải lại, vì tài khoản có thể vừa đổi ở Quản lý công ty.
   companies = danh sách công ty (có tinhNang); onResetPw(tài khoản, id công ty) dùng chung với các thẻ trên; onCompaniesChanged(id công ty). */
export default function SupplierAccounts({ open, companies, onResetPw, onCompaniesChanged }) {
  const navigate = useNavigate()
  const [st, setSt] = useState({ phase: 'loading', list: [], err: '' })
  const [n, setN] = useState(0)
  const [dlg, setDlg] = useState(false)
  const [assignOf, setAssignOf] = useState(null)   // {s: nhà cung cấp, u: tài khoản} đang mở hộp Chỉ định sản phẩm
  const [opening, setOpening] = useState('')   // id nhà cung cấp đang mở trang nhập sản phẩm
  const [busy, setBusy] = useState('')         // id nhà cung cấp đang khoá / mở / xoá
  const openRef = useRef(false)
  const alive = useRef(true)
  useEffect(() => { alive.current = true; return () => { alive.current = false } }, [])
  useEffect(() => {
    const ac = new AbortController()
    setSt(s => (s.phase === 'error' ? { ...s, phase: 'loading', err: '' } : s))
    api.listSupplierAccounts(ac.signal).then(r => setSt({ phase: 'ready', list: (r && r.suppliers) || [], err: '' }),
      e => {
        if (isAbort(e)) return
        // tải lại sau khi tạo / khoá mà lỗi thì giữ danh sách đang hiện
        setSt(s => (s.phase === 'ready' ? s : { phase: 'error', list: [], err: e.message }))
        if (n) qsToast('Không tải lại được tài khoản nhà cung cấp: ' + e.message)
      })
    return () => ac.abort()
  }, [n])
  const wasOpen = useRef(open)
  useEffect(() => {
    if (open && !wasOpen.current) setN(x => x + 1)
    wasOpen.current = open
  }, [open])
  useEffect(() => { setSt(s => { const list = syncStoreFlag(s.list, companies); return list === s.list ? s : { ...s, list } }) }, [companies])
  const ctOf = id => companies.filter(c => String(c.id) === String(id))[0] || null
  // công ty đã đặt danh sách phân hệ mà thiếu Nhập dữ liệu: /qs sẽ nhảy sang tab khác, nên khoá nút và nói lý do
  const noImport = id => { const f = (ctOf(id) || {}).tinhNang || []; return f.length > 0 && f.indexOf('import') < 0 }
  const changed = id => { setN(x => x + 1); onCompaniesChanged(id) }

  async function toggle(s) {
    if (busy) return
    if (s.active && !(await qsConfirm({ title: 'Khoá nhà cung cấp', note: 'Khoá "' + s.ten + '"? Mọi tài khoản của nhà cung cấp này không đăng nhập được cho tới khi mở lại; người đang đăng nhập còn dùng được tới khi hết phiên. Sản phẩm vẫn giữ nguyên.', ok: 'Khoá', nguyHiem: true }))) return
    setBusy(String(s.id))
    try { await api.updateCongTy(s.id, { active: !s.active }); qsToast((s.active ? 'Đã khoá ' : 'Đã mở khoá ') + s.ten); changed(s.id) }
    catch (e) { qsToast('Lỗi: ' + e.message) }
    finally { if (alive.current) setBusy('') }
  }

  // Xoá cả công ty như ở Quản lý công ty: gõ đúng mã mới xoá
  async function remove(s) {
    if (busy) return
    const go = await qsAsk({
      title: 'Xoá nhà cung cấp', note: 'Xoá VĨNH VIỄN "' + s.ten + '" cùng ' + num((s.taiKhoan || []).length) + ' tài khoản, ' + num(s.soSp) + ' sản phẩm họ tự nhập và toàn bộ dữ liệu của họ.' + (s.soChiDinh > 0 ? ' Sản phẩm có sẵn ở kho Dezon không bị xoá.' : '') + ' Không thể hoàn tác. Chỉ muốn chặn đăng nhập thì dùng Khoá.',
      label: 'Gõ đúng mã nhà cung cấp để xác nhận: ' + s.ma, placeholder: s.ma, confirmText: 'Xoá vĩnh viễn',
    })
    if (go == null) return
    if (String(go).trim() !== s.ma) { qsToast('Mã xác nhận không đúng, chưa xoá gì'); return }
    setBusy(String(s.id))
    try { await api.deleteCongTy(s.id); qsToast('Đã xoá nhà cung cấp ' + s.ten); changed('') }
    catch (e) { qsToast('Lỗi: ' + e.message) }
    finally { if (alive.current) setBusy('') }
  }

  async function openImport(s) {
    if (openRef.current) return
    openRef.current = true
    setOpening(String(s.id))
    const ct = ctOf(s.id) || { phanLoai: 'ncc', ...s }
    try { if ((await openImportFor(ct, navigate)) !== false && alive.current) setDlg(false) } catch (e) { qsToast('Lỗi: ' + ((e && e.message) || 'không mở được trang nhập sản phẩm')) }
    finally { openRef.current = false; if (alive.current) setOpening('') }
  }

  const account = (s, u, off) => {
    const ten = accName(u), b = assignBrief(u), tat = s.dungSpDezon === false
    return (
      <div key={u.id} className="qsco-sa-u">
        <div className="qsco-sa-ut">
          <b title={ten}>{ten}</b>
          <span className="qsa-mail" title={u.username}>{u.username}{u.active ? '' : ' · đã khoá'}</span>
          {b ? <span className="qsa-mail qsco-sa-has" title={'Trong kho Dezon: ' + b.all + (tat ? '. Kho Dezon của công ty đang tắt nên chưa thấy sản phẩm nào' : '')}>
            <span>Trong kho Dezon: {b.ten}</span><i>{b.them}{tat ? ' (đang tắt)' : ''}</i></span>
            : <span className="qsa-mail">Chưa chỉ định</span>}
        </div>
        <button type="button" className="qsa-btn xs" disabled={off || !!opening} onClick={() => setAssignOf({ s, u })}
          title={'Chỉ định sản phẩm có sẵn ở kho Dezon cho tài khoản ' + (ten === u.username ? ten : ten + ' (' + u.username + ')')}>Chỉ định</button>
      </div>
    )
  }

  const icBtn = (icon, title, disabled, onClick, cls = '') => (
    <button type="button" className={'qsa-btn ghost xs qsco-sa-ic' + cls} disabled={disabled} title={title} aria-label={title} onClick={onClick}><QsIcon name={icon} size={14} /></button>
  )

  const row = s => {
    const [cls, label] = status(s)
    const users = s.taiKhoan || []
    const main = users.filter(u => u.role === 'admin')[0] || null
    const off = busy === String(s.id)
    const coSan = storeCount(s)
    const why = isPending(s) ? 'Đăng ký của nhà cung cấp này đang chờ duyệt, duyệt ở Quản lý công ty rồi nhập sản phẩm'
      : s.trangThaiDk === 'rejected' ? 'Đăng ký của nhà cung cấp này đã bị từ chối'
      : !s.active ? 'Nhà cung cấp đang bị khoá, bấm nút Mở khoá rồi nhập sản phẩm'
        : noImport(s.id) ? 'Nhà cung cấp này chưa bật phân hệ Nhập dữ liệu, bật ở Quản lý công ty rồi nhập sản phẩm' : ''
    return (
      <tr key={s.id} className={s.active || isPending(s) ? undefined : 'locked'}>
        <td><b>{s.ten}</b><span className="qsa-mail">{s.ma}</span></td>
        <td>{users.length ? users.map(u => account(s, u, off)) : <span className="qsa-st-lk">Chưa có tài khoản</span>}</td>
        <td className="r">{num((Number(s.soSp) || 0) + coSan)}{coSan > 0 ? <span className="qsco-sa-san" title="Sản phẩm có sẵn ở kho Dezon, chỉ xem: cộng các tài khoản, mỗi sản phẩm tính một lần">{num(coSan)} có sẵn</span> : null}{s.choDuyet > 0 ? <span className="qsco-sa-wait">{num(s.choDuyet)} chờ duyệt</span> : null}</td>
        <td><span className={`qsco-badge ${cls}`}>{label}</span></td>
        <td className="qsco-pf-a"><div className="qsa-act">
          <button type="button" className="qsa-btn xs" disabled={!!why || !!opening} title={why || 'Nhập sản phẩm của ' + s.ten} onClick={() => openImport(s)}>
            <QsIcon name="navImport" size={12} /> {opening === String(s.id) ? 'Đang mở…' : 'Nhập sản phẩm'}</button>
          {main ? icBtn('key', 'Đặt mật khẩu cho tài khoản ' + main.username, off, () => onResetPw(main, s.id)) : null}
          {/* đăng ký chờ duyệt / bị từ chối: chỉ mở bằng Duyệt ở Quản lý công ty */}
          {s.trangThaiDk === 'pending' || s.trangThaiDk === 'rejected' ? null
            : icBtn(s.active ? 'lock' : 'unlock', (s.active ? 'Khoá' : 'Mở khoá') + ' nhà cung cấp ' + s.ten, off, () => toggle(s))}
          {icBtn('trash', 'Xoá nhà cung cấp ' + s.ten + ' và toàn bộ dữ liệu', off || !!opening, () => remove(s), ' danger')}
        </div></td>
      </tr>
    )
  }

  return (
    <div className="qsco-pf-c qsco-sa">
      <div className="qsco-pf-h">
        <span className="qsa-card-ic"><QsIcon name="building" size={16} /></span>
        <div className="qsco-pf-t"><h3>Tài khoản nhà cung cấp <span className="qsco-cnt">{st.phase === 'ready' ? st.list.length : '…'}</span></h3>
          <i>Tạo tài khoản riêng, chỉ định sản phẩm có sẵn cho từng tài khoản hoặc nhập mới</i></div>
        <button type="button" className="qsa-btn blue sm" onClick={() => setDlg(true)}><QsIcon name="plus" size={13} /> Thêm nhà cung cấp</button>
      </div>
      {st.phase === 'loading' ? <div className="qsco-pf-st">Đang tải…</div>
        : st.phase === 'error' ? (
          <div className="qsco-pf-st"><span className="qsco-mx-err">Không tải được tài khoản nhà cung cấp: {st.err} <button type="button" className="qsa-btn xs" onClick={() => setN(x => x + 1)}>Thử lại</button></span></div>
        ) : st.list.length ? (
          <div className="qsco-pf-tw"><table className="qsa-tbl">
            <thead><tr><th>Nhà cung cấp</th><th>Tài khoản</th><th className="r">Sản phẩm</th><th>Trạng thái</th><th /></tr></thead>
            <tbody>{st.list.map(row)}</tbody>
          </table></div>
        ) : <div className="qsco-pf-st">Chưa có nhà cung cấp nào. Bấm <b>Thêm nhà cung cấp</b> để tạo tài khoản và chọn sản phẩm có sẵn của họ.</div>}
      {dlg ? <SupplierAccountDlg onClose={() => setDlg(false)} onCreated={changed} onImport={openImport} opening={!!opening} /> : null}
      {assignOf ? <SupplierAssignDlg key={assignOf.s.id + ':' + assignOf.u.id} supplier={assignOf.s} account={assignOf.u} onClose={() => setAssignOf(null)}
        onSaved={r => { const { s, u } = assignOf; setAssignOf(null); setSt(x => ({ ...x, list: patchAssign(x.list, s.id, u.id, r) })); changed(s.id) }} /> : null}
    </div>
  )
}
