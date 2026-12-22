import { memo, useEffect, useRef, useState } from 'react'
import QsIcon from '../common/QsIcon'
import { qsToast, qsConfirm, qsAsk } from '../common/dialogs'
import { coSpec_, specNganh_, CB_NG } from '../../lib/productFields'
import { ctCbHm_ } from '../../lib/tree'
import { ngSp_ } from './importLogic'
import { mediaUrl, templateUrl } from '../../api/files'
import { useImp, impSet } from './importStore'
import { viewAsNcc_ } from '../../state/store'
import GhiPicker from './GhiPicker'
import { impUploadFiles_, pickFiles_ } from './imgUpload'
import { impParseFile_, impVsCheck_, impSpec_, impImgs_, impCommitBulk_, impRemoveRows_, impThieu_ } from './importActions'
import DbCard from './DbCard'
import { impDeny, impHideLabel } from '../products/list/spItems'
import { docName_ } from './DocField'
import { docList_, docExt_ } from '../../lib/productFields'
import { safeUrl_, qbNorm_ } from '../../lib/format'
import { uploadRaw, DOC_MAX_MB } from '../../api/files'
import { upBusy_ } from './importStore'

/* Thẻ "Nhập hàng loạt từ file" + bảng xem trước (port renderImport phần file mẫu, sonTplBtn_, impPick, impShow, impRow_, impEdit,
   impRerow_, impVsSummary_, impImgCell2_, impPickMain / impPickMore / impDelImg, impCommit — PUB/nhap.js:702-719, 851-861, 1147-1296).
   Ô bảng sửa thẳng p._raw như bản gốc (contenteditable), dòng chỉ vẽ lại khi rời ô HẠNG MỤC. */
/* Máy chủ API khác nguồn nên trình duyệt bỏ qua thuộc tính download, mà mẫu đèn không có Content-Disposition (tải về thành
   "mau-nhap-hang-loat.xlsx") -> tải blob rồi lưu đúng tên bản gốc (PUB/nhap.js:855-859). Lỗi thì báo, không im lặng. */
