import { useEffect, useLayoutEffect, useMemo, useRef, useState } from 'react'
import Icon from '../../../../components/ui/Icon'
import { useQs } from '../../state/QsData'
import { getState, showTab, useQsStore, isAdminRole_, ownProjs } from '../../state/store'
import { m2Text, money, qbNorm_, safeUrl_ } from '../../lib/format.js'
import { projectGroups } from '../../lib/dashModel.js'
import * as api from '../../api/qsApi'
import { uploadRaw, mediaUrl } from '../../api/files'
import { qsToast as toast, qsConfirm, qsAsk } from '../common/dialogs'
import SearchSelect from '../common/SearchSelect'
import { importProjectForm, projInfoModal } from '../project/projectActions'
import { MrootPortal } from '../common/Mroot'
import { statCache, loadStats_, onStatsReset, statErr_ } from '../project/projectStats'
import StatFail from '../project/StatFail'
import '../project/gallery.css'
import './designer.css'
import { denyQs, useQsCan } from '../../state/qsAccess'
import { useItemOff } from '../project/itemAccess'
import NccUsed from './NccUsed'
import KhuVucChips from './KhuVucChips'
import ProfileTab from './ProfileTab'
import { gopHoSo_, profileDs_, sachProfile_ } from './profileModel.js'
import LogoImg from '../supplier/LogoImg'
import { ganKvCty_, kvChips_, kvOf_ } from './khuVuc.js'
import { loaiOf_, ntkGet, ntkLoad, ntkPut, ntkPutList, s_, SUBS, SUB_ITEM, truong_, useNtkData, useNtkNcc } from './useDesignerCount'
import StatusView from '../common/StatusView'
import { useChoDanhSach } from '../common/useChoDanhSach'
import { spPageNums_ } from '../products/list/spModel.js'

/* Hồ sơ nhà thiết kế tạo tay (nút "Tạo hồ sơ"): dữ liệu công ty 'ntkInfo' = [{id, loai: 'kts'|'studio', ten, anh (ảnh đại diện / logo),
   các trường của HS_GROUPS, phongCach[], loaiCT[], phanKhuc[], danhGia (1-5), gioiThieu, profile[]}] (api.getProjData / setProjData với mã '__cty', như nccInfo).
   Bản đang dùng nằm ở useDesignerCount.js (chung với số đếm trên thanh đầu trang) */
/* ảnh của 1 mục {t, key, hs}: hồ sơ công ty trước, rồi kho Dezon */
const anhOf_ = o => (o ? s_(o.hs && o.hs.anh) || (ntkGet().anh && ntkGet().anh[o.t][o.key]) || '' : '')
/* Ruột khung tròn: logo studio phủ tròn khung, nền khung liền màu logo (LogoImg tron, như trang Nhà cung cấp); ảnh KTS phủ kín khung */
const avTron_ = o => {
  const anh = anhOf_(o), ini = ini_(o.ten) || '?'
  if (!anh) return ini
  return o.t === 'studio' ? <LogoImg src={mediaUrl(anh)} alt="" lazy tron="anh" ini={ini} /> : <img src={mediaUrl(anh)} alt="" />
}
const maMoi_ = () => ({ id: 'ntk' + Date.now().toString(36), at: new Date().toISOString() })
/* Trang KTS / studio chưa có hồ sơ (chỉ có tên trong dự án): nhớ mã hồ sơ tạo từ trang đó, kể cả khi lúc tạo đã đổi tên */
const idTrang = new Map()   // khoá trang -> id hồ sơ
const trangCua_ = o => ({ k: getState().key + '|' + o.t + ':' + o.key, t: o.t, key: o.key })
const hsTrang_ = (ds, trang) => ds.find(h => h.id && h.id === idTrang.get(trang.k)) || ds.find(h => h.loai === trang.t && qbNorm_(h.ten) === trang.key)
/* khoá trạng thái tải file của tab Profile: không đổi khi đổi tên hay khi hồ sơ vừa được tạo */
const khoaPf_ = o => (o.hs ? ([...idTrang].find(x => x[1] === o.hs.id) || [getState().key + '|' + o.hs.id])[0] : trangCua_(o).k)
let hangGhi = Promise.resolve()   // các lần ghi ntkInfo xếp hàng: lần sau đọc được phần lần trước vừa lưu
function useNtkInfo() {
  const d = useNtkData()
  async function save(next, key) {
    if (denyQs('dsntk', 'edit')) return false   // N21: Đơn vị thiết kế dùng quyền QS > Dự án
    if (ntkGet().state !== 'ok') { toast('Chưa tải được hồ sơ, chưa lưu được. Tải lại trang rồi thử lại.'); return false }   // danh sách chưa đủ mà ghi thì mất hồ sơ cũ
    const old = ntkGet().list
    ntkPutList(next)
    try { await api.setProjData('__cty', 'ntkInfo', next); return true } catch (e) { if (key === getState().key) ntkPutList(old); toast('Lỗi lưu hồ sơ: ' + ((e && e.message) || e)); return false }
  }
  /* đọc lại sau khi máy chủ ghi ntkInfo (Lấy ảnh từ dezon.vn) */
  const reload = async (key = getState().key) => ntkPut(await api.getProjData('__cty'), key)
  /* Ghi trên bản mới nhất của máy chủ: mod(danh sách) -> danh sách ghi, null = không ghi. key: công ty lúc bắt đầu việc.
     Trả Promise<true nếu đã lưu> */
  function ghi(mod, key = getState().key) {
    if (denyQs('dsntk', 'edit')) return Promise.resolve(false)
    const p = hangGhi.then(async () => {
      const doi = () => { if (key === getState().key) return false; toast('Đã chuyển công ty khác, chưa lưu hồ sơ'); return true }
      if (doi()) return false
      try { await reload(key) } catch (e) { toast('Chưa đọc được hồ sơ mới nhất, chưa lưu: ' + ((e && e.message) || e)); return false }
      if (doi()) return false
      const next = mod(ntkGet().list)
      return next ? save(next, key) : false
    })
    hangGhi = p.catch(() => {})
    return p
  }
  return { d, list: d.list, ghi, reload }
}
/* Trường hồ sơ theo nhóm: [khoá, nhãn, gợi ý, kiểu, chỉ cho loại ('kts' | 'studio'; bỏ trống = cả hai)].
   kiểu: text · num · tel · email · url (mở link) · studio (gợi ý danh sách studio) · area (nhiều dòng) */
const LIEN_HE = 'Liên hệ'   // nhóm theo mục quyền lienHe
const MXH = 'Mạng xã hội & hồ sơ năng lực'   // ở hồ sơ hiện thành nút link (Trên mạng)
const HS_GROUPS = [
  ['Thông tin cơ bản', [
    ['chucDanh', 'Chức danh', 'VD: KTS chủ trì, Giám đốc thiết kế', 'text', 'kts'],
    ['studio', 'Thuộc studio / công ty', 'Bỏ trống nếu làm độc lập', 'studio', 'kts'],
    ['namKN', 'Số năm kinh nghiệm', 'VD: 10', 'num', 'kts'],
    ['chungChi', 'Chứng chỉ hành nghề', 'Số chứng chỉ / hạng', 'text', 'kts'],
    ['tenPhapLy', 'Tên pháp lý', 'VD: Công ty TNHH Thiết kế ABC', 'text', 'studio'],
    ['mst', 'Mã số thuế', '', 'text', 'studio'],
    ['namTL', 'Năm thành lập', 'VD: 2015', 'num', 'studio'],
    ['nhanSu', 'Quy mô nhân sự', 'VD: 20 người', 'text', 'studio'],
    ['daiDien', 'Người đại diện / liên hệ chính', '', 'text', 'studio'],
    ['khuVuc', 'Khu vực hoạt động', 'VD: TP.HCM, Hà Nội', 'text'],
  ]],
  [LIEN_HE, [
    ['dienThoai', 'Điện thoại', '', 'tel'], ['zalo', 'Zalo', 'Số Zalo (nếu khác)', 'tel'],
    ['email', 'Email', '', 'email'], ['website', 'Website', 'https://…', 'url'],
    ['diaChi', 'Địa chỉ / văn phòng', '', 'text'],
  ]],
  [MXH, [
    ['facebook', 'Facebook', 'Link trang / cá nhân', 'url'], ['instagram', 'Instagram', 'Link Instagram', 'url'],
    ['portfolio', 'Hồ sơ năng lực / Behance', 'Link portfolio, file profile…', 'url'],
  ]],
]
/* Chuyên môn: chọn nhiều bằng chip */
const HS_CHIPS = [
  ['phongCach', 'Phong cách thiết kế', ['Hiện đại', 'Tối giản', 'Tân cổ điển', 'Cổ điển', 'Indochine', 'Japandi', 'Scandinavian', 'Wabi-sabi', 'Nhiệt đới', 'Industrial', 'Luxury']],
  ['loaiCT', 'Loại công trình', ['Nhà phố', 'Biệt thự', 'Căn hộ', 'Penthouse', 'Văn phòng', 'F&B / Nhà hàng', 'Khách sạn / Resort', 'Showroom / Bán lẻ', 'Công trình công cộng']],
  ['phanKhuc', 'Phân khúc', ['Phổ thông', 'Trung cấp', 'Cao cấp', 'Hạng sang']],
]
const href_ = v => safeUrl_(/^https?:/i.test(v) ? v : 'https://' + v)
/* Quá trình làm việc của KTS (như LinkedIn): kinhNghiem = [{id, cty, chucDanh, tu: 'YYYY-MM', den: 'YYYY-MM' | '', hienTai, diaDiem, moTa}].
   Hiển thị mới nhất trước (đang làm đứng đầu, rồi theo tháng bắt đầu giảm dần); thời lượng = tu -> den (hoặc hôm nay nếu đang làm) */
const thang_ = s => { const m = /^(\d{4})-(\d{2})$/.exec(s || ''); return m ? (+m[1]) * 12 + (+m[2]) - 1 : null }
const fmtThang_ = s => { const m = /^(\d{4})-(\d{2})$/.exec(s || ''); return m ? 'T' + (+m[2]) + '/' + m[1] : '' }
const nowThang_ = () => { const d = new Date(); return d.getFullYear() * 12 + d.getMonth() }
function thoiLuong_(tu, den, hienTai) {
  const a = thang_(tu), b = hienTai ? nowThang_() : thang_(den)
  if (a == null || b == null || b < a) return ''
  const n = b - a + 1, y = Math.floor(n / 12), mo = n % 12
  return [y ? y + ' năm' : '', mo ? mo + ' tháng' : ''].filter(Boolean).join(' ')
}
const knSort_ = arr => (Array.isArray(arr) ? arr : []).slice().sort((x, y) => (y.hienTai ? 1 : 0) - (x.hienTai ? 1 : 0) || (thang_(y.tu) || 0) - (thang_(x.tu) || 0))
/* số năm kinh nghiệm tính từ quá trình làm việc: từ tháng bắt đầu sớm nhất tới hôm nay */
const knNam_ = arr => { const t = (Array.isArray(arr) ? arr : []).map(e => thang_(e.tu)).filter(v => v != null); return t.length ? Math.max(0, Math.floor((nowThang_() - Math.min(...t)) / 12)) : 0 }
const blankHs_ = (loai, ten, website) => ({ loai, ten: ten || '', website: website || '', anh: '', gioiThieu: '', danhGia: 0 })

