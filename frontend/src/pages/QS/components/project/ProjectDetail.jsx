import { useEffect, useMemo, useRef, useState } from 'react'
import Icon from '../../../../components/ui/Icon'
import ProductThumb from '../common/ProductThumb'
import ImgViewer from '../common/ImgViewer'
import * as api from '../../api/qsApi'
import { mediaUrl } from '../../api/files'
import { safeUrl_, money, m2Text } from '../../lib/format.js'
import { lineOwnerAn, anCount } from '../../lib/lineOwner.js'
import { dezonUrl_, NEN_TANG, nenTangOf, LOAI_DU_AN, sameNameGroups_, projNameKey_ } from '../../lib/dashModel.js'
import { qsToast as toast, qsConfirm } from '../common/dialogs'
import { HeroSlider, ImageManager, anhUrl_ } from './ProjectImages'
import { nodeName } from '../../lib/tree.js'
import { uploadRaw } from '../../api/files'
import { qsAsk } from '../common/dialogs'
import { showTab, isSharedProj, isPeerProj, onList, ownProjs, sharedPart } from '../../state/store'
import { resolveProjectEdit, editProjectForm } from './projectActions'
import { statCache, loadStats_, statErr_ } from './projectStats'
import StatFail from './StatFail'
import { itemOff, useItemOff } from './itemAccess'
import { ListReviewBar } from './listReview'
import { useQs } from '../../state/QsData'
import SearchSelect from '../common/SearchSelect'
import { nccSession_ } from '../products/list/spActions'
import { useAccess } from '../../../../services/accessService'
import { useQsSession } from '../../session/QsSession'
import '../supplier/supplier.css'
const REL_HUES = [212, 196, 168, 28, 262, 340, 145, 18]
const relHue_ = s => { let h = 0; for (const c of String(s || '')) h = (h * 31 + c.charCodeAt(0)) >>> 0; return REL_HUES[h % REL_HUES.length] }

/* Trang chi tiết 1 dự án (mở từ trang Danh sách dự án, tham khảo trang dự án của dezon.vn):
   tên dự án ở đầu trang · ảnh công trình của dự án (dữ liệu phụ 'anhDuAn', trình chiếu như dezon.vn; chưa có thì bấm để thêm) · tab Thông tin (bảng thông tin 2 cột nhãn IN HOA : giá trị + giới thiệu) / Hình ảnh / Sản phẩm /
   Nhà cung cấp / Dự án liên quan. Dữ liệu: thông tin dự án + các dòng báo giá (api.getLines).
   Props: p (dự án), projects (để tìm dự án liên quan), onBack(), onOpenBoc(p), onOpen(p) (mở dự án liên quan). */
const kv_ = x => { const a = String(x.diaChi || '').split(',').map(t => t.trim()).filter(Boolean); return a.length ? a[a.length - 1] : '' }
const img1 = v => (v ? mediaUrl(String(v).split('\n')[0].trim()) : '')
const s_ = v => String(v == null ? '' : v).trim()
const nccKey_ = v => s_(v).replace(/\s+/g, ' ').toLowerCase()   // so tên nhà cung cấp như nccKey máy chủ
const TABS = [['info', 'Thông tin'], ['img', 'Hình ảnh'], ['ncc', 'Nhà cung cấp'], ['sp', 'Sản phẩm'], ['rel', 'Dự án liên quan'], ['boq', 'BOQ']]
const TAB_ITEM = { img: 'tabImg', sp: 'tabSp', ncc: 'tabNcc', rel: 'tabRel', boq: 'tabBoq' }
/* Ngành hàng của 1 dòng = đề mục cấp 3 của cây hạng mục (3.2.5 Thiết bị vệ sinh, 3.2.6 Thiết bị điện…); đề mục ngắn hơn giữ nguyên */
/* Cột Tầng của bảng / thẻ sản phẩm: sản phẩm ghi trên dezon.vn (dz) không có tầng -> nhóm hàng */
const tangOf_ = l => (l.dz ? (l.nhomDz || 'Trên Dezon.vn') : (l.tang || 'Chưa phân tầng'))
/* 1 dòng bảng sản phẩm: dòng báo giá, hoặc sản phẩm ghi trên dezon.vn (tên mở trang sản phẩm, không có SL / giá) */
/* Đơn giá / Thành tiền bị bỏ quyền xem (N21 cấp 4): bỏ 2 cột tiền, lưới còn 5 cột */
/* Dự án của Dezon được chia sẻ mà không cho xem giá (phanChiaSe.gia = false, prop noGia): cũng bỏ 2 cột tiền */
const giaOn_ = noGia => !noGia && !itemOff('dsduan', 'spGia')
const spGrid_ = noGia => (giaOn_(noGia) ? undefined : { gridTemplateColumns: '60px minmax(0, 3fr) minmax(0, 1.2fr) minmax(0, 1fr) 60px' })
function SpHead({ noGia }) {
  return <div className="qs-pd-sprow head" style={spGrid_(noGia)}><span>Ảnh</span><span>Sản phẩm</span><span>Thương hiệu</span><span>Tầng</span><span className="r">SL</span>{giaOn_(noGia) && <><span className="r">Đơn giá</span><span className="r">Thành tiền</span></>}</div>
}
// dòng bị ẩn giá theo người tạo / NCC: máy chủ trả số 0 giả -> để trống
const NO_GIA = 'Bạn chưa được cấp quyền xem giá của dòng này'
function SpRow({ l, onView, noGia }) {
  const href = l.dz && l.link ? safeUrl_(l.link) : '#'
  return (
    <div className="qs-pd-sprow" style={spGrid_(noGia)}>
      <ProductThumb product={l} size={44} src={img1(l.hinhAnh)} onClick={l.hinhAnh ? () => onView(img1(l.hinhAnh)) : undefined} />
      {href !== '#' ? <a className="nm" href={href} target="_blank" rel="noopener noreferrer" title={'Mở ' + l.ten + ' trên Dezon'}>{l.ten}</a> : <span className="nm" title={l.ten}>{l.ten}</span>}
      <span>{l.thuongHieu || '—'}</span>
      <span>{tangOf_(l)}</span>
      <span className="r">{l.dz ? '—' : Number(l.soLuong) || 0}</span>
      {giaOn_(noGia) && <span className="r" title={lineOwnerAn(l) ? NO_GIA : undefined}>{l.dz ? '—' : lineOwnerAn(l) ? '' : money(l.donGiaBan)}</span>}
      {giaOn_(noGia) && <span className="r b" title={lineOwnerAn(l) ? NO_GIA : undefined}>{l.dz ? '—' : lineOwnerAn(l) ? '' : money(l.thanhTienBan)}</span>}
    </div>
  )
}
const nganh_ = l => { if (l.dz) return '__dz'; const c = s_(l.nhom); if (!c) return ''; const a = c.split('.'); return a.length > 3 ? a.slice(0, 3).join('.') : c }
/* Thu gọn module (ảnh / thông tin) nhớ trong máy */
const FOLD_LS = 'qs_pd_fold'
const foldGet = () => { try { return JSON.parse(localStorage.getItem(FOLD_LS) || '{}') || {} } catch (e) { return {} } }
const foldSet = v => { try { localStorage.setItem(FOLD_LS, JSON.stringify(v)) } catch (e) { /* bỏ qua */ } }
const BOQ_ACCEPT = '.xlsx,.xls,.csv,.pdf'
/* Khối Thông tin cơ bản + bảng Thông tin: [nhãn, khoá, kiểu] - cùng 1 bảng cho xem và sửa tại chỗ (nút Sửa thông tin / Yêu cầu sửa).
   Khu vực (khoá null) tự lấy từ đoạn cuối Địa điểm, Mã dự án (kiểu 'ma') tự tạo khi nhập: cả hai không sửa được. Hàng 'edit' chỉ hiện khi sửa (VAT, link Dezon). */
const TRANG_THAI = ['Bản nháp', 'Đang thực hiện', 'Hoàn thành']
/* Thông tin cơ bản (như trang dự án dezon.vn, 2 cột nhãn : giá trị, đọc theo hàng): Công ty = cột studio (migration 0038);
   Nhóm thiết kế / Nhiếp ảnh gia / Nhà thầu thi công / Năm hoàn thiện = migration 0039. Còn lại là Thông tin nâng cao */
const BASIC_ROWS = [
  ['Dự án', 'ten'], ['Công ty', 'studio'],
  ['Địa điểm', 'diaChi'], ['Nhóm thiết kế', 'nhomThietKe'],
  ['Kiến trúc sư', 'kienTrucSu'], ['Nhiếp ảnh gia', 'nhiepAnhGia'],
  ['Nhà thầu thi công', 'nhaThauThiCong'], ['Năm hoàn thiện', 'namHoanThien', 'nam'],
  ['Khu vực', null], ['Mã dự án', 'maDA', 'ma'],
  ['Loại hình dự án', 'loaiHinh', 'lh'], ['Mã báo giá', 'maBaoGia'],
  ['Báo giá', null, 'bg'],
]
/* Phiếu IT #20: Báo giá (số dòng + tổng tiền của bản nháp, chỉ xem) và Mã báo giá đưa lên Thông tin cơ bản;
   Công ty / Kiến trúc sư bấm được để mở hồ sơ ở trang Đơn vị thiết kế (HS_LINK: khoá -> loại hồ sơ) */