async function dlTpl_(e, name) {
  e.preventDefault()
  const url = e.currentTarget.href
  try {
    const r = await fetch(url)
    if (!r.ok) throw new Error('HTTP ' + r.status)
    const u = URL.createObjectURL(await r.blob())
    const a = document.createElement('a')
    a.href = u; a.download = name; document.body.appendChild(a); a.click(); a.remove()
    setTimeout(() => URL.revokeObjectURL(u), 1500)
  } catch (err) { qsToast('Lỗi tải file mẫu: ' + (err.message || err)) }
}
function TplBtn({ loai, hmVal, specs }) {
  if (loai === 'vs') return <a className="qsi-btn qsi-sm" href={templateUrl('vs')} download="Mau-nhap-thiet-bi-ve-sinh-DezonQS.xlsx" onClick={e => dlTpl_(e, 'Mau-nhap-thiet-bi-ve-sinh-DezonQS.xlsx')}><QsIcon name="download" size={14} /> Tải file mẫu thiết bị vệ sinh</a>
  if (loai === CB_NG) {
    // CB - tủ điện (route /product-templates/cb-tu-dien): đã chọn hạng mục CB ở form -> file chỉ của hạng mục đó, chưa chọn -> cả 2 hạng mục CB
    const CT = specs && specs.CT_SPEC, hm0 = CT ? (CT.chuanHM(hmVal) || '') : '', hm = hm0 && ctCbHm_(hm0) ? hm0 : ''
    const ten = 'Mau-nhap-cb-tu-dien' + (hm ? '-' + qbNorm_(hm).replace(/[^a-z0-9]+/g, '-').replace(/^-|-$/g, '') : '') + '-DezonQS.xlsx'
    return <a className="qsi-btn qsi-sm" href={templateUrl(CB_NG, hm)} download={ten} onClick={e => dlTpl_(e, ten)} title={hm ? 'File mẫu chỉ gồm thông số của hạng mục ' + hm : '1 file cho thiết bị đóng cắt và tủ điện — cột HẠNG MỤC quyết định bộ thông số'}><QsIcon name="download" size={14} /> Tải file mẫu CB - tủ điện{hm ? ' · ' + hm : ''}</a>
  }
  if (loai === 'ct') return <a className="qsi-btn qsi-sm" href={templateUrl('ct')} download="Mau-nhap-cong-tac-o-cam-DezonQS.xlsx" onClick={e => dlTpl_(e, 'Mau-nhap-cong-tac-o-cam-DezonQS.xlsx')} title="1 file cho cả ổ cắm và công tắc — cột HẠNG MỤC quyết định bộ thông số. CB / tủ điện: chọn ngành CB - tủ điện"><QsIcon name="download" size={14} /> Tải file mẫu công tắc - ổ cắm</a>
  if (loai === 'dl') return <a className="qsi-btn qsi-sm" href={templateUrl('dl')} download="Mau-nhap-dien-lanh-DezonQS.xlsx" onClick={e => dlTpl_(e, 'Mau-nhap-dien-lanh-DezonQS.xlsx')} title="1 file cho điều hoà, vật tư lắp đặt và thông gió — cột HẠNG MỤC quyết định bộ thông số"><QsIcon name="download" size={14} /> Tải file mẫu điện lạnh</a>
  if (loai === 'gach') return <a className="qsi-btn qsi-sm" href={templateUrl('gach')} download="Mau-nhap-gach-DezonQS.xlsx" onClick={e => dlTpl_(e, 'Mau-nhap-gach-DezonQS.xlsx')} title="1 file cho mọi hạng mục gạch — cột HẠNG MỤC: Gạch lát nền / ốp tường / ngoài trời / trang trí"><QsIcon name="download" size={14} /> Tải file mẫu gạch ốp lát</a>
  if (loai === 'cua') return <a className="qsi-btn qsi-sm" href={templateUrl('cua')} download="Mau-nhap-cua-noi-that-DezonQS.xlsx" onClick={e => dlTpl_(e, 'Mau-nhap-cua-noi-that-DezonQS.xlsx')} title="1 file cho cửa và phụ kiện cửa — cột HẠNG MỤC: Cửa nội thất / Phụ kiện cửa (file mẫu An Cường 2 sheet cũng đọc được)"><QsIcon name="download" size={14} /> Tải file mẫu cửa nội thất</a>
  if (loai === 'son2') {
    // file mẫu sơn nước chỉ gồm thông số của hạng mục đang chọn ở form
    const SP = specs && specNganh_('son2', specs)
    const hm = SP ? (SP.chuanHM(hmVal) || '') : ''
    if (!hm) return <button className="qsi-btn qsi-sm" disabled title="Chọn Hạng mục ở khối Thông tin cơ bản trước — file mẫu sẽ đúng bộ thông số của hạng mục đó"><QsIcon name="download" size={14} /> Tải file mẫu — chọn hạng mục trước</button>
    const ten = 'Mau-nhap-son-nuoc-' + qbNorm_(hm).replace(/^son /, '').replace(/[^a-z0-9]+/g, '-') + '-DezonQS.xlsx'
    return <a className="qsi-btn qsi-sm" href={templateUrl('son2', hm)} download={ten} onClick={e => dlTpl_(e, ten)} title={'File mẫu chỉ gồm thông số của hạng mục ' + hm}><QsIcon name="download" size={14} /> Tải file mẫu Sơn nước · {hm}</a>
  }
  return <a className="qsi-btn qsi-sm" href={templateUrl('sp')} download="Mau-nhap-hang-loat-DezonQS.xlsx" onClick={e => dlTpl_(e, 'Mau-nhap-hang-loat-DezonQS.xlsx')}><QsIcon name="download" size={14} /> Tải file mẫu</a>
}

