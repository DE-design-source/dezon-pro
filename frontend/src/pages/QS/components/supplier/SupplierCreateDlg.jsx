import { useEffect, useId, useRef, useState } from 'react'
import Icon from '../../../../components/ui/Icon'
import { MrootPortal } from '../common/Mroot'
import { qsConfirm } from '../common/dialogs'
import { qbNorm_ } from '../../lib/format.js'
import { mediaUrl, uploadRaw, DOC_MAX_MB } from '../../api/files'
import { LOAI_NCC, LIEN_HE, FILE_KEYS, s_, loaiOf_, normUrl_, isHttp_, hrefOf_, isDezon_, arr_, tags_ } from './nccFields'
import '../common/common.css'
import './supplier.css'

/* Hộp "Tạo nhà cung cấp" / "Sửa thông tin nhà cung cấp" (phiếu IT #122, #123): các trường như hồ sơ nhà cung cấp trên Lark -
   tên (bắt buộc, không trùng), tên công ty, loại tài khoản (Supplier / Thương hiệu), giới thiệu, ngành hàng (nhiều thẻ),
   catalogue / chính sách hợp tác / báo giá sản phẩm (tệp hoặc link), địa chỉ, link Google Maps, website, link dezon.vn, ghi chú,
   thông tin liên hệ (họ tên, email, số điện thoại); logo (chỉ khi tạo).
   Props: open, onClose(), onSave({ten, info, logoFile}) -> Promise<bool> (true thì đóng),
   exists: hàm (ten) => bool hoặc danh sách tên đã có (so bỏ dấu, không phân biệt hoa thường) - chỉ khi tạo,
   init: hồ sơ đang có (có init = sửa, tên không đổi được; info gửi đủ khoá để xoá được ô), ten: tên khi sửa,
   lhOff: ẩn và không gửi trường liên hệ (N21 cấp 4), sugg: gợi ý ngành hàng. */
const TEXT_KEYS = ['tenCongTy', 'gioiThieu', 'xuatXu', 'diaChi', 'mapLink', 'website', 'linkDezon', 'ghiChu', 'lienHeTen', 'email', 'dienThoai']
const URL_KEYS = ['mapLink', 'website', 'linkDezon']
const EMPTY = { ten: '', loai: '', nganhHang: [], catalogue: [], chinhSach: [], baoGia: [], ...Object.fromEntries(TEXT_KEYS.map(k => [k, ''])) }
const key_ = v => qbNorm_(s_(v)).replace(/\s+/g, ' ')

function isDup(exists, ten) {
  const k = key_(ten)
  if (!k || !exists) return false
  if (typeof exists === 'function') return !!exists(s_(ten))
  for (const x of exists) if (key_(x) === k) return true
  return false
}
function fromInit(init, ten) {
  const d = init || {}
  const o = { ...EMPTY, ten: s_(ten) }
  TEXT_KEYS.forEach(k => { o[k] = s_(d[k]) })
  o.loai = loaiOf_(d)
  o.nganhHang = tags_(d.nganhHang)
  FILE_KEYS.forEach(k => { o[k] = arr_(d[k]) })
  return o
}

/* Ngành hàng: nhiều thẻ; Enter / dấu phẩy để thêm, Backspace ở ô trống bỏ thẻ cuối */
function TagsField({ id, value, onChange, sugg, disabled }) {
  const [t, setT] = useState('')
  const lid = id + 'dl'
  const add = raw => {
    const nw = String(raw).split(/[,;\n]/).map(s_).filter(Boolean)
    if (!nw.length) return
    const out = [...value]
    nw.forEach(x => { if (!out.some(y => key_(y) === key_(x))) out.push(x) })
    onChange(out); setT('')
  }
  return (
    <div className={'qs-sup-cd-tags' + (disabled ? ' off' : '')}>
      {value.map(x => (
        <span key={x} className="tg">{x}<button type="button" disabled={disabled} title={'Bỏ ngành ' + x} aria-label={'Bỏ ngành ' + x} onClick={() => onChange(value.filter(y => y !== x))}>✕</button></span>
      ))}
      <input id={id} value={t} list={lid} disabled={disabled} placeholder={value.length ? '' : 'VD: Đèn chiếu sáng (Enter để thêm)'}
        onChange={e => { const v = e.target.value; if (/[,;]/.test(v)) add(v); else setT(v) }}
        onBlur={() => add(t)}
        onKeyDown={e => {
          if (e.key === 'Enter' && !e.nativeEvent.isComposing) { e.preventDefault(); add(t) } else if (e.key === 'Backspace' && !t && value.length) onChange(value.slice(0, -1))
        }} />
      <datalist id={lid}>{(sugg || []).filter(x => !value.some(y => key_(y) === key_(x))).map(x => <option key={x} value={x} />)}</datalist>
    </div>
  )
}