const HS_LINK = { studio: 'studio', kienTrucSu: 'kts' }
const INFO_ROWS = [
  ['Khách hàng', 'khachHang'], ['Điện thoại', 'sdt'],
  ['Loại dự án', 'phanKhuc'], ['Nền tảng', 'nenTang', 'nt'],
  ['Quy mô', 'quyMo'],
  ['Tổng diện tích', 'tongDT', 'm2'], ['Diện tích báo giá', 'dtBaoGia', 'm2'],
  ['Trạng thái', 'trangThai', 'tt'], ['Tiến độ', 'tienDo', 'pct'],
  ['VAT', 'vat', 'vat', 'edit'], ['Link Dezon', 'linkDezon', 'url', 'edit'],
]
const INTRO_ROWS = [['Giới thiệu dự án', 'gioiThieu', 'Đoạn giới thiệu công trình (bố cục, vật liệu, điểm nổi bật)'], ['Nhu cầu', 'nhuCau', 'Nhu cầu của khách hàng'], ['Hiện trạng', 'hienTrang', 'Hiện trạng công trình / mặt bằng (in trên tờ bìa báo giá)'], ['Ghi chú', 'ghiChu', 'Ghi chú cho bản nháp này']]
/* Nhãn của từng khoá (phiếu yêu cầu sửa hiện cũ -> mới) */
const FIELD_LABELS = {}
const ALL_ROWS = BASIC_ROWS.concat(INFO_ROWS, INTRO_ROWS)
ALL_ROWS.forEach(r => { if (r[1]) FIELD_LABELS[r[1]] = r[0] })
const draftOf_ = p => {
  const o = {}
  ALL_ROWS.forEach(r => { if (r[1]) o[r[1]] = s_(p[r[1]]) })
  o.tienDo = Number(p.tienDo) || 0
  o.vat = s_(p.vat === '' || p.vat == null ? 0 : p.vat)
  if (TRANG_THAI.indexOf(o.trangThai) < 0) o.trangThai = TRANG_THAI[0]
  return o
}
/* Chế độ xem tab Sản phẩm (nhớ trong máy): Bảng · Lưới thẻ · Theo tầng (bảng gom nhóm theo tầng, có tổng từng tầng) */
const SP_VIEWS = [['table', 'Bảng', 'table'], ['grid', 'Lưới thẻ', 'grid'], ['floor', 'Theo tầng', 'layers']]
const SPV_LS = 'qs_pd_spview'
const spvGet = () => { try { const v = localStorage.getItem(SPV_LS); return SP_VIEWS.some(x => x[0] === v) ? v : 'table' } catch (e) { return 'table' } }

/* Khối Nhu cầu / Hiện trạng / Ghi chú: khung thẻ, tách đoạn theo dòng trống; chữ dài (bài giới thiệu dự án) thu gọn còn ~5 dòng + Xem thêm */
const INTRO_LONG = 480
function IntroBlock({ title, text, fieldKey, hit }) {
  const t = s_(text)
  const long = t.length > INTRO_LONG
  const [open, setOpen] = useState(false)
  const paras = t.split(/\n\s*\n|\n/).map(s_).filter(Boolean)
  return (
    <section data-pd-field={fieldKey || undefined} className={'qs-pd-intro' + (long && !open ? ' clamp' : '') + (hit ? ' qs-pd-hit' : '')}>
      <h3><Icon name="fileText" size={15} /> {title}</h3>
      <div className="tx">{paras.map((x, i) => <p key={i}>{x}</p>)}</div>
      {long && <button type="button" className="more" onClick={() => setOpen(!open)}>{open ? 'Thu gọn' : 'Xem thêm'}<Icon name={open ? 'chevronUp' : 'chevronDown'} size={14} /></button>}
    </section>
  )
}

