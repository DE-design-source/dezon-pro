import { useEffect, useLayoutEffect, useMemo, useRef, useState } from 'react'
import Icon from '../../../../components/ui/Icon'
import ProductThumb from '../common/ProductThumb'
import { useQs } from '../../state/QsData'
import { showTab, useQsStore, isAdminRole_, ownProjs } from '../../state/store'
import { imgUrl, mediaUrl, uploadRaw } from '../../api/files'
import * as api from '../../api/qsApi'
import { qsToast as toast, qsConfirm } from '../common/dialogs'
import { money, qbNorm_ } from '../../lib/format.js'
import { prodGiaHid, rowHid } from '../../lib/itemCols.js'
import { spNodeCodeOf_, nodeName } from '../../lib/tree.js'
import { statCache, loadStats_, onStatsReset, statErr_ } from '../project/projectStats'
import StatFail from '../project/StatFail'
import '../project/gallery.css'
import '../products/list/list.css'
import './supplier.css'
import SpModal, { MultiProjPop } from '../products/list/SpModal'
import { useSpecs } from '../breakdown/catalog/useSpecs'
import { MrootPortal } from '../common/Mroot'
import { spAddToProject } from '../products/list/spActions'
import { useNccInfo, nccKey_, IntroTab, PartnerTab, CatalogueTab, DeleteSupplierButton } from './SupplierInfo'
import SupplierCreateDlg from './SupplierCreateDlg'
import { SupplierRow, SupplierRows, ANH_MAX } from './SupplierRow'
import SupplierAccountPickDlg from '../congty/SupplierAccountPickDlg'
import { logoBg_, logoTron_ } from './logoBg'
import { denyQs, useQsCan } from '../../state/qsAccess'
import { useItemOff } from '../project/itemAccess'
import { useAccess } from '../../../../services/accessService'
import { scopeLevel } from '../../lib/brandScope'
import { placeCfg, cutRow, isOwnRow, nccOf } from '../../lib/dezonPlace.js'

// giá bị ẩn theo người tạo / NCC / chia sẻ Dezon: máy chủ trả số 0 giả -> bỏ hẳn, không hiện dấu gạch
const NO_GIA = 'Bạn chưa được cấp quyền xem giá của sản phẩm này'

/* Trang "Nhà cung cấp" (cùng kiểu trang Danh sách dự án): nhà cung cấp = thương hiệu trong danh mục sản phẩm
   (khớp chip "Nhà cung cấp" của Danh sách dự án). Thẻ: ảnh ghép 4 sản phẩm, ngành hàng, số sản phẩm, khoảng giá, số dự án đang dùng.
   Bấm thẻ = trang chi tiết: tab Sản phẩm (lọc hạng mục) · Dự án đang dùng · Nhà phân phối (cột NCC của sản phẩm)
   · Giới thiệu · Đối tác · Catalogue (hồ sơ nhập tay, SupplierInfo.jsx).
   Số dự án đang dùng đọc từ projectStats (dùng chung với Danh sách dự án). */
/* Ảnh sản phẩm: như Danh sách sản phẩm (imgUrl: link chia sẻ Google Drive -> ảnh thu nhỏ của file) */
const img1 = v => (v ? imgUrl(String(v).split('\n')[0].trim()) : '')
/* 1 ô ảnh sản phẩm của thẻ nhà cung cấp: ảnh lỗi (link hỏng, file đã xoá) -> ô trống như khi không có ảnh (như ProductThumb) */
function SpCell({ src, Tag = 'span' }) {
  const [bad, setBad] = useState('')
  const ok = !!src && bad !== src
  return <Tag className={ok ? '' : 'emp'}>{ok ? <img src={src} alt="" loading="lazy" onError={() => setBad(src)} /> : null}</Tag>
}
const s_ = v => String(v == null ? '' : v).trim()
/* Ảnh sản phẩm của 1 hãng cho dải ảnh (tối đa ANH_MAX, nhớ theo đối tượng hãng): lấy lần lượt mỗi nhóm (hạng mục + dòng sản phẩm) 1 ảnh
   để các ảnh đầu là những sản phẩm khác loại, không phải cùng một mẫu */
const anhSpNho = new WeakMap()
function anhSp_(o) {
  let r = anhSpNho.get(o)
  if (!r) {
    r = []
    const co = new Set(), nhom = new Map()
    o.sp.forEach(p => {
      const src = img1(p.hinhAnh); if (!src || co.has(src)) return
      co.add(src)
      const k = s_(p.hangMuc) + '|' + s_(p.dongSanPham)
      if (!nhom.has(k)) nhom.set(k, [])
      nhom.get(k).push({ src, ten: s_(p.ten) || o.ten, kind: 'sp' })
    })
    const ds = [...nhom.values()]
    for (let i = 0; r.length < ANH_MAX && ds.some(g => i < g.length); i++) ds.forEach(g => { if (i < g.length && r.length < ANH_MAX) r.push(g[i]) })
    anhSpNho.set(o, r)
  }
  return r.slice()
}
/* Chế độ xem: Hồ sơ (mỗi hãng 1 hàng: logo, tên, dải ảnh sản phẩm - SupplierRow.jsx) · Lưới nhỏ (logo tròn, tên, số liệu) · Logo (chỉ tên + số liệu) · Danh sách (như Hồ sơ nhưng logo, tên và dải ảnh nằm trên cùng 1 hàng) */
const VIEWS = [['row', 'Hồ sơ', 'grid'], ['small', 'Lưới nhỏ', 'table'], ['logo', 'Thẻ gọn', 'tag'], ['list', 'Danh sách', 'listLines']]
const COLS_DEF = { hang: 3, small: 7, logo: 6 }
const V_LS = 'qs_sup_view'
const vGet = () => { try { const v = localStorage.getItem(V_LS); return VIEWS.some(x => x[0] === v) ? v : 'row' } catch (e) { return 'row' } }
const HUES = [212, 196, 168, 28, 262, 340, 145, 18]
const hue_ = s => { let h = 0; for (const c of String(s || '')) h = (h * 31 + c.charCodeAt(0)) >>> 0; return HUES[h % HUES.length] }

/* Logo nhà cung cấp: dữ liệu công ty 'nccLogo' = {thương hiệu: URL ảnh} (api.getProjData / setProjData với mã '__cty').
   Có logo -> phần ảnh của thẻ là logo; chưa có -> ảnh ghép 4 sản phẩm tiêu biểu + nút "Thêm logo" khi rê chuột */