/* Trang "Đơn vị thiết kế": 2 tab con Kiến trúc sư · Studio. Danh sách gom từ
   - cột Kiến trúc sư / Studio (Công ty) của dự án (mỗi dự án = 1 nhóm bản nháp, lấy giá trị khác rỗng của bản mới nhất)
   - đối tác "Được tin dùng bởi" ở hồ sơ nhà cung cấp (nccInfo.doiTac: loại Kiến trúc sư -> KTS; Công ty / Studio thiết kế -> Studio).
   Trùng tên (không phân biệt hoa thường / dấu) gộp 1. Số liệu dự án (giá trị, nhà cung cấp đã dùng) đọc từ projectStats của bản mới nhất.
   Bấm thẻ = trang chi tiết: Dự án · Nhà cung cấp đã dùng · Thương hiệu tin dùng. */
/* dải chọn loại ở danh sách (kiểu dezon.vn); 'all' = mọi loại được quyền xem */
const LOAI = [['all', 'Tất cả'], ['studio', 'Văn phòng thiết kế'], ['kts', 'Chuyên gia (KTS)']]
const SUB_LS = 'qs_ntk_sub'
const subGet = () => { try { const v = localStorage.getItem(SUB_LS); return v === 'all' || SUBS.some(x => x[0] === v) ? v : 'all' } catch (e) { return 'all' } }
/* Tạm ẩn theo yêu cầu 2026-12-29; nếu không cần nữa thì xoá: nút "Tạo hồ sơ", "Lấy ảnh từ dezon.vn" và lời nhắc Tạo hồ sơ ở danh sách */
const AN_TAO_HS = true
/* số thẻ mỗi trang ở danh sách: chia hết cho 4 / 3 / 2 cột nên hàng cuối luôn đủ thẻ */
const NTK_PER = 24
const HUES = [212, 196, 168, 28, 262, 340, 145, 18]
const hue_ = s => { let h = 0; for (const c of String(s || '')) h = (h * 31 + c.charCodeAt(0)) >>> 0; return HUES[h % HUES.length] }
const ini_ = t => s_(t).replace(/^(KTS|Ks|Kts)\.?\s+/i, '').split(/\s+/).filter(Boolean).slice(-2).map(w => w[0]).join('').toUpperCase()