/* Ảnh kéo / dán vào ô Ảnh (phiếu IT #39, #46): file ảnh, hoặc link ảnh kéo từ trang web khác */
const filesOf_ = dt => [...((dt && dt.files) || [])].filter(f => /^image\//.test(f.type))
const linkOf_ = dt => { const u = String((dt && (dt.getData('text/uri-list') || dt.getData('text/plain'))) || '').split('\n')[0].trim(); return /^https?:\/\/\S+$/i.test(u) ? u : '' }
const isAnhDrag_ = e => { const t = [...((e.dataTransfer && e.dataTransfer.types) || [])]; return t.indexOf('Files') >= 0 || t.indexOf('text/uri-list') >= 0 }
let oAnh = null   // ô Ảnh đang rê chuột / đang chọn: Ctrl+V dán vào đây

function ImgCell({ p, onChange }) {
  const [wait, setWait] = useState(false)
  const imgs = impImgs_(p), main = imgs[0] || '', more = imgs.slice(1)
  const setImgs = arr => { p.hinhAnh = arr.filter(Boolean).join('\n'); onChange() }
  const pick = (multi, fn) => pickFiles_(multi, 'image/*', async fs => {
    if (!fs.length) return
    setWait(true)
    try { fn(await impUploadFiles_(multi ? fs : fs.slice(0, 1))) } finally { setWait(false) }
  })
  const del = idx => { const cur = impImgs_(p); cur.splice(idx, 1); setImgs(cur) }
  /* zone 'main' = thay ảnh chính (ảnh thừa thành ảnh chi tiết); '' = chưa có ảnh chính thì ảnh đầu là ảnh chính, còn lại là ảnh chi tiết */
  const nhan = async (dt, zone) => {
    const fs = filesOf_(dt), link = fs.length ? '' : linkOf_(dt)
    if (!fs.length && !link) { qsToast('Không thấy ảnh — hãy kéo / dán file ảnh hoặc link ảnh'); return }
    setWait(true)
    try {
      const toks = fs.length ? await impUploadFiles_(fs) : [link]
      if (!toks.length) return
      const cur = impImgs_(p)
      if (zone === 'main' && cur.length) setImgs([toks[0]].concat(cur.slice(1), toks.slice(1)))
      else setImgs(cur.concat(toks))
    } finally { setWait(false) }
  }
  const [over, setOver] = useState(false)
  const drop = zone => ({
    onDragOver: e => { if (!isAnhDrag_(e)) return; e.preventDefault(); e.stopPropagation(); e.dataTransfer.dropEffect = 'copy'; setOver(true) },
    onDrop: e => { if (!isAnhDrag_(e)) return; e.preventDefault(); e.stopPropagation(); setOver(false); nhan(e.dataTransfer, zone) },
  })
  const me = useRef({}); me.current.nhan = nhan
  useEffect(() => () => { if (oAnh === me.current) oAnh = null }, [])
  if (wait) return <span className="qsi-iiwait">⏳ Đang tải…</span>
  return (
    <div className={'qsi-iicell' + (over ? ' over' : '')} tabIndex={0} title="Kéo thả ảnh vào đây, hoặc rê chuột vào ô rồi Ctrl+V để dán" {...drop('')} onDragLeave={e => { if (!e.currentTarget.contains(e.relatedTarget)) setOver(false) }}
      onMouseEnter={() => { oAnh = me.current }} onMouseLeave={() => { if (oAnh === me.current) oAnh = null }} onFocus={() => { oAnh = me.current }} onBlur={() => { if (oAnh === me.current) oAnh = null }}>
      <div className="qsi-iislot" {...drop('main')}><span className="qsi-iilb">Ảnh chính</span>
        {main ? (
          <div className="qsi-iithumb"><img src={mediaUrl(main)} alt="" onError={e => { e.currentTarget.style.visibility = 'hidden' }} /><button className="qsi-iix" title="Xoá" onClick={() => del(0)}>✕</button></div>
        ) : (
          <button className="qsi-iiadd" title="Tải ảnh chính" onClick={() => pick(false, toks => { let cur = impImgs_(p); if (toks.length) { if (cur.length) cur[0] = toks[0]; else cur = [toks[0]] } setImgs(cur) })}><QsIcon name="camera" size={16} /></button>
        )}</div>
      <div className="qsi-iislot"><span className="qsi-iilb">Ảnh chi tiết</span><div className="qsi-iimore">
        {more.map((u, k) => (
          <div className="qsi-iithumb qsi-sm" key={k + '|' + u}><img src={mediaUrl(u)} alt="" onError={e => { e.currentTarget.style.visibility = 'hidden' }} /><button className="qsi-iix" onClick={() => del(k + 1)}>✕</button></div>
        ))}
        <button className="qsi-iiadd qsi-sm" title="Thêm ảnh chi tiết" onClick={() => pick(true, toks => setImgs(impImgs_(p).concat(toks)))}>＋</button>
      </div></div>
    </div>
  )
}

/* Ô tài liệu của bảng nhập file (phiếu IT #87): Tài liệu kỹ thuật / Thông số kỹ thuật / Hướng dẫn cài đặt / File bản vẽ.
   Giá trị p._raw[h] = mỗi dòng 1 link như ô tài liệu của form. Kéo thả tệp (tải lên kho) hoặc link vào ô, bấm ＋ để chọn tệp, 🔗 để dán link. */
const DOC_HEADS = { 'LINK DATASHEET': 1, 'THÔNG SỐ KỸ THUẬT': 1, 'HƯỚNG DẪN CÀI ĐẶT': 1, 'FILE BẢN VẼ': 1 }
const DOC_ACCEPT = '.pdf,.png,.jpg,.jpeg,.webp,.dwg,.dxf,.skp,.zip,.rar,.7z,.doc,.docx,.xls,.xlsx,.ppt,.pptx'
function DocCell({ p, h, onChange }) {
  const [wait, setWait] = useState('')
  const [over, setOver] = useState(false)
  const ds = docList_(p._raw && p._raw[h])
  const put = fn => { if (!p._raw) p._raw = {}; p._raw[h] = fn(docList_(p._raw[h])).join('\n'); onChange() }
  const len = async fs => {
    fs = [...(fs || [])]; if (!fs.length) return
    upBusy_(1)
    try {
      for (let k = 0; k < fs.length; k++) {
        const f = fs[k]
        setWait('⏳ ' + (k + 1) + '/' + fs.length)
        if (f.size > DOC_MAX_MB * 1024 * 1024) { qsToast('"' + f.name + '" nặng ' + (f.size / 1048576).toFixed(1) + 'MB — quá giới hạn ' + DOC_MAX_MB + 'MB, hãy dán link'); continue }
        try { const r = await uploadRaw(f); if (r && r.url) put(l => (l.indexOf(r.url) < 0 ? l.concat(r.url) : l)) } catch (e) { qsToast('Tải "' + f.name + '" lỗi: ' + e.message) }
      }
    } finally { setWait(''); upBusy_(-1) }
  }
  const themLink = u => { u = String(u || '').trim(); if (!u) return; if (!/^https?:\/\//i.test(u)) u = 'https://' + u; put(l => (l.indexOf(u) < 0 ? l.concat(u) : l)) }
  const hoiLink = async () => { const u = await qsAsk({ title: 'Thêm link tài liệu', label: 'Dán link tài liệu', placeholder: 'https://...', confirmText: 'Thêm' }); if (u) themLink(u) }
  return (
    <div className={'qsi-iidoc' + (over ? ' over' : '')} title="Kéo thả tệp / link vào đây, bấm ＋ để chọn tệp"
      onDragOver={e => { e.preventDefault(); e.stopPropagation(); e.dataTransfer.dropEffect = 'copy'; setOver(true) }}
      onDragLeave={e => { if (!e.currentTarget.contains(e.relatedTarget)) setOver(false) }}
      onDrop={e => { e.preventDefault(); e.stopPropagation(); setOver(false); const fs = e.dataTransfer.files; if (fs && fs.length) len(fs); else themLink(linkOf_(e.dataTransfer)) }}>
      {ds.map((u, i) => {
        const ext = docExt_(u)
        return (
          <span className="qsi-iidoc-it" key={i + '|' + u}><span className={'qsi-tl-ext qsi-e-' + ext}>{ext === 'link' ? 'LINK' : ext.toUpperCase()}</span>
            <a href={safeUrl_(u)} target="_blank" rel="noopener noreferrer" title={'Mở: ' + docName_(u)}>{docName_(u)}</a>
            <button type="button" title="Bỏ" onClick={() => put(l => l.filter((x, k) => k !== i))}>✕</button></span>
        )
      })}
      {wait ? <span className="qsi-iiwait">{wait}</span> : (
        <span className="qsi-iidoc-add">
          <button type="button" title="Chọn tệp tải lên (PDF, ảnh, DWG/DXF, ZIP…)" onClick={() => pickFiles_(true, DOC_ACCEPT, len)}>＋ Tệp</button>
          <button type="button" title="Dán link" onClick={hoiLink}>🔗</button>
        </span>
      )}
    </div>
  )
}

/* Một dòng: chỉ vẽ lại khi rowVer đổi (rời ô HẠNG MỤC, đổi ảnh) để con trỏ không nhảy khi đang gõ */
const PvRow = memo(function PvRow({ p, i, heads, nganh, specs, sel, onSel, onEdited, onRerow }) {
  const vs = coSpec_(ngSp_(nganh)), ck = vs ? impVsCheck_(p, nganh, specs) : null
  const err = ck && ck.loi.length
  const edit = (e, h) => {
    const el = e.currentTarget
    if (!p._raw) p._raw = {}
    p._raw[h] = el.textContent
    const SP = vs ? impSpec_(nganh, specs) : null
    if (SP && SP.METRIC[h]) el.classList.toggle('qsi-iimiss', !el.textContent.trim() && impVsCheck_(p, nganh, specs).thieu[h] === 1)
    // đồng bộ vài trường cơ bản để danh sách chờ hiển thị đúng
    if (h === 'TÊN SẢN PHẨM') p.ten = el.textContent
    else if (h === 'THƯƠNG HIỆU') p.thuongHieu = el.textContent
    else if (h === 'MÃ SẢN PHẨM') p.ma = el.textContent
    else if (h === 'NHÀ CUNG CẤP' && viewAsNcc_()) p.ncc = el.textContent   // ncc điền sẵn: xoá ô thì không để máy chủ lấy lại p.ncc
    onEdited()
  }
  return (
    <tr className={err ? 'qsi-iierr' : undefined} title={err ? (ck.hm || '') + (ck.hm ? ': ' : '') + ck.loi.join(', ') : undefined}>
      <td className="qsi-iisttd"><label className="qsi-iisel"><input type="checkbox" checked={!!sel} onChange={() => onSel(p)} aria-label={'Chọn dòng ' + (i + 1)} />{i + 1}</label>{err ? <span className="qsi-iiwarn" title={ck.loi.join(', ')}>!</span> : null}</td>
      <td className="qsi-iiimgtd"><ImgCell p={p} onChange={() => onRerow(p)} /></td>
      {heads.map(h => {
        // cột thông số không thuộc hạng mục của dòng này -> khoá, không nhập
        if (ck && ck.na[h]) return <td key={h} className="qsi-iina" title={'Không áp dụng cho ' + ck.hm}>—</td>
        const miss = ck && (ck.thieu[h] || (h === 'HẠNG MỤC' && !ck.hm))
        if (DOC_HEADS[h]) return <td key={h} className={'qsi-iidoctd' + (miss ? ' qsi-iimiss' : '')}><DocCell p={p} h={h} onChange={() => onRerow(p)} /></td>
        const v = p._raw && p._raw[h] != null ? String(p._raw[h]) : ''
        return (
          <td key={h} className={'qsi-iied' + (miss ? ' qsi-iimiss' : '')} contentEditable suppressContentEditableWarning spellCheck={false}
            onInput={e => edit(e, h)} onBlur={h === 'HẠNG MỤC' && vs ? () => onRerow(p) : undefined}>{v}</td>
        )
      })}
    </tr>
  )
}, (a, b) => a.ver === b.ver && a.p === b.p && a.specs === b.specs && a.sel === b.sel && a.i === b.i)

/* khoá React theo sản phẩm (không theo số dòng): xoá dòng thì ô contentEditable của dòng khác giữ đúng chữ */
const rowIds = new WeakMap(); let rowSeq = 0
const rowId_ = p => { if (!rowIds.has(p)) rowIds.set(p, ++rowSeq); return rowIds.get(p) }

function Preview({ bulk, specs }) {
  const [rowVer, setRowVer] = useState({})
  const [sel, setSel] = useState(() => new Set())
  const [full, setFull] = useState(false)
  const [, setTick] = useState(0)
  const [btn, setBtnSt] = useState({ dis: false, text: '' })
  const ps = bulk.products || [], heads = (bulk.headers || []).filter(h => !impHideLabel(h)), res = bulk.res || {}
  const vs = coSpec_(ngSp_(bulk.nganh))
  const nImg = ps.filter(p => p.hinhAnh).length
  const loiN = vs ? ps.filter(p => impVsCheck_(p, bulk.nganh, specs).loi.length).length : 0
  const rerow = p => setRowVer(r => ({ ...r, [rowId_(p)]: (r[rowId_(p)] || 0) + 1 }))
  const chon = ps.filter(p => sel.has(p))
  const toggle = p => setSel(s => { const n = new Set(s); if (n.has(p)) n.delete(p); else n.add(p); return n })
  const thieu = ps.filter(p => impThieu_(p, bulk.nganh, specs))
  const xoa = async () => {
    if (!await qsConfirm('Xoá ' + chon.length + ' dòng đã chọn khỏi bảng?\n(Chưa vào Database; muốn lấy lại thì chọn lại file.)')) return
    impRemoveRows_(chon); setSel(new Set())
  }
  // Ctrl+V: dán ảnh vào ô Ảnh đang rê chuột / đang chọn; đang gõ chữ ở ô khác và không rê lên ô ảnh thì để trình duyệt dán bình thường
  useEffect(() => {
    const h = e => { if (oAnh && filesOf_(e.clipboardData).length) { e.preventDefault(); e.stopImmediatePropagation(); oAnh.nhan(e.clipboardData, '') } }
    document.addEventListener('paste', h, true)   // capture: chặn trước ô ảnh của form (ImgUpBlock cũng nghe paste)
    return () => document.removeEventListener('paste', h, true)
  }, [])
  useEffect(() => {
    if (!full) return undefined
    const h = e => { if (e.key === 'Escape' && !document.querySelector('[role="dialog"], [role="alertdialog"]')) setFull(false) }
    document.addEventListener('keydown', h)
    return () => document.removeEventListener('keydown', h)
  }, [full])
  const recog = Object.keys(res.mapped || {}).map(k => res.mapped[k]).filter(h => !impHideLabel(h)).join(' · ')
  return (
    <div className={'qsi-pv' + (full ? ' full' : '')}>
      <div className="qsi-pv-info">
        <div className="qsi-pv-h">Đọc được <b>{res.count}</b> sản phẩm · <b>{heads.length}</b> cột từ file{ps.length !== res.count ? <> · còn <b>{ps.length}</b> dòng</> : null}</div>
        <div className="qsi-pv-sub"><QsIcon name="image" size={15} /> Tải <b>ảnh chính</b> và <b>ảnh chi tiết</b> cho từng SP ở cột đầu — <b style={{ color: nImg < ps.length ? 'var(--finance)' : 'var(--success)' }}>{nImg}</b>/{ps.length} đã có ảnh (kéo thả hoặc Ctrl+V vào ô Ảnh)</div>
        {vs && (
          <div className="qsi-pv-sub">{loiN
            ? <span><b style={{ color: '#c33' }}>{loiN}</b> dòng thiếu thông số bắt buộc / sai hạng mục (ô viền đỏ) — sẽ KHÔNG được nhập nếu chưa sửa</span>
            : <span style={{ color: '#1a7f37' }}>Mọi dòng đủ thông số bắt buộc theo hạng mục</span>}</div>
        )}
      </div>
      <div className="qsi-pv-tools">
        <label><input type="checkbox" checked={!!ps.length && chon.length === ps.length} onChange={e => setSel(new Set(e.target.checked ? ps : []))} /> Chọn tất cả</label>
        <button type="button" className="qsi-btn qsi-sm" disabled={!thieu.length} onClick={() => setSel(new Set(thieu))} title="Thiếu tên / mã / giá / ảnh chính hoặc thông số bắt buộc">Chọn {thieu.length} dòng chưa đủ dữ liệu</button>
        <button type="button" className="qsi-btn qsi-sm qsi-pv-del" disabled={!chon.length} onClick={xoa}><QsIcon name="trash" size={13} /> Xoá {chon.length || ''} dòng đã chọn</button>
        <button type="button" className="qsi-btn qsi-sm qsi-pv-full" aria-pressed={full} onClick={() => setFull(v => !v)}>{full ? 'Thu nhỏ (Esc)' : 'Toàn màn hình'}</button>
      </div>
      <div className="qsi-pv-wrap" onDragOver={e => { if (isAnhDrag_(e)) { e.preventDefault(); e.dataTransfer.dropEffect = 'none' } }} onDrop={e => { if (isAnhDrag_(e)) { e.preventDefault(); qsToast('Thả ảnh vào cột Ảnh của sản phẩm') } }}>
        <table className="qsi-pvtbl">
          <thead><tr><th className="qsi-iistth">STT</th><th className="qsi-iiimgth">Ảnh (chính + chi tiết)</th>{heads.map(h => <th key={h}>{h}</th>)}</tr></thead>
          <tbody>{ps.map((p, i) => (
            <PvRow key={rowId_(p)} p={p} i={i} heads={heads} nganh={bulk.nganh} specs={specs} ver={rowVer[rowId_(p)] || 0} sel={sel.has(p)} onSel={toggle}
              onEdited={() => { if (vs) setTick(t => t + 1) }} onRerow={rerow} />
          ))}</tbody>
        </table>
      </div>
      <div className="qsi-pv-foot">
        <button className="qsi-btn qsi-blue" disabled={btn.dis} onClick={() => impCommitBulk_((dis, text) => setBtnSt({ dis, text }), specs)}>
          {btn.text || <><QsIcon name="check" size={15} /> Đưa {ps.length} sản phẩm vào danh sách chờ</>}</button>
        <span className="qsi-pv-note">Cột nhận diện &amp; map DB: {recog}</span>
      </div>
    </div>
  )
}

export default function BulkImport({ specs, loai, hmVal }) {
  const bulk = useImp(s => s.bulk)
  const onPick = e => { const f = e.target.files && e.target.files[0]; if (f) impParseFile_(f, specs) }
  return (
    <DbCard title="Nhập hàng loạt từ file" ic="download" note="Tải file mẫu → điền dữ liệu → chọn file lên. Hệ thống tự dò cột theo tiêu đề; tải ảnh cho từng SP rồi đưa vào danh sách chờ — bấm Thêm sản phẩm để lưu.">
      <div className="qsi-file-row">
        <TplBtn loai={loai} hmVal={hmVal} specs={specs} />
        <span className="qsi-file-sep" />
        <input key={bulk.fileSeq || 0} type="file" accept=".xlsx,.xls,.csv" onChange={onPick} />
      </div>
      <div className="qsi-preview">
        {bulk.msg ? <div className={bulk.msg.kind === 'err' ? 'qsi-pv-err' : 'qsi-pv-msg'}>{bulk.msg.text}</div>
          : (bulk.res && bulk.res.count ? <Preview key={bulk.ver} bulk={bulk} specs={specs} /> : null)}
      </div>
      {/* Ghi danh CẢ LÔ: chọn 1 / nhiều dự án (hoặc tạo dự án mới) - áp cho mọi SP của file khi bấm Đưa vào danh sách chờ */}
      {!impDeny('ghi') && <div className="qsi-bulk-ghi">
        <div className="qsi-bulk-ghi-h"><QsIcon name="building" size={14} /> Ghi danh cả lô vào dự án <i>(tuỳ chọn — áp cho mọi sản phẩm trong file)</i></div>
        <GhiPicker g={bulk.ghi || { on: false, ds: null, qty: '1' }} put={fn => impSet(s => ({ bulk: { ...s.bulk, ghi: fn(s.bulk.ghi || { on: false, ds: null, qty: '1' }) } }))}
          qtyLabel="Số lượng mỗi sản phẩm (mỗi dự án)" checkLabel="Thêm toàn bộ sản phẩm của file vào dự án đã chọn sau khi lưu" />
      </div>}
    </DbCard>
  )
}