/* Tệp đính kèm: tải nhiều file (lưu kho file QS) hoặc dán link; mỗi mục {url, name, at} */
function FilesField({ id, value, onChange, accept, disabled, onBusy, onErr }) {
  const ref = useRef(null)
  const [lk, setLk] = useState('')
  const [up, setUp] = useState(0)
  const cur = useRef(value)
  cur.current = value
  async function pick(files) {
    const ok = [...(files || [])].filter(f => f && f.size > 0)
    if (!ok.length) return
    setUp(n => n + ok.length); onBusy(1)
    const added = []
    for (const f of ok) {
      try { const r = await uploadRaw(f); if (r && r.url) added.push({ url: r.url, name: f.name, at: new Date().toISOString() }); else onErr('Tải "' + f.name + '" lỗi: máy chủ không trả đường dẫn') } catch (e) { onErr('Tải "' + f.name + '" lỗi: ' + ((e && e.message) || e)) }
      setUp(n => n - 1)
    }
    onBusy(-1)
    if (added.length) onChange([...cur.current, ...added])
  }
  function addLink() {
    const u = normUrl_(lk)
    if (u.length <= 8) return
    if (!cur.current.some(x => x.url === u)) {
      let nm = ''
      try { nm = decodeURIComponent(new URL(u).pathname.split('/').filter(Boolean).pop() || '') } catch (e) { /* link lạ: lấy tên miền */ }
      if (!/\.\w{2,4}$/.test(nm)) { try { nm = new URL(u).hostname.replace(/^www\./, '') } catch (e) { nm = 'Link' } }
      onChange([...cur.current, { url: u, name: nm, at: new Date().toISOString() }])
    }
    setLk('')
  }
  return (
    <div className="qs-sup-cd-files">
      {value.length > 0 && (
        <div className="ls">
          {value.map((x, j) => {
            const img = /\.(png|jpe?g|webp|gif|svg)$/i.test(s_(x.url).split(/[?#]/)[0])
            return (
              <span key={x.url + j} className="it">
                {img ? <img src={mediaUrl(x.url)} alt="" /> : <Icon name={isHttp_(x.url) ? 'link' : 'file'} size={13} />}
                <a href={isHttp_(x.url) ? hrefOf_(x.url) : mediaUrl(x.url)} target="_blank" rel="noopener noreferrer" title={x.name}>{x.name || x.url}</a>
                <button type="button" disabled={disabled} title={'Bỏ ' + (x.name || 'tệp')} aria-label={'Bỏ ' + (x.name || 'tệp')} onClick={() => onChange(value.filter((y, i) => i !== j))}>✕</button>
              </span>
            )
          })}
        </div>
      )}
      <div className="row">
        <input ref={ref} type="file" multiple accept={accept} hidden onChange={e => { pick(e.target.files); e.target.value = '' }} />
        <button type="button" className="qsc-btn" disabled={disabled} onClick={() => ref.current && ref.current.click()}>
          <Icon name={up ? 'refresh' : 'upload'} size={13} />{up ? 'Đang tải ' + up + ' tệp…' : 'Tải tệp'}
        </button>
        <input id={id} value={lk} disabled={disabled} inputMode="url" placeholder="hoặc dán link (Google Drive, website…) rồi Enter"
          onChange={e => setLk(e.target.value)} onBlur={addLink}
          onKeyDown={e => { if (e.key === 'Enter' && !e.nativeEvent.isComposing) { e.preventDefault(); addLink() } }} />
      </div>
    </div>
  )
}

export default function SupplierCreateDlg({ open, onClose, onSave, exists, init, ten: tenSua, lhOff, sugg }) {
  const sua = !!init
  const [f, setF] = useState(EMPTY)
  const [f0, setF0] = useState(EMPTY)
  const [logo, setLogo] = useState(null)   // {file, url}
  const [err, setErr] = useState('')
  const [busy, setBusy] = useState(false)
  const [upN, setUpN] = useState(0)         // số ô đang tải tệp
  const uid = useId()
  const tenRef = useRef(null)
  const fileRef = useRef(null)
  const askRef = useRef(false)
  const liveRef = useRef(true)

  useEffect(() => { liveRef.current = true; return () => { liveRef.current = false } }, [])
  useEffect(() => {
    if (!open) return
    const o = sua ? fromInit(init, tenSua) : EMPTY
    setF(o); setF0(o); setLogo(null); setErr(''); setBusy(false); setUpN(0)
    const t = setTimeout(() => { if (tenRef.current && !sua) tenRef.current.focus() }, 40)
    return () => clearTimeout(t)
  }, [open]) // eslint-disable-line react-hooks/exhaustive-deps
  useEffect(() => () => { if (logo) URL.revokeObjectURL(logo.url) }, [logo])

  const dup = !sua && isDup(exists, f.ten)
  const dirty = JSON.stringify(f) !== JSON.stringify(f0) || !!logo

  async function close() {
    if (busy || askRef.current) return
    if (dirty) {
      askRef.current = true
      const ok = await qsConfirm({ title: sua ? 'Bỏ các thay đổi?' : 'Bỏ nhà cung cấp đang tạo?', note: 'Thông tin vừa nhập sẽ không được lưu.', ok: 'Bỏ', huy: 'Tiếp tục nhập', nguyHiem: true })
      askRef.current = false
      if (!ok) return
    }
    onClose()
  }
  const closeRef = useRef(close)
  closeRef.current = close
  useEffect(() => {
    if (!open) return
    const esc = e => { if (e.key === 'Escape' && !askRef.current) { e.preventDefault(); closeRef.current() } }
    document.addEventListener('keydown', esc)
    return () => document.removeEventListener('keydown', esc)
  }, [open])

  function pick(e) {
    const file = e.target.files && e.target.files[0]
    e.target.value = ''
    if (!file) return
    if (!/^image\//.test(file.type)) { setErr('Logo chỉ nhận file ảnh (png, jpg, svg, webp…).'); return }
    setErr('')
    setLogo({ file, url: URL.createObjectURL(file) })
  }

  async function submit() {
    if (busy) return
    if (upN > 0) { setErr('Chờ tải tệp xong rồi lưu.'); return }
    const ten = sua ? s_(tenSua) : s_(f.ten)
    if (!ten) { setErr('Vui lòng nhập tên nhà cung cấp.'); if (tenRef.current) tenRef.current.focus(); return }
    if (dup) { if (tenRef.current) tenRef.current.focus(); return }
    const em = s_(f.email)
    if (!lhOff && em && !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(em)) { setErr('Email liên hệ chưa đúng dạng (vd ten@congty.vn).'); return }
    if (s_(f.linkDezon) && !isDezon_(f.linkDezon)) { setErr('Link dezon.vn phải là một trang trên dezon.vn (vd https://shop.dezon.vn/…).'); return }
    const info = {}
    TEXT_KEYS.forEach(k => { if (!(lhOff && LIEN_HE.includes(k))) info[k] = URL_KEYS.includes(k) ? normUrl_(f[k]) : s_(f[k]) })
    info.loai = f.loai
    info.nganhHang = f.nganhHang
    FILE_KEYS.forEach(k => { info[k] = f[k] })
    // Tạo mới: bỏ mảng rỗng (tên trùng hồ sơ cũ thì không xoá catalogue / tệp đang có)
    if (!sua) ['nganhHang', ...FILE_KEYS].forEach(k => { if (!info[k].length) delete info[k] })
    setErr(''); setBusy(true)
    let ok = false
    try { ok = !!(await onSave({ ten, info, logoFile: logo ? logo.file : null })) } catch (e) {
      if (liveRef.current) setErr('Không lưu được: ' + ((e && e.message) || e))
    }
    if (!liveRef.current) return
    setBusy(false)
    if (ok) onClose()
  }

  if (!open) return null
  const set = k => e => { setF({ ...f, [k]: e.target.value }); if (err) setErr('') }
  const put = k => v => { setF(x => ({ ...x, [k]: v })); if (err) setErr('') }
  const enter = e => { if (e.key === 'Enter' && !e.nativeEvent.isComposing) { e.preventDefault(); submit() } }
  const onBusy = d => setUpN(n => n + d)
  const inp = (k, label, ph, type) => (
    <div className="qs-sup-cd-f">
      <label htmlFor={uid + k}>{label}</label>
      <input id={uid + k} type={type || 'text'} value={f[k]} placeholder={ph || ''} disabled={busy} onChange={set(k)} onKeyDown={enter} />
    </div>
  )
  const files = (k, label, accept) => (
    <div className="qs-sup-cd-f">
      <label htmlFor={uid + k}>{label}</label>
      <FilesField id={uid + k} value={f[k]} onChange={put(k)} accept={accept} disabled={busy} onBusy={onBusy} onErr={setErr} />
    </div>
  )
  const DOC = '.pdf,.xlsx,.xls,.ppt,.pptx,.doc,.docx,image/*'

  return (
    <MrootPortal>
      <div className="qsc-ov" onClick={e => { if (e.target === e.currentTarget) close() }}>
        <div className="qsc-dlg qs-sup-cd" role="dialog" aria-modal="true" aria-labelledby={uid + 'h'}>
          <div className="qs-sup-cd-h">
            <span className="ic"><Icon name="building" size={16} /></span>
            <h3 id={uid + 'h'}>{sua ? 'Sửa thông tin ' + tenSua : 'Tạo nhà cung cấp'}</h3>
            <button type="button" className="qsc-x" title="Đóng hộp nhà cung cấp" aria-label="Đóng hộp nhà cung cấp" disabled={busy} onClick={close}>✕</button>
          </div>
          <div className="qs-sup-cd-b">
            <div className="qs-sup-cd-cols">
            <div className="qs-sup-cd-side">
              {!sua && (
                <div className="qs-sup-cd-logo">
                  <button type="button" className={'qs-sup-cd-lbox' + (logo ? ' has' : '')} disabled={busy}
                    title={logo ? 'Đổi logo' : 'Chọn ảnh logo'} aria-label={logo ? 'Đổi logo' : 'Chọn ảnh logo'}
                    onClick={() => fileRef.current && fileRef.current.click()}>
                    {logo ? <img src={logo.url} alt="Logo xem trước" /> : <><Icon name="upload" size={18} /><span>Logo</span></>}
                  </button>
                  {logo
                    ? <button type="button" className="qs-sup-cd-lrm" disabled={busy} onClick={() => setLogo(null)}>Bỏ logo</button>
                    : <small>Tuỳ chọn</small>}
                  <input ref={fileRef} type="file" accept="image/*" hidden onChange={pick} />
                </div>
              )}
              <div className="qs-sup-cd-f">
                <label id={uid + 'loai'}>Loại tài khoản</label>
                <div className="qs-sup-cd-loai" role="radiogroup" aria-labelledby={uid + 'loai'}>
                  {LOAI_NCC.map(r => (
                    <button type="button" key={r[0]} role="radio" aria-checked={f.loai === r[0]} disabled={busy}
                      className={(f.loai === r[0] ? 'on ' : '') + (r[0] === 'Brand' ? 'b' : 's')}
                      title={r[0] === 'Brand' ? 'Thương hiệu (Brand): chủ thương hiệu sản phẩm' : 'Supplier: nhà cung cấp / phân phối'}
                      onClick={() => put('loai')(f.loai === r[0] ? '' : r[0])}>{r[1]}</button>
                  ))}
                </div>
                <div className="qs-sup-cd-hint">Phân loại như dữ liệu trên dezon.vn. Bấm lại để bỏ chọn.</div>
              </div>
              {!lhOff && (
                <fieldset className="qs-sup-cd-grp">
                  <legend>Thông tin liên hệ</legend>
                  {inp('lienHeTen', 'Họ & tên', 'Người liên hệ')}
                  {inp('email', 'Email', 'ten@congty.vn', 'email')}
                  {inp('dienThoai', 'Số điện thoại', '', 'tel')}
                </fieldset>
              )}
              {inp('xuatXu', 'Xuất xứ', 'VD: Đức, Việt Nam')}
              <div className="qs-sup-cd-f">
                <label htmlFor={uid + 'linkDezon'}>Link dezon.vn</label>
                <input id={uid + 'linkDezon'} type="url" value={f.linkDezon} placeholder="https://shop.dezon.vn/…" disabled={busy} onChange={set('linkDezon')} onKeyDown={enter} />
                <div className="qs-sup-cd-hint">Trang nhà cung cấp / thương hiệu trên dezon.vn.</div>
              </div>
            </div>
            <div className="qs-sup-cd-main">
              <div className={'qs-sup-cd-f' + (dup ? ' bad' : '')}>
                <label htmlFor={uid + 'ten'}>Tên nhà cung cấp {sua ? null : <em>*</em>}</label>
                <input id={uid + 'ten'} ref={tenRef} value={sua ? tenSua : f.ten} maxLength={120} disabled={busy || sua} autoComplete="off"
                  placeholder="VD: TOTO, Dulux, Daikin" aria-invalid={dup || undefined} onChange={set('ten')} onKeyDown={enter} />
                {dup
                  ? <div className="qs-sup-cd-msg">Đã có nhà cung cấp này</div>
                  : <div className="qs-sup-cd-hint">{sua ? 'Tên trùng với thương hiệu sản phẩm nên không đổi ở đây.' : 'Tên trùng với thương hiệu của sản phẩm thì sản phẩm sẽ hiện ở nhà cung cấp này.'}</div>}
              </div>
              {inp('tenCongTy', 'Tên công ty', 'VD: Công ty TNHH …')}
              <div className="qs-sup-cd-f">
                <label htmlFor={uid + 'gt'}>Giới thiệu</label>
                <textarea id={uid + 'gt'} className="gt" rows={7} value={f.gioiThieu} disabled={busy}
                  placeholder="Công ty, thương hiệu, sản phẩm chính, thế mạnh…" onChange={set('gioiThieu')} />
              </div>
              <div className="qs-sup-cd-f">
                <label htmlFor={uid + 'ng'}>Ngành hàng</label>
                <TagsField id={uid + 'ng'} value={f.nganhHang} onChange={put('nganhHang')} sugg={sugg} disabled={busy} />
              </div>
              {files('catalogue', 'Catalogue', DOC)}
              {!lhOff && inp('diaChi', 'Địa chỉ công ty', '')}
              {!lhOff && inp('mapLink', 'Link Google Maps', 'https://maps.google.com/…', 'url')}
              {files('chinhSach', 'Chính sách hợp tác', DOC)}
              {files('baoGia', 'Báo giá sản phẩm', DOC)}
              {inp('website', 'Link web nhà cung ứng', 'https://…', 'url')}
              <div className="qs-sup-cd-f">
                <label htmlFor={uid + 'gc'}>Ghi chú</label>
                <textarea id={uid + 'gc'} className="sm" rows={2} value={f.ghiChu} disabled={busy} placeholder="VD: Đã có báo giá" onChange={set('ghiChu')} />
              </div>
              <div className="qs-sup-cd-hint">Tệp tối đa {DOC_MAX_MB}MB, nặng hơn thì dán link.</div>
            </div>
            </div>
            {err ? <div className="qs-sup-cd-err" role="alert">{err}</div> : null}
          </div>
          <div className="qs-sup-cd-ft">
            <button type="button" className="qsc-btn" disabled={busy} onClick={close}>Huỷ</button>
            <button type="button" className="qsc-btn blue" disabled={busy || dup || upN > 0} onClick={submit}>
              <Icon name={busy ? 'refresh' : 'check'} size={14} />{busy ? 'Đang lưu…' : sua ? 'Lưu thông tin' : 'Tạo nhà cung cấp'}
            </button>
          </div>
        </div>
      </div>
    </MrootPortal>
  )
}