export default function DesignerPage() {
  const { projects, panelVisible, visibleSeq, consumeIntent } = useQs()
  const HS = useNtkInfo()
  const info = useNtkNcc(HS.d)
  const [form, setForm] = useState(null)        // hộp tạo / sửa hồ sơ: {id?, loai, ten, ...}
  const [dangLuu, setDangLuu] = useState(false)
  const formRef = useRef(null)
  formRef.current = form
  const me = useQsStore(s => s.me)
  const canEdit = useQsCan()('dsntk', 'edit')
  const [logoBusy, setLogoBusy] = useState(false)
  const off = useItemOff()
  const subs = SUBS.filter(x => !off('dsntk', SUB_ITEM[x[0]]))
  const [sub0, setSubSt] = useState(subGet)
  // 'all' chỉ khi xem được cả hai loại; còn một loại thì ép về loại đó
  const okSub = v => (v === 'all' ? subs.length > 1 : subs.some(x => x[0] === v))
  const sub = okSub(sub0) ? sub0 : subs.length > 1 ? 'all' : subs.length ? subs[0][0] : 'kts'
  const setSub = v => { setSubSt(v); try { localStorage.setItem(SUB_LS, v) } catch (e) { /* bỏ qua */ } }
  const [q, setQ] = useState('')
  const [kv0, setKv] = useState('')       // khoá khu vực đang lọc ('' = tất cả khu vực)
  const [kvMo, setKvMo] = useState(false) // chip khu vực: false = thu gọn 1 hàng, true = hiện hết
  const [pg0, setPg] = useState(1)        // trang đang xem của lưới thẻ; đổi loại / khu vực / ô tìm thì về trang 1
  useEffect(() => { setPg(1) }, [sub, kv0, q])
  const gridRef = useRef(null)
  const [detail, setDetail] = useState(null)    // nhà thiết kế đang xem: {t: 'kts'|'studio', key: qbNorm_(tên)}
  const nhoCho = useChoDanhSach(detail ? detail.t + ':' + detail.key : '')
  const [, setStatVer] = useState(0)
  const groups = useMemo(() => projectGroups(ownProjs(projects)), [projects])
  /* Chỉ đếm khi trang Đơn vị thiết kế đang hiện (các tab luôn được mount); rời trang thì thôi chờ */
  const vis = panelVisible('dsntk')
  const [rv, setRv] = useState(0)   // tăng khi số đã đếm bị xoá (resetStats, Thử lại) -> đếm lại
  useEffect(() => onStatsReset(() => setRv(v => v + 1)), [])
  useEffect(() => {
    if (!vis) return undefined
    setStatVer(v => v + 1)   // số đã do trang khác đếm xong: vẽ lại
    const ctl = new AbortController()
    loadStats_(groups.map(g => g.drafts[g.drafts.length - 1]), () => { if (!ctl.signal.aborted) setStatVer(v => v + 1) }, { signal: ctl.signal })
    return () => ctl.abort()
  }, [groups, vis, rv])
  /* Trang khác (Thông tin cơ bản của dự án - phiếu IT #20) mở thẳng hồ sơ 1 KTS / studio: showTab('dsntk', { loai: 'kts'|'studio', ten }) */
  const ntkVis = visibleSeq('dsntk')
  useEffect(() => {
    const it = consumeIntent('dsntk')
    if (it && SUBS.some(x => x[0] === it.loai) && s_(it.ten)) { setDetail({ t: it.loai, key: qbNorm_(s_(it.ten)) }) }
  }, [ntkVis]) // eslint-disable-line react-hooks/exhaustive-deps

  /* Gom theo loại: {kts: Map, studio: Map}; mỗi mục {ten, projs[], brands{tên thương hiệu: 1}}.
     Nhớ kết quả: hơn nghìn đơn vị, không tính lại mỗi lần đổi trang / bộ lọc. Bên ngoài chỉ đọc, không sửa all */
  const { all, byMa } = useMemo(() => {
    const all = { kts: {}, studio: {} }
    const get = (t, ten) => { const k = qbNorm_(ten); return all[t][k] || (all[t][k] = { key: k, t, ten, projs: [], brands: {}, link: '', hs: null, members: [], kvKho: (HS.d.kv && HS.d.kv[t][k]) || '' }) }
    // hồ sơ tạo tay đứng đầu: tên hiển thị theo hồ sơ
    HS.list.forEach(h => { if (all[h.loai] && s_(h.ten)) { const o = get(h.loai, s_(h.ten)); o.hs = h; o.ten = s_(h.ten); if (s_(h.website)) o.link = s_(h.website) } })
    groups.forEach(g => {
      SUBS.forEach(([t, , field]) => {
        const v = truong_(g, field)
        if (v) get(t, v).projs.push(g)
      })
    })
    /* Quá trình làm việc của KTS: dự án ghi danh ở từng vị trí cộng vào Dự án của KTS (và của studio nếu studio đã có trang);
       KTS ghi studio ở vị trí làm việc / ô Thuộc studio = thành viên của studio đó (tab Kiến trúc sư ở trang studio) */
    const byMa = {}
    groups.forEach(g => g.drafts.forEach(d => { byMa[d.maDA] = g }))
    HS.list.forEach(h => {
      if (h.loai === 'studio' && s_(h.ten)) {   // dự án ghi danh ở hồ sơ studio -> tab Dự án của studio
        const st = all.studio[qbNorm_(s_(h.ten))]
        ;(Array.isArray(h.duAn) ? h.duAn : []).forEach(d => { const g = d.maDA && byMa[d.maDA]; if (g && st.projs.indexOf(g) < 0) st.projs.push(g) })
        return
      }
      if (h.loai !== 'kts' || !s_(h.ten)) return
      const o = all.kts[qbNorm_(s_(h.ten))]
      const seen = {}
      const member = (cty, e) => {
        const st = s_(cty) && all.studio[qbNorm_(s_(cty))]
        if (!st || seen[st.key]) return st
        seen[st.key] = 1
        st.members.push({ key: o.key, ten: o.ten, chucDanh: s_((e && e.chucDanh) || h.chucDanh), hienTai: !e || !!e.hienTai, anh: h.anh || '' })
        return st
      }
      if (s_(h.studio)) member(h.studio, null)
      ;(Array.isArray(h.kinhNghiem) ? h.kinhNghiem : []).forEach(e => {
        const st = member(e.cty, e)
        ;(e.duAn || []).forEach(d => { const g = d.maDA && byMa[d.maDA]; if (g) [o, st].forEach(t => { if (t && t.projs.indexOf(g) < 0) t.projs.push(g) }) })
      })
    })
    ganKvCty_(all.kts, all.studio, g => qbNorm_(truong_(g, 'studio')))
    Object.keys(info || {}).forEach(brand => {
      ;((info[brand] && info[brand].doiTac) || []).forEach(x => {
        const t = loaiOf_(x.loai)
        if (!t || !s_(x.ten)) return
        const o = get(t, s_(x.ten))
        o.brands[brand] = 1
        if (!o.link && s_(x.link)) o.link = s_(x.link)
      })
    })
    return { all, byMa }
  }, [groups, HS.list, HS.d.kv, info])
  // đọc lỗi = chưa biết số (như chưa đếm), không tính là 0
  const statOf = g => { const st = statCache[g.drafts[g.drafts.length - 1].maDA]; return st && !st.err ? st : null }
  const nErr = statErr_(groups.map(g => g.drafts[g.drafts.length - 1]))
  const chuaTxt = nErr ? 'Chưa tải được' : 'Đang đếm…'
  const sumOf = o => {
    let tong = 0, n = 0
    const ncc = {}
    o.projs.forEach(g => { const st = statOf(g); if (!st) return; n++; tong += st.tong || 0; (st.ncc || []).forEach(b => { ncc[b] = (ncc[b] || 0) + 1 }) })
    // chưa đủ số của mọi dự án thì chưa ghi số nhà cung cấp (0 giả)
    const nNcc = n < o.projs.length ? (nErr ? '?' : '…') : Object.keys(ncc).length
    return { tong, counted: n, nNcc, ncc: Object.keys(ncc).sort((a, b) => ncc[b] - ncc[a] || a.localeCompare(b, 'vi')), nccN: ncc }
  }
  // có ảnh đại diện / logo lên trước, rồi nhiều dự án trước, rồi theo tên
  const coAnh = o => (anhOf_(o) ? 1 : 0)
  const byRank = (a, b) => coAnh(b) - coAnh(a) || b.projs.length - a.projs.length || a.ten.localeCompare(b.ten, 'vi')

  /* Lưu hồ sơ: trùng tên (không phân biệt hoa thường / dấu) cùng loại với hồ sơ khác thì báo; đổi tên thì trang chi tiết theo tên mới */
  async function saveHs(f) {
    const ten = s_(f.ten)
    if (!ten) { toast('Nhập tên ' + (f.loai === 'kts' ? 'kiến trúc sư' : 'studio')); return }
    const { goc, trang, ...o } = { ...f, ten }   // của form: goc = hồ sơ lúc mở, trang = trang chưa có hồ sơ đã mở form
    Object.keys(o).forEach(k => { if (typeof o[k] === 'string') o[k] = s_(o[k]) })
    /* quá trình làm việc: bỏ mục trống; vị trí đang làm điền sẵn Thuộc studio / Chức danh nếu còn trống */
    if (Array.isArray(o.kinhNghiem)) {
      o.kinhNghiem = o.kinhNghiem.filter(e => s_(e.cty) || s_(e.chucDanh))
      const c = o.loai === 'kts' && o.kinhNghiem.find(e => e.hienTai)
      if (c) { if (!o.studio) o.studio = s_(c.cty); if (!o.chucDanh) o.chucDanh = s_(c.chucDanh) }
    }
    setDangLuu(true)
    const ok = await HS.ghi(ds => {
      /* trang chưa có hồ sơ: tab Profile (hoặc người khác) có thể vừa tạo hồ sơ này lúc form đang mở, khi đó điền tiếp vào đó */
      const cu = f.id ? ds.find(h => h.id === f.id) : trang && hsTrang_(ds, trang)
      if (f.id && !cu) { toast('Hồ sơ này vừa bị xoá, chưa lưu được'); return null }
      if (ds.some(h => h !== cu && h.loai === o.loai && qbNorm_(h.ten) === qbNorm_(ten))) { toast('Đã có hồ sơ "' + ten + '"'); return null }
      if (cu) return ds.map(h => (h === cu ? gopHoSo_(cu, goc || {}, o) : h))
      const moi = { ...o, ...maMoi_() }
      if (trang) idTrang.set(trang.k, moi.id)
      return [...ds, moi]
    }).finally(() => setDangLuu(false))
    if (!ok) return
    toast((f.id ? 'Đã lưu hồ sơ ' : 'Đã tạo hồ sơ ') + ten)
    if (formRef.current !== f) return   // đã đóng form, có thể đang xem hoặc sửa hồ sơ khác
    setForm(null)
    nhoCho(); setDetail({ t: o.loai, key: qbNorm_(ten) })
  }
  async function delHs(h) {
    if (!await qsConfirm('Xoá hồ sơ "' + h.ten + '"? (Dự án và đối tác ghi tên này vẫn giữ nguyên)')) return
    if (await HS.ghi(ds => ds.filter(x => x.id !== h.id))) { toast('Đã xoá hồ sơ ' + h.ten); setDetail(null) }
  }
  /* Tab Profile của KTS: sửa trên bản mới nhất (tải file lên lâu, người khác có thể vừa sửa); KTS chưa có hồ sơ thì tạo */
  function luuProfile(o, sua) {
    const trang = trangCua_(o)
    return HS.ghi(ds => {
      const cu = (o.hs && ds.find(x => x.id === o.hs.id)) || (!o.hs && hsTrang_(ds, trang))
      if (!cu && o.hs) { toast('Hồ sơ ' + o.ten + ' vừa bị xoá, chưa lưu được profile'); return null }
      const moi = x => ({ ...x, profile: sua(sachProfile_(x.profile)) })
      if (cu) return ds.map(x => (x === cu ? moi(x) : x))
      const hs = moi({ ...blankHs_(o.t, o.ten, o.link), ...maMoi_() })
      idTrang.set(trang.k, hs.id)
      return [...ds, hs]
    }, HS.d.key)
  }
  /* mở form Sửa / Tạo hồ sơ từ trang của o */
  const moForm = o => { const goc = o.hs || blankHs_(o.t, o.ten, o.link); setForm({ ...goc, goc, ...(o.hs ? null : { trang: trangCua_(o) }) }) }
  const newHs = () => setForm(blankHs_(sub === 'all' ? 'kts' : sub, q.trim()))
  /* Lấy ảnh đại diện KTS / studio từ dezon.vn (máy chủ ghi ntkInfo: chỉ điền hồ sơ chưa có ảnh, tạo hồ sơ cho tên chưa có) */
  async function layAnhDezon() {
    if (logoBusy || denyQs('dsntk', 'edit')) return
    if (!await qsConfirm('Lấy ảnh đại diện KTS / studio từ dezon.vn? Chỉ điền hồ sơ chưa có ảnh, tạo hồ sơ cho tên chưa có hồ sơ, không thay ảnh đã có.')) return
    setLogoBusy(true)
    try {
      const r = (await api.dezonvnLogos('designers')) || {}
      await HS.reload().catch(() => {})
      const khong = Math.max(0, (Number(r.total) || 0) - (Number(r.matched) || 0))
      toast('Đã lưu ' + (Number(r.saved) || 0) + ' ảnh mới, ' + (Number(r.skipped) || 0) + ' đã có ảnh, ' + khong + ' không tìm thấy trên dezon.vn'
        + (Number(r.failed) ? ', ' + r.failed + ' tải lỗi' : ''))
    } catch (e) { toast('Lấy ảnh từ dezon.vn lỗi: ' + ((e && e.message) || e)) }
    setLogoBusy(false)
  }
  /* liên kết cho khung Quá trình làm việc: tra studio đã có trang, tạo nhanh trang studio, danh sách dự án QS để ghi danh */
  const studioOf = name => (s_(name) && all.studio[qbNorm_(s_(name))]) || null
  async function quickStudio(name) {
    const ten = s_(name)
    if (!ten || studioOf(ten)) return
    if (await HS.ghi(ds => (ds.some(h => h.loai === 'studio' && qbNorm_(h.ten) === qbNorm_(ten)) ? null : [...ds, { ...blankHs_('studio', ten), ...maMoi_() }]))) toast('Đã tạo trang studio ' + ten)
  }
  const projOpts = useMemo(() => groups.map(g => [g.drafts[g.drafts.length - 1].maDA, g.name + (g.khachHang ? ' · ' + g.khachHang : '')]), [groups])
  /* hàng cho bảng chọn dự án (ProjPicker): mỗi dự án lấy giá trị khác rỗng của bản nháp mới nhất; khu vực = đoạn cuối Địa điểm */
  const projRows = useMemo(() => groups.map(g => {
    const ds = g.drafts.slice().reverse()
    const v = k => s_((ds.find(d => s_(d[k])) || {})[k])
    const dc = s_(g.diaChi)
    return { maDA: g.drafts[g.drafts.length - 1].maDA, ten: g.name, kh: s_(g.khachHang), kts: v('kienTrucSu'), studio: v('studio'),
      kv: dc ? s_(dc.split(',').pop()) : '', tt: s_(ds[0].trangThai) || 'Bản nháp', nam: String(ds[0].ngayTao || '').slice(0, 4) }
  }), [groups])
  const lk = { studioOf, quickStudio, projOpts, projRows, byMa }
  const openNtk = (t, key) => { if (off('dsntk', SUB_ITEM[t])) { toast('Bạn chưa được cấp quyền Xem ở QS > Đơn vị thiết kế > ' + SUBS.find(x => x[0] === t)[1]); return } nhoCho(); setDetail({ t, key }) }
  // giá trị Chuyên môn tự tạo ở mọi hồ sơ -> thành lựa chọn chung cho các hồ sơ sau
  const extra = {}
  HS_CHIPS.forEach(([k]) => { extra[k] = [].concat(...HS.list.map(h => (Array.isArray(h[k]) ? h[k] : []))) })
  const dlg = form && <HsDialog f={form} setF={setForm} studios={Object.values(all.studio).map(o => o.ten)} lk={lk} extra={extra} onSave={saveHs} dangLuu={dangLuu} onClose={() => setForm(null)} />

  const nq = qbNorm_(q.trim())
  const loaiXem = sub === 'all' ? subs.map(x => x[0]).join() : sub
  const pool = useMemo(() => [].concat(...loaiXem.split(',').map(t => Object.values(all[t]))), [all, loaiXem])
  // chip đếm theo loại đang chọn, không theo ô tìm; đổi loại thì bỏ lọc khu vực; khoá không còn trong chip (dữ liệu đổi) thì coi như tất cả
  const chips = useMemo(() => kvChips_(pool), [pool])
  const kvC = chips.find(c => c.k === kv0) || null
  const shown = useMemo(() => pool.filter(o => (!kvC || kvOf_(o).some(x => x.k === kvC.k))
    && (!nq || qbNorm_(o.ten).indexOf(nq) >= 0 || o.projs.some(g => qbNorm_(g.name).indexOf(nq) >= 0))).sort(byRank),
  [pool, kvC, nq, HS.d.anh])   // eslint-disable-line react-hooks/exhaustive-deps

  if (!subs.length) return <div className="wb-page"><div className="wb-empty">Tài khoản chưa được cấp quyền xem Kiến trúc sư / Studio.</div></div>
  const cur = detail && subs.some(x => x[0] === detail.t) ? all[detail.t][detail.key] : null
  if (cur) {
    return (
      <>
        <StatFail n={nErr} />
        <DesignerDetail key={cur.t + ':' + cur.key} o={cur} sub={cur.t} sum={sumOf(cur)} statOf={statOf} chuaTxt={chuaTxt} lk={lk} onOpen={openNtk} onBack={() => setDetail(null)}
          onEdit={() => moForm(cur)}
          onDel={cur.hs ? () => delHs(cur.hs) : null} canEdit={canEdit} pfKhoa={khoaPf_(cur)} onProfile={sua => luuProfile(cur, sua)} />
        {dlg}
      </>
    )
  }

  const pages = Math.max(1, Math.ceil(shown.length / NTK_PER))
  const pg = Math.min(pg0, pages)
  const goPg = n => { setPg(n); cuonToi_(gridRef.current) }
  const subLb = sub === 'all' ? 'đơn vị thiết kế' : SUBS.find(x => x[0] === sub)[1].toLowerCase()
  const oTen = sub === 'all' ? 'Kiến trúc sư / Công ty' : sub === 'kts' ? 'Kiến trúc sư' : 'Công ty'
  return (
    <div className="qs-ntk">
      {dlg}
      {/* đầu trang kiểu dezon.vn: tiêu đề · dải loại · ô tìm */}
      <div className="qs-ntk-top">
        <h1>Danh sách chuyên gia và văn phòng thiết kế tại Việt Nam</h1>
        {subs.length > 1 && (
          <div className="qs-ntk-seg" role="tablist" aria-label="Loại đơn vị thiết kế">
            {LOAI.map(([k, lb]) => (
              <button type="button" key={k} role="tab" aria-selected={sub === k} className={sub === k ? 'on' : ''} onClick={() => { setSub(k); setKv(''); setKvMo(false); setDetail(null) }}>{lb}</button>
            ))}
          </div>
        )}
        {HS.d.state !== 'load' && chips.length > 0 && <KhuVucChips chips={chips} sel={kvC ? kvC.k : ''} onSel={setKv} mo={kvMo} setMo={setKvMo} />}
        {/* Tạm ẩn theo yêu cầu 2026-12-29; nếu không cần nữa thì xoá */}
        {!AN_TAO_HS && (
          <div className="qs-ntk-act">
            <button type="button" className="qsc-btn blue" title="Tạo hồ sơ kiến trúc sư hoặc studio" onClick={newHs}><Icon name="plus" size={15} stroke={3} />Tạo hồ sơ</button>
            {isAdminRole_(me) && canEdit && (
              <button type="button" className="qsc-btn qs-ntk-dz" disabled={logoBusy} aria-busy={logoBusy}
                title="Lấy ảnh đại diện kiến trúc sư / logo studio từ dezon.vn (chỉ điền hồ sơ chưa có ảnh)" aria-label="Lấy ảnh từ dezon.vn" onClick={layAnhDezon}>
                <Icon name="download" size={15} stroke={2.6} /><span className="lb">{logoBusy ? 'Đang lấy ảnh…' : 'Lấy ảnh từ dezon.vn'}</span>
              </button>
            )}
          </div>
        )}
        <div className="qs-ntk-q">
          <Icon name="search" size={24} />
          <input placeholder="Khám phá..." aria-label="Tìm theo tên đơn vị thiết kế hoặc tên dự án" value={q} onChange={e => setQ(e.target.value)} />
          {q && <button type="button" title="Xoá tìm kiếm" onClick={() => setQ('')}><Icon name="x" size={16} /></button>}
        </div>
      </div>

      <StatFail n={nErr} />
      {HS.d.state === 'err' && (
        <div className="qsc-note err" role="alert">Chưa tải được hồ sơ đơn vị thiết kế, danh sách có thể thiếu.
          <button type="button" className="qsc-btn qsc-note-retry" onClick={ntkLoad}>Thử lại</button>
        </div>
      )}
      {HS.d.state === 'load' ? <StatusView kind="loading" /> : shown.length ? (
        <>
          <div className="qs-ntk-grid" ref={gridRef}>
            {shown.slice((pg - 1) * NTK_PER, pg * NTK_PER).map((o, i) => <NtkCard key={o.t + ':' + o.key} o={o} i={i} statOf={statOf} onOpen={openNtk} />)}
          </div>
          <NtkPager pg={pg} pages={pages} onGo={goPg} />
        </>
      ) : (
        <div className="qs-pg-empty">
          {nq ? 'Không có ' + subLb + ' khớp tìm kiếm' + (kvC ? ' ở khu vực ' + kvC.ten : '') + '.'
            : <>Chưa có {subLb} nào. {AN_TAO_HS ? 'Ghi' : <>Bấm <b>Tạo hồ sơ</b>, ghi</>} ô <b>{oTen}</b> ở thông tin dự án, hoặc thêm đối tác ở tab <b>Đối tác</b> của nhà cung cấp.
              {/* Tạm ẩn theo yêu cầu 2026-12-29; nếu không cần nữa thì xoá */}
              {!AN_TAO_HS && <div style={{ marginTop: 14 }}><button type="button" className="qs-pd-btn primary" onClick={newHs}><Icon name="plus" size={14} stroke={3} /> Tạo hồ sơ {subLb}</button></div>}</>}
        </div>
      )}
    </div>
  )
}