export default function ProjectDetail({ p, projects, locate, onLocateDone, onBack, onOpenBoc, onOpen }) {
  const [lines, setLines] = useState(null)
  const [err, setErr] = useState('')
  const [tab0, setTab] = useState('info')
  const pdRef = useRef(null)
  const ycRef = useRef(null)
  const [hitFields, setHitFields] = useState(() => new Set())
  const [hitYc, setHitYc] = useState(false)
  const hitTimerRef = useRef(null)
  useEffect(() => () => { if (hitTimerRef.current) clearTimeout(hitTimerRef.current) }, [])
  /* Phân quyền N21 cấp 4 (QS > Danh sách dự án): tab con, Thông tin nâng cao, điện thoại, tiền */
  const off = useItemOff()
  /* Dự án của Dezon được chia sẻ (ro): chỉ xem, không sửa / tải lên / gửi yêu cầu sửa; phần không được chia sẻ thì ẩn hẳn:
     boc = dòng bóc tách (tab Sản phẩm, Nhà cung cấp, BOQ trong hệ thống, nút mở Bóc tách), anh = ảnh, taiLieu = file BOQ,
     khach = khách hàng / điện thoại / địa điểm, gia = giá bán và tổng tiền.
     Dự án chung của công ty khác (peer, N63): chỉ tên, ảnh, khu vực, sản phẩm, nhà cung cấp; bỏ hẳn trạng thái, thông tin nâng cao,
     giới thiệu, BOQ, link Dezon */
  const ro = isSharedProj(p), peer = isPeerProj(p)
  const bocOn = sharedPart(p, 'boc'), anhOn = sharedPart(p, 'anh'), tlOn = sharedPart(p, 'taiLieu'), khachOn = sharedPart(p, 'khach')
  const noGiaShare = !sharedPart(p, 'gia')
  const tabs = TABS.filter(t => (!TAB_ITEM[t[0]] || !off('dsduan', TAB_ITEM[t[0]])) && !(ro && (
    (t[0] === 'img' && !anhOn) || ((t[0] === 'sp' || t[0] === 'ncc') && !bocOn) || (t[0] === 'boq' && (peer || (!bocOn && !tlOn))))))
  const tab = tabs.some(t => t[0] === tab0) ? tab0 : 'info'
  const imgOn = !off('dsduan', 'tabImg') && anhOn, advOn = !peer && !off('dsduan', 'infoAdv'), sdtOn = !off('dsduan', 'khachSdt') && khachOn
  const giaOn = !noGiaShare && !off('dsduan', 'spGia'), tongOn = !noGiaShare && !off('dsduan', 'tong')
  const gopOn = giaOn && tongOn   // tổng từng tầng / từng nhà cung cấp (cộng lại ra tổng báo giá)
  const hideF = INFO_ROWS.filter(r => !advOn || (r[1] === 'sdt' && !sdtOn) || (r[1] === 'khachHang' && !khachOn)).map(r => r[1])   // trường không được xem: không hiện, không gửi
  const basicRows = peer ? BASIC_ROWS.filter(r => r[1] === 'ten' || (r[0] === 'Khu vực' && kv_(p))) : khachOn ? BASIC_ROWS : BASIC_ROWS.filter(r => r[1] !== 'diaChi' && r[0] !== 'Khu vực')
  const [view, setView] = useState('')
  const [anh, setAnh] = useState(null)          // ảnh công trình (mảng URL), null = đang tải
  const fileRef = useRef(null)
  const [fold, setFoldSt] = useState(foldGet)
  const toggleFold = k => setFoldSt(f => { const n = { ...f, [k]: !f[k] }; foldSet(n); return n })
  const [nganh, setNganh] = useState('')        // lọc tab Sản phẩm theo ngành hàng
  const [nccOpen, setNccOpen] = useState('')    // tab Nhà cung cấp: thẻ đang chọn ('' = hiện sản phẩm mọi nhà)
  const [spv, setSpvSt] = useState(spvGet)
  const setSpv = v => { setSpvSt(v); try { localStorage.setItem(SPV_LS, v) } catch (e) { /* bỏ qua */ } }
  const [boq, setBoq] = useState(null)          // file BOQ đính kèm (mảng {url, name, at})
  const [nccDz, setNccDz] = useState(null)      // nhà cung cấp ghi trên dezon.vn (khoá nccDezon, lượt nhập dezon.vn): [{ten, link, moTa}]
  const [spDz, setSpDz] = useState(null)        // sản phẩm ghi trên dezon.vn (khoá spDezon): [{ten, link, anh, thuongHieu, nhom}]
  const [nccThem, setNccThem] = useState([])    // nhà cung cấp thêm tay (khoá nccThem, phiếu IT #52 #83): [{ten, at}]
  const { products } = useQs()
  const { isSuper, isMod } = useQsSession()
  const nccChinh = isSuper || isMod   // Super Admin, Dev (super có cờ dev), Mod: nút ghi "Thêm nhà cung cấp"; tài khoản khác ghi "Ghi danh"
  /* Gợi ý tên nhà cung cấp: nhà cung cấp + thương hiệu của danh mục sản phẩm, xếp A-Z */
  const nccGoiY = useMemo(() => {
    const m = {}
    ;(products || []).forEach(x => [x.ncc, x.thuongHieu].forEach(v => { const t = s_(v); if (t && !m[t.toLowerCase()]) m[t.toLowerCase()] = t }))
    return Object.values(m).sort((a, b) => a.localeCompare(b, 'vi'))
  }, [products])
  const [nccPick, setNccPick] = useState(false)
  const nccInRef = useRef(null)
  useEffect(() => { if (nccPick && nccInRef.current) nccInRef.current.focus() }, [nccPick])
  const maRef = useRef(p.maDA)
  maRef.current = p.maDA
  /* Ghi nccThem: đọc lại bản đang lưu trên máy chủ (Super có thể vừa duyệt thêm tên) rồi chỉ thêm / bỏ đúng 1 tên.
     add = true: thêm ten; false: bỏ ten. Trả 'ok' | 'co' (đã có sẵn) | '' (lỗi, đã báo) */
  async function saveNccThem(ten, add) {
    const ma = p.maDA
    let cur
    try {
      const d = await api.getProjData(ma)
      cur = Array.isArray(d && d.nccThem) ? d.nccThem.filter(x => x && s_(x.ten)) : []
    } catch (e) { toast('Lỗi đọc nhà cung cấp của dự án: ' + ((e && e.message) || e)); return '' }
    const k = nccKey_(ten)
    const had = cur.some(x => nccKey_(x.ten) === k)
    if (add && had) { if (maRef.current === ma) setNccThem(cur); return 'co' }
    const list = add ? [...cur, { ten: s_(ten), at: new Date().toISOString() }] : cur.filter(x => nccKey_(x.ten) !== k)
    try { await api.setProjData(ma, 'nccThem', list) } catch (e) {
      if (maRef.current === ma) setNccThem(cur)
      toast('Lỗi lưu nhà cung cấp: ' + ((e && e.message) || e)); return ''
    }
    if (maRef.current === ma) setNccThem(list)
    return 'ok'
  }
  /* N68: tài khoản nhà cung cấp xem dự án Dezon / dự án chung (ro) thêm nhà cung cấp = gửi phiếu chờ Super Admin duyệt;
     phiếu đang chờ của công ty cho dự án này hiện thành thẻ mờ "Chờ duyệt" (lỗi tải phiếu thì bỏ qua) */
  useAccess()
  const nccDuyet = ro && nccSession_()
  const [nccWait, setNccWait] = useState([])
  const [nccWaitVer, setNccWaitVer] = useState(0)
  const [nccSending, setNccSending] = useState(false)
  const nccSendRef = useRef(false)
  useEffect(() => {
    setNccWait([])
    if (!nccDuyet) return undefined
    const ac = new AbortController()
    api.listEnrollRequests('pending', ac.signal, 'ncc').then(r => {
      if (ac.signal.aborted) return
      setNccWait(((r && r.requests) || []).filter(x => x && x.kind === 'ncc' && x.projectCode === p.maDA && s_(x.productName)))
    }, () => { /* bỏ qua: không chặn trang */ })
    return () => ac.abort()
  }, [p.maDA, nccDuyet, nccWaitVer])
  /* Chỉ thêm được nhà cung cấp của chính tài khoản (máy chủ cũng chặn): nhà cung cấp ở tab Nhà cung cấp của công ty (thương hiệu
     sản phẩm; không gồm kho Dezon chia sẻ) + nhà cung cấp Dezon được chỉ định; không có tên công ty;
     null = đang tải, {err} = lỗi tải */
  const [nccOwn, setNccOwn] = useState(null)
  const [nccOwnVer, setNccOwnVer] = useState(0)
  useEffect(() => {
    setNccOwn(null)
    if (!nccDuyet) return undefined
    const ac = new AbortController()
    api.supplierRequestOptions(ac.signal).then(r => {
      if (!ac.signal.aborted) setNccOwn({ names: ((r && r.names) || []).map(s_).filter(Boolean) })
    }, e => { if (!ac.signal.aborted) setNccOwn({ err: (e && e.message) || String(e) }) })
    return () => ac.abort()
  }, [p.maDA, nccDuyet, nccOwnVer])
  const nccOwnOk = !!(nccOwn && nccOwn.names)
  useEffect(() => { if (nccPick && nccOwnOk && nccInRef.current) nccInRef.current.focus() }, [nccPick, nccOwnOk])
  async function addNcc(v) {
    let t = s_(v)
    if (v === '__go__') {
      const r = await qsAsk(nccDuyet
        ? { title: 'Gửi duyệt thêm nhà cung cấp', label: 'Tên nhà cung cấp / thương hiệu', placeholder: 'VD: LYK Lighting', ok: 'Gửi duyệt' }
        : { title: 'Thêm nhà cung cấp cho dự án', label: 'Tên nhà cung cấp / thương hiệu', placeholder: 'VD: LYK Lighting', ok: 'Thêm' })
      t = s_(r && r.v != null ? r.v : r)
    }
    setNccPick(false)
    if (!t) return
    const tk = nccKey_(t)
    if (ncc.some(o => nccKey_(o.ten) === tk)) { toast('"' + t + '" đã có trong nhà cung cấp của dự án'); return }
    if (nccDuyet) {
      if (nccWait.some(x => nccKey_(x.productName) === tk)) { toast('Nhà cung cấp "' + t + '" đã gửi duyệt, đang chờ duyệt'); return }
      if (nccSendRef.current) return
      nccSendRef.current = true; setNccSending(true)
      try {
        await api.requestProjectSupplier(p.maDA, t)
        toast('Đã gửi duyệt thêm nhà cung cấp "' + t + '"')
        setNccWaitVer(x => x + 1)
      } catch (e) {
        toast((e && e.message) || String(e))
        if (e && e.status === 409) setNccWaitVer(x => x + 1)   // đồng nghiệp đã gửi: nạp lại để hiện thẻ Chờ duyệt
      } finally { nccSendRef.current = false; setNccSending(false) }
      return
    }
    const r = await saveNccThem(t, true)
    if (r === 'co') toast('"' + t + '" đã có trong nhà cung cấp của dự án')
    else if (r) toast('Đã thêm nhà cung cấp "' + t + '"')
  }
  const [boqBusy, setBoqBusy] = useState(0)
  const boqRef = useRef(null)
  /* Sửa thông tin (migration 0037): người duyệt lưu thẳng, người khác gửi yêu cầu; phiếu chờ duyệt của dự án hiện ở đầu trang */
  const [editing, setEditing] = useState(false)
  const [f, setF] = useState(null)              // bản nháp đang sửa (cùng khoá với INFO_ROWS / INTRO_ROWS)
  const [lyDo, setLyDo] = useState('')
  const [saving, setSaving] = useState(false)
  const setFld = k => e => { const v = e.target.value; setF(x => ({ ...x, [k]: v })) }
  /* Thông tin nâng cao (tab Thông tin, dưới khối cơ bản): mặc định thu gọn, nhớ trong máy; bấm sửa thì mở. Giới thiệu luôn hiện */
  const advOpen = !!fold.advOpen
  const startEdit = () => {
    setF(draftOf_(p)); setLyDo(''); setTab('info'); setEditing(true)
    if (advOn && !fold.advOpen) toggleFold('advOpen')
  }
  async function saveEdit() {
    if (saving) return
    /* Phiếu IT #82: đổi tên trùng / gần giống dự án khác -> chặn / hỏi trước khi lưu */
    if (projNameKey_(f.ten) !== projNameKey_(p.ten)) {
      const same = sameNameGroups_(ownProjs(projects), f.ten, p.ten)
      if (same.exact) { toast('Đã có dự án tên "' + same.exact.name + '" - đặt tên khác (vd thêm khu vực) để không trùng'); return }
      if (same.similar.length && !(await qsConfirm('Đã có dự án tên gần giống:\n' + same.similar.slice(0, 5).map(g => '- ' + g.name).join('\n') +
        '\n\nVẫn đổi tên thành "' + s_(f.ten) + '"?'))) return
    }
    setSaving(true)
    const r = await editProjectForm(p, f, lyDo, hideF)
    setSaving(false)
    if (r) { setEditing(false); loadYc() }
  }
  const [yc, setYc] = useState({ canApprove: false, items: [], err: '', loaded: false })
  const [ycBusy, setYcBusy] = useState(0)
  const [hitYcId, setHitYcId] = useState('')
  const [focusYcId, setFocusYcId] = useState('')
  const missingYcRef = useRef('')
  const prevMaRef = useRef(p.maDA)
  const loadYc = () => api.listProjectEditRequests(p.maDA, 'pending').then(
    r => setYc({ canApprove: !!(r && r.canApprove), items: (r && r.items) || [], err: '', loaded: true }),
    e => setYc(y => ({ ...y, items: [], err: String((e && e.message) || e), loaded: true })))
  useEffect(() => { setEditing(false); setF(null); if (!ro) loadYc(); else setYc({ canApprove: false, items: [], err: '', loaded: true }) }, [p.maDA, ro])   // eslint-disable-line react-hooks/exhaustive-deps
  /* Link /qs?da=...&tab=dsduan&yc=<id>: yêu cầu đã được người khác xử lý thì báo rõ, không đoán là còn chờ. */
  useEffect(() => {
    if (!focusYcId || !yc.loaded || yc.err) return
    if (yc.items.some(r => String(r.id) === focusYcId)) { missingYcRef.current = ''; return }
    const key = p.maDA + '|' + focusYcId
    if (missingYcRef.current === key) return
    missingYcRef.current = key
    toast('Không tìm thấy yêu cầu sửa #' + focusYcId + ' (có thể đã được xử lý hoặc bạn không có quyền xem)')
  }, [focusYcId, yc.loaded, yc.err, yc.items, p.maDA]) // eslint-disable-line react-hooks/exhaustive-deps
  useEffect(() => {
    if (!locate || !locate.seq) return
    const fields = Array.isArray(locate.fields) ? locate.fields : []
    const ycId = locate.ycId ? String(locate.ycId) : ''
    setTab('info')
    if ((locate.pending || ycId) && !ro) loadYc()
    if (advOn && !fold.advOpen && INFO_ROWS.some(r => r[1] && fields.includes(r[1]))) {
      setFoldSt(prev => { const n = { ...prev, advOpen: true }; foldSet(n); return n })
    }
    setHitFields(new Set(fields))
    setHitYc(!!(locate.pending || ycId))
    setFocusYcId(ycId)
    setHitYcId(ycId)
    if (hitTimerRef.current) clearTimeout(hitTimerRef.current)
    hitTimerRef.current = setTimeout(() => { setHitFields(new Set()); setHitYc(false); setHitYcId('') }, 3600)
    let raf2 = 0
    const raf1 = requestAnimationFrame(() => {
      raf2 = requestAnimationFrame(() => {
        let el = null
        if (ycId && pdRef.current) {
          const esc = typeof CSS !== 'undefined' && CSS.escape ? CSS.escape(ycId) : ycId.replace(/"/g, '\\"')
          el = pdRef.current.querySelector('[data-yc-id="' + esc + '"]')
        }
        if (!el && (locate.pending || ycId) && ycRef.current) el = ycRef.current
        if (!el && pdRef.current) {
          for (const fk of fields) {
            const esc = typeof CSS !== 'undefined' && CSS.escape ? CSS.escape(fk) : String(fk).replace(/"/g, '\\"')
            const found = pdRef.current.querySelector('[data-pd-field="' + esc + '"]')
            if (found) { el = found; break }
          }
        }
        if (!el) el = pdRef.current
        if (el && el.scrollIntoView) el.scrollIntoView({ behavior: 'smooth', block: 'center' })
        if (onLocateDone) onLocateDone()
      })
    })
    return () => { cancelAnimationFrame(raf1); if (raf2) cancelAnimationFrame(raf2) }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [locate && locate.seq, p.maDA])
  async function resolveYc(r, approve) {
    let lyDo = ''
    if (!approve) {
      lyDo = await qsAsk({ title: 'Từ chối yêu cầu sửa', label: 'Lý do từ chối (tuỳ chọn)', placeholder: 'Gửi kèm thông báo cho người yêu cầu', ok: 'Từ chối' })
      if (lyDo == null) return
    }
    setYcBusy(r.id)
    await resolveProjectEdit(r.id, approve, lyDo)
    setYcBusy(0)
    loadYc()
  }
  useEffect(() => {
    let alive = true
    setLines(null); setErr(''); setTab('info')
    if (prevMaRef.current !== p.maDA) {
      prevMaRef.current = p.maDA
      setFocusYcId(''); setHitYcId(''); missingYcRef.current = ''
    }
    setAnh(null); setBoq(null); setNccDz(null); setSpDz(null); setNganh(''); setNccThem([]); setNccPick(false)
    api.getProjData(p.maDA).then(d => {
      if (!alive) return
      setAnh(Array.isArray(d && d.anhDuAn) ? d.anhDuAn : [])
      setBoq(Array.isArray(d && d.boqFiles) ? d.boqFiles : [])
      setNccDz(Array.isArray(d && d.nccDezon) ? d.nccDezon : [])
      setSpDz(Array.isArray(d && d.spDezon) ? d.spDezon : [])
      setNccThem(Array.isArray(d && d.nccThem) ? d.nccThem.filter(x => x && s_(x.ten)) : [])
    }, () => { if (alive) { setAnh([]); setBoq([]); setNccDz([]); setSpDz([]) } })
    api.getLines(p.maDA).then(ls => { if (alive) setLines(ls || []) }, e => { if (alive) { setErr(String((e && e.message) || e)); setLines([]) } })
    return () => { alive = false }
  }, [p.maDA])

  const ls = lines || []
  const imgs = useMemo(() => { const seen = {}; const out = []; ls.forEach(l => { const u = img1(l.hinhAnh); if (u && !seen[u]) { seen[u] = 1; out.push(u) } }); return out }, [lines])   // eslint-disable-line react-hooks/exhaustive-deps
  const tong = ls.reduce((t, l) => t + (Number(l.thanhTienBan) || 0), 0)
  const anN = anCount(ls)   // có dòng bị ẩn giá: tổng thiếu, không hiện tiền tổng
  /* Sản phẩm ghi trên dezon.vn (spDezon, lượt nhập dezon.vn) hiện như dòng báo giá ở tab Sản phẩm / Nhà cung cấp (dz: true):
     không có SL / giá / tầng (cột Tầng hiện nhóm hàng), bấm tên mở trang sản phẩm trên Dezon. Số "dòng báo giá" vẫn chỉ đếm ls. */
  const spL = useMemo(() => ls.concat((spDz || []).filter(o => o && s_(o.ten)).map((o, i) => ({
    lineId: 'dz' + i, dz: true, ten: s_(o.ten), thuongHieu: s_(o.thuongHieu), hinhAnh: s_(o.anh), nhomDz: s_(o.nhom), link: s_(o.link)
  }))), [lines, spDz])   // eslint-disable-line react-hooks/exhaustive-deps
  /* Thẻ nhà cung cấp: gom theo thương hiệu của spL; nhà cung cấp ghi trên dezon.vn (nccDezon) cùng tên thì thêm mô tả / link,
     chưa có sản phẩm nào thì thành thẻ riêng ở cuối (n = 0) */
  const ncc = useMemo(() => {
    const m = {}
    spL.forEach(l => { const t = s_(l.thuongHieu) || 'Chưa rõ thương hiệu'; const k = t.toLowerCase(); const o = m[k] || (m[k] = { ten: t, n: 0, dz: 0, sl: 0, tong: 0 }); o.n++; if (l.dz) o.dz++; if (lineOwnerAn(l)) o.an = (o.an || 0) + 1; o.sl += Number(l.soLuong) || 0; o.tong += Number(l.thanhTienBan) || 0 })
    const out = Object.values(m).sort((a, b) => b.tong - a.tong || b.n - a.n)
    ;(nccDz || []).forEach(x => {
      const t = s_(x && x.ten); if (!t) return
      const o = out.find(y => y.ten.toLowerCase() === t.toLowerCase())
      if (o) { o.moTa = o.moTa || s_(x.moTa); o.link = o.link || s_(x.link) } else out.push({ ten: t, n: 0, dz: 0, sl: 0, tong: 0, moTa: s_(x.moTa), link: s_(x.link) })
    })
    nccThem.forEach(x => {
      const t = s_(x.ten)
      const o = out.find(y => y.ten.toLowerCase() === t.toLowerCase())
      if (o) o.tay = true; else out.push({ ten: t, n: 0, dz: 0, sl: 0, tong: 0, tay: true })
    })
    return out
  }, [spL, nccDz, nccThem])
  const nccWaitL = nccWait.filter(r => !ncc.some(o => nccKey_(o.ten) === nccKey_(r.productName)))   // phiếu chờ, bỏ tên đã có
  /* Gợi ý của tài khoản NCC: nhà cung cấp của tài khoản, bỏ tên đã có trong dự án hoặc đang chờ duyệt */
  const nccOwnL = nccOwn && nccOwn.names
    ? nccOwn.names.filter(t => { const k = nccKey_(t); return !ncc.some(o => nccKey_(o.ten) === k) && !nccWait.some(r => nccKey_(r.productName) === k) })
    : null
  const related = (projects || []).filter(x => x.maDA !== p.maDA && onList(x) && ((s_(p.khachHang) && s_(x.khachHang) === s_(p.khachHang)) || (kv_(p) && kv_(x) === kv_(p))))
  /* Tab Dự án liên quan: đếm ảnh bìa / số ảnh / số dòng của các dự án liên quan (dùng chung statCache với Danh sách dự án) */
  const [, setRelVer] = useState(0)
  /* Cùng khu vực có thể rất nhiều dự án (sau khi nhập dự án dezon.vn): vẽ + đếm relN dự án đầu, "Xem thêm" thì thêm REL_PAGE */
  const REL_PAGE = 48
  const [relN, setRelN] = useState(REL_PAGE)
  useEffect(() => { setRelN(REL_PAGE) }, [p.maDA])
  const relShown = related.length > relN ? related.slice(0, relN) : related
  const relKey = relShown.map(x => x.maDA).join('|')
  useEffect(() => {
    if (tab !== 'rel' || !relShown.length) return undefined
    const ctl = new AbortController()
    loadStats_(relShown, () => { if (!ctl.signal.aborted) setRelVer(v => v + 1) }, { signal: ctl.signal })
    return () => ctl.abort()
  }, [tab, relKey])   // eslint-disable-line react-hooks/exhaustive-deps
  const link = peer ? '' : s_(p.linkDezon)
  const pics = anh || []
  // ảnh có gắn phòng lưu dạng {url, phong}: lấy url trước khi đưa vào trình xem ảnh lớn (mediaUrl của object = link hỏng, ảnh trống)
  const picUrls = pics.map(u => mediaUrl(anhUrl_(u)))
  async function saveAnh(list) {
    const old = anh
    setAnh(list)
    try { await api.setProjData(p.maDA, 'anhDuAn', list) } catch (e) { setAnh(old); toast('Lỗi lưu ảnh dự án: ' + ((e && e.message) || e)) }
  }
  /* chưa có ảnh: bấm ô ảnh đầu trang -> sang tab Hình ảnh + mở hộp chọn file */
  const addPics = () => { setTab('img'); setTimeout(() => { if (fileRef.current) fileRef.current.click() }, 0) }

  /* Giá trị hiển thị của 1 hàng (xem) */
  const infoVal = r => {
    const k = r[1]
    if (r[2] === 'bg') return lines == null ? '' : ls.length ? ls.length + ' dòng' + (tongOn && tong > 0 && !anN ? ' · ' + money(tong) + ' đ' : '') : ''
    if (!k) return kv_(p)
    const v = s_(p[k])
    if (r[2] === 'm2') return m2Text(v)
    if (r[2] === 'pct') return p.tienDo != null && p.tienDo !== '' ? (Number(p.tienDo) || 0) + '%' : ''
    if (r[2] === 'tt') return v || 'Bản nháp'
    if (r[2] === 'nt') return nenTangOf(p)
    return v
  }
  /* Ô sửa của 1 hàng (sửa tại chỗ) */
  const infoInput = r => {
    const k = r[1]
    if (r[2] === 'bg') return <input value={infoVal(r)} readOnly tabIndex={-1} placeholder="Chưa có báo giá" title="Tự tính từ dòng báo giá của bản nháp" />
    if (!k) return <input value={kv_({ diaChi: f.diaChi })} readOnly tabIndex={-1} placeholder="Tự lấy từ Địa điểm" />
    if (r[2] === 'ma') return <input value={s_(p[k])} readOnly tabIndex={-1} title="Mã tự tạo khi nhập dự án, không sửa được" />
    if (r[2] === 'tt') return <select value={f.trangThai} onChange={setFld('trangThai')}>{TRANG_THAI.map(o => <option key={o}>{o}</option>)}</select>
    if (r[2] === 'nt') return <select value={f.nenTang} onChange={setFld('nenTang')}><option value="">Tự theo link Dezon ({nenTangOf({ linkDezon: f.linkDezon })})</option>{NEN_TANG.map(o => <option key={o}>{o}</option>)}</select>
    if (r[2] === 'lh') return <><input list="qs-loai-da" value={f.loaiHinh} onChange={setFld('loaiHinh')} placeholder="Chọn hoặc tự gõ" /><datalist id="qs-loai-da">{LOAI_DU_AN.map(o => <option key={o} value={o} />)}</datalist></>
    if (r[2] === 'pct') return <span className="rg"><input type="range" min="0" max="100" value={f.tienDo} onChange={setFld('tienDo')} /><b>{f.tienDo}%</b></span>
    if (r[2] === 'vat') return <span className="un"><input type="number" min="0" max="100" value={f.vat} onChange={setFld('vat')} /><i>%</i></span>
    if (r[2] === 'm2') return <span className="un"><input inputMode="decimal" value={f[k]} onChange={setFld(k)} /><i>m²</i></span>
    const ph = r[2] === 'url' ? 'https://dezon.vn/…' : r[2] === 'nam' ? 'VD: 2025' : k === 'nhomThietKe' ? 'Các thành viên, cách nhau dấu phẩy' : 'Chưa có'
    return <input type={r[2] === 'url' ? 'url' : 'text'} inputMode={r[2] === 'nam' ? 'numeric' : undefined} value={f[k]} onChange={setFld(k)} autoFocus={k === 'ten'}
      placeholder={ph} className={k === 'ten' && !f.ten.trim() ? 'invalid' : ''} />
  }
  /* Ngành hàng có trong dự án + số dòng */
  const nganhList = useMemo(() => {
    const m = {}
    spL.forEach(l => { const k = nganh_(l); m[k] = (m[k] || 0) + 1 })
    return Object.keys(m).sort().map(k => [k, k === '__dz' ? 'Trên Dezon.vn' : k ? nodeName(k) : 'Khác', m[k]])
  }, [spL])
  const lsShown = nganh ? spL.filter(l => nganh_(l) === (nganh === '__khac' ? '' : nganh)) : spL
  async function saveBoq(list) {
    const old = boq
    setBoq(list)
    try { await api.setProjData(p.maDA, 'boqFiles', list) } catch (e) { setBoq(old); toast('Lỗi lưu file BOQ: ' + ((e && e.message) || e)) }
  }
  async function addBoq(files) {
    const ok = [...files].filter(f => /\.(xlsx|xls|csv|pdf)$/i.test(f.name))
    if (!ok.length) { toast('Chỉ nhận file Excel (.xlsx, .xls, .csv) hoặc PDF'); return }
    setBoqBusy(ok.length)
    const added = []
    for (const f of ok) {
      try { const r = await uploadRaw(f); if (r && r.url) added.push({ url: r.url, name: f.name, at: new Date().toISOString() }) } catch (e) { toast('Tải "' + f.name + '" lỗi: ' + e.message) }
      setBoqBusy(n => n - 1)
    }
    if (added.length) { await saveBoq([...(boq || []), ...added]); toast('Đã thêm ' + added.length + ' file BOQ') }
  }
  const intro = peer ? [] : [['Giới thiệu dự án', 'gioiThieu', p.gioiThieu], ['Nhu cầu', 'nhuCau', p.nhuCau], ['Hiện trạng', 'hienTrang', p.hienTrang], ['Ghi chú', 'ghiChu', p.ghiChu]].filter(x => s_(x[2]))

  /* 1 ô của lưới thông tin: xem = giá trị (trống -> "—"), sửa = ô nhập. Trạng thái hiện dạng nhãn, Tiến độ có thanh */
  const kvItem = r => {
    const k = r[1]
    const wide = r[2] === 'url'
    if (editing) return <div key={r[0]} className={'kv' + (wide ? ' wide' : '')}><dt>{r[0]}{k === 'ten' ? ' *' : ''}</dt><dd>{infoInput(r)}</dd></div>
    const v = infoVal(r)
    let body = v || (r[2] === 'bg' && lines == null ? 'Đang tải…' : 'Chưa có')
    if (v && r[2] === 'tt') body = <span className="pill">{v}</span>
    if (v && HS_LINK[k]) body = <button type="button" className="qs-pd-hs" title="Mở hồ sơ ở trang Đơn vị thiết kế" onClick={() => showTab('dsntk', { loai: HS_LINK[k], ten: v })}>{v}<Icon name="arrowRight" size={12} /></button>
    if (v && r[2] === 'pct') body = <span className="prog"><span className="tr"><i style={{ width: Math.min(100, Math.max(0, Number(p.tienDo) || 0)) + '%' }} /></span><b>{v}</b></span>
    const isHit = !!(k && hitFields.has(k))
    return <div key={r[0]} data-pd-field={k || undefined} className={'kv' + (wide ? ' wide' : '') + (isHit ? ' qs-pd-hit' : '')}><dt>{r[0]}</dt><dd className={v ? (k === 'ten' ? 'main' : '') : 'nil'}>{body}</dd></div>
  }
  const advRows = (editing ? INFO_ROWS : INFO_ROWS.filter(r => r[3] !== 'edit')).filter(r => hideF.indexOf(r[1]) < 0)
  const advFilled = advRows.filter(r => infoVal(r) && !(r[2] === 'tt' && !s_(p.trangThai)) && !(r[2] === 'pct' && !(Number(p.tienDo) > 0))).length
  const showVal = (k, v) => (s_(v) ? (k === 'tienDo' || k === 'vat' ? s_(v) + '%' : s_(v)) : '(trống)')

  /* Băng navy đầu trang (chuẩn QS), một dòng: quay lại · tên + trạng thái · số dòng + tổng báo giá · nút thao tác.
     Số đang tải hiện "…" (không hiện 0); tổng tiền bị ẩn theo quyền / có dòng ẩn giá thì bỏ hẳn ô */
  const tt = p.trangThai || 'Bản nháp'
  const kpis = [
    peer ? bocOn && ['Sản phẩm', lines == null || spDz == null ? '…' : spL.length] : ['Dòng báo giá', lines == null ? '…' : ls.length],
    peer && tabs.some(t => t[0] === 'ncc') && ['Nhà cung cấp', lines == null || nccDz == null || spDz == null ? '…' : ncc.length],
    tongOn && (lines == null || !anN) && ['Tổng báo giá', lines == null ? '…' : tong > 0 ? money(tong) + ' đ' : '—'],
  ].filter(Boolean)
  return (
    <div ref={pdRef} className="qs-pd">
      <header className="qs-pd-band">
        <button type="button" className="qs-pd-back" onClick={onBack} title="Quay lại Danh sách dự án"><Icon name="arrowLeft" size={15} /><span className="lb">Danh sách dự án</span></button>
        <div className="qs-pd-bt">
          <div className="nm"><h1 title={p.ten}>{p.ten}</h1>{!peer && <span className={'st' + (tt === 'Hoàn thành' ? ' ok' : tt === 'Đang thực hiện' ? ' run' : '')}>{tt}</span>}
            {ro && <span className="qs-pd-ro" title={peer ? 'Dự án của công ty khác đã được duyệt vào danh sách chung - chỉ xem, không sửa được' : 'Dự án của Dezon được chia sẻ cho công ty bạn - chỉ xem, không sửa được'}><Icon name="lock" size={12} />{peer ? 'Dự án chung' : 'Dezon'} · chỉ xem</span>}</div>
        </div>
        <div className="qs-pd-kpi">
          {kpis.map(k => <div key={k[0]}><span>{k[0]}</span><b>{k[1]}</b></div>)}
        </div>
        <div className="qs-pd-bact">
          {link && <a className="qs-pd-bbtn ic" href={safeUrl_(dezonUrl_(link))} target="_blank" rel="noopener noreferrer" title="Xem dự án trên Dezon.vn"><Icon name="link" size={14} /><span className="lb">Xem trên Dezon.vn</span></a>}
          {editing ? (
            <>
              <button type="button" className="qs-pd-bbtn" disabled={saving} onClick={() => setEditing(false)}>Huỷ</button>
              <button type="button" className="qs-pd-bbtn primary" disabled={saving || !f.ten.trim()} onClick={saveEdit}>
                <Icon name={yc.canApprove ? 'check' : 'send'} size={14} />
                {saving ? (yc.canApprove ? 'Đang lưu…' : 'Đang gửi…') : (yc.canApprove ? 'Lưu thông tin' : 'Gửi yêu cầu sửa')}
              </button>
            </>
          ) : (
            <>
              {!ro && <button type="button" className="qs-pd-bbtn ic" title={yc.canApprove ? 'Sửa thông tin dự án (lưu thẳng, áp dụng ngay)' : 'Gửi yêu cầu sửa thông tin - Admin / người có quyền duyệt xem xét'}
                onClick={startEdit}>
                <Icon name="edit" size={14} /><span className="lb">{yc.canApprove ? 'Sửa thông tin' : 'Yêu cầu sửa'}</span>
              </button>}
              {bocOn && <button type="button" className="qs-pd-bbtn primary" onClick={() => onOpenBoc(p)}><Icon name="table" size={14} /> {ro ? 'Xem ở Bóc tách' : 'Mở ở Bóc tách'}</button>}
            </>
          )}
        </div>
      </header>

      <ListReviewBar p={p} />
      {editing && (
        <div className={`qs-pd-editbar${yc.canApprove ? ' ok' : ''}`}>
          <Icon name={yc.canApprove ? 'check' : 'clock'} size={15} />
          <span>{yc.canApprove
            ? 'Đang sửa tại tab Thông tin - bạn có quyền duyệt: lưu xong áp dụng ngay, mọi người đều thấy thông tin mới.'
            : 'Đang soạn yêu cầu sửa tại tab Thông tin - gửi tới Admin / người có quyền duyệt; dự án giữ thông tin cũ cho tới khi được duyệt.'}</span>
          {!yc.canApprove && <input value={lyDo} maxLength={500} onChange={e => setLyDo(e.target.value)} placeholder="Lý do / ghi chú cho người duyệt (tuỳ chọn)" />}
        </div>
      )}

      {yc.items.length > 0 && (
        <section ref={ycRef} className={'qs-pd-yc' + (hitYc ? ' qs-pd-hit' : '')}>
          <div className="h"><Icon name="clock" size={15} /><b>{yc.items.length} yêu cầu sửa đang chờ duyệt</b>
            {!yc.canApprove && <span>Thông tin bên dưới vẫn là bản cũ cho tới khi được duyệt</span>}</div>
          {yc.items.map(r => (
            <div key={r.id} data-yc-id={r.id} className={'qs-pd-yci' + (hitYcId && String(r.id) === hitYcId ? ' qs-pd-hit' : '')}>
              <div className="who"><b>{r.requester || 'Không rõ'}</b><small>{r.at ? new Date(r.at).toLocaleString('vi-VN') : ''}</small>
                {r.lyDo ? <i>"{r.lyDo}"</i> : null}</div>
              <dl>
                {Object.keys(r.changes || {}).filter(k => hideF.indexOf(k) < 0).map(k => (
                  <div key={k}><dt>{FIELD_LABELS[k] || k}</dt>
                    <dd><s>{showVal(k, (r.oldValues || {})[k])}</s><Icon name="arrowRight" size={13} /><b>{showVal(k, r.changes[k])}</b></dd></div>
                ))}
              </dl>
              {yc.canApprove && (
                <div className="act">
                  <button type="button" className="qs-pd-btn" disabled={ycBusy === r.id} onClick={() => resolveYc(r, false)}><Icon name="x" size={14} /> Từ chối</button>
                  <button type="button" className="qs-pd-btn primary" disabled={ycBusy === r.id} onClick={() => resolveYc(r, true)}><Icon name="check" size={14} /> Duyệt &amp; áp dụng</button>
                </div>
              )}
            </div>
          ))}
        </section>
      )}

      {anhOn && (imgOn || pics.length > 0) && !(peer && anh && !pics.length) && <section className={`qs-pd-mod${fold.img ? ' folded' : ''}`}>
        <button type="button" className="qs-pd-modh" aria-expanded={!fold.img} onClick={() => toggleFold('img')}>
          <span>Hình ảnh dự án{pics.length ? <small>{pics.length} ảnh</small> : null}</span><Icon name="chevronUp" size={16} />
        </button>
        {!fold.img && (anh == null ? <div className="qs-pd-hero empty"><span>Đang tải ảnh dự án…</span></div>
          : <HeroSlider list={pics} readOnly={ro} onAdd={addPics} onView={setView} onAll={() => (imgOn ? setTab('img') : setView(picUrls[0]))} />)}
      </section>}

      <div className="qs-pd-tabs" role="tablist">
        {tabs.map(t => {
          const n = t[0] === 'img' ? pics.length : t[0] === 'sp' ? spL.length : t[0] === 'ncc' ? ncc.length : t[0] === 'rel' ? related.length : t[0] === 'boq' ? (ls.length ? 1 : 0) + (boq || []).length : null
          return <button type="button" role="tab" key={t[0]} aria-selected={tab === t[0]} className={tab === t[0] ? 'on' : ''} onClick={() => setTab(t[0])}>{t[1]}{n ? <small>{n}</small> : null}</button>
        })}
      </div>
      {err && <div className="qs-pd-err">Lỗi tải dòng báo giá: {err}</div>}

      {tab === 'info' && (
        <div className="qs-pd-sec">
          {/* 1 thẻ Thông tin dự án: hàng Thông tin cơ bản (nổi bật) + Thông tin nâng cao (thu gọn được); cùng lưới nhãn trên / giá trị dưới */}
          <div className={`qs-pd-card${editing ? ' editing' : ''}`}>
            <section className="qs-pd-cardsec basic" aria-label="Thông tin cơ bản">
              <div className="qs-pd-cardh"><span className="ic"><Icon name="building" size={16} /></span><h3>Thông tin cơ bản</h3></div>
              <dl className="qs-pd-kv basic">{basicRows.map(kvItem)}</dl>
            </section>
            {advOn && <section className={`qs-pd-cardsec adv${advOpen ? ' open' : ''}`} aria-label="Thông tin nâng cao">
              <button type="button" className="qs-pd-cardh tog" aria-expanded={advOpen} onClick={() => toggleFold('advOpen')}>
                <span className="ic"><Icon name="sliders" size={16} /></span><h3>Thông tin nâng cao</h3>
                {!editing && <span className="cnt">{advFilled}/{advRows.length} mục đã có</span>}
                <span className="more">{advOpen ? 'Thu gọn' : 'Mở rộng'}<Icon name={advOpen ? 'chevronUp' : 'chevronDown'} size={15} /></span>
              </button>
              {advOpen && <dl className="qs-pd-kv basic">{advRows.map(kvItem)}</dl>}
            </section>}
          </div>
          {editing ? (
            <div className="qs-pd-introedit">
              {INTRO_ROWS.map(r => (
                <label key={r[1]}><h3>{r[0]}</h3><textarea value={f[r[1]]} onChange={setFld(r[1])} placeholder={r[2]} /></label>
              ))}
            </div>
          ) : intro.length ? intro.map(x => <IntroBlock key={x[1]} fieldKey={x[1]} title={x[0]} text={x[2]} hit={hitFields.has(x[1])} />)
            : peer ? null : <div className="qs-pd-empty">{ro ? 'Chưa có phần giới thiệu dự án.' : <>Chưa có phần giới thiệu (Giới thiệu dự án / Nhu cầu / Hiện trạng / Ghi chú) — bấm {yc.canApprove ? 'Sửa thông tin' : 'Yêu cầu sửa'} để nhập.</>}</div>}
        </div>
      )}
      {tab === 'img' && (
        <div className="qs-pd-sec">
          {anh == null ? <div className="qs-pd-empty">Đang tải…</div> : <ImageManager list={pics} readOnly={ro} onSave={saveAnh} onView={setView} inputRef={fileRef} spImgs={ls.map(l => l.hinhAnh)} />}
        </div>
      )}
      {tab === 'sp' && (
        <div className="qs-pd-sec">
          <div className="qs-pd-spbar">
          {nganhList.length > 1 ? (
            <div className="qs-pd-nganh" role="group" aria-label="Lọc theo ngành hàng">
              <button type="button" className={!nganh ? 'on' : ''} onClick={() => setNganh('')}>Tất cả<small>{spL.length}</small></button>
              {nganhList.map(g => (
                <button type="button" key={g[0] || '__khac'} className={nganh === (g[0] || '__khac') ? 'on' : ''} title={g[0] === '__dz' ? 'Sản phẩm ghi nhận trên Dezon.vn' : g[0] ? g[0] + '. ' + g[1] : 'Dòng chưa có đề mục'}
                  onClick={() => setNganh(g[0] || '__khac')}>{g[1]}<small>{g[2]}</small></button>
              ))}
            </div>
          ) : <span />}
            {/* thêm sản phẩm cho dự án: mở Bóc tách của dự án này (phiếu IT #53) */}
            {!ro && <button type="button" className="qs-pd-btn primary qs-pd-addsp" onClick={() => onOpenBoc(p)} title="Mở dự án ở Bóc tách để thêm sản phẩm">
              <Icon name="plus" size={14} /> Thêm sản phẩm</button>}
            <div className="qs-pd-spv" role="group" aria-label="Chế độ xem sản phẩm">
              {SP_VIEWS.map(v => (
                <button type="button" key={v[0]} className={spv === v[0] ? 'on' : ''} title={'Xem dạng ' + v[1]} onClick={() => setSpv(v[0])}>
                  <Icon name={v[2]} size={15} /><span>{v[1]}</span>
                </button>
              ))}
            </div>
          </div>
          {spL.length ? (spv === 'grid' ? (
            <div className="qs-pd-spgrid">
              {lsShown.map(l => (
                <div key={l.lineId} className="qs-pd-spcard">
                  <button type="button" className="img" onClick={() => l.hinhAnh && setView(img1(l.hinhAnh))}><ProductThumb product={l} size={56} fill src={img1(l.hinhAnh)} /></button>
                  <b title={l.ten}>{l.ten}</b>
                  <span className="br">{[l.thuongHieu, tangOf_(l)].filter(Boolean).join(' · ')}</span>
                  {l.dz ? (
                    <div className="ft">{l.link && safeUrl_(l.link) !== '#' ? <a href={safeUrl_(l.link)} target="_blank" rel="noopener noreferrer"><Icon name="link" size={12} /> Xem trên Dezon</a> : <span>Ghi nhận trên Dezon.vn</span>}</div>
                  ) : <div className="ft"><span>SL <b>{Number(l.soLuong) || 0}</b>{giaOn && !lineOwnerAn(l) && <> × {money(l.donGiaBan)}</>}</span>{giaOn && !lineOwnerAn(l) && <b className="tt">{money(l.thanhTienBan)} đ</b>}</div>}
                </div>
              ))}
            </div>
          ) : spv === 'floor' ? (
            <div className="qs-pd-sp">
              <SpHead noGia={noGiaShare} />
              {(() => {
                const g = {}; const ord = []
                lsShown.forEach(l => { const k = (l.dz ? 'Trên Dezon.vn · ' : '') + tangOf_(l); if (!g[k]) { g[k] = []; ord.push(k) } g[k].push(l) })
                return ord.map(k => (
                  <div key={k} className="qs-pd-spgrp">
                    <div className="qs-pd-spgh"><b>{k}</b>{g[k].every(l => l.dz) ? <span>{g[k].length} sản phẩm trên Dezon.vn</span> : <><span>{g[k].length} dòng</span>{gopOn && !anCount(g[k]) && <b className="t">{money(g[k].reduce((t, l) => t + (Number(l.thanhTienBan) || 0), 0))} đ</b>}</>}</div>
                    {g[k].map(l => (
                <SpRow key={l.lineId} l={l} onView={setView} noGia={noGiaShare} />
                    ))}
                  </div>
                ))
              })()}
            </div>
          ) : (
            <div className="qs-pd-sp">
              <SpHead noGia={noGiaShare} />
              {lsShown.map(l => (
                <SpRow key={l.lineId} l={l} onView={setView} noGia={noGiaShare} />
              ))}
            </div>
          )
          ) : <div className="qs-pd-empty">{lines == null || spDz == null ? 'Đang tải…' : ro ? 'Dự án chưa có sản phẩm.' : <>Dự án chưa có sản phẩm. Bấm <b>Thêm sản phẩm</b> để mở Bóc tách và chọn sản phẩm cho dự án.</>}</div>}
        </div>
      )}
      {tab === 'ncc' && (
        <div className="qs-pd-sec">
          {/* thêm nhà cung cấp cho dự án (phiếu IT #52 #83): chọn từ nhà cung cấp / thương hiệu đã có trong danh mục, hoặc gõ tên mới */}
          {(!ro || nccDuyet) && <div className="qs-pd-nccbar">
            {nccPick ? (
              <>
                {!nccDuyet ? (
                  <SearchSelect className="sm qs-pd-nccss" inRef={nccInRef} value="" allLabel={null} placeholder="Gõ tên nhà cung cấp để tìm"
                    options={nccGoiY.map(x => [x, x]).concat([['__go__', '＋ Nhập tên khác…']])} onChange={addNcc} />
                ) : nccOwn && nccOwn.err ? (
                  <span className="qs-pd-nccnote">Không tải được nhà cung cấp của bạn: {nccOwn.err}
                    {' '}<button type="button" className="qs-pd-btn" onClick={() => setNccOwnVer(x => x + 1)}>Thử lại</button></span>
                ) : nccOwn && !nccOwn.names.length ? (
                  <span className="qs-pd-nccnote">Công ty bạn chưa có nhà cung cấp nào - nhập sản phẩm có thương hiệu trước</span>
                ) : nccOwnL && !nccOwnL.length ? (
                  <span className="qs-pd-nccnote">Nhà cung cấp của bạn đã có trong dự án hoặc đang chờ duyệt</span>
                ) : (
                  <SearchSelect className="sm qs-pd-nccss" inRef={nccInRef} value="" allLabel={null}
                    placeholder={nccOwnL ? 'Chọn nhà cung cấp của bạn' : 'Đang tải…'}
                    options={(nccOwnL || []).map(x => [x, x])} onChange={addNcc} />
                )}
                <button type="button" className="qs-pd-btn" onClick={() => setNccPick(false)}>Huỷ</button>
              </>
            ) : (
              <button type="button" className="qs-pd-btn primary" disabled={nccSending} onClick={() => setNccPick(true)}
                title={nccDuyet ? 'Gửi yêu cầu thêm nhà cung cấp - Super Admin duyệt rồi mới thêm vào dự án' : undefined}>
                <Icon name="plus" size={14} /> {nccSending ? 'Đang gửi…' : nccChinh ? 'Thêm nhà cung cấp' : 'Ghi danh'}</button>
            )}
            {!ro && <button type="button" className="qs-pd-btn" onClick={() => onOpenBoc(p)} title="Mở dự án ở Bóc tách để thêm sản phẩm của nhà cung cấp"><Icon name="table" size={14} /> Thêm sản phẩm ở Bóc tách</button>}
            {nccDuyet && <span className="qs-pd-nccnote">Dự án chỉ xem: nhà cung cấp gửi thêm cần Super Admin duyệt</span>}
          </div>}
          {ncc.length || nccWaitL.length ? (
            <div className="qs-pd-ncc">
              {ncc.map(o => {
                const href = o.link ? safeUrl_(o.link) : '#'
                const lk = href !== '#' && <a className="lk" href={href} target="_blank" rel="noopener noreferrer" onClick={e => e.stopPropagation()} onKeyDown={e => e.stopPropagation()}><Icon name="link" size={12} /> Xem trên Dezon</a>
                /* nhà cung cấp ghi trên dezon.vn chưa có sản phẩm: thẻ chỉ có mô tả + link */
                if (!o.n) return (
                  <div key={o.ten} className="qs-pd-nccc dz"><b>{o.ten}</b>
                    {o.tay && <span>Thêm tay · chưa có sản phẩm trong dự án</span>}
                    {o.moTa && <span className="mt">{o.moTa}</span>}{lk}
                    {o.tay && !ro && <button type="button" className="qs-pd-nccx" title={'Bỏ ' + o.ten + ' khỏi dự án'}
                      onClick={() => saveNccThem(o.ten, false)}><Icon name="x" size={13} /></button>}
                  </div>
                )
                return (
                <div key={o.ten} className={`qs-pd-nccc${nccOpen === o.ten ? ' on' : ''}`} role="button" tabIndex={0} aria-expanded={nccOpen === o.ten}
                  title={nccOpen === o.ten ? 'Bấm để xem tất cả nhà cung cấp' : 'Bấm để chỉ xem sản phẩm ' + o.ten}
                  onClick={() => setNccOpen(v => (v === o.ten ? '' : o.ten))} onKeyDown={e => { if (e.key === 'Enter') setNccOpen(v => (v === o.ten ? '' : o.ten)) }}>
                  <b>{o.ten}</b>
                  <span>{o.n} sản phẩm{o.n > o.dz ? ' · SL ' + o.sl : ' · trên Dezon.vn'}</span>
                  {gopOn && o.n > o.dz && !o.an && <span className="t">{money(o.tong)} đ</span>}
                  {o.moTa && <span className="mt">{o.moTa}</span>}
                  {lk}
                  {gopOn && o.n > o.dz && !anN && <i style={{ width: tong > 0 ? Math.max(3, Math.round(o.tong / tong * 100)) + '%' : 0 }} />}
                </div>
                )
              })}
              {nccWaitL.map(r => (
                <div key={'w' + r.id} className="qs-pd-nccc dz qs-pd-nccw" title="Đang chờ Super Admin duyệt" aria-label={'Nhà cung cấp ' + s_(r.productName) + ' đang chờ duyệt'}>
                  <em className="qs-pd-nccwt">Chờ duyệt</em>
                  <b>{r.productName}</b>
                  <span>{r.requesterName ? 'Gửi bởi ' + r.requesterName + ' · ' : ''}chưa thêm vào dự án</span>
                </div>
              ))}
            </div>
          ) : null}
          {/* Sản phẩm theo nhà cung cấp: mặc định hiện tất cả, gom theo từng nhà; bấm thẻ = chỉ xem nhà đó */}
          {ncc.some(o => o.n) ? ncc.filter(o => o.n && (!nccOpen || o.ten === nccOpen)).map(o => (
            <div key={o.ten} className="qs-pd-nccsp">
              <div className="h"><b>Sản phẩm {o.ten}</b><span>{o.n > o.dz ? o.n + ' dòng' + (gopOn && !o.an ? ' · ' + money(o.tong) + ' đ' : '') : o.n + ' sản phẩm trên Dezon.vn'}</span>
                {nccOpen && <button type="button" className="qs-pd-foldb" title="Xem tất cả nhà cung cấp" onClick={() => setNccOpen('')}><Icon name="x" size={14} /></button>}</div>
              <div className="qs-pd-sp">
                <SpHead noGia={noGiaShare} />
                {spL.filter(l => (s_(l.thuongHieu) || 'Chưa rõ thương hiệu').toLowerCase() === o.ten.toLowerCase()).map(l => (
                  <SpRow key={l.lineId} l={l} onView={setView} noGia={noGiaShare} />
                ))}
              </div>
            </div>
          )) : ncc.length || nccWaitL.length ? null : <div className="qs-pd-empty">{lines == null || nccDz == null || spDz == null ? 'Đang tải…' : 'Chưa có nhà cung cấp.'}</div>}
        </div>
      )}
      {tab === 'rel' && (
        <div className="qs-pd-sec">
          <StatFail n={statErr_(relShown)} />
          {related.length ? (
            /* Thẻ như tab Dự án đang dùng của Nhà cung cấp: ảnh bìa, trạng thái, số sản phẩm, số ảnh, địa điểm · phân khúc · năm */
            <div className="qs-sup-pj">
              {relShown.map(x => {
                const st = statCache[x.maDA] || {}
                const tt = isPeerProj(x) ? 'Dự án chung' : x.trangThai || 'Bản nháp'
                const sub = [x.diaChi, x.phanKhuc, x.namHoanThien].filter(v => s_(v)).join(' · ')
                return (
                  <button type="button" key={x.maDA} className="qs-sup-pjc" title={'Xem chi tiết dự án ' + x.ten} onClick={() => onOpen(x)}>
                    <span className="cv" style={{ '--h': relHue_(x.ten) }}>
                      {st.cover ? <img src={mediaUrl(st.cover)} alt="" loading="lazy" /> : <b className="ini">{s_(x.ten).split(/\s+/).filter(Boolean).slice(0, 2).map(w => w[0]).join('').toUpperCase() || '?'}</b>}
                      <span className={'st' + (tt === 'Hoàn thành' ? ' ok' : '')}>{tt}</span>
                      {st.n > 0 && <span className="n">{st.n} sản phẩm</span>}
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
              {related.length > relN && (
                <div style={{ gridColumn: '1 / -1', display: 'flex', justifyContent: 'center', padding: '8px 0' }}>
                  <button type="button" className="qs-pd-btn" onClick={() => setRelN(n => n + REL_PAGE)}>Xem thêm ({related.length - relN} dự án)</button>
                </div>
              )}
            </div>
          ) : <div className="qs-pd-empty">Không có dự án cùng khách hàng / khu vực.</div>}
        </div>
      )}
      {tab === 'boq' && (
        <div className="qs-pd-sec qs-pd-boq">
          {bocOn && <div className="qs-pd-boqcard">
            <div className="ic"><Icon name="table" size={22} /></div>
            <div className="tx">
              <b>BOQ trong hệ thống</b>
              <span>{lines == null ? 'Đang tải…' : ls.length ? ls.length + ' dòng bóc tách' + (tongOn && tong > 0 && !anN ? ' · ' + money(tong) + ' đ' : '') + ' · ' + nganhList.length + ' ngành hàng' : 'Dự án chưa có dòng bóc tách nào'}</span>
            </div>
            {(!ro || ls.length > 0) && <button type="button" className="qs-pd-btn primary" onClick={() => onOpenBoc(p)}><Icon name="table" size={14} /> {ls.length ? (ro ? 'Xem BOQ đầy đủ ở Bóc tách' : 'Mở BOQ đầy đủ ở Bóc tách') : 'Bắt đầu bóc tách'}</button>}
          </div>}
          {tlOn && <div className="qs-pd-boqf">
            <div className="h"><b>File BOQ đính kèm</b><span>Excel (.xlsx, .xls, .csv) hoặc PDF</span></div>
            {ro && !(boq || []).length && <div className="qs-pd-empty">{boq == null ? 'Đang tải…' : 'Chưa có file BOQ đính kèm.'}</div>}
            {!ro && <input ref={boqRef} type="file" accept={BOQ_ACCEPT} multiple hidden onChange={e => { addBoq(e.target.files); e.target.value = '' }} />}
            {!ro && <div className="qs-pim-drop" onClick={() => boqRef.current && boqRef.current.click()}
              onDragOver={e => e.preventDefault()} onDrop={e => { e.preventDefault(); addBoq(e.dataTransfer.files) }}>
              <Icon name="upload" size={24} />
              <b>{boqBusy ? 'Đang tải lên ' + boqBusy + ' file…' : 'Kéo thả file BOQ vào đây hoặc bấm để chọn'}</b>
              <span>Dùng khi BOQ của dự án nằm ngoài hệ thống (file của khách, nhà thầu…)</span>
            </div>}
            {(boq || []).length > 0 && (
              <div className="qs-pd-boql">
                {boq.map((f, j) => (
                  <div key={f.url + j} className="qs-pd-boqi">
                    <span className={'ty ' + (/\.pdf$/i.test(f.name) ? 'pdf' : 'xls')}>{/\.pdf$/i.test(f.name) ? 'PDF' : 'XLS'}</span>
                    <a href={safeUrl_(mediaUrl(f.url))} target="_blank" rel="noopener noreferrer" title="Mở / tải file">{f.name}</a>
                    <small>{f.at ? new Date(f.at).toLocaleDateString('vi-VN') : ''}</small>
                    {!ro && <button type="button" title={'Xoá file ' + f.name} onClick={() => saveBoq(boq.filter((x, k) => k !== j))}><Icon name="x" size={14} /></button>}
                  </div>
                ))}
              </div>
            )}
          </div>}
        </div>
      )}
      {view && <ImgViewer src={view} gallery={picUrls.indexOf(view) >= 0 ? picUrls : imgs} onClose={() => setView('')} />}
    </div>
  )
}