let logoCache = null
let logoQ = Promise.resolve()
function useLogos() {
  const [logos, setLogos] = useState(logoCache || {})
  useEffect(() => {
    if (logoCache) return
    api.getCtyData().then(d => { logoCache = (d && d.nccLogo && typeof d.nccLogo === 'object') ? d.nccLogo : {}; setLogos(logoCache) }, () => {})
  }, [])
  /* mod(bảng logo) -> bảng mới: hiện ngay, rồi ghi lên bản nccLogo mới nhất trên máy chủ (các lần ghi xếp hàng),
     để không mất logo người khác / lần ghi trước vừa lưu. Trả true khi ghi được */
  async function save(mod) {
    if (denyQs('dsncc', 'edit')) return false   // N21: Nhà cung cấp dùng quyền QS > Danh sách sản phẩm
    const old = logoCache || {}
    logoCache = mod(old); setLogos(logoCache)
    const p = logoQ.then(async () => {
      const d = await api.getProjData('__cty')
      const next = mod((d && d.nccLogo && typeof d.nccLogo === 'object') ? d.nccLogo : {})
      await api.setProjData('__cty', 'nccLogo', next)
      logoCache = next; setLogos(next)
    })
    logoQ = p.catch(() => {})
    try { await p; return true } catch (e) { logoCache = old; setLogos(old); toast('Lỗi lưu logo: ' + ((e && e.message) || e)); return false }
  }
  /* Trả true khi logo đã lưu */
  async function upload(ten, file) {
    if (!file) return false
    if (!/^image\//.test(file.type)) { toast('Chỉ nhận file ảnh (png, jpg, svg, webp…)'); return false }
    try {
      const f = await logoFile_(file)
      const r = await uploadRaw(f)
      if (!(r && r.url)) { toast('Tải logo lỗi: máy chủ không trả đường dẫn ảnh'); return false }
      if (!await save(m => ({ ...m, [ten]: r.url }))) return false
      toast('Đã lưu logo ' + ten)
      return true
    } catch (e) { toast('Tải logo lỗi: ' + ((e && e.message) || e)); return false }
  }
  /* Logo kéo từ trang web khác: tải ảnh về rồi lưu như file; trang nguồn chặn thì hướng dẫn dán */
  async function uploadUrl(ten, url) {
    let blob
    try { const res = await fetch(url); if (!res.ok) throw new Error('HTTP ' + res.status); blob = await res.blob() } catch (e) {
      toast('Trang nguồn chặn tải ảnh - bấm chuột phải ảnh > Sao chép hình ảnh, rê chuột vào ô logo rồi dán (Ctrl+V)'); return
    }
    upload(ten, new File([blob], 'logo-' + Date.now(), { type: String(blob.type || '').split(';')[0] }))
  }
  /* Kéo thả (file hoặc ảnh từ trang web) / dán Ctrl+V khi rê chuột vào ô logo */
  function dropProps(ten) {
    return {
      onDragOver: e => { e.preventDefault(); e.stopPropagation(); e.dataTransfer.dropEffect = 'copy' },
      onDrop: e => {
        e.preventDefault(); e.stopPropagation()
        const f = [...(e.dataTransfer.files || [])].find(x => /^image\//.test(x.type))
        if (f) { upload(ten, f); return }
        const u = droppedUrl_(e.dataTransfer)
        if (u) uploadUrl(ten, u); else toast('Không nhận được ảnh - thử kéo file ảnh hoặc dán (Ctrl+V)')
      },
      onMouseEnter: () => { logoHover = ten },
      onMouseLeave: () => { if (logoHover === ten) logoHover = '' },
    }
  }
  useEffect(() => {
    const h = e => {
      if (!logoHover) return
      const t = e.target
      if (t && (t.tagName === 'INPUT' || t.tagName === 'TEXTAREA' || t.isContentEditable)) return
      const f = [...((e.clipboardData && e.clipboardData.files) || [])].find(x => /^image\//.test(x.type))
      if (!f) return
      e.preventDefault(); e.stopImmediatePropagation()
      upload(logoHover, f)
    }
    document.addEventListener('paste', h, true)
    return () => document.removeEventListener('paste', h, true)
  })
  async function remove(ten) {
    if (!await qsConfirm('Xoá logo của ' + ten + '?')) return
    save(m => { const n = { ...m }; delete n[ten]; return n })
  }
  async function reload() {
    const d = await api.getProjData('__cty')
    logoCache = (d && d.nccLogo && typeof d.nccLogo === 'object') ? d.nccLogo : {}; setLogos(logoCache)
  }
  return { logos, upload, remove, dropProps, reload }
}

/* Lấy logo thương hiệu từ shop.dezon.vn (admin / super có quyền tạo dự án + sửa Nhà cung cấp, như route máy chủ):
   chỉ điền thương hiệu chưa có logo; xong thì nạp lại nccLogo */
function DezonLogoButton({ L }) {
  const me = useQsStore(s => s.me)
  const can = useQsCan()
  const [busy, setBusy] = useState(false)
  if (!isAdminRole_(me) || !can('duan', 'create') || !can('dsncc', 'edit')) return null
  async function run() {
    if (busy) return
    if (!await qsConfirm('Lấy logo thương hiệu từ shop.dezon.vn? Chỉ điền thương hiệu chưa có logo, không thay logo đã có.')) return
    setBusy(true)
    try {
      const r = (await api.dezonvnLogos('suppliers')) || {}
      try { await L.reload() } catch (e) { /* logo đã lưu ở máy chủ; mở lại trang sẽ thấy */ }
      const miss = Math.max(0, (Number(r.total) || 0) - (Number(r.matched) || 0))
      toast('Đã lưu ' + (Number(r.saved) || 0) + ' logo mới, ' + (Number(r.skipped) || 0) + ' thương hiệu đã có logo, ' + miss + ' không tìm thấy trên dezon.vn'
        + (Number(r.failed) ? ', ' + r.failed + ' tải lỗi' : ''))
    } catch (e) { toast('Lấy logo lỗi: ' + ((e && e.message) || e)) } finally { setBusy(false) }
  }
  return (
    <button type="button" className="qs-pg-new" disabled={busy} onClick={run}
      title="Lấy logo thương hiệu từ shop.dezon.vn cho các thương hiệu chưa có logo" aria-label="Lấy logo từ dezon.vn">
      <Icon name={busy ? 'refresh' : 'download'} size={15} stroke={2.6} />{busy ? 'Đang lấy logo…' : 'Lấy logo từ dezon.vn'}
    </button>
  )
}
let logoHover = ''   // thương hiệu có ô logo đang được rê chuột (dán Ctrl+V vào đó)
const LOGO_EXT = { 'image/png': 'png', 'image/jpeg': 'jpg', 'image/webp': 'webp', 'image/gif': 'gif' }
/* Máy chủ chỉ nhận png / jpg / webp / gif: ảnh loại khác (svg, avif, bmp, ico…) vẽ lại thành PNG (tối đa 600px);
   tên file đặt theo loại ảnh để máy chủ nhận đúng đuôi */
async function logoFile_(file) {
  const ext = LOGO_EXT[String(file.type).toLowerCase()]
  if (ext) return /\.(png|jpe?g|webp|gif)$/i.test(file.name) ? file : new File([file], 'logo-' + Date.now() + '.' + ext, { type: file.type })
  const url = URL.createObjectURL(file)
  try {
    const img = await new Promise((res, rej) => { const i = new Image(); i.onload = () => res(i); i.onerror = () => rej(new Error('Không đọc được ảnh ' + (file.name || ''))); i.src = url })
    const w0 = img.naturalWidth || 600, h0 = img.naturalHeight || 600
    const k = Math.min(1, 600 / Math.max(w0, h0)) || 1
    const c = document.createElement('canvas')
    c.width = Math.max(1, Math.round(w0 * k)); c.height = Math.max(1, Math.round(h0 * k))
    c.getContext('2d').drawImage(img, 0, 0, c.width, c.height)
    const blob = await new Promise(res => c.toBlob(res, 'image/png'))
    if (!blob) throw new Error('Không chuyển được ảnh sang PNG')
    return new File([blob], String(file.name || 'logo').replace(/\.\w+$/, '') + '.png', { type: 'image/png' })
  } finally { URL.revokeObjectURL(url) }
}
/* URL ảnh khi kéo từ trang web khác: <img src> trong text/html, rồi text/uri-list, rồi text/plain */
function droppedUrl_(dt) {
  const m = /<img[^>]+src\s*=\s*["']([^"']+)["']/i.exec(dt.getData('text/html') || '')
  if (m) return m[1].replace(/&amp;/g, '&')
  const uri = (dt.getData('text/uri-list') || '').split(/\r?\n/).map(s => s.trim()).find(s => s && s[0] !== '#')
  if (uri) return uri
  const t = (dt.getData('text/plain') || '').trim()
  return /^(https?:|data:)/i.test(t) ? t : ''
}
/* Ảnh logo phủ kín khung (contain); tải xong thì nền khung lấy màu nền của logo để phần dư liền màu.
   tron = khung tròn: đặt ảnh sao cho phần nét của logo nằm trọn trong vòng tròn (logoTron_).
   Ảnh lỗi -> hiện ini (chữ viết tắt), khung thêm lớp 'none' (nền màu như chưa có logo) */
function LogoImg({ src, alt, ini, lazy, tron }) {
  const [bad, setBad] = useState('')
  const ref = useRef(null)
  const noneRef = useRef(false)
  // useLayoutEffect: dọn trước khi React ghi className mới của khung (ảnh lỗi rồi đổi / gỡ logo không giữ lớp 'none' thừa)
  useLayoutEffect(() => {
    const p = ref.current && ref.current.parentElement
    return () => {
      if (!p) return
      p.style.background = ''
      if (ref.current) ref.current.style.cssText = ''
      if (noneRef.current) { p.classList.remove('none'); noneRef.current = false }
    }
  }, [src])
  if (bad === src) return ini
  return (
    // ?cors: tách khỏi bản <img> thường của cùng file trong bộ nhớ đệm trình duyệt (bản đó không có header CORS, dùng lại sẽ báo lỗi ảnh)
    <img ref={ref} src={/\/files\/[^?]*$/.test(src) ? src + '?cors=1' : src} alt={alt} loading={lazy ? 'lazy' : undefined} crossOrigin={/\/files\//.test(src) ? 'anonymous' : undefined}
      onLoad={e => { const im = e.currentTarget, p = im.parentElement; if (!p) return; p.style.background = logoBg_(im); if (tron) Object.assign(im.style, logoTron_(im)); else im.style.objectFit = fitCover_(im, p) ? 'cover' : '' }}
      onError={e => {
        const p = e.currentTarget.parentElement
        if (p) { p.style.background = ''; if (!p.classList.contains('none')) { p.classList.add('none'); noneRef.current = true } }
        setBad(src)
      }} />
  )
}
/* Ảnh gần đúng tỉ lệ khung (lệch <= 30%, vd logo tự tải lên như Lyk) thì phủ kín khung (cover, xén rất ít); lệch nhiều thì hiện đủ (contain) trên nền cùng màu logo */
function fitCover_(im, p) {
  const r = p.clientWidth / Math.max(p.clientHeight, 1), ri = im.naturalWidth / Math.max(im.naturalHeight, 1)
  return ri > 0 && r > 0 && Math.abs(ri / r - 1) <= 0.3
}
function LogoPick({ onFile, children, className, title }) {
  const ref = useRef(null)
  return (
    <>
      <input ref={ref} type="file" accept="image/*" hidden onChange={e => { onFile(e.target.files[0]); e.target.value = '' }} />
      <button type="button" className={className} title={title} onClick={e => { e.stopPropagation(); ref.current && ref.current.click() }}>{children}</button>
    </>
  )
}

/* Khoá so tên NCC với danh sách duyệt lên kho Dezon (máy chủ chuẩn hoá như nccTen): NFC, chữ thường, gộp khoảng trắng */
const nccRvKey_ = s => String(s || '').normalize('NFC').trim().replace(/\s+/g, ' ').toLowerCase()

export default function SupplierPage() {
  const off = useItemOff()
  const giaOn = !off('dsncc', 'price')   // N21 cấp 4: Giá và khoảng giá
  const anhDaOn = !off('dsncc', 'tabPj') && !off('dsduan', 'tabImg')   // ảnh dự án ở chế độ Hồ sơ (chỉ khi hãng chưa có ảnh sản phẩm)
  const gtOn = !off('dsncc', 'tabIntro'), lhOn = !off('dsncc', 'lienHe')
  const L = useLogos()
  const NI = useNccInfo()
  const canEdit = useQsCan()('dsncc', 'edit')
  const [creating, setCreating] = useState(false)
  const { products, projects: tatCa, panelVisible } = useQs()
  const projects = useMemo(() => ownProjs(tatCa), [tatCa])   // dự án chung của công ty khác không tính là dự án đang dùng hãng này
  /* Mức theo thương hiệu của người xem (me.brandScope): thương hiệu mức Ẩn không có thẻ (kể cả thẻ tạo tay). Máy chủ đã bỏ sản phẩm
     của thương hiệu đó trừ sản phẩm do chính người xem tạo; ở đây bỏ thêm phần còn sót (bản đệm cũ) */
  const brandScope = useAccess().brandScope
  const meName = String(useQsStore(s => s.me && s.me.username) || '')
  /* Chia sẻ Dezon, nơi "ncc" (dezonNoi, lib/dezonPlace.js): dòng kho chung của thương hiệu mức Ẩn ở tab này không gom vào thẻ,
     mức Không giá thì ẩn giá; trừ dòng của nhà cung cấp được chỉ định cho công ty (chưa ghi thương hiệu thì gom theo tên nhà cung cấp) */
  const dzNoi = useQsStore(s => s.dezonNoi)
  const dzNcc = useMemo(() => placeCfg(dzNoi, 'ncc'), [dzNoi])
  const [q, setQ] = useState('')
  const [nganhF, setNganhF] = useState({})
  const [open, setOpen] = useState(false)
  const [ddq, setDdq] = useState('')            // ô tìm trong danh sách Ngành hàng
  const [view, setViewSt] = useState(vGet)
  const setView = v => { setViewSt(v); try { localStorage.setItem(V_LS, v) } catch (e) { /* bỏ qua */ } }
  const [detail, setDetail] = useState('')
  const [cols, setColsSt] = useState(() => { try { return { ...COLS_DEF, ...JSON.parse(localStorage.getItem('qs_sup_cols') || '{}') } } catch (e) { return COLS_DEF } })
  const colK = view === 'row' ? 'hang' : view   // chế độ Hồ sơ: số nhà cung cấp trên 1 trang
  const setCols = n => setColsSt(c => { const x = { ...c, [colK]: n }; try { localStorage.setItem('qs_sup_cols', JSON.stringify(x)) } catch (e) { /* bỏ qua */ } return x })
  const nCol = cols[colK] || COLS_DEF[colK] || 5
  const [statVer, setStatVer] = useState(0)
  const ddRef = useRef(null)
  /* "Dự án đang dùng" cần thương hiệu của mọi dự án: chỉ đếm khi trang Nhà cung cấp đang hiện (các tab luôn được mount,
     trước đây mở QS là đếm hết dù đang ở tab khác); rời trang thì thôi chờ (số đã đếm nhớ trong phiên) */
  const vis = panelVisible('dsncc')
  const [rv, setRv] = useState(0)
  useEffect(() => onStatsReset(() => { setStatVer(v => v + 1); setRv(v => v + 1) }), [])
  /* NCC công ty tạo đang chờ Dezon Pro duyệt lên kho Dezon / bị từ chối: {khoá tên: mục}; lỗi tải thì không gắn nhãn */
  const [ncRv, setNcRv] = useState({})
  useEffect(() => {
    if (!vis) return undefined
    const ac = new AbortController()
    api.listSupplierReviews(ac.signal).then(r => {
      if (ac.signal.aborted) return
      const m = {}
      ;((r && r.items) || []).forEach(x => { const k = nccRvKey_(x && x.ten); if (k && (x.trangThai === 'cho' || x.trangThai === 'tuChoi')) m[k] = x })
      setNcRv(m)
    }, () => { /* bỏ qua: không có nhãn */ })
    return () => ac.abort()
  }, [vis, NI.info, rv])
  useEffect(() => {
    if (!vis) return undefined
    setStatVer(v => v + 1)   // số đã do trang khác đếm xong (loadStats_ không còn mã cần đọc nên không báo): projOf tính lại
    const ctl = new AbortController()
    loadStats_(projects || [], () => { if (!ctl.signal.aborted) setStatVer(v => v + 1) }, { signal: ctl.signal })
    return () => ctl.abort()
  }, [projects, vis, rv])
  useEffect(() => {
    if (!open) return undefined
    const down = e => { if (ddRef.current && !ddRef.current.contains(e.target)) setOpen(false) }
    document.addEventListener('mousedown', down)
    return () => document.removeEventListener('mousedown', down)
  }, [open])

  /* Gom sản phẩm theo thương hiệu */
  const sups = useMemo(() => {
    const m = {}
    const lvOf = scopeLevel(brandScope)
    const an = ten => lvOf(ten) === 'hidden'
    ;(products || []).forEach(p0 => {
      const p = cutRow(p0, dzNcc); if (!p) return
      const k = s_(p.thuongHieu) || (isOwnRow(p, dzNoi) ? s_(nccOf(p)) : ''); if (!k) return
      // sản phẩm không rõ người tạo (cột bị ẩn) thì theo máy chủ; người khác tạo thì bỏ
      if (an(k) && p.nguoiTao !== undefined && s_(p.nguoiTao) !== meName) return
      const o = m[k] || (m[k] = { ten: k, sp: [], nganh: {}, hm: {}, dist: {}, min: Infinity, max: 0 })
      o.sp.push(p)
      /* ngành hàng = hạng mục của sản phẩm trên cây hạng mục (cùng tên với trang Danh sách sản phẩm, vd 3.2.6.1 Thiết bị đèn) */
      const ng = spNodeCodeOf_(p); if (ng) o.nganh[ng] = (o.nganh[ng] || 0) + 1
      const hm = s_(p.hangMuc); if (hm) o.hm[hm] = (o.hm[hm] || 0) + 1
      const d = s_(p.ncc); if (d) o.dist[d] = (o.dist[d] || 0) + 1
      // giá bị ẩn theo người tạo / NCC (số 0 giả): không tính vào khoảng giá, đếm để không ghi "Chưa có giá"
      if (prodGiaHid(p)) { o.an = (o.an || 0) + 1; return }
      const g = Number(p.donGiaBan) || 0; if (g > 0) { o.min = Math.min(o.min, g); o.max = Math.max(o.max, g) }
    })
    /* Nhà cung cấp tạo tay (nccInfo có taoTay) chưa có sản phẩm nào mang thương hiệu đó: thêm thẻ 0 sản phẩm;
       ngành hàng lấy theo mã ngành đã chọn khi tạo (nếu có) */
    const daCo = new Set(Object.keys(m).map(qbNorm_))
    Object.keys(NI.info || {}).forEach(k => {
      const h = NI.info[k]; const ten = s_(k)
      if (!ten || !h || !h.taoTay || daCo.has(qbNorm_(ten)) || an(ten)) return
      daCo.add(qbNorm_(ten))
      const ng = s_(h.nganh)
      m[ten] = { ten, sp: [], nganh: ng ? { [ng]: 0 } : {}, hm: {}, dist: {}, min: Infinity, max: 0, taoTay: true }
    })
    return Object.values(m).sort((a, b) => b.sp.length - a.sp.length || a.ten.localeCompare(b.ten, 'vi'))
  }, [products, NI.info, brandScope, meName, dzNoi, dzNcc])
  /* Dự án đang dùng từng thương hiệu (theo dòng báo giá) */
  const projOf = useMemo(() => {
    const m = {}
    // khoá không phân biệt hoa thường / dấu: nhà cung cấp ghi trên dezon.vn ("Dulux") khớp thương hiệu sản phẩm ("DULUX")
    // mỗi dự án chỉ 1 lần / khoá ("Dulux" và "DULUX" trong cùng dự án)
    ;(projects || []).forEach(x => { const st = statCache[x.maDA]; new Set(((st && st.ncc) || []).map(qbNorm_)).forEach(k => { (m[k] = m[k] || []).push(x) }) })
    return m
  }, [projects, statVer])
  const nErr = statErr_(projects)   // đọc lỗi: chưa biết dự án dùng hãng nào, không coi là 0
  const statDone = !nErr && (projects || []).every(x => statCache[x.maDA])

  /* 1 hàng của chế độ Hồ sơ / Danh sách */
  const infoOf = useMemo(() => { const m = {}; Object.keys(NI.info || {}).forEach(k => { m[nccKey_(k)] = NI.info[k] }); return m }, [NI.info])
  function hang(o, thu) {
    const pj = projOf[qbNorm_(o.ten)] || []
    const imgs = anhSp_(o)
    const cho = !imgs.length && anhDaOn && !statDone && !nErr
    // hãng chưa có ảnh sản phẩm nào: dùng ảnh bìa các dự án đang dùng hãng
    if (!imgs.length && anhDaOn) pj.forEach(x => { const st = statCache[x.maDA]; if (st && st.cover && imgs.length < ANH_MAX) imgs.push({ src: mediaUrl(st.cover), ten: 'Dự án ' + (x.ten || x.maDA), kind: 'pj' }) })
    const h = infoOf[nccKey_(o.ten)] || {}
    const logo = L.logos[o.ten]
    const ini = <b className="ini">{o.ten.slice(0, 2).toUpperCase()}</b>
    const rvo = ncRv[nccRvKey_(o.ten)]
    const tuChoi = !!rvo && rvo.trangThai === 'tuChoi'
    return (
      <SupplierRow key={o.ten} ten={o.ten} nguoc={thu % 2 === 1} cho={cho} imgs={imgs} onOpen={() => setDetail(o.ten)}
        ini={ini} logo={logo ? <LogoImg src={mediaUrl(logo)} alt={'Logo ' + o.ten} ini={null} /> : null} dropProps={canEdit ? L.dropProps(o.ten) : {}}
        logoBtn={canEdit && <LogoPick className="qs-sup-r-lgb" title={(logo ? 'Đổi logo ' : 'Thêm logo ') + o.ten} onFile={f => L.upload(o.ten, f)}><Icon name={logo ? 'edit' : 'upload'} size={12} /></LogoPick>}
        tag={rvo ? <span className={'qs-sup-rv' + (tuChoi ? ' no' : '')}
          title={tuChoi ? ('Dezon Pro từ chối' + (rvo.lyDo ? ': ' + rvo.lyDo : '') + '. Sửa lại thông tin để gửi duyệt lại.') : 'Đang chờ Dezon Pro duyệt lên kho Dezon'}>{tuChoi ? 'Từ chối' : 'Chờ duyệt'}</span> : null}
        diaChi={gtOn && lhOn ? s_(h.diaChi) : ''}
        meta={<>
          {o.sp.length ? <span><b>{o.sp.length}</b> sản phẩm</span> : <span>Chưa có sản phẩm</span>}
          <span><b>{statDone ? pj.length : nErr ? '?' : '…'}</b> dự án</span>
        </>} />
    )
  }

  const qq = q.trim().toLowerCase()
  const nSel = Object.keys(nganhF)
  /* Hãng có ảnh lên trước (cùng bậc thì nhiều sản phẩm trước). Hồ sơ / Danh sách: ảnh sản phẩm, rồi ảnh dự án, rồi logo; Lưới nhỏ / Thẻ gọn chỉ hiện logo nên xét logo trước */
  const bacAnh = o => {
    const lg = L.logos[o.ten] ? 1 : 0, sp = o.sp.some(p => img1(p.hinhAnh)) ? 1 : 0
    if (view === 'small' || view === 'logo') return lg * 2 + sp
    const da = !sp && anhDaOn && statDone && (projOf[qbNorm_(o.ten)] || []).some(x => (statCache[x.maDA] || {}).cover) ? 1 : 0
    return sp * 4 + da * 2 + lg
  }
  const shown = sups.filter(o => (!qq || o.ten.toLowerCase().indexOf(qq) >= 0 || Object.keys(o.dist).some(d => d.toLowerCase().indexOf(qq) >= 0))
    && (!nSel.length || nSel.some(n => o.nganh[n] != null)))
    .map(o => ({ o, b: bacAnh(o) })).sort((x, y) => y.b - x.b).map(x => x.o)
  const nganhCnt = {}
  sups.forEach(o => Object.keys(o.nganh).forEach(n => { nganhCnt[n] = (nganhCnt[n] || 0) + 1 }))

  /* Tạo nhà cung cấp: lưu hồ sơ (taoTay) rồi logo nếu có chọn; xong mở trang chi tiết */
  const trung = ten => { const k = nccKey_(ten); return !!k && sups.some(o => nccKey_(o.ten) === k) }
  async function taoNcc({ ten, info, logoFile }) {
    const t = s_(ten)
    if (!t) return false
    if (trung(t)) { toast('Nhà cung cấp ' + t + ' đã có'); return false }
    const key = await NI.create(t, { ...(info || {}), taoTay: true, at: new Date().toISOString() })   // tên đã lưu hoặc false
    if (!key) return false
    const logoOk = logoFile ? await L.upload(key, logoFile) : true
    toast(logoOk ? 'Đã tạo nhà cung cấp ' + key : 'Đã tạo nhà cung cấp ' + key + ', nhưng chưa lưu được logo - thêm lại ở trang chi tiết')
    setCreating(false); setQ(''); setNganhF({}); setDetail(key)
    return true
  }
  const createDlg = <SupplierCreateDlg open={creating} onClose={() => setCreating(false)} onSave={taoNcc} exists={trung} />

  const ds = detail ? sups.find(o => o.ten === detail) : null
  if (ds) return <SupplierDetail o={ds} projs={projOf[qbNorm_(ds.ten)] || []} statDone={statDone} nErr={nErr} onBack={() => setDetail('')} L={L} canEdit={canEdit} />

  return (
    <div className="qs-sup">
      {createDlg}
      <div className="qs-pg-head">
        <span className="qs-pg-total" title={shown.length + ' nhà cung cấp đang hiện'}>{shown.length}</span>
        <div className="qs-pg-mod qs-pg-flt">
          <div className="qs-pg-dd" ref={ddRef}>
            <button type="button" className={`qs-pg-ddb${nSel.length ? ' on' : ''}`} onClick={() => setOpen(v => !v)}>
              {nSel.length === 1 ? <><span className="lb">Ngành hàng:</span> {nodeName(nSel[0])}</> : nSel.length ? <><span className="lb">Ngành hàng:</span> {nSel.length} đã chọn</> : 'Ngành hàng'}
              <Icon name="chevronDown" size={14} />
            </button>
            {open && (
              <div className="qs-pg-ddm multi">
                <div className="qs-pg-ddq"><Icon name="search" size={14} /><input autoFocus placeholder="Tìm ngành hàng…" value={ddq} onChange={e => setDdq(e.target.value)} /></div>
                <div className="qs-pg-ddl">
                  {Object.keys(nganhCnt).sort().filter(n => !ddq.trim() || qbNorm_(n + ' ' + nodeName(n)).indexOf(qbNorm_(ddq.trim())) >= 0).map(n => (
                    <label key={n} className={`qs-pg-ddi${nganhF[n] ? ' on' : ''}`}>
                      <input type="checkbox" checked={!!nganhF[n]} onChange={() => setNganhF(f => { const x = { ...f }; if (x[n]) delete x[n]; else x[n] = 1; return x })} />
                      <span title={n + '. ' + nodeName(n)}>{nodeName(n)}</span><small>{nganhCnt[n]}</small>
                    </label>
                  ))}
                </div>
                <div className="qs-pg-ddf">
                  <button type="button" disabled={!nSel.length} onClick={() => setNganhF({})}>Bỏ chọn</button>
                  <button type="button" className="ok" onClick={() => setOpen(false)}>Xong</button>
                </div>
              </div>
            )}
          </div>
          {nSel.length > 0 && <button type="button" className="qs-pg-clear" onClick={() => setNganhF({})}>Xoá lọc ({nSel.length})</button>}
        </div>
        <div className="qs-pg-mod qs-pg-views" role="group" aria-label="Chế độ xem">
          {VIEWS.map(v => <button type="button" key={v[0]} className={view === v[0] ? 'on' : ''} onClick={() => setView(v[0])}><Icon name={v[2]} size={15} /><span>{v[1]}</span></button>)}
        </div>
        {view !== 'list' && (
          <label className="qs-pg-mod qs-pg-cols" title={view === 'row' ? 'Kéo để đổi số nhà cung cấp trên một trang' : 'Kéo để đổi số cột'}>
            <span>{view === 'row' ? 'Hàng' : 'Cột'}</span>
            <input type="range" min="2" max={view === 'row' ? 5 : 10} step="1" value={nCol} onChange={e => setCols(Number(e.target.value))} />
            <b>{nCol}</b>
          </label>
        )}
        {canEdit && (
          <div className="qs-pg-acts">
            <button type="button" className="qs-pg-new" onClick={() => setCreating(true)} title="Tạo nhà cung cấp mới (chưa cần có sản phẩm)" aria-label="Tạo nhà cung cấp">
              <Icon name="plus" size={15} stroke={2.6} />Tạo nhà cung cấp
            </button>
            <DezonLogoButton L={L} />
          </div>
        )}
        <div className="qs-pg-search qs-pg-mod">
          <Icon name="search" size={16} />
          <input placeholder="Tìm nhà cung cấp…" title="Tìm nhà cung cấp, nhà phân phối" aria-label="Tìm nhà cung cấp, nhà phân phối" value={q} onChange={e => setQ(e.target.value)} />
          {q && <button type="button" className="qs-pg-x" title="Xoá" onClick={() => setQ('')}><Icon name="x" size={16} /></button>}
        </div>
      </div>

      <StatFail n={nErr} />
      {shown.length && (view === 'row' || view === 'list') ? <SupplierRows key={view} items={shown} gon={view === 'list'} hang={nCol} vis={vis} render={hang} /> : shown.length ? (
        <div className={'qs-sup-grid ' + view} style={{ '--cols': nCol }}>
          {shown.map(o => {
            const pj = projOf[qbNorm_(o.ten)] || []
            const ngs = Object.keys(o.nganh).sort((a, b) => o.nganh[b] - o.nganh[a])
            const nTag = nCol <= 3 ? 2 : 1   // số nhãn ngành hàng vừa hàng đầu của thẻ, còn lại gom "+N"
            const logo = L.logos[o.ten]
            const rvo = ncRv[nccRvKey_(o.ten)]
            const tuChoi = !!rvo && rvo.trangThai === 'tuChoi'
            return (
              <div key={o.ten} className="qs-sup-card" style={{ '--h': hue_(o.ten) }} onClick={() => setDetail(o.ten)} title={'Xem nhà cung cấp ' + o.ten}>
                {/* Module 1: logo thương hiệu trong khung tròn (chưa có -> chữ viết tắt + nút Thêm logo) */}
                {view !== 'logo' && (
                  <div className="qs-sup-m1" {...L.dropProps(o.ten)}>
                    <span className={'qs-sup-tron' + (logo ? '' : ' none')}>{logo ? <LogoImg src={mediaUrl(logo)} alt={'Logo ' + o.ten} lazy tron ini={<b className="ini">{o.ten.slice(0, 2).toUpperCase()}</b>} /> : <b className="ini">{o.ten.slice(0, 2).toUpperCase()}</b>}</span>
                    <LogoPick className="qs-sup-logobtn" title={logo ? 'Đổi logo' : 'Thêm logo'} onFile={f => L.upload(o.ten, f)}><Icon name={logo ? 'edit' : 'upload'} size={13} /><span>{logo ? 'Đổi logo' : 'Thêm logo'}</span></LogoPick>
                  </div>
                )}
                {/* Module 2: thông tin (tên, số liệu; Thẻ gọn thêm ngành hàng, giá) */}
                <div className="qs-sup-body">
                  <div className="qs-sup-name">{view === 'logo' && logo && <img className="mini" src={mediaUrl(logo)} alt="" />}<span className="t" title={o.ten}>{o.ten}</span></div>
                  {view === 'logo' && <hr className="qs-sup-hr" />}
                  {view === 'logo' && <div className="qs-sup-tags">{ngs.length ? ngs.slice(0, nTag).map(n => <span key={n} title={n + '. ' + nodeName(n)}>{nodeName(n)}</span>) : <i>Chưa rõ ngành hàng</i>}
                    {ngs.length > nTag ? <span className="more" title={ngs.slice(nTag).map(n => n + '. ' + nodeName(n)).join('\n')}>+{ngs.length - nTag}</span> : null}</div>}
                  <div className="qs-sup-meta">{rvo ? <span className={'qs-sup-rv' + (tuChoi ? ' no' : '')}
                    title={tuChoi ? ('Dezon Pro từ chối' + (rvo.lyDo ? ': ' + rvo.lyDo : '') + '. Sửa lại thông tin để gửi duyệt lại.') : 'Đang chờ Dezon Pro duyệt lên kho Dezon'}>
                    {tuChoi ? 'Từ chối' : 'Chờ duyệt'}</span> : null}{o.sp.length ? <span><b>[{o.sp.length}]</b> sản phẩm</span> : <span>Chưa có sản phẩm</span>}<span><b>[{statDone ? pj.length : nErr ? '?' : '…'}]</b> dự án</span></div>
                  {view === 'logo' && giaOn && o.sp.length > 0 && (o.max > 0 || !o.an) && <div className="qs-sup-price">{o.max > 0 ? (o.min === o.max ? money(o.min) + ' đ' : money(o.min) + ' – ' + money(o.max) + ' đ') : 'Chưa có giá'}</div>}
                </div>
              </div>
            )
          })}
        </div>
      ) : <div className="qs-pg-empty">Không có nhà cung cấp khớp tìm kiếm / bộ lọc.</div>}
    </div>
  )
}

/* Trang chi tiết 1 nhà cung cấp */
/* Chế độ xem tab Sản phẩm của nhà cung cấp (nhớ trong máy): Lưới lớn · Lưới nhỏ · Bảng · Danh sách */
const SPD_VIEWS = [['grid', 'Lưới lớn', 'grid'], ['small', 'Lưới nhỏ', 'table'], ['table', 'Bảng', 'sliders'], ['list', 'Danh sách', 'listLines']]
const spdGet = () => { try { const v = localStorage.getItem('qs_sup_spview'); return SPD_VIEWS.some(x => x[0] === v) ? v : 'grid' } catch (e) { return 'grid' } }
/* 2 nút trên mỗi sản phẩm: "Thêm vào bóc tách" (dự án đang mở; đã có trong dự án -> "Đang có", bấm vẫn cộng số lượng)
   · "Ghi danh vào dự án" (bảng chọn nhiều dự án, dùng lại MultiProjPop của modal Thông tin sản phẩm) */
function SpActs({ p, cur, has, onMulti, compact }) {
  return (
    <div className={'qs-sup-acts' + (compact ? ' compact' : '')} onClick={e => e.stopPropagation()}>
      <button type="button" className={'add' + (has ? ' has' : '')} disabled={!cur}
        title={!cur ? 'Chưa mở dự án nào — chọn dự án ở Bóc tách' : (has ? 'Đã có trong "' + cur.ten + '" — bấm để cộng thêm số lượng' : 'Thêm vào bóc tách của "' + cur.ten + '"')}
        onClick={() => spAddToProject(p)}>
        <Icon name={has ? 'check' : 'plus'} size={13} /><span>{has ? 'Đang có' : 'Thêm vào bóc tách'}</span>
      </button>
      <button type="button" className="multi" title="Ghi danh vào nhiều dự án" onClick={() => onMulti(p)}><Icon name="layers" size={13} /><span>Ghi danh vào dự án</span></button>
    </div>
  )
}
/* Tab con -> mục quyền (N21 cấp 4) */
const TAB_ITEM = { sp: 'tabSp', pj: 'tabPj', dist: 'tabDist', intro: 'tabIntro', partner: 'tabPartner', cat: 'tabCat' }
function SupplierDetail({ o, projs, statDone, nErr, onBack, L, canEdit }) {
  const off = useItemOff()
  const giaOn = !off('dsncc', 'price'), lhOn = !off('dsncc', 'lienHe'), spOn = !off('dsncc', 'tabSp')
  const { cur, lines } = useQs()
  const [multiP, setMultiP] = useState(null)
  const inCur = useMemo(() => {
    const m = {}
    if (cur) (lines || []).forEach(l => { if (l.maSP) m['m:' + l.maSP] = 1; if (l.ten) m['t:' + l.ten] = 1 })
    return m
  }, [cur, lines])
  const has = p => !!(cur && ((p.ma && inCur['m:' + p.ma]) || inCur['t:' + p.ten]))
  const acts = (p, compact) => <SpActs p={p} cur={cur} has={has(p)} onMulti={setMultiP} compact={compact} />
  const [spv, setSpvSt] = useState(spdGet)
  const setSpv = v => { setSpvSt(v); try { localStorage.setItem('qs_sup_spview', v) } catch (e) { /* bỏ qua */ } }
  const [tab0, setTab] = useState(o.sp.length ? 'sp' : 'intro')   // NCC tạo tay chưa có sản phẩm: mở Giới thiệu
  const [hm, setHm] = useState('')
  const [spq, setSpq] = useState('')          // ô tìm sản phẩm của NCC (tên, mã, hạng mục, nhà phân phối; không dấu)
  const [xem, setXem] = useState(null)        // SP đang xem thông tin mở rộng (SpModal) trước khi thêm vào dự án
  const canAssign = useQsStore(s => !!(s.me && (s.me.role === 'super' || s.me.mod)))   // Super Admin, Dev (super có cờ dev), Mod của Dezon Pro
  const [asg, setAsg] = useState(false)       // hộp chỉ định NCC này cho tài khoản nhà cung cấp (Super Admin, Dev, Mod)
  const { specs, error: specErr } = useSpecs()
  const hms = Object.keys(o.hm).sort((a, b) => o.hm[b] - o.hm[a])
  /* Dải hạng mục gọn 1 hàng; tràn thì nút "+N" mở hết (ngAn = số chip bị khuất, đo khi đang gọn); đang gọn thì hạng mục đang lọc đứng đầu để không bị khuất */
  const ngRef = useRef(null)
  const [ngMo, setNgMo] = useState(false)
  const [ngAn, setNgAn] = useState(0)
  const [dist, setDist] = useState('')   // lọc tab Sản phẩm theo nhà phân phối (bấm thẻ ở tab Nhà phân phối)
  const qw = qbNorm_(spq).trim().split(/\s+/).filter(Boolean)
  const sp = o.sp.filter(p => (!hm || s_(p.hangMuc) === hm) && (!dist || s_(p.ncc) === dist)
    && (!qw.length || (t => qw.every(w => t.includes(w)))(qbNorm_([p.ten, p.ma, p.hangMuc, p.dongSanPham, p.ncc].join(' ')))))
  const mo = p => ({ onClick: () => setXem(p), title: 'Bấm để xem thông tin mở rộng (ảnh, thông số, tài liệu)' })
  const dists = Object.keys(o.dist).sort((a, b) => o.dist[b] - o.dist[a])
  /* Số liệu từng nhà phân phối: ảnh 3 sản phẩm đầu, khoảng giá, hạng mục */
  const distSt = useMemo(() => {
    const m = {}
    o.sp.forEach(p => {
      const d = s_(p.ncc); if (!d) return
      const x = m[d] || (m[d] = { imgs: [], min: Infinity, max: 0, hm: {} })
      const im = img1(p.hinhAnh); if (im && x.imgs.length < 3 && x.imgs.indexOf(im) < 0) x.imgs.push(im)
      const g = prodGiaHid(p) ? 0 : Number(p.donGiaBan) || 0; if (g > 0) { x.min = Math.min(x.min, g); x.max = Math.max(x.max, g) }
      if (prodGiaHid(p)) x.an = (x.an || 0) + 1
      const h = s_(p.hangMuc); if (h) x.hm[h] = (x.hm[h] || 0) + 1
    })
    return m
  }, [o.sp])
  const NI = useNccInfo()
  const hs = NI.info[o.ten] || {}
  const saveHs = part => NI.patch(o.ten, part)
  const kTen = qbNorm_(o.ten)
  // số dòng sản phẩm của hãng trong dự án (cộng các cách viết khác hoa thường / dấu của cùng tên, như projOf)
  const nOf = x => { const m = (statCache[x.maDA] || {}).nccN || {}; return Object.keys(m).reduce((t, k) => t + (qbNorm_(k) === kTen ? m[k] : 0), 0) }
  const TABS = [['sp', 'Sản phẩm', o.sp.length], ['pj', 'Dự án đang dùng', projs.length], ['dist', 'Nhà phân phối', dists.length],
    ['intro', 'Giới thiệu', 0], ['partner', 'Đối tác', (hs.doiTac || []).length], ['cat', 'Catalogue', (hs.catalogue || []).length]]
    .filter(t => !off('dsncc', TAB_ITEM[t[0]]))
  const tab = TABS.some(t => t[0] === tab0) ? tab0 : (TABS.length ? TABS[0][0] : '')
  const toDist = d => { if (!spOn) return; setDist(d); setHm(''); setTab('sp') }
  const ngKey = tab + '|' + hms.join('|')
  useLayoutEffect(() => {
    const el = ngRef.current
    if (!el || ngMo) return undefined
    const tinh = () => { const bs = [...el.children]; const top = bs.length ? bs[0].offsetTop : 0; setNgAn(bs.filter(b => b.offsetTop > top + 4).length) }
    tinh()
    const ro = new ResizeObserver(tinh)
    ro.observe(el)
    return () => ro.disconnect()
  }, [ngMo, ngKey])
  const giaCot = giaOn && o.sp.some(p => !prodGiaHid(p))   // mọi sản phẩm bị ẩn giá: bỏ cả cột Giá
  const bang = giaCot ? undefined : { gridTemplateColumns: '60px minmax(0, 3fr) minmax(0, 1.2fr) minmax(0, 1.2fr) 110px 76px' }   // bỏ cột Giá
  return (
    <div className="qs-pd qs-sup-d">
      {xem && <SpModal tab="dsncc" hidePrice={!giaOn} product={xem} specs={specs} specErr={specErr} canEdit={false} onClose={() => setXem(null)} onEdit={() => {}} />}
      {multiP && (
        <MrootPortal>
          <div className="qsc-ov qspl-ov" onMouseDown={e => { if (e.target === e.currentTarget) setMultiP(null) }}>
            <div className="qspl-pd qs-sup-mpbox"><MultiProjPop p={multiP} onClose={() => setMultiP(null)} /></div>
          </div>
        </MrootPortal>
      )}
      <div className="qs-pd-title">
        <button type="button" className="qs-pd-back ic" title="Về danh sách nhà cung cấp" aria-label="Về danh sách nhà cung cấp" onClick={onBack}><Icon name="arrowLeft" size={16} /></button>
        <div className="qs-sup-dlogo" title="Kéo thả hoặc dán (Ctrl+V) ảnh logo vào đây" {...L.dropProps(o.ten)}>
          {L.logos[o.ten] ? <LogoImg src={mediaUrl(L.logos[o.ten])} alt={'Logo ' + o.ten} ini={<span>{o.ten.slice(0, 2).toUpperCase()}</span>} /> : <span>{o.ten.slice(0, 2).toUpperCase()}</span>}
        </div>
        <h1>{o.ten}</h1>
        <LogoPick className="qs-pd-btn ic" title={(L.logos[o.ten] ? 'Đổi logo ' : 'Thêm logo ') + o.ten} onFile={f => L.upload(o.ten, f)}><Icon name={L.logos[o.ten] ? 'edit' : 'upload'} size={14} /></LogoPick>
        {L.logos[o.ten] && <button type="button" className="qs-pd-btn ic" title={'Xoá logo ' + o.ten} aria-label={'Xoá logo ' + o.ten} onClick={() => L.remove(o.ten)}><Icon name="x" size={14} /></button>}
        {canEdit && o.taoTay && !o.sp.length && <DeleteSupplierButton ten={o.ten} onDone={onBack} />}
        {canAssign && <button type="button" className="qs-pd-btn qs-sup-asgbtn" title={'Chỉ định ' + o.ten + ' cho tài khoản nhà cung cấp'} onClick={() => setAsg(true)}><Icon name="tag" size={14} /> Chỉ định</button>}
        {asg && <SupplierAccountPickDlg ncc={o.ten} onClose={() => setAsg(false)} />}
        <span className="sum"><b>{o.sp.length}</b> sản phẩm · <b>{statDone ? projs.length : nErr ? '?' : '…'}</b> dự án đang dùng{giaOn && o.max > 0 ? <> · giá {money(o.min)} – {money(o.max)} đ</> : null}</span>
      </div>
      <div className="qs-sup-dbar">
        <div className="qs-pd-tabs" role="tablist">
          {TABS.map(t => <button type="button" role="tab" key={t[0]} aria-selected={tab === t[0]} className={tab === t[0] ? 'on' : ''} onClick={() => setTab(t[0])}>{t[1]}{t[2] ? <small>{t[2]}</small> : null}</button>)}
        </div>
        {tab === 'sp' && (
          <div className="qs-sup-tools">
            <label className="qs-sup-spq"><Icon name="search" size={14} />
              <input value={spq} placeholder={'Tìm trong ' + o.sp.length + ' sản phẩm: tên, mã…'} onChange={e => setSpq(e.target.value)} />
              {spq && <button type="button" title="Xoá tìm" onClick={() => setSpq('')}><Icon name="x" size={12} /></button>}
            </label>
            {dist && <button type="button" className="qs-sup-distf" title="Bỏ lọc nhà phân phối" onClick={() => setDist('')}>Nhà phân phối: <b>{dist}</b><small>{sp.length}</small><Icon name="x" size={13} /></button>}
            <div className="qs-pd-spv" role="group" aria-label="Chế độ xem sản phẩm">
              {SPD_VIEWS.map(v => <button type="button" key={v[0]} className={spv === v[0] ? 'on' : ''} title={'Xem dạng ' + v[1]} onClick={() => setSpv(v[0])}><Icon name={v[2]} size={15} /><span>{v[1]}</span></button>)}
            </div>
          </div>
        )}
      </div>
      {!TABS.length && <div className="qs-pd-empty">Tài khoản chưa được cấp quyền xem mục nào của nhà cung cấp.</div>}
      {tab === 'sp' && (
        <div className="qs-pd-sec">
          {hms.length > 1 && (
            <div className="qs-pd-spbar">
              <div ref={ngRef} className={'qs-pd-nganh' + (ngMo ? '' : ' fold')}>
                <button type="button" className={!hm ? 'on' : ''} onClick={() => setHm('')}>Tất cả<small>{o.sp.length}</small></button>
                {(ngMo || !hm ? hms : [hm, ...hms.filter(h => h !== hm)]).map(h => <button type="button" key={h} className={hm === h ? 'on' : ''} onClick={() => setHm(h)}>{h}<small>{o.hm[h]}</small></button>)}
              </div>
              {(ngMo || ngAn > 0) && <button type="button" className="qs-sup-ngmore" aria-expanded={ngMo} onClick={() => setNgMo(v => !v)}>{ngMo ? 'Thu gọn' : '+' + ngAn + ' hạng mục'}<Icon name={ngMo ? 'chevronUp' : 'chevronDown'} size={13} /></button>}
            </div>
          )}
          {!o.sp.length ? <div className="qs-pd-empty">Chưa có sản phẩm. Sản phẩm có thương hiệu "{o.ten}" ở Danh sách sản phẩm sẽ hiện ở đây.</div>
            : !sp.length ? <div className="qs-pd-empty">{spq ? <>Không có sản phẩm khớp "{spq}".</> : 'Không có sản phẩm khớp bộ lọc.'}</div> : spv === 'table' ? (
            <div className="qs-pd-sp">
              <div className="qs-pd-sprow head qs-sup-sprow" style={bang}><span>Ảnh</span><span>Sản phẩm</span><span>Mã</span><span>Hạng mục</span><span>Trạng thái</span>{giaCot && <span className="r">Giá</span>}<span /></div>
              {sp.map(p => (
                <div key={p.recordId || p.ma} className="qs-pd-sprow qs-sup-sprow qs-sup-click" style={bang} {...mo(p)}>
                  <ProductThumb product={p} size={44} src={img1(p.hinhAnh)} />
                  <span className="nm" title={p.ten}>{p.ten}</span>
                  <span>{p.ma || (rowHid(p, 'ma') ? '' : '—')}</span>
                  <span>{p.hangMuc || (rowHid(p, 'hangMuc') ? '' : '—')}</span>
                  <span>{p.daDuyet ? 'Đã duyệt' : 'Chưa duyệt'}</span>
                  {giaCot && (prodGiaHid(p) ? <span className="r b" title={NO_GIA} /> : <span className="r b">{money(p.donGiaBan)} đ</span>)}
                  {acts(p, true)}
                </div>
              ))}
            </div>
          ) : spv === 'list' ? (
            <div className="qs-sup-splist">
              {sp.map(p => (
                <div key={p.recordId || p.ma} className="qs-sup-spli qs-sup-click" {...mo(p)}>
                  <span className="im"><ProductThumb product={p} size={96} src={img1(p.hinhAnh)} /></span>
                  <div className="tx"><b title={p.ten}>{p.ten}</b><span>{[p.ma, p.hangMuc, p.ncc].filter(v => s_(v)).join(' · ')}</span><span>{p.daDuyet ? 'Đã duyệt' : 'Chưa duyệt'}</span></div>
                  {giaOn && !prodGiaHid(p) && <b className="tt">{money(p.donGiaBan)} đ</b>}
                  {acts(p)}
                </div>
              ))}
            </div>
          ) : (
          <div className={'qs-pd-spgrid' + (spv === 'small' ? ' small' : '')}>
            {sp.map(p => (
              <div key={p.recordId || p.ma} className="qs-pd-spcard qs-sup-click" {...mo(p)}>
                <div className="img"><ProductThumb product={p} size={56} fill src={img1(p.hinhAnh)} /></div>
                <b title={p.ten}>{p.ten}</b>
                <span className="br">{[p.ma, p.hangMuc].filter(v => s_(v)).join(' · ')}</span>
                <div className="ft"><span>{p.daDuyet ? 'Đã duyệt' : 'Chưa duyệt'}</span>{giaOn && !prodGiaHid(p) && <b className="tt">{money(p.donGiaBan)} đ</b>}</div>
                {acts(p, spv === 'small')}
              </div>
            ))}
          </div>
          )}
        </div>
      )}
      {tab === 'pj' && (
        <div className="qs-pd-sec">
          <StatFail n={nErr} />
          {projs.length ? (
            <div className="qs-sup-pj">
              {[...projs].sort((a, b) => nOf(b) - nOf(a) || s_(a.ten).localeCompare(s_(b.ten), 'vi')).map(x => {
                const st = statCache[x.maDA] || {}
                const tt = x.trangThai || 'Bản nháp'
                const sub = [x.diaChi, x.phanKhuc, x.namHoanThien].filter(v => s_(v)).join(' · ')
                return (
                  <button type="button" key={x.maDA} className="qs-sup-pjc" title={'Xem chi tiết dự án ' + x.ten} onClick={() => showTab('dsduan', { detail: x.maDA })}>
                    <span className="cv" style={{ '--h': hue_(x.ten) }}>
                      {st.cover ? <img src={mediaUrl(st.cover)} alt="" loading="lazy" /> : <b className="ini">{s_(x.ten).split(/\s+/).filter(Boolean).slice(0, 2).map(w => w[0]).join('').toUpperCase() || '?'}</b>}
                      <span className={'st' + (tt === 'Hoàn thành' ? ' ok' : '')}>{tt}</span>
                      {nOf(x) > 0 && <span className="n">{nOf(x)} sản phẩm {o.ten}</span>}
                      {st.nAnh > 1 && <span className="na"><Icon name="grid" size={12} /> {st.nAnh}</span>}
                    </span>
                    <span className="tx">
                      <b>{x.ten}</b>
                      <span className={sub ? '' : 'nil'}>{sub || 'Chưa có địa điểm'}</span>
                      {s_(x.khachHang) && <small>Khách hàng: {x.khachHang}</small>}
                    </span>
                  </button>
                )
              })}
            </div>
          ) : <div className="qs-pd-empty">{statDone ? 'Chưa có dự án nào dùng sản phẩm của nhà cung cấp này.' : nErr ? 'Chưa tải được số liệu dự án.' : 'Đang đếm…'}</div>}
        </div>
      )}
      {tab === 'dist' && (
        <div className="qs-pd-sec">
          {dists.length ? (
            <div className="qs-sup-pj">
              {dists.map(d => {
                const x = distSt[d] || { imgs: [], min: Infinity, max: 0, hm: {} }
                const logo = L.logos[d]
                const hmT = Object.keys(x.hm).sort((a, b) => x.hm[b] - x.hm[a])
                const lh = NI.info[d] || {}
                const lien = [lh.dienThoai, lh.diaChi].filter(v => s_(v)).join(' · ')
                return (
                  <div key={d} role="button" tabIndex={0} className="qs-sup-pjc qs-sup-dc" title={'Xem ' + o.dist[d] + ' sản phẩm ' + o.ten + ' của ' + d}
                    onClick={e => { if (e.target.closest && e.target.closest('input,.qs-sup-logobtn')) return; toDist(d) }} onKeyDown={e => { if (e.key === 'Enter') toDist(d) }}>
                    <span className={'cv' + (logo ? '' : x.imgs.length ? ' col' : '')} style={{ '--h': hue_(d) }} {...L.dropProps(d)}>
                      {logo ? <LogoImg src={mediaUrl(logo)} alt={'Logo ' + d} lazy ini={<b className="ini">{d.slice(0, 2).toUpperCase()}</b>} />
                        : x.imgs.length ? x.imgs.map((u, j) => <SpCell key={j} Tag="i" src={u} />)
                          : <b className="ini">{d.slice(0, 2).toUpperCase()}</b>}
                      <span className="n">{o.dist[d]} sản phẩm</span>
                      <LogoPick className="qs-sup-logobtn" title={logo ? 'Đổi logo' : 'Thêm logo'} onFile={f => L.upload(d, f)}><Icon name={logo ? 'edit' : 'upload'} size={13} /><span>{logo ? 'Đổi logo' : 'Thêm logo'}</span></LogoPick>
                    </span>
                    <span className="tx">
                      <b>{d}</b>
                      {giaOn && (x.max > 0 || !x.an) && <span>{x.max > 0 ? (x.min === x.max ? money(x.min) + ' đ' : money(x.min) + ' – ' + money(x.max) + ' đ') : 'Chưa có giá'}</span>}
                      {hmT.length > 0 && <span className="hm">{hmT.slice(0, 3).map(h => <em key={h}>{h}</em>)}{hmT.length > 3 && <em>+{hmT.length - 3}</em>}</span>}
                      {lhOn && <small className={lien ? '' : 'nil'}>{lien || 'Chưa có thông tin liên hệ'}</small>}
                    </span>
                  </div>
                )
              })}
            </div>
          ) : <div className="qs-pd-empty">{o.sp.length ? 'Sản phẩm chưa ghi nhà phân phối.' : 'Chưa có sản phẩm nên chưa có nhà phân phối.'}</div>}
        </div>
      )}
      {tab === 'intro' && <div className="qs-pd-sec"><IntroTab key={o.ten} ten={o.ten} d={hs} onSave={saveHs} /></div>}
      {tab === 'partner' && <div className="qs-pd-sec"><PartnerTab ten={o.ten} d={hs} onSave={saveHs} projs={projs} /></div>}
      {tab === 'cat' && <div className="qs-pd-sec"><CatalogueTab key={o.ten} ten={o.ten} d={hs} onSave={saveHs} sp={o.sp} /></div>}
    </div>
  )
}