/* Nút thả tim (như dezon.vn) ở thẻ danh sách và logo trang hồ sơ. CHỈ CÓ GIAO DIỆN theo yêu cầu 2026-12-29: chưa lưu ở đâu,
   chỉ nhớ trong lúc trang đang mở (tải lại là mất); thẻ và hồ sơ cùng một tập nên bấm ở đâu cũng đổi cả hai */
const timDaChon = new Set()
const timNghe = new Set()
function TimBtn({ k, ten }) {
  const [, ve] = useState(0)
  useEffect(() => { const f = () => ve(v => v + 1); timNghe.add(f); return () => { timNghe.delete(f) } }, [])
  const on = timDaChon.has(k)
  const bam = e => { e.stopPropagation(); if (on) timDaChon.delete(k); else timDaChon.add(k); timNghe.forEach(f => f()) }
  return (
    <button type="button" className={'qs-ntk-tim' + (on ? ' on' : '')} aria-pressed={on} title={(on ? 'Bỏ tim ' : 'Thả tim ') + ten} aria-label={(on ? 'Bỏ tim ' : 'Thả tim ') + ten} onClick={bam}>
      <Icon name="heart" size={20} />
    </button>
  )
}

/* Ảnh bìa: tải xong mới hiện dần, không bật ra đột ngột; ảnh có sẵn trong bộ nhớ đệm thì hiện luôn */
function AnhBia({ src, lop }) {
  const [xong, setXong] = useState(false)
  const ref = useRef(null)
  useLayoutEffect(() => { if (ref.current && ref.current.complete) setXong(true) }, [])
  return <img ref={ref} className={'cv' + (xong ? '' : ' cho') + lop} src={src} alt="" loading="lazy" onLoad={() => setXong(true)} onError={() => setXong(true)} />
}

/* Thẻ 1 đơn vị thiết kế ở danh sách (kiểu dezon.vn): ảnh bìa = ảnh bìa các dự án đã đếm (tối đa 5, bấm chấm để đổi, không mở hồ sơ),
   logo / ảnh đại diện tròn đè mép ảnh bìa, tên, khu vực đầu tiên (khuVuc.js), số công trình. Từ 2 ảnh: nút < > hai bên (hiện khi rê chuột,
   vòng lại đầu / cuối) và chấm dưới góc phải để chuyển ảnh. Thẻ là div vì bên trong có nút.
   idx = thứ tự trong lưới, cho hiệu ứng hiện dần (--i, designer.css) */
function NtkCard({ o, i: idx, statOf, onOpen }) {
  const [i0, setI] = useState(0)
  const [dir, setDir] = useState('')   // hướng ảnh mới trượt vào: 'l' (ảnh sau) / 'r' (ảnh trước) / '' (lần đầu)
  const covers = o.projs.map(statOf).filter(st => st && st.cover).slice(0, 5).map(st => st.cover)
  const i = i0 < covers.length ? i0 : 0
  const toi = (j, e) => { e.stopPropagation(); if (j === i) return; setDir(j > i ? 'l' : 'r'); setI(j) }
  const buoc = (d, e) => { e.stopPropagation(); setDir(d > 0 ? 'l' : 'r'); setI((i + d + covers.length) % covers.length) }
  /* rê chuột vào thẻ: tải sẵn các ảnh bìa còn lại để bấm < > không chớp */
  const taiSan = () => { if (covers.length > 1) covers.forEach(c => { new Image().src = mediaUrl(c) }) }
  const kv = (kvOf_(o)[0] || {}).ten
  const open = () => onOpen(o.t, o.key)
  return (
    <div className="qs-ntk-card" role="button" tabIndex={0} style={{ '--h': hue_(o.ten), '--i': idx }} title={'Xem hồ sơ ' + o.ten} onClick={open} onMouseEnter={taiSan}
      onKeyDown={e => { if (e.target === e.currentTarget && (e.key === 'Enter' || e.key === ' ')) { e.preventDefault(); open() } }}>
      {/* khung ảnh bìa dùng chung với thẻ Danh sách dự án (.qs-pg-cover, gallery.css): nền màu theo tên, ảnh .cv, chữ viết tắt .ini */}
      <div className="qs-pg-cover bia">
        {covers.length ? <AnhBia key={i} lop={dir ? ' in-' + dir : ''} src={mediaUrl(covers[i])} /> : <span className="ini">{ini_(o.ten) || '?'}</span>}
        <TimBtn k={o.t + ':' + o.key} ten={o.ten} />
        {covers.length > 1 && (
          <>
            <button type="button" className="nav pv" title="Ảnh trước" aria-label={'Ảnh trước của ' + o.ten} onClick={e => buoc(-1, e)}><Icon name="chevronRight" size={22} stroke={2.4} /></button>
            <button type="button" className="nav nx" title="Ảnh sau" aria-label={'Ảnh sau của ' + o.ten} onClick={e => buoc(1, e)}><Icon name="chevronRight" size={22} stroke={2.4} /></button>
            <span className="dots">
              {covers.map((c, j) => <button type="button" key={j} className={j === i ? 'on' : ''} aria-label={'Ảnh ' + (j + 1) + ' của ' + o.ten} aria-pressed={j === i}
                onClick={e => toi(j, e)} />)}
            </span>
          </>
        )}
      </div>
      <span className={'av' + (o.t === 'studio' ? ' lg' : '')}>{avTron_(o)}</span>
      <b className="nm">{o.ten}</b>
      <span className="kv">{kv && <><Icon name="mapPin" size={16} />{kv}</>}</span>
      <span className="ct"><b>{o.projs.length}</b> công trình</span>
      <span className="go">Xem hồ sơ <Icon name="arrowRight" size={16} stroke={2.6} /></span>
    </div>
  )
}

/* Hộp tạo / sửa hồ sơ (gần toàn màn hình): cột trái = ảnh đại diện / logo (bấm để tải) + chọn loại + đánh giá;
   cột phải cuộn = tên (bắt buộc) · các nhóm HS_GROUPS (trường theo loại) · Chuyên môn (chip chọn nhiều) · Giới thiệu; chân hộp cố định */
/* Chip "+ Tạo mới" cuối dải Chuyên môn: bấm -> ô nhập ngay tại chỗ; Enter / rời ô = thêm (và chọn luôn), Esc = huỷ */
function ChipMoi({ lb, onAdd }) {
  const [v, setV] = useState(null)   // null = đang là nút
  const xong = luu => { const t = s_(v); if (luu && t) onAdd(t); setV(null) }
  if (v == null) return <button type="button" className="qs-bd-strip-chip qs-colchip qs-ntk-chipmoi" title={'Thêm ' + lb.toLowerCase() + ' mới'} onClick={() => setV('')}><Icon name="plus" size={12} stroke={3} />Tạo mới</button>
  return (
    <input className="qs-ntk-chipin" autoFocus value={v} placeholder={'Tên ' + lb.toLowerCase() + ' mới…'} onChange={e => setV(e.target.value)} onBlur={() => xong(true)}
      onKeyDown={e => { if (e.key === 'Enter') { e.preventDefault(); xong(true) } else if (e.key === 'Escape') { e.preventDefault(); e.stopPropagation(); xong(false) } }} />
  )
}

