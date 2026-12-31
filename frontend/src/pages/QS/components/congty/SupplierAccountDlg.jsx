import { useRef, useState } from 'react'
import * as api from '../../api/qsApi'
import { qsConfirm } from '../common/dialogs'
import QsIcon from '../common/QsIcon'
import AdmDlg from '../admin/AdmDlg'
import { slugMa, maCamErr } from './CongTyForm'
import { EMAIL_RE, unHead, unFull } from './PlaceUserDlg'
import { brandsOf, pruneBrands, withBrands } from '../../lib/supplierAssign'
import SupplierPick, { sameNames, useSupplierOptions } from './SupplierPick'

// như máy chủ (companies.sdtSai): chỉ số và + ( ) . - khoảng trắng, ít nhất 9 chữ số
const sdtSai = s => !/^[0-9+().\s-]+$/.test(s) || s.replace(/\D/g, '').length < 9
const USER_RE = /^[a-z0-9._-]{3,}$/   // như máy chủ (companies.reNccUser)
const USER0 = 'admin'
const STEPS = [['tk', 'Tài khoản', 'Tên, đăng nhập, sản phẩm có sẵn'], ['sp', 'Sản phẩm', 'Nhập thêm nếu cần']]

/* Hộp Thêm nhà cung cấp hai bước (Quản trị Dezon Pro, chỉ super): 1. tạo công ty loại 'ncc' kèm tài khoản Admin và
   chỉ định cho đúng tài khoản đó nhà cung cấp tương ứng trong kho Dezon (thấy ngay sản phẩm có sẵn, chỉ xem, không sao chép), 2. mời nhập thêm sản phẩm.
   onCreated(id công ty) gọi ngay khi máy chủ tạo xong; onImport(công ty) mở trang nhập; opening = đang mở trang nhập. */