function HsDialog({ f, setF, studios, lk, extra, onSave, dangLuu, onClose }) {
  /* N21 cấp 4: nhóm Liên hệ và Đánh giá hợp tác bị bỏ xem thì không hiện (giá trị cũ giữ nguyên trong f); bỏ sửa đánh giá = chỉ đọc */
  const off = useItemOff()
  const lhOff = off('dsntk', 'lienHe'), dgOff = off('dsntk', 'danhGia'), dgRo = off('dsntk', 'danhGia', 'edit')
  const set = k => e => setF({ ...f, [k]: e.target.value })
  const fileRef = useRef(null)
  const [up, setUp] = useState(false)
  const kts = f.loai === 'kts'
  async function upAnh(file) {
    if (!file) return
    if (!/^image\//.test(file.type)) { toast('Chỉ nhận file ảnh'); return }
    setUp(true)
    try { const r = await uploadRaw(file); if (r && r.url) setF(x => (x && x.goc === f.goc ? { ...x, anh: r.url } : x)) } catch (e) { toast('Tải ảnh lỗi: ' + e.message) }
    setUp(false)
  }
  const togChip = (k, v) => setF(x => { const a = Array.isArray(x[k]) ? x[k] : []; return { ...x, [k]: a.indexOf(v) >= 0 ? a.filter(y => y !== v) : a.concat(v) } })
  const fld = ([k, lb, ph, kieu]) => (
    <label key={k} className={kieu === 'area' ? 'wide' : ''}><span>{lb}</span>
      {kieu === 'area' ? <textarea rows={3} value={f[k] || ''} onChange={set(k)} placeholder={ph} />
        : <input value={f[k] || ''} onChange={set(k)} list={kieu === 'studio' ? 'qs-ntk-studios' : undefined}
          placeholder={k === 'namKN' && knNam_(f.kinhNghiem) ? 'Theo quá trình làm việc: ~' + knNam_(f.kinhNghiem) + ' năm' : ph}
          type={kieu === 'email' ? 'email' : kieu === 'tel' ? 'tel' : 'text'} inputMode={kieu === 'num' ? 'numeric' : undefined} />}
    </label>
  )
  return (
    <MrootPortal>
      <div className="qsc-ov" onMouseDown={e => { if (e.target === e.currentTarget) onClose() }}>
        <form className="qsc-dlg qs-ntk-dlg" role="dialog" aria-modal="true" onSubmit={e => { e.preventDefault(); if (!dangLuu && !up) onSave(f) }}>
          <div className="qs-ntk-dh">
            <h3>{f.id ? 'Sửa hồ sơ' : 'Tạo hồ sơ nhà thiết kế'}</h3>
            <span>{kts ? 'Kiến trúc sư' : 'Studio / công ty thiết kế'}{s_(f.ten) ? ' · ' + s_(f.ten) : ''}</span>
            <button type="button" className="qsc-x" onClick={onClose}>✕</button>
          </div>
          <div className="qs-ntk-dbody" inert={dangLuu ? '' : undefined}>
            <aside className="qs-ntk-dside">
              <input ref={fileRef} type="file" accept="image/*" hidden onChange={e => { upAnh(e.target.files[0]); e.target.value = '' }} />
              <button type="button" className={'qs-ntk-avup' + (kts ? ' round' : '')} style={{ '--h': hue_(f.ten) }} title="Bấm để tải ảnh" onClick={() => fileRef.current && fileRef.current.click()}>
                {f.anh ? <img src={mediaUrl(f.anh)} alt="" /> : <b>{ini_(f.ten) || <Icon name="upload" size={26} />}</b>}
                <span>{up ? 'Đang tải…' : f.anh ? 'Đổi ảnh' : (kts ? 'Ảnh đại diện' : 'Logo studio')}</span>
              </button>
              {f.anh && <button type="button" className="qs-ntk-avx" onClick={() => setF({ ...f, anh: '' })}>Xoá ảnh</button>}
              <div className="qs-ntk-loai" role="radiogroup" aria-label="Loại hồ sơ">
                {SUBS.map(([k, lb, , ic]) => (
                  <button type="button" key={k} role="radio" aria-checked={f.loai === k} className={f.loai === k ? 'on' : ''} onClick={() => setF({ ...f, loai: k })}>
                    <Icon name={ic} size={16} /><b>{lb}</b><span>{k === 'kts' ? 'Cá nhân kiến trúc sư' : 'Studio / công ty thiết kế'}</span>
                  </button>
                ))}
              </div>
              {!dgOff && <div className="qs-ntk-rate"><span>Đánh giá hợp tác</span>
                <div>{[1, 2, 3, 4, 5].map(n => (
                  <button type="button" key={n} disabled={dgRo} className={n <= (Number(f.danhGia) || 0) ? 'on' : ''} title={n + ' sao' + (n === Number(f.danhGia) ? ' - bấm lại để bỏ' : '')}
                    onClick={() => setF({ ...f, danhGia: n === Number(f.danhGia) ? 0 : n })}><Icon name="star" size={18} /></button>
                ))}</div>
              </div>}
            </aside>
            <div className="qs-ntk-dmain">
              {/* mỗi nhóm là 1 module có viền riêng (.qs-ntk-dmain > section); module đầu = Tên + Thông tin cơ bản */}
              {HS_GROUPS.map(([gt, fs], gi) => {
                const ds = fs.filter(x => !x[4] || x[4] === f.loai)
                return [
                  !(lhOff && gt === LIEN_HE) && <section key={gt}>
                    {gi === 0 && (
                      <div className="qs-ntk-fg qs-ntk-ten">
                        <label className="wide big"><span>Tên {kts ? 'kiến trúc sư' : 'studio'} *</span>
                          <input value={f.ten} onChange={set('ten')} autoFocus placeholder={kts ? 'VD: KTS Nguyễn Văn A' : 'VD: Studio ABC'} /></label>
                      </div>
                    )}
                    <h4>{gt}</h4><div className="qs-ntk-fg">{ds.map(fld)}</div>
                  </section>,
                  gi === 0 && kts && <KinhNghiem key="kn" list={f.kinhNghiem} ktsTen={f.ten} lk={lk} onChange={kn => setF(x => ({ ...x, kinhNghiem: kn }))} />,
                  gi === 1 && !kts && (
                    <section key="da"><h4>Dự án</h4>
                      <div className="qs-ntk-fg"><DuAnGhiDanh list={f.duAn} ctyTen={f.ten} lk={lk} nhan="Dự án của studio" onChange={duAn => setF(x => ({ ...x, duAn }))} /></div>
                    </section>
                  ),
                ]
              })}
              <datalist id="qs-ntk-studios">{studios.map(t => <option key={t} value={t} />)}</datalist>
              {/* Chuyên môn: mỗi nhóm chip (Phong cách · Loại công trình · Phân khúc) 1 module */}
              {HS_CHIPS.map(([k, lb, vals]) => {
                const a = Array.isArray(f[k]) ? f[k] : []
                /* lựa chọn = mặc định + giá trị tự tạo ở các hồ sơ khác (extra) + giá trị đã chọn ở hồ sơ này; trùng (không phân biệt hoa thường / dấu) gộp 1 */
                const all = []
                vals.concat((extra && extra[k]) || [], a).forEach(v => { if (s_(v) && !all.some(x => qbNorm_(x) === qbNorm_(v))) all.push(s_(v)) })
                return (
                  <section key={k} className="qs-ntk-chips">
                    <h4>{lb}{a.length > 0 && <em> · {a.length} đã chọn</em>}</h4>
                    {/* chip cùng kiểu chip "Thông tin dự án" của tờ bìa (.qs-bd-strip-chip.qs-colchip, QS.css): bo 5px;
                        chưa chọn = viền xám, đã chọn = nền xám; cuối dải = "+ Tạo mới" */}
                    <div>{all.map(v => {
                      const on = a.indexOf(v) >= 0
                      return <button type="button" key={v} className={'qs-bd-strip-chip qs-colchip' + (on ? ' on' : '')} aria-pressed={on} onClick={() => togChip(k, v)}>{v}</button>
                    })}
                      <ChipMoi lb={lb} onAdd={v => {
                        const co = all.find(x => qbNorm_(x) === qbNorm_(v))
                        if (co) { if (a.indexOf(co) < 0) togChip(k, co); return }
                        setF(x => ({ ...x, [k]: (Array.isArray(x[k]) ? x[k] : []).concat(v) }))
                      }} />
                    </div>
                  </section>
                )
              })}
              <section><h4>Giới thiệu</h4>
                <div className="qs-ntk-fg"><label className="wide"><textarea rows={5} value={f.gioiThieu || ''} onChange={set('gioiThieu')} placeholder="Phong cách thiết kế, công trình tiêu biểu, giải thưởng…" /></label></div>
              </section>
            </div>
          </div>
          <div className="qs-ntk-dfoot">
            <span>* bắt buộc. Các trường khác có thể bổ sung sau.</span>
            <button type="button" className="qsc-btn" onClick={onClose}>Huỷ</button>
            <button type="submit" className="qsc-btn blue" disabled={up || dangLuu}>{dangLuu ? 'Đang lưu…' : f.id ? 'Lưu hồ sơ' : 'Tạo hồ sơ'}</button>
          </div>
        </form>
      </div>
    </MrootPortal>
  )
}

/* Khung "Quá trình làm việc" trong hộp hồ sơ KTS: mỗi mục 1 thẻ sửa tại chỗ (công ty / studio, chức danh, từ - đến tháng hoặc
   "Đang làm ở đây", địa điểm, mô tả) + 2 kiểu ghi danh:
   - Studio: tên khớp trang studio đã có -> báo "Đã ghi danh vào trang studio" (trang chi tiết bấm được); chưa có -> nút tạo nhanh trang studio
   - Dự án: duAn = [{k: 'pro' | 'dezon', maDA?, ten, link?}] - chọn dự án có sẵn trong Dezon Pro (chọn nhiều, gõ để tìm),
     dán link dự án dezon.vn, hoặc tạo dự án mới (thêm vào Danh sách dự án, ghi sẵn Kiến trúc sư = KTS này, Công ty = studio của vị trí)
   lk = {studioOf, quickStudio, projOpts, byMa} từ DesignerPage; ktsTen = tên KTS đang sửa */
function KinhNghiem({ list, ktsTen, lk, onChange }) {
  const arr = Array.isArray(list) ? list : []
  const upd = (id, patch) => onChange(arr.map(e => (e.id === id ? { ...e, ...patch } : e)))
  const add = () => onChange([{ id: 'kn' + Date.now().toString(36), cty: '', chucDanh: '', tu: '', den: '', hienTai: !arr.some(e => e.hienTai), diaDiem: '', moTa: '', duAn: [] }, ...arr])
  return (
    <section className="qs-ntk-kn">
      <div className="qs-ntk-knh"><h4>Quá trình làm việc</h4>
        <span>{arr.length ? arr.length + ' vị trí' + (knNam_(arr) ? ' · ~' + knNam_(arr) + ' năm kinh nghiệm' : '') : 'Các studio / công ty đã và đang làm'}</span>
        <button type="button" className="qsc-btn" onClick={add}><Icon name="plus" size={13} stroke={3} /> Thêm quá trình</button>
      </div>
      {!arr.length && <button type="button" className="qs-ntk-knempty" onClick={add}><Icon name="briefcase" size={18} />Chưa có quá trình làm việc. Bấm để thêm vị trí đầu tiên.</button>}
      {arr.map(e => {
        const tl = thoiLuong_(e.tu, e.den, e.hienTai)
        const st = lk.studioOf(e.cty)
        return (
          <div key={e.id} className={'qs-ntk-kne' + (e.hienTai ? ' cur' : '')}>
            <span className="lg" style={{ '--h': hue_(e.cty) }}>{anhOf_(st) ? <img src={mediaUrl(anhOf_(st))} alt="" /> : (ini_(e.cty) || <Icon name="building" size={16} />)}</span>
            <div className="qs-ntk-fg">
              <div className="lbl"><span>Công ty / studio</span>
                <input list="qs-ntk-studios" value={e.cty} onChange={ev => upd(e.id, { cty: ev.target.value })} placeholder="Gõ để chọn studio đã có trang, hoặc nhập tên mới" />
                {s_(e.cty) && (st
                  ? <span className="qs-ntk-lk ok"><Icon name="check" size={12} stroke={3} /> Đã ghi danh vào trang studio <b>{st.ten}</b></span>
                  : <span className="qs-ntk-lk">Studio chưa có trang · <button type="button" onClick={() => lk.quickStudio(e.cty)}><Icon name="plus" size={11} stroke={3} /> Tạo trang studio "{s_(e.cty)}"</button></span>)}
              </div>
              <label><span>Chức danh</span><input value={e.chucDanh} onChange={ev => upd(e.id, { chucDanh: ev.target.value })} placeholder="VD: KTS chủ trì" /></label>
              <label><span>Từ tháng</span><input type="month" value={e.tu} max={e.den || undefined} onChange={ev => upd(e.id, { tu: ev.target.value })} /></label>
              <div className="lbl"><span>Đến tháng {tl && <em>· {tl}</em>}</span>
                <span className="qs-ntk-den">
                  <input type="month" aria-label="Đến tháng" value={e.hienTai ? '' : e.den} min={e.tu || undefined} disabled={!!e.hienTai} onChange={ev => upd(e.id, { den: ev.target.value })} />
                  <label className="cb"><input type="checkbox" checked={!!e.hienTai} onChange={ev => upd(e.id, { hienTai: ev.target.checked, den: ev.target.checked ? '' : e.den })} /> Đang làm ở đây</label>
                </span>
              </div>
              <label className="wide"><span>Địa điểm</span><input value={e.diaDiem} onChange={ev => upd(e.id, { diaDiem: ev.target.value })} placeholder="VD: TP.HCM" /></label>
              <label className="wide"><span>Mô tả công việc</span><textarea rows={2} value={e.moTa} onChange={ev => upd(e.id, { moTa: ev.target.value })} placeholder="Phụ trách thiết kế nội thất biệt thự, căn hộ cao cấp…" /></label>
              <DuAnGhiDanh list={e.duAn} ktsTen={ktsTen} ctyTen={e.cty} lk={lk} onChange={duAn => upd(e.id, { duAn })} />
            </div>
            <button type="button" className="x" title="Xoá vị trí này" onClick={() => onChange(arr.filter(x => x.id !== e.id))}><Icon name="trash" size={14} /></button>
          </div>
        )
      })}
    </section>
  )
}

/* Ghi danh dự án (1 vị trí làm việc của KTS, hoặc cả studio): thẻ các dự án đã ghi danh + 3 cách thêm (Dự án Dezon Pro · Link dezon.vn · Tạo dự án mới) */
function DuAnGhiDanh({ list, ktsTen, ctyTen, lk, onChange, nhan }) {
  const ds = Array.isArray(list) ? list : []
  const [pick, setPick] = useState(false)
  const [busy, setBusy] = useState(false)
  const proSel = ds.filter(d => d.k === 'pro' && d.maDA).map(d => d.maDA)
  const setPro = mas => {
    const keep = ds.filter(d => d.k !== 'pro' || mas.indexOf(d.maDA) >= 0)
    const them = mas.filter(m => !ds.some(d => d.maDA === m)).map(m => { const o = lk.projOpts.find(x => x[0] === m); return { k: 'pro', maDA: m, ten: o ? o[1].split(' · ')[0] : m } })
    onChange(keep.concat(them))
  }
  async function addDezon() {
    const r = await qsAsk({ title: 'Ghi danh dự án trên dezon.vn', fields: [{ key: 'ten', label: 'Tên dự án', placeholder: 'VD: Verona villa' }, { key: 'link', label: 'Link dự án dezon.vn', type: 'url', placeholder: 'https://dezon.vn/du-an/…' }], ok: 'Ghi danh' })
    if (!r) return
    onChange(ds.concat({ k: 'dezon', ten: r.ten, link: /^https?:/i.test(r.link) ? r.link : 'https://' + r.link }))
  }
  async function addMoi() {
    const ten = await qsAsk({ title: 'Tạo dự án mới & ghi danh', note: 'Dự án được thêm vào Danh sách dự án (không mở thành dự án đang làm), ghi sẵn Kiến trúc sư' + (s_(ktsTen) ? ' = ' + s_(ktsTen) : '') + (s_(ctyTen) ? ', Công ty = ' + s_(ctyTen) : '') + '.', label: 'Tên dự án', placeholder: 'VD: Biệt thự Thảo Điền', ok: 'Tạo & ghi danh' })
    if (!ten) return
    setBusy(true)
    const p = await importProjectForm({ ten, kienTrucSu: s_(ktsTen), studio: s_(ctyTen) })
    setBusy(false)
    if (p && p.maDA) onChange(ds.concat({ k: 'pro', maDA: p.maDA, ten: p.ten || ten }))
  }
  return (
    <div className="lbl wide qs-ntk-da"><span>{nhan || 'Dự án tham gia'} {ds.length > 0 && <em>· {ds.length}</em>}</span>
      {ds.length > 0 && (
        <div className="qs-ntk-dachips">
          {ds.map((d, i) => (
            <span key={(d.maDA || d.link || d.ten) + i} className={'c ' + d.k} title={d.k === 'pro' ? 'Dự án trong Dezon Pro' + (lk.byMa[d.maDA] ? '' : ' (đã xoá?)') : d.link}>
              <Icon name={d.k === 'pro' ? 'folder' : 'link'} size={12} />{d.ten}
              <button type="button" title="Bỏ ghi danh" onClick={() => onChange(ds.filter((x, j) => j !== i))}><Icon name="x" size={11} /></button>
            </span>
          ))}
        </div>
      )}
      <div className="qs-ntk-daadd">
        <button type="button" className={pick ? 'on' : ''} onClick={() => setPick(v => !v)}><Icon name="folder" size={13} /> Dự án có sẵn (Dezon Pro)</button>
        <button type="button" onClick={addDezon}><Icon name="link" size={13} /> Dự án dezon.vn</button>
        <button type="button" disabled={busy} onClick={addMoi}><Icon name="plus" size={13} stroke={3} /> {busy ? 'Đang tạo…' : 'Tạo dự án mới'}</button>
      </div>
      {pick && <ProjPicker rows={lk.projRows} value={proSel} onChange={setPro} ktsTen={ktsTen} ctyTen={ctyTen} onClose={() => setPick(false)} />}
    </div>
  )
}

/* Bảng chọn dự án Dezon Pro để ghi danh: ô tìm (tên dự án, khách hàng, KTS, studio, địa điểm; không phân biệt dấu) +
   lọc nhanh "Của KTS này" / "Của studio này" + lọc KTS · Studio · Khu vực · Năm (ô gõ để tìm) · Trạng thái (chip);
   danh sách dạng bảng có ô đánh dấu (dự án đã chọn đứng đầu), chân: Đã chọn n · Chọn n kết quả · Bỏ chọn · Xong.
   rows = lk.projRows; value = mảng maDA đang chọn; onChange(mảng mới) */
const TT_DS = ['Bản nháp', 'Đang thực hiện', 'Hoàn thành']
function ProjPicker({ rows, value, onChange, ktsTen, ctyTen, onClose }) {
  const [q, setQ] = useState('')
  const [fl, setFl] = useState({ kts: '', studio: '', kv: '', nam: '', tt: '' })
  const setOne = (k, v) => setFl(x => ({ ...x, [k]: v }))
  const sel = Array.isArray(value) ? value : []
  const uniq = k => [...new Set(rows.map(r => r[k]).filter(Boolean))].sort((a, b) => (k === 'nam' ? b.localeCompare(a) : a.localeCompare(b, 'vi')))
  const nq = qbNorm_(q.trim())
  const khop = (a, b) => qbNorm_(a) === qbNorm_(b)
  const hits = rows.filter(r => (!nq || qbNorm_([r.ten, r.kh, r.kts, r.studio, r.kv].join(' ')).indexOf(nq) >= 0)
    && (!fl.kts || khop(r.kts, fl.kts)) && (!fl.studio || khop(r.studio, fl.studio)) && (!fl.kv || khop(r.kv, fl.kv))
    && (!fl.nam || r.nam === fl.nam) && (!fl.tt || r.tt === fl.tt))
    .sort((a, b) => (sel.indexOf(b.maDA) >= 0 ? 1 : 0) - (sel.indexOf(a.maDA) >= 0 ? 1 : 0) || b.nam.localeCompare(a.nam))
  const nFl = Object.keys(fl).filter(k => fl[k]).length + (nq ? 1 : 0)
  const tog = m => onChange(sel.indexOf(m) >= 0 ? sel.filter(x => x !== m) : sel.concat(m))
  const quick = [s_(ktsTen) && ['kts', 'Của KTS này', s_(ktsTen)], s_(ctyTen) && ['studio', 'Của studio này', s_(ctyTen)]].filter(Boolean)
  return (
    <div className="qs-ntk-pp">
      <div className="qs-ntk-pp-top">
        <div className="qs-ntk-pp-q"><Icon name="search" size={14} /><input autoFocus value={q} onChange={e => setQ(e.target.value)} placeholder="Tìm tên dự án, khách hàng, KTS, studio, địa điểm…" />
          {q && <button type="button" title="Xoá" onClick={() => setQ('')}><Icon name="x" size={12} /></button>}</div>
        {quick.map(([k, lb, v]) => (
          <button type="button" key={k} className={'qs-ntk-pp-qk' + (khop(fl[k], v) ? ' on' : '')} title={v} onClick={() => setOne(k, khop(fl[k], v) ? '' : v)}>
            <Icon name={k === 'kts' ? 'user' : 'building'} size={13} />{lb}
          </button>
        ))}
      </div>
      <div className="qs-ntk-pp-flt">
        <SearchSelect className="sm" value={fl.kts} options={uniq('kts')} allLabel="Mọi KTS" onChange={v => setOne('kts', v)} />
        <SearchSelect className="sm" value={fl.studio} options={uniq('studio')} allLabel="Mọi studio" onChange={v => setOne('studio', v)} />
        <SearchSelect className="sm" value={fl.kv} options={uniq('kv')} allLabel="Mọi khu vực" onChange={v => setOne('kv', v)} />
        <SearchSelect className="sm" value={fl.nam} options={uniq('nam')} allLabel="Mọi năm" onChange={v => setOne('nam', v)} />
        <div className="qs-ntk-pp-tt" role="radiogroup" aria-label="Trạng thái">
          {[''].concat(TT_DS).map(t => <button type="button" key={t || 'all'} role="radio" aria-checked={fl.tt === t} className={fl.tt === t ? 'on' : ''} onClick={() => setOne('tt', t)}>{t || 'Mọi trạng thái'}</button>)}
        </div>
      </div>
      <div className="qs-ntk-pp-list" role="listbox" aria-multiselectable="true">
        <div className="qs-ntk-pp-row head"><span /><span>Dự án</span><span>Kiến trúc sư</span><span>Studio</span><span>Khu vực</span><span>Năm</span></div>
        {hits.map(r => {
          const on = sel.indexOf(r.maDA) >= 0
          return (
            <button type="button" key={r.maDA} role="option" aria-selected={on} className={'qs-ntk-pp-row' + (on ? ' on' : '')} onClick={() => tog(r.maDA)}>
              <i className="bx">{on && <Icon name="check" size={11} stroke={3} />}</i>
              <span className="nm"><b>{r.ten}</b>{r.kh && <small>{r.kh} · {r.tt}</small>}</span>
              <span className={r.kts ? '' : 'nil'}>{r.kts || '—'}</span>
              <span className={r.studio ? '' : 'nil'}>{r.studio || '—'}</span>
              <span className={r.kv ? '' : 'nil'}>{r.kv || '—'}</span>
              <span>{r.nam || '—'}</span>
            </button>
          )
        })}
        {!hits.length && <div className="qs-ntk-pp-none">Không có dự án khớp bộ lọc.</div>}
      </div>
      <div className="qs-ntk-pp-foot">
        <span>Đã chọn <b>{sel.length}</b> · {hits.length}/{rows.length} dự án</span>
        {nFl > 0 && <button type="button" onClick={() => { setQ(''); setFl({ kts: '', studio: '', kv: '', nam: '', tt: '' }) }}>Bỏ lọc ({nFl})</button>}
        {hits.length > 0 && <button type="button" onClick={() => onChange(sel.concat(hits.map(r => r.maDA).filter(m => sel.indexOf(m) < 0)))}>Chọn {hits.length} kết quả</button>}
        <button type="button" disabled={!sel.length} onClick={() => onChange([])}>Bỏ chọn</button>
        <button type="button" className="ok" onClick={onClose}>Xong</button>
      </div>
    </div>
  )
}

/* Dòng thời gian quá trình làm việc ở tab Hồ sơ (chỉ đọc): tên studio có trang -> bấm mở trang studio; dự án ghi danh -> bấm xem
   (Dezon Pro: hộp Thông tin dự án; dezon.vn: mở link) */
function KnTimeline({ list, lk, onOpen }) {
  const arr = knSort_(list).filter(e => s_(e.cty) || s_(e.chucDanh))
  if (!arr.length) return null
  return (
    <div className="qs-ntk-tl"><h4>Quá trình làm việc</h4>
      {arr.map(e => {
        const tl = thoiLuong_(e.tu, e.den, e.hienTai)
        const ky = [fmtThang_(e.tu), e.hienTai ? 'Hiện tại' : fmtThang_(e.den)].filter(Boolean).join(' – ')
        const st = lk.studioOf(e.cty)
        const ds = Array.isArray(e.duAn) ? e.duAn : []
        return (
          <div key={e.id} className={'it' + (e.hienTai ? ' cur' : '')}>
            <span className="lg" style={{ '--h': hue_(e.cty) }}>{anhOf_(st) ? <img src={mediaUrl(anhOf_(st))} alt="" /> : (ini_(e.cty) || '?')}</span>
            <div>
              <b>{s_(e.chucDanh) || '(chưa ghi chức danh)'}</b>
              <span className="ct">
                {st ? <button type="button" className="stl" title="Mở trang studio" onClick={() => onOpen('studio', st.key)}>{st.ten}</button> : s_(e.cty)}
                {e.hienTai && <i>Đang làm</i>}
              </span>
              {(ky || tl) && <span className="t">{ky}{ky && tl ? ' · ' : ''}{tl}</span>}
              {s_(e.diaDiem) && <span className="t">{s_(e.diaDiem)}</span>}
              {s_(e.moTa) && <p>{s_(e.moTa)}</p>}
              {ds.length > 0 && (
                <div className="qs-ntk-dachips ro">
                  {ds.map((d, i) => (d.k === 'pro'
                    ? <button type="button" key={(d.maDA || '') + i} className="c pro" title="Xem thông tin dự án" onClick={() => projInfoModal(d.maDA)}><Icon name="folder" size={12} />{d.ten}</button>
                    : <a key={(d.link || '') + i} className="c dezon" href={href_(d.link || '')} target="_blank" rel="noopener noreferrer"><Icon name="link" size={12} />{d.ten}</a>))}
                </div>
              )}
            </div>
          </div>
        )
      })}
    </div>
  )
}

/* Hàng số trang dưới lưới thẻ (danh sách đơn vị thiết kế, lưới dự án ở hồ sơ); 1 trang thì không hiện */
function NtkPager({ pg, pages, onGo }) {
  if (pages <= 1) return null
  return (
    <nav className="qs-ntk-pg" aria-label="Chọn trang danh sách">
      <button type="button" className="nx pv" disabled={pg <= 1} title="Trang trước" aria-label="Trang trước" onClick={() => onGo(pg - 1)}><Icon name="chevronRight" size={20} /></button>
      {spPageNums_(pg, pages).map((n, i) => (n === '…'
        ? <span key={'d' + i} className="gap">…</span>
        : <button type="button" key={n} className={n === pg ? 'on' : ''} aria-current={n === pg ? 'page' : undefined} aria-label={'Trang ' + n} onClick={() => onGo(n)}>{n}</button>))}
      <button type="button" className="nx" disabled={pg >= pages} title="Trang sau" aria-label="Trang sau" onClick={() => onGo(pg + 1)}><Icon name="chevronRight" size={20} /></button>
    </nav>
  )
}
const cuonToi_ = el => { if (el) el.scrollIntoView({ block: 'start', behavior: window.matchMedia('(prefers-reduced-motion: reduce)').matches ? 'auto' : 'smooth' }) }

/* Trang hồ sơ 1 nhà thiết kế, bố cục trang hồ sơ dezon.vn: studio có ảnh bìa tràn ngang (ảnh bìa dự án đầu tiên có ảnh) + logo tròn đè mép;
   KTS không có ảnh bìa. Cột trái (ngắn, dính khi cuộn): tên, khu vực, website, bảng số, giới thiệu (cắt 8 dòng), mạng xã hội, Sửa / Xoá.
   Cột phải: tab Dự án · Thông tin (giới thiệu đủ, chuyên môn, nhóm thông tin) · Kiến trúc sư (studio) · Quá trình làm việc (KTS) · Dự án đã ghi danh (studio) · Nhà cung cấp đã dùng · Thương hiệu tin dùng · Profile (KTS).
   Quyền N21 cấp 4: tabHs = phần hồ sơ (giới thiệu, nhóm thông tin, chuyên môn, quá trình làm việc, dự án đã ghi danh); tab con, lienHe, danhGia, tong như cũ */
const DTAB_ITEM = { hs: 'tabHs', tv: 'tabTv', pj: 'tabPj', ncc: 'tabNcc', tin: 'tabTin' }
const PJ_PER = 12   // dự án mỗi trang ở hồ sơ: chia hết cho 2 / 3 cột
const fld_ = (g, k) => g.drafts.map(x => s_(x[k])).filter(Boolean).pop() || ''   // giá trị của bản nháp mới nhất có ghi
// loại dự án: ô "Loại hình dự án" (loaiHinh); trống thì lấy ô ghi nhãn "Loại dự án" ở form dự án (phanKhuc)
const loaiHinh_ = g => fld_(g, 'loaiHinh') || fld_(g, 'phanKhuc')
/* thẻ dự án ở hồ sơ KTS: ảnh, loại hình, tên, giới thiệu dự án, diện tích · địa điểm; trường trống thì bỏ dòng */
function PjCard({ g, st, i }) {
  const d = g.drafts[g.drafts.length - 1]
  const lh = loaiHinh_(g), mt = fld_(g, 'gioiThieu')
  const ft = [m2Text(fld_(g, 'tongDT')), s_(g.diaChi)].filter(Boolean).join(' · ')
  return (
    <button type="button" className="qs-ntk-pjc" style={{ '--h': hue_(g.name), '--i': i }} title={'Mở trang dự án ' + g.name} onClick={() => showTab('dsduan', { detail: d.maDA })}>
      <span className="qs-pg-cover bia">{st && st.cover ? <img className="cv" src={mediaUrl(st.cover)} alt="" loading="lazy" /> : <span className="ini">{ini_(g.name) || '?'}</span>}</span>
      <span className="bd">
        {lh && <span className="ey">{lh}</span>}
        <b>{g.name}</b>
        {mt && <span className="mt">{mt}</span>}
        <span className="ft"><span>{ft}</span><span className="go">Hồ sơ chi tiết<Icon name="arrowRight" size={14} /></span></span>
      </span>
    </button>
  )
}
function DesignerDetail({ o, sub, sum, statOf, chuaTxt, lk, onOpen, onBack, onEdit, onDel, canEdit, pfKhoa, onProfile }) {
  const off = useItemOff()
  const lhOn = !off('dsntk', 'lienHe'), tongOn = !off('dsntk', 'tong'), hsOn = !off('dsntk', DTAB_ITEM.hs)
  const tvOn = !off('dsntk', DTAB_ITEM.tv), tinOn = !off('dsntk', DTAB_ITEM.tin)
  const studio = sub === 'studio'
  const h = o.hs || {}
  const brands = Object.keys(o.brands).sort((a, b) => a.localeCompare(b, 'vi'))
  const ghiDanh = studio && Array.isArray(h.duAn) ? h.duAn : []
  const coKn = !studio && knSort_(h.kinhNghiem).some(e => s_(e.cty) || s_(e.chucDanh))
  const profile = profileDs_(h)
  const TABS = [
    !off('dsntk', DTAB_ITEM.pj) && ['pj', 'Dự án', o.projs.length],
    studio && tvOn && ['tv', 'Kiến trúc sư', o.members.length],
    hsOn && o.hs && ['tt', 'Thông tin', 0],
    hsOn && coKn && ['kn', 'Quá trình làm việc', 0],
    hsOn && ghiDanh.length > 0 && ['gd', 'Dự án đã ghi danh', ghiDanh.length],
    !off('dsntk', DTAB_ITEM.ncc) && ['ncc', 'Nhà cung cấp đã dùng', sum.ncc.length],
    tinOn && ['tin', 'Thương hiệu tin dùng', brands.length],
    !studio && hsOn && ['pf', 'Profile', profile.length],
  ].filter(Boolean)
  const [tab0, setTab] = useState('pj')
  const tab = TABS.some(t => t[0] === tab0) ? tab0 : (TABS.length ? TABS[0][0] : '')
  /* lưới dự án: lọc theo Loại hình dự án (chip, chỉ chọn một), 12 dự án / trang; đổi chip về trang 1 */
  const [lh, setLh] = useState('')
  const [pg0, setPg] = useState(1)
  const mainRef = useRef(null)
  const lhN = {}
  o.projs.forEach(g => { const v = loaiHinh_(g); if (v) lhN[v] = (lhN[v] || 0) + 1 })
  const lhs = Object.keys(lhN).sort((a, b) => lhN[b] - lhN[a] || a.localeCompare(b, 'vi'))
  const lhC = lhs.indexOf(lh) >= 0 ? lh : ''
  const pjs = lhC ? o.projs.filter(g => loaiHinh_(g) === lhC) : o.projs
  const per = PJ_PER
  const pages = Math.max(1, Math.ceil(pjs.length / per))
  const pg = Math.min(pg0, pages)
  const chonLh = v => { setLh(v); setPg(1) }
  const goPg = n => { setPg(n); cuonToi_(mainRef.current) }
  const saoOn = hsOn && !off('dsntk', 'danhGia') && Number(h.danhGia) > 0
  /* KTS: bố cục v2 (ảnh bìa, thẻ hồ sơ ngang, tab và chip lọc như studio, lưới thẻ dự án); studio giữ bố cục 2 cột */
  const v2 = !studio
  const cover = (o.projs.map(statOf).find(st => st && st.cover) || {}).cover
  const link = o.link ? (/^https?:/i.test(o.link) ? o.link : 'https://' + o.link) : ''
  const kv = kvOf_(o).map(x => x.ten).join(', ')
  const gt = s_(h.gioiThieu)
  const mxh = (HS_GROUPS.find(g => g[0] === MXH) || [, []])[1].filter(x => s_(h[x[0]]))
  const vLink = (v, kieu) => (kieu === 'email' ? <a href={'mailto:' + v}>{v}</a>
    : kieu === 'url' ? <a href={href_(v)} target="_blank" rel="noopener noreferrer">{v.replace(/^https?:\/\//i, '')}</a>
      : kieu === 'tel' ? <a href={'tel:' + v.replace(/\s/g, '')}>{v}</a> : v)
  const xemThem = () => { setTab('tt'); cuonToi_(mainRef.current) }
  const cur = pjs.slice((pg - 1) * per, pg * per)
  const avatar = (
    <div className="qs-ntk-avw">
      <span className={'qs-ntk-dav pav' + (studio ? ' lg' : '')}>{avTron_(o)}</span>
      <TimBtn k={o.t + ':' + o.key} ten={o.ten} />
    </div>
  )
  const stars = saoOn && <span className="qs-ntk-stars" title={'Đánh giá hợp tác ' + h.danhGia + '/5'}>{[1, 2, 3, 4, 5].map(n => <Icon key={n} name="star" size={15} className={n <= h.danhGia ? 'on' : ''} />)}</span>
  const meta = (kv || (lhOn && link) || (hsOn && !studio && s_(h.chucDanh))) && (
    <ul className="qs-ntk-meta">
      {hsOn && !studio && s_(h.chucDanh) && <li><Icon name="briefcase" size={16} />{h.chucDanh}</li>}
      {kv && <li><Icon name="mapPin" size={16} />{kv}</li>}
      {lhOn && link && <li><Icon name="link" size={16} /><a href={safeUrl_(link)} target="_blank" rel="noopener noreferrer">{link.replace(/^https?:\/\//i, '').replace(/\/$/, '')}</a></li>}
    </ul>
  )
  const nums = (
    <dl className="qs-ntk-num">
      <div><dt>Số dự án</dt><dd>{o.projs.length}</dd></div>
      <div><dt>{v2 ? 'Đối tác' : 'Nhà cung cấp'}</dt><dd>{sum.nNcc}</dd></div>
      {studio && tvOn && <div><dt>Kiến trúc sư</dt><dd>{o.members.length}</dd></div>}
      {tinOn && <div><dt>Thương hiệu tin dùng</dt><dd>{brands.length}</dd></div>}
      {tongOn && sum.tong > 0 && <div><dt>Tổng báo giá</dt><dd>{money(sum.tong)} đ</dd></div>}
      {!v2 && stars && <div><dt>Đánh giá hợp tác</dt><dd>{stars}</dd></div>}
    </dl>
  )
  const soc = hsOn && o.hs && mxh.length > 0 && (
    <div className="qs-ntk-soc">
      {mxh.map(([k, lb]) => <a key={k} href={href_(s_(h[k]))} target="_blank" rel="noopener noreferrer" title={lb + ': ' + s_(h[k])}><Icon name="link" size={14} />{k === 'portfolio' ? 'Hồ sơ năng lực' : lb}</a>)}
    </div>
  )
  const noHs = !o.hs && <p className="qs-ntk-nohs">Chưa có hồ sơ cho {o.ten}.</p>
  const acts = canEdit && (
    <div className="qs-ntk-pact">
      <button type="button" className={'qs-pd-btn' + (o.hs && !v2 ? '' : ' primary')} onClick={onEdit}><Icon name={o.hs ? 'edit' : 'plus'} size={14} stroke={o.hs ? 2 : 3} /> {o.hs ? 'Sửa hồ sơ' : 'Tạo hồ sơ'}</button>
      {onDel && <button type="button" className="qs-pd-btn" onClick={onDel}><Icon name="trash" size={14} /> Xoá hồ sơ</button>}
    </div>
  )
  const lhChips = o.projs.length > 0 && (   // luôn hiện khi có dự án, kể cả chỉ 1 loại hình
    <div className="qs-ntk-seg qs-ntk-kv qs-ntk-lh" role="group" aria-label="Lọc theo loại hình dự án">
      <button type="button" aria-pressed={!lhC} className={lhC ? '' : 'on'} onClick={() => chonLh('')}>Tất cả loại dự án</button>
      {lhs.map(v => <button type="button" key={v} aria-pressed={lhC === v} className={lhC === v ? 'on' : ''} onClick={() => chonLh(lhC === v ? '' : v)}>{v}<small>{lhN[v]}</small></button>)}
    </div>
  )
  return (
    <div className={'qs-pd qs-ntk-d' + (studio ? ' studio' : ' v2')} style={{ '--h': hue_(o.ten) }}>
      <div className="qs-pd-top">
        {/* nút về danh sách: tròn trắng nổi (cùng dáng nút < > ở thẻ), dính góc trên trái khi cuộn, rê chuột thì giãn ra hiện chữ */}
        <button type="button" className="qs-ntk-back" title="Về Danh sách đơn vị thiết kế" aria-label="Về Danh sách đơn vị thiết kế" onClick={onBack}>
          <Icon name="chevronRight" size={22} stroke={2.4} /><span className="lb">Danh sách đơn vị thiết kế</span>
        </button>
      </div>
      <div className="qs-ntk-cv">{cover ? <img src={mediaUrl(cover)} alt="" /> : null}</div>
      <div className="qs-ntk-pl">
        {v2 ? (
          <section className="qs-ntk-hc" aria-label={'Hồ sơ ' + o.ten}>
            {avatar}
            <div className="bd">
              <div className="nm"><h1>{o.ten}</h1><span className="qs-ntk-pill">Kiến trúc sư</span>{stars}</div>
              {meta}
              {hsOn && o.hs && (gt ? (
                <>
                  <p className="gt"><span>Giới thiệu</span> - {gt}</p>
                  {gt.length > 200 && TABS.some(t => t[0] === 'tt') && <button type="button" className="qs-ntk-more" onClick={xemThem}>Xem thêm</button>}
                </>
              ) : <p className="gt nil">Chưa có giới thiệu.</p>)}
              {soc}
              {noHs}
            </div>
            <div className="rt">{nums}{acts}</div>
          </section>
        ) : (
          <aside className="qs-ntk-side">
            {avatar}
            <h1>{o.ten}</h1>
            <span className="qs-ntk-pill">Studio</span>
            {meta}
            {nums}
            {hsOn && o.hs && (
              <>
                <section className="qs-ntk-ps"><h4>Giới thiệu</h4>
                  {gt ? <p className="cl">{gt}</p> : <p className="nil">Chưa có giới thiệu.</p>}
                  {gt.length > 420 && TABS.some(t => t[0] === 'tt') && <button type="button" className="qs-ntk-more" onClick={xemThem}>Xem thêm</button>}
                </section>
                {soc && <section className="qs-ntk-ps"><h4>Trên mạng</h4>{soc}</section>}
              </>
            )}
            {noHs}
            {acts}
          </aside>
        )}

        <div className="qs-ntk-main" ref={mainRef}>
          {TABS.length > 0 && (
            <div className="qs-ntk-tbar">
              <div className="qs-ntk-ptabs" role="tablist" aria-label={'Mục trong hồ sơ ' + o.ten}>
                {TABS.map(t => <button type="button" role="tab" key={t[0]} aria-selected={tab === t[0]} className={tab === t[0] ? 'on' : ''} onClick={() => setTab(t[0])}>{t[1]}{t[2] ? ' (' + t[2] + ')' : ''}</button>)}
              </div>
            </div>
          )}
          {!TABS.length && <div className="qs-pd-empty">Tài khoản chưa được cấp quyền xem mục nào của hồ sơ.</div>}
          {tab === 'pj' && (o.projs.length ? (v2 ? (
            <>
              {lhChips}
              <div className="qs-ntk-pjg v2">{cur.map((g, i) => <PjCard key={g.drafts[g.drafts.length - 1].maDA} g={g} st={statOf(g)} i={i} />)}</div>
              <NtkPager pg={pg} pages={pages} onGo={goPg} />
            </>
          ) : (
            <>
              {lhChips}
              <div className="qs-ntk-pjg">
                {cur.map((g, i) => {
                  const st = statOf(g)
                  const d = g.drafts[g.drafts.length - 1]
                  return (
                    <button type="button" key={d.maDA} className="qs-ntk-pjk" style={{ '--h': hue_(g.name), '--i': i }} title={'Mở trang dự án ' + g.name} onClick={() => showTab('dsduan', { detail: d.maDA })}>
                      <span className="qs-pg-cover bia">{st && st.cover ? <img className="cv" src={mediaUrl(st.cover)} alt="" loading="lazy" /> : <span className="ini">{ini_(g.name) || '?'}</span>}</span>
                      <b>{g.name}</b>
                      {(loaiHinh_(g) || g.diaChi) && <span className="m">{[loaiHinh_(g), g.diaChi].filter(s_).join(' · ')}</span>}
                    </button>
                  )
                })}
              </div>
              <NtkPager pg={pg} pages={pages} onGo={goPg} />
            </>
          )) : <div className="qs-pd-empty">Chưa gắn với dự án nào (ghi ở ô {studio ? 'Công ty' : 'Kiến trúc sư'} trong thông tin dự án).</div>)}
          {tab === 'tt' && (
            <div className="qs-ntk-tt">
              <section className="qs-ntk-ps"><h4>Giới thiệu</h4>
                {gt ? gt.split(/\n{2,}/).map((x, i) => <p key={i}>{x}</p>) : <p className="nil">Chưa có giới thiệu.</p>}
              </section>
              {HS_CHIPS.some(([k]) => Array.isArray(h[k]) && h[k].length) && (
                <section className="qs-ntk-ps"><h4>Chuyên môn</h4>
                  {HS_CHIPS.map(([k, lb]) => (Array.isArray(h[k]) && h[k].length ? (
                    <div key={k} className="qs-ntk-tagrow"><span>{lb}</span><div>{h[k].map(v => <i key={v}>{v}</i>)}</div></div>
                  ) : null))}
                </section>
              )}
              {HS_GROUPS.map(([nhom, fs]) => {
                const ds = fs.filter(x => (!x[4] || x[4] === sub) && s_(h[x[0]]))
                const doclap = nhom === HS_GROUPS[0][0] && !studio && !s_(h.studio)
                if (nhom === MXH || (!ds.length && !doclap) || (!lhOn && nhom === LIEN_HE)) return null
                return (
                  <section key={nhom} className="qs-ntk-ps"><h4>{nhom}</h4>
                    <dl className="qs-ntk-info">
                      {ds.map(([k, lb, , kieu]) => <div key={k}><dt>{lb}</dt><dd>{vLink(s_(h[k]), kieu)}</dd></div>)}
                      {doclap && <div><dt>Thuộc studio</dt><dd className="nil">Độc lập</dd></div>}
                    </dl>
                  </section>
                )
              })}
            </div>
          )}
          {tab === 'tv' && (o.members.length ? (
            <div className="qs-ntk-mem">
              {o.members.slice().sort((a, b) => (b.hienTai ? 1 : 0) - (a.hienTai ? 1 : 0) || a.ten.localeCompare(b.ten, 'vi')).map(m => (
                <button type="button" key={m.key} className="qs-ntk-memc" style={{ '--h': hue_(m.ten) }} onClick={() => onOpen('kts', m.key)} title={'Mở hồ sơ ' + m.ten}>
                  <span className="av">{m.anh ? <img src={mediaUrl(m.anh)} alt="" /> : ini_(m.ten)}</span>
                  <b>{m.ten}</b><span>{m.chucDanh || 'Kiến trúc sư'}</span>
                  <i className={m.hienTai ? 'on' : ''}>{m.hienTai ? 'Đang làm' : 'Đã từng làm'}</i>
                </button>
              ))}
            </div>
          ) : <div className="qs-pd-empty">Chưa có kiến trúc sư nào ghi danh vào {o.ten} (ghi ở ô Thuộc studio hoặc Quá trình làm việc trong hồ sơ KTS).</div>)}
          {tab === 'kn' && <KnTimeline list={h.kinhNghiem} lk={lk} onOpen={onOpen} />}
          {tab === 'gd' && (
            <div className="qs-ntk-dachips ro">
              {ghiDanh.map((d, i) => (d.k === 'pro'
                ? <button type="button" key={(d.maDA || '') + i} className="c pro" title="Xem thông tin dự án" onClick={() => projInfoModal(d.maDA)}><Icon name="folder" size={12} />{d.ten}</button>
                : <a key={(d.link || '') + i} className="c dezon" href={href_(d.link || '')} target="_blank" rel="noopener noreferrer"><Icon name="link" size={12} />{d.ten}</a>))}
            </div>
          )}
          {tab === 'ncc' && (sum.ncc.length ? (
            <NccUsed names={sum.ncc} nccN={sum.nccN} />
          ) : <div className="qs-pd-empty">{sum.counted < o.projs.length ? chuaTxt : 'Các dự án chưa có dòng báo giá.'}</div>)}
          {tab === 'pf' && <ProfileTab khoa={pfKhoa} ten={o.ten} ds={profile} canEdit={canEdit} onSave={onProfile} />}
          {tab === 'tin' && (brands.length ? (
            <div className="qs-pd-ncc">
              {brands.map(b => <button type="button" key={b} className="qs-pd-nccc" title="Mở trang Nhà cung cấp" onClick={() => showTab('dsncc')}><b>{b}</b><span>ghi ở tab Đối tác</span></button>)}
            </div>
          ) : <div className="qs-pd-empty">Chưa nhà cung cấp nào ghi {o.ten} ở tab Đối tác ("Được tin dùng bởi").</div>)}
        </div>
      </div>
    </div>
  )
}