export default function SupplierAccountDlg({ onClose, onCreated, onImport, opening }) {
  const [f, setF] = useState({ ten: '', username: USER0, hoTen: '', email: '', sdt: '', pw: '' })
  const [maGo, setMaGo] = useState(null)   // mã người dùng tự gõ; null = lấy theo tên
  const [show, setShow] = useState(false)
  const [busy, setBusy] = useState(false)
  const [tried, setTried] = useState(false)
  const [err, setErr] = useState('')
  const [made, setMade] = useState(null)   // {company, user, nhaCungCap, soChiDinh, thuongHieuNcc} sau khi tạo xong = bước 2
  const opts = useSupplierOptions()
  const [pick, setPick] = useState(null)   // nhà cung cấp ở kho Dezon người dùng tự chọn; null = chưa đụng tới, theo gợi ý từ tên
  const [thPick, setThPick] = useState({})   // giới hạn thương hiệu {"<nhà cung cấp>": ["<thương hiệu>"]}; thiếu khoá = mọi thương hiệu
  const sending = useRef(false)
  const madeAt = useRef(0)
  const set = (k, v) => setF(s => ({ ...s, [k]: v }))

  const ten = f.ten.trim()
  const chon = pick || sameNames(opts.list, ten)
  const brands = pruneBrands(thPick, chon)
  // chuẩn hoá hai lần: cắt 32 ký tự có thể để lại dấu '-' ở cuối, máy chủ chuẩn hoá mã gửi lên lần nữa sẽ bỏ dấu đó nên đuôi tên đăng nhập lệch mã
  const ma = slugMa(slugMa(maGo === null ? ten : maGo))
  const full = unFull(f.username, ma).toLowerCase()
  const em = f.email.trim().toLowerCase(), sdt = f.sdt.trim()
  const bad = {
    ten: ten ? '' : 'Chưa nhập tên nhà cung cấp',
    ma: ma ? maCamErr(ma) : ten || maGo !== null ? 'Mã cần có ít nhất một chữ cái không dấu hoặc chữ số' : 'Chưa có mã nhà cung cấp',
    username: !unHead(f.username, ma).trim() ? 'Chưa nhập tên đăng nhập' : USER_RE.test(full) ? '' : 'Tên đăng nhập chỉ gồm chữ không dấu, số và . _ -, từ 3 ký tự',
    pw: f.pw.length < 4 ? 'Mật khẩu tối thiểu 4 ký tự' : '',
    email: em && !EMAIL_RE.test(em) ? 'Email không hợp lệ' : '',
    sdt: sdt && sdtSai(sdt) ? 'Số điện thoại không hợp lệ' : '',
  }
  const dirty = !!(ten || maGo || f.hoTen.trim() || em || sdt || f.pw || pick || Object.keys(thPick).length || f.username.trim() !== USER0)

  async function close() {
    if (sending.current) return
    if (!made && dirty && !(await qsConfirm({ title: 'Bỏ nhà cung cấp đang nhập?', note: 'Các thông tin vừa nhập sẽ mất.', ok: 'Bỏ', nguyHiem: true }))) return
    onClose()
  }

  async function save() {
    if (sending.current) return
    setTried(true); setErr('')
    if (Object.keys(bad).some(k => bad[k])) return
    sending.current = true
    setBusy(true)
    try {
      const r = await api.createSupplierAccount({ ten, ma, username: full, hoTen: f.hoTen.trim(), email: em, sdt, password: f.pw, ...(chon.length ? { nhaCungCap: chon } : {}), ...(chon.length && Object.keys(brands).length ? { thuongHieuNcc: brands } : {}) })
      madeAt.current = Date.now()
      setMade({ company: r.company, user: r.user || {}, nhaCungCap: r.nhaCungCap || [], soChiDinh: Number(r.soChiDinh) || 0, thuongHieuNcc: brandsOf(r) })
      set('pw', '')
      onCreated(r.company.id)
    } catch (e) { setErr(e.message) }
    finally { sending.current = false; setBusy(false) }
  }
  // Bấm đúp "Tạo tài khoản" không được rơi vào nút "Nhập sản phẩm" vừa hiện cùng chỗ
  const goImport = e => { if (e.detail > 1 || Date.now() - madeAt.current < 400) return; onImport(made.company) }

  const at = made ? 1 : 0
  const coSan = made ? made.soChiDinh : 0
  const fErr = k => (tried && bad[k] ? <i className="qsco-ferr">{bad[k]}</i> : null)
  const fCls = k => `qsco-f${tried && bad[k] ? ' bad' : ''}`
  const inp = (k, more) => <input value={f[k]} disabled={busy} autoComplete="off" onChange={e => set(k, e.target.value)} {...more} />
  return (
    <AdmDlg icon="building" title="Thêm nhà cung cấp" wide className="qsco-dlg" onClose={close}>
      <div className="qsco-wz">
        <aside className="qsco-wz-side">
          <ol className="qsco-steps qsco-sa-steps">
            {STEPS.map((s, i) => (
              <li key={s[0]}>
                <div className={`qsco-step${i === at ? ' on' : ''}${i < at ? ' done' : ''}`} aria-current={i === at ? 'step' : undefined}>
                  <span className="qsco-step-n">{i < at ? <QsIcon name="check" size={13} /> : i + 1}</span>
                  <span className="qsco-step-t"><b>{s[1]}</b><i>{s[2]}</i></span>
                </div>
              </li>
            ))}
          </ol>
        </aside>
        {made ? (
          <section className="qsco-wz-main">
            <div className="qsco-sec-h"><h4>Sản phẩm</h4><p>{coSan ? 'Tài khoản vừa tạo đã có sản phẩm để xem, nhập thêm sản phẩm khác nếu cần.' : 'Nhập sản phẩm của nhà cung cấp vào kho riêng của họ.'}</p></div>
            <div className="qsco-sa-done" role="status">
              <QsIcon name="check" size={18} />
              <div>Đã tạo tài khoản <b>{made.user.username}</b>. {coSan
                ? <>Tài khoản này đã thấy <b>{coSan.toLocaleString('vi-VN')}</b> sản phẩm có sẵn ở kho Dezon (chỉ xem).</>
                : <>Kho sản phẩm của <b>{made.company.ten}</b> đang trống.</>}
                <p>{coSan ? 'Tài khoản thêm sau vào ' + made.company.ten + ' phải chỉ định riêng. Có thể nhập thêm sản phẩm khác vào kho riêng của họ. ' : ''}Sản phẩm nhập vào ở trạng thái Chưa duyệt, chỉ vào kho Dezon khi bạn duyệt.</p></div>
            </div>
            <div className="qsco-pu-ctx">
              <span><i>Nhà cung cấp</i><b>{made.company.ten}</b></span>
              <span><i>Mã</i><b>{made.company.ma}</b></span>
              <span><i>Tên đăng nhập</i><b>{made.user.username}</b></span>
              {made.nhaCungCap.length ? <span><i>Chỉ định trong kho Dezon</i><b>{withBrands(made.nhaCungCap, made.thuongHieuNcc).join(', ')}</b></span> : null}
            </div>
          </section>
        ) : (
          <section className="qsco-wz-main">
            <div className="qsco-sec-h"><h4>Tài khoản</h4><p>Nhà cung cấp có kho sản phẩm riêng, một tài khoản Admin để đăng nhập; sản phẩm có sẵn chỉ định cho đúng tài khoản này.</p></div>
            <div className="qsco-form">
              <div className={fCls('ten')}>
                <label><span>Tên nhà cung cấp<em className="qsco-req">*</em></span></label>
                {inp('ten', { autoFocus: true, placeholder: 'vd: LYK', 'aria-label': 'Tên nhà cung cấp' })}
                {fErr('ten')}
              </div>
              <div className={fCls('ma')}>
                <label><span>Mã<em className="qsco-req">*</em></span><i className="qsco-fhint">Tự lấy theo tên, sửa được</i></label>
                <input value={maGo === null ? ma : maGo} disabled={busy} autoComplete="off" placeholder="vd: lyk" aria-label="Mã nhà cung cấp"
                  onChange={e => setMaGo(e.target.value)} onBlur={() => { if (maGo !== null) setMaGo(slugMa(maGo) || null) }} />
                {fErr('ma')}
              </div>
              <div className={fCls('username')}>
                <label><span>Tên đăng nhập<em className="qsco-req">*</em></span>{ma ? <i className="qsco-fhint">Đuôi .{ma} tự thêm</i> : null}</label>
                <div className="qsa-um2-un">
                  {inp('username', { placeholder: 'vd: admin', 'aria-label': 'Tên đăng nhập', onBlur: () => set('username', unHead(f.username, ma).trim()) })}
                  <span className="qsa-um2-suf" title={ma ? 'Mã nhà cung cấp: ' + ma : 'Đuôi lấy theo mã nhà cung cấp'}>.{ma || 'mã'}</span>
                </div>
                {ma && full ? <i className="qsa-f-hint">Tên đăng nhập sẽ là <b>{full}</b></i> : null}
                {fErr('username')}
              </div>
              <div className={fCls('pw')}>
                <label><span>Mật khẩu<em className="qsco-req">*</em></span><i className="qsco-fhint">Tối thiểu 4 ký tự</i></label>
                <div className="qsco-pass">
                  {inp('pw', { type: show ? 'text' : 'password', placeholder: '••••', autoComplete: 'new-password', 'aria-label': 'Mật khẩu' })}
                  <button type="button" className="qsco-pass-b" title={show ? 'Ẩn mật khẩu' : 'Hiện mật khẩu'} aria-label={show ? 'Ẩn mật khẩu' : 'Hiện mật khẩu'}
                    onClick={() => setShow(s => !s)}><QsIcon name="eye" size={14} /></button>
                </div>
                {fErr('pw')}
              </div>
              <div className="qsco-f wide qsco-sa-sp">
                <label><span>Sản phẩm có sẵn chỉ định cho tài khoản này</span><i className="qsco-fhint">Có thể để trống</i></label>
                <SupplierPick opts={opts} value={chon} onChange={setPick} brands={brands} onBrands={setThPick} ten={ten} cho="tài khoản vừa tạo" suggested={!pick && !Object.keys(thPick).length} disabled={busy}
                  failNote="Vẫn tạo được tài khoản, chỉ định sau bằng nút Chỉ định cạnh tài khoản" />
              </div>
              <div className="qsco-f">
                <label><span>Họ tên người dùng</span><i className="qsco-fhint">Có thể để trống</i></label>
                {inp('hoTen', { placeholder: ten || 'Nguyễn Văn A', 'aria-label': 'Họ tên người dùng' })}
              </div>
              <div className={fCls('email')}>
                <label><span>Email</span><i className="qsco-fhint">Có thể để trống</i></label>
                {inp('email', { type: 'email', placeholder: 'vd: lienhe@lyk.vn', 'aria-label': 'Email' })}
                {fErr('email')}
              </div>
              <div className={fCls('sdt')}>
                <label><span>Số điện thoại</span><i className="qsco-fhint">Có thể để trống</i></label>
                {inp('sdt', { placeholder: 'vd: 0901 234 567', 'aria-label': 'Số điện thoại' })}
                {fErr('sdt')}
              </div>
            </div>
          </section>
        )}
      </div>
      <div className="qsco-f-btn">
        <span className="qsco-f-step">Bước {at + 1} / {STEPS.length}</span>
        {err ? <span className="qsco-ferr qsco-rd-err" role="alert">{err}</span> : <span className="qsco-f-sp" />}
        {made ? <>
          <button key="later" type="button" className="qsa-btn sm" disabled={opening} onClick={close}>{coSan ? 'Xong' : 'Để sau'}</button>
          <button key="import" type="button" className="qsa-btn blue" disabled={opening} onClick={goImport}><QsIcon name="navImport" size={15} /> {opening ? 'Đang mở…' : (coSan ? 'Nhập thêm sản phẩm của ' : 'Nhập sản phẩm của ') + made.company.ten}</button>
        </> : <>
          <button key="cancel" type="button" className="qsa-btn sm" disabled={busy} onClick={close}>Huỷ</button>
          <button key="save" type="button" className="qsa-btn blue" disabled={busy} onClick={save}>{busy ? 'Đang tạo…' : 'Tạo tài khoản'}</button>
        </>}
      </div>
    </AdmDlg>
  )
}
