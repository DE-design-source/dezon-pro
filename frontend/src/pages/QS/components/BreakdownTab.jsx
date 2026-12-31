import { Fragment, useCallback, useEffect, useMemo, useRef, useState } from 'react'
import Icon from '../../../components/ui/Icon'
import { useQs } from '../state/QsData'
import { qsHasCats, useQsCan, useQsCat, useQsItem } from '../state/qsAccess'
import { lineFieldsDenied } from '../state/qsGuard'
import { allowedCols, anyColAt, colDenied, colEditable, colEditableAt, lineVisible, visibleLines } from '../lib/itemCols.js'
import { useLinesSheet } from '../state/useLinesSheet'
import { histOf, setHist, setState, isTmp, DEFAULT_NODE, histPushView } from '../state/store'
import { useTicks, tickClick_, tickSet_, tickClear_ } from '../state/tickSel'
import CatalogPanel from './breakdown/CatalogPanel'
import SheetHeader from './breakdown/SheetHeader'
import ProductInfo from './breakdown/ProductInfo'
import SheetBody from './breakdown/SheetBody'
import PhanThoPanel, { usePtTotals, PtColsModule, PtPresetDock } from './phantho/PhanThoPanel'
import { PtFilters, PtLibrary, usePtLibCount } from './phantho/PtLibrary'
import PtDetail from './phantho/PtDetail'
import PtSecPanel from './phantho/PtSecPanel'
import { ptSetVat } from './phantho/ptActions'
import { usePtUi } from './phantho/ptState'
import { ptColsOk } from './phantho/ptPerm'
import { useFold, foldToggle_ } from './project/projectShell'
import ProductThumb from './common/ProductThumb'
import ImgViewer from './common/ImgViewer'
import ProductModal from './purchase/ProductModal'
import DocsPopover from './common/DocsPopover'
import { mediaUrl } from '../api/files'
import { COLS, PHONG_LIST, colPlain, cellSortVal_, tkSheetCo_, tkSheetOf_, TK_SHEETS } from '../lib/columns.js'
import { tkFieldsFor_, ttBan_, lnVnd_ } from '../lib/calc.js'
import { TREE, nodeName, customGroups, firstNodeOk_ } from '../lib/tree.js'
import { money } from '../lib/format.js'
import { vatOf_, vatCuaDong_, lineVatOwn_ } from '../lib/quote.js'
import { lineDocs_ } from '../lib/productFields.js'
import { lnDiffTip_, spOfLine_, giaLechList_ } from '../lib/bocSync.js'
import { CHUA_PHAN_TANG, floorsList } from '../lib/sheetModel.js'
import { lineOwnerAn, cellKhoaChu, MSG_AN_DOI, anCount } from '../lib/lineOwner.js'
import {
  ROW_NUM_WIDTH, colLetter, tkColumns, lineText, lineApply, tkFlatten, tkEntryText, tkSheetSua_, TK_SO, TK_PRICE_KEYS, tkXlsxBody, tkVatCtx_,
  cellOk, cellAn, lineTextAt, lineNumberAt,
} from './breakdown/sheet/tkModel'
import { useTkCols, tkView, setColsMap, hideCol, showAllCols, moveCol, setColW, quickPreset, sameCols, toggleQuick, startEdit, cancelEdit, endEdit, resetColW } from './breakdown/sheet/tkCols'
import { PT_LOAI_NHOM, ptLoaiNgan, ptSheetPick_, mmLoai_, usePtLoai } from './breakdown/sheet/ptLoai'
import * as act from './breakdown/sheet/bocActions'
import TreePopover from './breakdown/sheet/TreePopover'
import { PresetDock, ColsStrip, presetLabel } from './breakdown/sheet/ColsTools'
import ContextMenu from './breakdown/sheet/ContextMenu'
import ResizeDialog from './breakdown/sheet/ResizeDialog'
import { measureColW } from './breakdown/SheetGrid'
import ColFilterPop from './breakdown/sheet/ColFilterPop'
import LinePicker from './breakdown/sheet/LinePicker'
import GachPop from './breakdown/sheet/GachPop'
import ColorPalette, { MauCell, MauAskPop } from './breakdown/sheet/ColorPalette'
import { mauProduct, mauLineOk, saveLineMau, useMauCols, mauColsOn, setMauCols, ctxKeys } from './breakdown/sheet/mauModel'
import { son2Live } from './breakdown/sheet/son2Cols'
import { mauNode } from '../lib/paintColor.js'
import { laGach_ } from '../lib/gach.js'
import { spBocOk_, SP_CHUA_DUYET_BOC } from '../lib/catalogFilters.js'
import BulkBar from './breakdown/sheet/BulkBar'
import { LineUpdatePop, PriceSyncModal, LnPickPop, RecentPop, HistoryDock } from './breakdown/sheet/SyncPops'
import './breakdown/sheet/sheet.css'
import { setPcAlignX } from './project/pcSlot'

/* Bề rộng cột sản phẩm (px bố cục): mặc định và giới hạn khi kéo vạch ngăn */
const CATALOG_DEFAULT = 440
const TK_RN_W = 36
const CATALOG_MIN = 300
const CATALOG_MAX = 760
const TK_KEYS = COLS.map(c => c[0])
const INITIAL_SEL = { a: { r: 0, c: 0 }, f: { r: 0, c: 0 } }
const NO_FAVS = new Set()
const NO_SORT = { key: '', dir: 'asc' }
const TK_DATALISTS = { khuVuc: PHONG_LIST }

function lsGet(k) { try { return localStorage.getItem(k) || '' } catch (e) { return '' } }
function lsSet(k, v) { try { localStorage.setItem(k, v) } catch (e) { /* bỏ qua */ } }
function lsJson(k) { try { return JSON.parse(localStorage.getItem(k) || '{}') || {} } catch (e) { return {} } }
const img1 = v => mediaUrl(String(v || '').split('\n')[0].trim())
function copyText(t) {
  try { if (navigator.clipboard && navigator.clipboard.writeText) { navigator.clipboard.writeText(t); return } } catch (e) { /* dự phòng bên dưới */ }
  const a = document.createElement('textarea'); a.value = t; a.style.position = 'fixed'; a.style.opacity = '0'
  document.body.appendChild(a); a.select(); try { document.execCommand('copy') } catch (x) { /* bỏ qua */ } a.remove()
}
const pad2 = n => (n < 10 ? '0' : '') + n

/* Tab "Bóc tách": cột sản phẩm bên trái + bảng tính bóc tách bên phải.
   Dữ liệu thật: useQs() (dự án, dòng, sản phẩm, đề mục node) + useLinesSheet({node}) (mặt tiền nhóm theo tầng, hoàn tác).
   Port PUB/boc.js (renderTable, addProdObj, tầng, menu chuột phải, tìm & thay, lọc cột, chọn SP cho dòng, thanh hàng loạt,
   dòng lệch danh mục, cập nhật giá, sheet Nhân công / Vật tư), app.js (cây hạng mục, bộ cột, % LN nhanh, VAT), bangtinh.js (btFmt, Excel). */
export default function BreakdownTab() {
  const qs = useQs()
  const { cur, lines, products, node, setNode, setHmNode, mutate, navigate, toast, confirm, consumeIntent } = qs
  const visible = qs.panelVisible('boc')
  const bocVisSeq = qs.visibleSeq('boc')
  const isPT = node === '3.1'
  /* Phân quyền N21: QS > Bóc tách > Thêm / Sửa / Xoá / Xuất (ghi dòng còn được chặn ở state/qsGuard.js) */
  const qsCan = useQsCan()
  const canC = qsCan('boc', 'create'), canE = qsCan('boc', 'edit'), canD = qsCan('boc', 'delete'), canX = qsCan('boc', 'export')
  /* Quyền theo hạng mục (tab boc): dòng của hạng mục bị ẩn không có ở bảng / tổng / đếm (bocLines); ô của cột bị bỏ ở hạng mục
     của dòng là ô trống (tkModel lineTextAt), không sửa được (colEditableAt). Không đặt hạng mục: bocLines = lines như cũ */
  const cat = useQsCat()
  const bocLines = useMemo(() => visibleLines('boc', lines), [lines, cat])   // eslint-disable-line react-hooks/exhaustive-deps
  /* ---- Dòng đang bóc (bocLines_: đúng đề mục, sheet, lọc cột) ---- */
  const nodeLines = useMemo(() => bocLines.filter(l => l.nhom === node || String(l.nhom || '').indexOf(node + '.') === 0), [bocLines, node])
  // ô ẩn theo người tạo / giá theo NCC: không sửa; dòng bị ẩn giá cũng không đổi NCC / thương hiệu / mã SP (máy chủ 403)
  const catSua = (k, l) => (!qsHasCats('boc') || colEditableAt('boc', k, l && l.nhom)) && !cellAn(l, k) && !cellKhoaChu(l, k)
  const nodeAn = !lineVisible('boc', node)   // đề mục đang chọn bị ẩn (Phần thô 3.1: không hiện bảng ước tính)
  /* Ý định nhảy tới sản phẩm hoặc dòng bóc tách từ Dezbot */
  useEffect(() => {
    if (!visible) return
    const it = consumeIntent('boc')
    if (!it) return
    if (it.openCatalog) setCatalogOpen(true)
    if (it.locateSp) {
      setCatalogOpen(true)
      if (it.locateSp.node && it.locateSp.node !== node) {
        setNode(it.locateSp.node)
        setHmNode(it.locateSp.node, 'boc')
      }
      setLocateSp(it.locateSp)
    }
    if (it.locateLine && it.locateLine.lineId) {
      setLocateLine({ lineId: String(it.locateLine.lineId), seq: it.locateLine.seq || Date.now() })
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [visible, bocVisSeq])
  /* Đề mục đang chọn (S.node: qs_hm đã lưu, mặc định 3.2.6.1) bị ẩn ở Bóc tách: khi mở tab / quyền đổi chuyển sang hạng mục đầu tiên
     xem được có dòng (không có thì hạng mục đầu tiên xem được). Không ghi qs_hm, không thêm chip gần đây như chọn tay */
  useEffect(() => {
    if (!visible || !nodeAn) return
    const nn = firstNodeOk_(c => lineVisible('boc', c), bocLines)
    if (nn && nn !== node) setState({ node: nn })
  }, [visible, nodeAn, node, bocLines])
  /* Mục nhỏ của tab (cột, số liệu, khối): bị bỏ thì không có trên giao diện; colsOk = khoá cột được xem, colsSua = khoá cột được sửa.
     Cột lọc ở tầng tính cột hiện, bộ cột đã lưu của người dùng giữ nguyên; cột bị bỏ ở mọi hạng mục đang có dòng cũng ẩn */
  const qi = useQsItem()
  const hmCodes = useMemo(() => Array.from(new Set(nodeLines.map(l => String(l.nhom || '')))), [nodeLines])
  const colsOk = allowedCols('boc', TK_KEYS).filter(k => anyColAt('boc', k, hmCodes)).join('|')
  const colsSua = TK_KEYS.filter(k => colEditable('boc', k)).join('|')
  const okCol = useMemo(() => new Set(colsOk.split('|')), [colsOk])
  const coCatalog = qi('boc', 'catalog'), coInfo = qi('boc', 'productInfo'), coHist = qi('boc', 'history'), coToolbar = qi('boc', 'toolbar')
  const coCols = qi('boc', 'colTools'), coTree = qi('boc', 'tree'), coBulk = qi('boc', 'bulkBar')
  const coSheet = qi('boc', 'viewSheet'), coPlain = qi('boc', 'viewPlain')
  const coGiaMuc = act.giaSyncOk()
  const coGiaSync = canE && coGiaMuc
  const coPick = canE && !lineFieldsDenied(act.PICK_F).length
  /* Đề mục 3.1: thư viện + bước chọn + panel công tác của Phần thô cắm vào khung Bóc tách; đầu bảng dùng tổng Phần thô
     (renderPTLibrary phantho.js:1226-1295, ptShowDetail_ 1908-1932, ptTotalsBar_ 2331-2338, tkCount 2287) */
  const ptCount = usePtLibCount()
  const ptTot = usePtTotals()
  const ptCols = usePtUi(s => s.cols)
  const ptColsFold = useFold('cols') // true = đang ẩn hàng chip "Cột hiển thị" của Phần thô
  const facade = useLinesSheet({ node, tab: 'boc' })
  const { groups } = facade
  const colState = useTkCols()
  /* 4 cột màu sơn (Mã màu · Màu · Hiệu ứng · Tên màu) bật / tắt riêng theo ngữ cảnh (mauModel): đề mục Sơn nước hoặc có dòng màu
     thì mặc định hiện, đề mục khác mặc định ẩn. tkOn = cột đang bật (bộ cột chung + cột màu của ngữ cảnh) */
  const mauSt = useMauCols()
  const mauCtx = mauNode(node) || nodeLines.some(l => mauLineOk(l)) ? 'son2' : 'khac'
  const tkOn = useMemo(() => ({ ...colState.cols, ...mauColsOn(mauCtx) }), [colState.cols, mauSt, mauCtx])   // eslint-disable-line react-hooks/exhaustive-deps

  const [viewSel, setViewState] = useState(() => (lsGet('qs_bt_mode') === 'cu' ? 'plain' : 'sheet'))
  /* Chỉ được 1 kiểu bảng thì dùng kiểu đó; bị bỏ cả hai vẫn là Bảng thường */
  const view = coSheet && coPlain ? viewSel : (coSheet ? 'sheet' : 'plain')
  const [sheetSel, setSheetSel] = useState(() => lsGet('qs_sheet'))
  const [targetId, setTargetId] = useState('')
  const [catalogOpenSel, setCatalogOpen] = useState(true)
  const catalogOpen = catalogOpenSel && coCatalog
  const [panelSel, setPanel] = useState(null)
  const panel = panelSel === 'cols' && !coCols ? null : panelSel
  const [full, setFull] = useState(false)
  const [catalogW, setCatalogW] = useState(CATALOG_DEFAULT)
  const [resizing, setResizing] = useState(false)
  const resizeRef = useRef(null)
  const [dragProduct, setDragProduct] = useState(null)
  const dragSl = useRef(null)
  const [drop, setDrop] = useState(null)
  const [detailSel, setDetail] = useState(null)
  const detail = coInfo ? detailSel : null
  const [detailSl, setDetailSl] = useState(null)
  const [locateSp, setLocateSp] = useState(null)   // {key, node, seq}: cuộn & highlight sản phẩm trong cột danh mục từ Dezbot
  const [locateLine, setLocateLine] = useState(null) // {lineId, seq}: cuộn & highlight dòng bóc tách từ Dezbot
  const [hitRowId, setHitRowId] = useState('')
  const hitTimerRef = useRef(null)
  const sheetWrapRef = useRef(null)
  useEffect(() => () => { if (hitTimerRef.current) clearTimeout(hitTimerRef.current) }, [])
  const [flash, setFlash] = useState(null)
  const [sortSel, setSort] = useState(NO_SORT)
  const [colFilterSel, setColFilter] = useState({})
  /* Cột bị bỏ quyền xem: không còn sắp xếp / lọc theo cột đó */
  const sort = !sortSel.key || okCol.has(sortSel.key) ? sortSel : NO_SORT
  const colFilter = useMemo(() => { const m = {}; Object.keys(colFilterSel).forEach(k => { if (okCol.has(k)) m[k] = colFilterSel[k] }); return m }, [colFilterSel, okCol])
  const [cfRules, setCfRules] = useState({})
  const [freezeN, setFreezeN] = useState(0)
  const [frzRows, setFrzRows] = useState(0)
  const [rowH, setRowH] = useState(() => lsJson('qs_rowh'))
  /* chiều cao dòng tầng / phòng (đề mục lớn) và hàng tiêu đề cột: đặt ở hộp Thay đổi kích thước hàng; null = mặc định */
  const [grpH, setGrpHS] = useState(() => Number(lsGet('qs_grph')) || null)
  const [headH, setHeadHS] = useState(() => Number(lsGet('qs_headh')) || null)
  const setGrpH = v => { setGrpHS(v || null); lsSet('qs_grph', v ? String(v) : '') }
  const setHeadH = v => { setHeadHS(v || null); lsSet('qs_headh', v ? String(v) : '') }
  /* Dòng đã chọn cho thanh hàng loạt (S._tkSel, dùng chung với Chi phí / Dự án qua state/tickSel):
     Bảng thường = ô đánh dấu đầu dòng; Bảng tính = chọn cả dòng (bấm số dòng) */
  const rowSel = useTicks(cur ? cur.maDA : null)
  const sheetTick = useRef(false)
  const [adderKey, setAdderKey] = useState(0)
  const [pop, setPop] = useState(null)   // {kind, anchor, ...}
  const [presetDockSel, setPresetDock] = useState(false)   // khung "Chọn nhanh cột" bên trái vùng bảng
  const [histDockSel, setHistDock] = useState(null)   // khung "Lịch sử" cạnh cột sản phẩm: 'recent' | 'ops'
  const presetDock = presetDockSel && coCols
  const histDock = coHist ? histDockSel : null
  const histLast = useRef('recent')   // 1 nút Lịch sử: mở lại đúng tab dùng lần trước
  const toggleHist = () => setHistDock(v => (v ? null : histLast.current))
  const pickHistTab = t => { histLast.current = t; setHistDock(t) }
  /* Khung "Chọn nhanh cột" và dải chip cột đi cặp: nút bộ cột mở cả hai, đóng bên nào cũng đóng cả hai (huỷ phần đang sửa) */
  function closeColTools() { cancelEdit(); setPresetDock(false); setPanel(p => (p === 'cols' ? null : p)) }
  const [toolSlot, setToolSlot] = useState(null)   // khung module thanh công cụ (SheetBody vẽ thanh công cụ vào đây)
  /* Gióng hàng: hàng nút đầu cột Hạng mục cao bằng module thanh công cụ (thanh công cụ + ô công thức) -> danh sách sản phẩm
     bắt đầu ngang mép trên của bảng. Đo bằng ResizeObserver, gán --qs-toolmod-h lên .qs-bd-body */
  useEffect(() => {
    if (!toolSlot || typeof ResizeObserver === 'undefined') return undefined
    const body = toolSlot.closest('.qs-bd-body')
    if (!body) return undefined
    const set = () => body.style.setProperty('--qs-toolmod-h', toolSlot.offsetHeight ? toolSlot.offsetHeight + 'px' : '')
    set()
    const ro = new ResizeObserver(set)
    ro.observe(toolSlot)
    return () => { ro.disconnect(); body.style.removeProperty('--qs-toolmod-h') }
  }, [toolSlot])
  const [rowEdit, setRowEdit] = useState(false)   // Bảng thường: cột nút xoá / kéo dòng ở mép phải (bấm nút sửa trên khối công cụ mới hiện)
  const [imgView, setImgView] = useState('')
  const [xemSP, setXemSP] = useState(null)        // xem nhanh SP của 1 dòng (ảnh lớn + thông số), bấm ảnh dòng để mở
  const sheetApi = useRef(null)

  const ptLoai = usePtLoai()
  const sheetCo = tkSheetCo_(node) && !isPT
  const sheetF = sheetCo ? sheetSel : ''
  const plain = view === 'plain'

  const sheetLines = useMemo(() => (sheetF ? nodeLines.filter(l => tkSheetOf_(l) === sheetF) : nodeLines), [nodeLines, sheetF])
  const colFilterKeys = Object.keys(colFilter)
  const basePred = useMemo(() => {
    if (!sheetF && !colFilterKeys.length) return null
    return l => (!sheetF || tkSheetOf_(l) === sheetF) && colFilterKeys.every(k => (cellOk('boc', l, k) ? colPlain(l, k) : '') === colFilter[k])
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [sheetF, colFilter, cat])
  const shownLines = useMemo(() => (basePred ? nodeLines.filter(l => basePred(l)) : nodeLines), [nodeLines, basePred])
  const subtotal = shownLines.reduce((s, l) => s + (cellOk('boc', l, 'thanhTien') ? ttBan_(l) : 0), 0)
  /* VAT theo từng dòng (cột VAT (%), phiếu IT #63): dòng chưa đặt theo VAT hạng mục / dự án; cột VAT của bảng đọc cùng ngữ cảnh.
     Chỉ tính các dòng được xem Thành tiền (quyền theo hạng mục), khớp subtotal */
  const vatCtx = { vatHm: qs.projData && qs.projData.vatHm, cur }
  tkVatCtx_(vatCtx)
  const vatLines = shownLines.filter(l => cellOk('boc', l, 'thanhTien'))
  const vatTienDong = vatLines.some(l => lineVatOwn_(l) != null) ? vatCuaDong_(vatCtx, vatLines).vat : null

  /* ---- Tầng đang chọn để thêm (S.selFloor) ---- */
  const target = groups.find(g => g.id === targetId) || groups[0] || null
  const targetFloor = target && target.id !== CHUA_PHAN_TANG ? target.id : ''
  const floorNames = groups.map(g => g.id).filter(g => g !== CHUA_PHAN_TANG)
  /* Công bố tầng đang chọn cho tab khác (Danh sách SP thêm vào đúng tầng như S.selFloor, boc.js:294) */
  useEffect(() => { setState({ selFloor: target ? targetFloor : null }) }, [target ? target.id : null, targetFloor]) // eslint-disable-line react-hooks/exhaustive-deps
  /* mép phải cột Hạng mục + khe kéo .qs-bd-split (15): băng dự án gióng cụm "Hạng mục đã bóc" theo mép này.
     Không cộng khung Thông tin sản phẩm: mở / đóng khung đó thì băng dự án giữ nguyên (không bị đẩy xuống 2 hàng) */
  /* Băng dự án canh các module theo mép phải của cột trái (cột Hạng mục) và GIỮ CỐ ĐỊNH: mở thêm khung bên trái
     (chi tiết SP, Chọn nhanh cột, Bộ lọc) thì bảng bên dưới dời, còn băng không dồn lại (tránh mất chữ) */
  useEffect(() => { setPcAlignX(catalogOpen ? catalogW + 12 : 0) }, [catalogOpen, catalogW])

  /* ---- Cột: 27 cột theo thứ tự đã lưu, cột ẩn theo bộ cột của tài khoản ---- */
  const allOn = useMemo(() => { const m = {}; COLS.forEach(c => { m[c[0]] = okCol.has(c[0]) }); return m }, [okCol])
  const columns = useMemo(() => {
    const on = {}; COLS.forEach(c => { on[c[0]] = !!tkOn[c[0]] && okCol.has(c[0]) })
    const vis = tkColumns(colState.order, on, node, colState.w, freezeN, 1100)
    const pin = {}; vis.forEach(c => { pin[c.key] = c.pin })
    return tkColumns(colState.order, allOn, node, colState.w, 0, 1100).map(c => ({ ...c, pin: !!pin[c.key] }))
  }, [colState, tkOn, node, freezeN, allOn, okCol])
  const hiddenCols = useMemo(() => new Set(COLS.map(c => c[0]).filter(k => !tkOn[k])), [tkOn])
  const visibleCols = columns.filter(c => !hiddenCols.has(c.key))
  /* cột màu ghi vào ngữ cảnh màu, cột khác vào bộ cột chung (giữ nguyên giá trị cột màu đã lưu ở bộ chung) */
  const setTkOn = m => {
    const ks = ctxKeys(mauCtx)
    const mau = {}; ks.forEach(k => { if (k in m && !!m[k] !== !!tkOn[k]) mau[k] = !!m[k] })
    if (Object.keys(mau).length) setMauCols(mauCtx, mau)
    const base = { ...m }; ks.forEach(k => { base[k] = !!colState.cols[k] })
    if (COLS.some(c => ks.indexOf(c[0]) < 0 && !!base[c[0]] !== !!colState.cols[c[0]])) setColsMap(base)
  }
  const onHiddenCols = set => {
    const m = {}; COLS.forEach(c => { m[c[0]] = !set.has(c[0]) }); m.ten = true
    setTkOn(m)
  }   // cột bị bỏ quyền: hiddenCols giữ đúng trạng thái đã lưu nên không đổi

  /* ---- Cách đọc / ghi ô của dòng Line ---- */
  const sua = useMemo(() => { const m = {}; colsSua.split('|').forEach(k => { m[k] = true }); return m }, [colsSua])
  const adapter = useMemo(() => ({
    rowId: r => r.lineId,
    cellText: (r, k, stt) => lineTextAt('boc', r, k, stt),
    editText: (r, k) => lineTextAt('boc', r, k, ''),
    applyEdit: lineApply,
    cellNumber: (r, k) => lineNumberAt('boc', r, k),
    entryText: (e, k) => tkEntryText(e, k, 'boc'),
    colLetter,
    editable: canE ? ((k, r) => tkSheetSua_(k) && sua[k] && (!r || (catSua(k, r) && son2Live(r, k) == null))) : () => false,
    isNumeric: k => !!TK_SO[k],
    isFav: r => { const p = spOfLine_(r, products); return !!(p && p.yeuThich) },
    priceKeys: TK_PRICE_KEYS,
    rowNumWidth: TK_RN_W,   // ô góc vuông: cột số 1-2-3 rộng = hàng chữ A-B-C cao (QS.css .qs-tk-grid .qs-bd-letters)
  }), [products, canE, sua, cat])   // eslint-disable-line react-hooks/exhaustive-deps
  const flatten = useCallback((gs, pred) => tkFlatten(gs, pred, sort, 'boc'), [sort, cat])   // eslint-disable-line react-hooks/exhaustive-deps
  const dispFlat = useMemo(() => tkFlatten(groups, basePred, sort, 'boc'), [groups, basePred, sort, cat])   // eslint-disable-line react-hooks/exhaustive-deps
  const dispItems = dispFlat.filter(e => e.type === 'item')

  /* ---- Thêm sản phẩm / dòng ---- */
  const flashTo = useCallback((rowId, mark = true) => setFlash(f => ({ rowId, text: null, mark, n: (f ? f.n : 0) + 1 })), [])
  const expandFloor = useCallback(fid => facade.patch(gs => (gs.some(g => g.id === fid && g.collapsed) ? gs.map(g => (g.id === fid ? { ...g, collapsed: false } : g)) : gs)), [facade])
  useEffect(() => {
    if (!visible || !locateLine) return
    const line = bocLines.find(l => l.lineId === locateLine.lineId)
    if (!line) {
      toast('Không tìm thấy dòng trong bảng Bóc tách (có thể đã bị xoá hoặc hạng mục bị ẩn)')
      setLocateLine(null)
      return
    }
    const targetNode = String(line.nhom || '')
    const sameNode = targetNode === node || targetNode.indexOf(node + '.') === 0
    if (targetNode && !sameNode) {
      setNode(targetNode)
      setHmNode(targetNode, 'boc')
      return
    }
    if (sheetF && tkSheetOf_(line) !== sheetF) {
      setSheetSel('')
      lsSet('qs_sheet', '')
      return
    }
    if (colFilterKeys.length && basePred && !basePred(line)) {
      setColFilter({})
      return
    }
    const fid = line.tang || CHUA_PHAN_TANG
    if (groups.some(g => g.id === fid && g.collapsed)) {
      expandFloor(fid)
      return
    }
    if (!dispFlat.some(e => e.type === 'item' && e.r.lineId === line.lineId)) {
      setLocateLine(null)
      return
    }
    flashTo(line.lineId, true)
    setHitRowId(line.lineId)
    if (hitTimerRef.current) clearTimeout(hitTimerRef.current)
    hitTimerRef.current = setTimeout(() => setHitRowId(curId => (curId === line.lineId ? '' : curId)), 3600)
    const esc = typeof CSS !== 'undefined' && CSS.escape ? CSS.escape(line.lineId) : line.lineId.replace(/"/g, '\\"')
    requestAnimationFrame(() => {
      const tr = sheetWrapRef.current && sheetWrapRef.current.querySelector('tr[data-row="' + esc + '"]')
      if (tr) tr.scrollIntoView({ behavior: 'smooth', block: 'center', inline: 'nearest' })
    })
    setLocateLine(null)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [visible, locateLine, node, bocLines, dispFlat, sheetF, colFilterKeys.length, groups])
  async function addProduct(product, opts = {}) {
    if (!product) return
    const floor = opts.tang != null ? opts.tang : targetFloor
    expandFloor(floor || CHUA_PHAN_TANG)
    let tmp = null
    /* Sơn nước (son2): mỗi màu là 1 dòng -> không cộng dồn; thêm xong hỏi có chọn màu không: Chọn màu = mở bảng màu, Để sau = để trống (ô "Chọn màu") */
    const mau = mauProduct(product, node)
    const r = await act.addProdObj(product, {
      floor, sl: opts.sl, node, sheet: sheetF, noMerge: mau,
      onTemp: id => { tmp = id; flashTo(id) },
    })
    if (r) { if (floor) setTargetId(floor); if (r.lineId !== tmp) flashTo(r.lineId) }
    if (!(r && !r.merged && mau && canE && colEditable('boc', 'maMau') && catSua('maMau', { nhom: node }))) return
    setPop({ kind: 'mauAsk', line: { lineId: r.lineId }, ten: product.ten || '' })
  }
  async function addBlank() {
    const l = await act.addItemToFloor(targetFloor, node, sheetF)
    if (l) flashTo(l.lineId, false)
  }
  async function addGroup(name) {
    const nm = await act.addFloorName(name)
    if (nm) setTargetId(nm)
  }

  /* ---- Kéo vạch ngăn cột sản phẩm ---- */
  function startResize(e) {
    const el = e.currentTarget.previousElementSibling
    const w = el.offsetWidth
    resizeRef.current = { x: e.clientX, w, scale: el.getBoundingClientRect().width / w || 1 }
    try { e.currentTarget.setPointerCapture(e.pointerId) } catch {}
    setResizing(true)
  }
  function moveResize(e) {
    const d = resizeRef.current
    if (!d) return
    if (e.buttons === 0) { endResize(); return }
    setCatalogW(Math.max(CATALOG_MIN, Math.min(CATALOG_MAX, Math.round(d.w + (e.clientX - d.x) / d.scale))))
  }
  function endResize() { resizeRef.current = null; setResizing(false) }

  /* ---- Kéo sản phẩm từ cột trái thả vào bảng: thả lên 1 dòng -> vào tầng của dòng đó; lên dòng tầng -> tầng đó;
     chỗ khác -> tầng đang chọn. Dòng mới vào cuối tầng như bản gốc (tkSheetNhanTha_ bangtinh.js:625-642, boc.js:625-631) ---- */
  const dropGroup = (drop && groups.find(g => g.id === drop.groupId)) || target
  const dropMark = !dragProduct ? null
    : drop ? { key: drop.rowId || `g:${drop.groupId}`, pos: 'after' }
      : target ? { key: target.rows.length && !target.collapsed ? target.rows[target.rows.length - 1].lineId : `g:${target.id}`, pos: 'after' } : null
  const isProdDrag = e => !!dragProduct || (e.dataTransfer && Array.from(e.dataTransfer.types || []).indexOf('text/plain') >= 0)
  function onDragOver(e) {
    if (!isProdDrag(e)) return
    e.preventDefault()
    e.dataTransfer.dropEffect = 'copy'
    const tr = e.target.closest ? e.target.closest('tr[data-group]') : null
    let next = null
    if (tr) next = { groupId: tr.dataset.group, rowId: tr.dataset.row || null }
    const same = (!next && !drop) || (next && drop && next.groupId === drop.groupId && next.rowId === drop.rowId)
    if (!same) setDrop(next)
  }
  function onDrop(e) {
    if (!isProdDrag(e)) return
    e.preventDefault()
    let p = dragProduct
    if (!p) {
      let t = ''
      try { t = e.dataTransfer.getData('text/plain') } catch (x) { t = '' }
      if (!t || t.indexOf('qs-row:') === 0) { endDragProduct(); return }
      p = products.filter(x => String(x.recordId) === t || String(x.ma) === t)[0]
    }
    const g = dropGroup
    const floor = g ? (g.id === CHUA_PHAN_TANG ? '' : g.id) : targetFloor
    const sl = dragProduct ? dragSl.current : null
    endDragProduct()
    if (p && !spBocOk_(p)) { toast(SP_CHUA_DUYET_BOC); return }   // M14.6: SP chưa duyệt không vào bóc tách
    if (p) addProduct(p, { tang: floor, sl: sl || undefined })
  }
  /* sl: số lượng đi kèm khi kéo SP con của combo từ panel chi tiết (comboSL) */
  function onDragProduct(product, sl) { dragSl.current = sl || null; setDragProduct(product) }
  function endDragProduct() { dragSl.current = null; setDragProduct(null); setDrop(null) }

  /* ---- Kéo đổi chỗ dòng / tầng (tkMoveLine_ qua mặt tiền -> hoàn tác được; moveFloor) ---- */
  const rowDrag = useMemo(() => ({
    canGroup: g => g.id !== CHUA_PHAN_TANG,
    onDrop: (src, dst, before) => {
      if (sort.key) { toast('Đang sắp xếp theo cột — bỏ sắp xếp (chuột phải → Bỏ sắp xếp) rồi kéo'); return }
      if (src.kind === 'group') {
        const fl = floorsList(cur, lines)
        const den = dst.kind === 'group' ? dst.id : ((lines.filter(l => l.lineId === dst.id)[0] || {}).tang || '')
        if (!den || den === src.id) return
        if (fl.indexOf(den) < 0 || den === CHUA_PHAN_TANG) { toast('Thả lên một tầng / phòng khác để đổi thứ tự'); return }
        act.moveFloor(src.id, den, fl.indexOf(src.id) < fl.indexOf(den))
        return
      }
      if (dst.kind === 'item' && dst.id === src.id) return
      /* Gọi thẳng tkMoveLine_ (btDoiHang_ bangtinh.js:518-523) để vị trí trong CẢ dự án đúng bản gốc: qua mặt tiền thì
         "thả sau X" bị đổi thành "trước dòng kế cùng hạng mục", lệch khi giữa hai dòng có dòng của hạng mục khác.
         Bước đổi chỗ vẫn ghi vào lịch sử để hoàn tác được (D12). */
      const t = dst.kind === 'item' ? lines.filter(l => l.lineId === dst.id)[0] : null
      const run = dst.kind === 'group' ? mutate.moveLine(src.id, dst.id, null, false) : mutate.moveLine(src.id, (t && t.tang) || '', dst.id, before)
      if (dst.kind === 'group') expandFloor(dst.id)
      Promise.resolve(run).then(moves => {
        if (!cur || !moves || !moves.length) return
        const h = histOf(cur.maDA)
        setHist(cur.maDA, { past: [...h.past, { label: 'Di chuyển dòng', patches: [], moves }], future: [] })
      })
    },
  }), [sort.key, cur, lines, mutate, toast, expandFloor])

  /* Hoàn tác đổi chiều cao (hàng sản phẩm / dòng tầng / hàng tiêu đề): chụp {rowH, grpH, headH} lúc bắt đầu kéo hoặc trước khi đặt */
  const sizeRef = useRef(null)
  sizeRef.current = { rowH, grpH, headH }
  const sizeBase = useRef(null)
  function applySize(st) { setRowH(st.rowH || {}); lsSet('qs_rowh', JSON.stringify(st.rowH || {})); setGrpH(st.grpH); setHeadH(st.headH) }
  function pushSize(label, base, after) { histPushView(label, () => applySize(base), () => applySize(after)) }
  function sizeStep(done, label, patchOf) {
    if (!done) { if (!sizeBase.current) sizeBase.current = sizeRef.current; return }
    const base = sizeBase.current || sizeRef.current; sizeBase.current = null
    pushSize(label, base, { ...base, ...patchOf(base) })
  }
  function onRowHeight(id, h, done) {
    sizeStep(done, 'Đổi chiều cao hàng', b => ({ rowH: { ...b.rowH, [id]: h } }))
    setRowH(m => {
      const n = { ...m, [id]: h }
      if (done) lsSet('qs_rowh', JSON.stringify(n))
      return n
    })
  }

  /* ---- Ô vẽ riêng: ảnh, tài liệu, chip lệch danh mục, nút chọn SP, % LN nhanh, tên tầng ---- */
  const renderCell = (e, c, info) => {
    if (e.type === 'group') {
      if (c.key !== 'khuVuc' && c.key !== 'ten') return undefined
      if (info.live != null) return info.live
      const nameCol = visibleCols.findIndex(x => x.key === 'khuVuc') >= 0 ? 'khuVuc' : 'ten'
      if (c.key !== nameCol) return undefined
      const on = target && target.id === e.g.id
      return (
        <>
          {e.g.name}{e.g.collapsed ? '  ·  ' + e.count + ' dòng (đang thu gọn)' : ''}
          {plain && <span className={`qs-tk-gsel${on ? ' on' : ''}`} onMouseDown={ev => { ev.stopPropagation(); setTargetId(e.g.id) }}>{on ? '✓ đang thêm' : 'chọn'}</span>}
        </>
      )
    }
    if (e.type !== 'item') return undefined
    const l = e.r
    if (!cellOk('boc', l, c.key)) return ''   // ô bị che theo hạng mục của dòng
    /* Bảng thường: ô chọn dòng + tay kéo + số gi.ri (boc.js:540-543) */
    if (c.key === 'stt' && plain) {
      return (
        <span className="qs-tk-sttcell">
          <input type="checkbox" className="qs-tk-ck" checked={selSet.has(l.lineId)} title="Chọn dòng (giữ Shift để chọn cả vùng)"
            onMouseDown={ev => ev.stopPropagation()} onChange={() => {}} onClick={ev => selClick(ev, l.lineId)} />
          <span className="qs-tk-grip">⠿</span><span className="qs-tk-sttn">{e.stt}</span>
        </span>
      )
    }
    if (c.key === 'hinhAnh') {
      if (!l.hinhAnh) return ''
      const src = img1(l.hinhAnh)
      return <ProductThumb product={l} size={120} src={src} onClick={coInfo ? () => setXemSP(l) : undefined} title={coInfo ? 'Bấm để xem nhanh sản phẩm (ảnh lớn, thông số)' : undefined} className="qs-tk-img" />
    }
    if (c.key === 'taiLieu') {
      const dl = lineDocs_(l, products)
      if (!dl.length) return plain ? <span className="qs-tk-tlnone" title="Sản phẩm chưa có tài liệu">—</span> : ''
      return (
        <button className="qs-tk-tlbadge" title={'Xem ' + dl.length + ' tài liệu'} onMouseDown={ev => ev.stopPropagation()}
          onClick={ev => setPop({ kind: 'docs', anchor: ev.currentTarget, line: l, docs: dl })}>
          <Icon name="fileText" size={13} /> {dl.length}
        </button>
      )
    }
    /* Màu sơn: ô Màu tô đúng màu (rê chuột: CMYK · RGB · HEX); bấm ô Mã màu / Màu mở lại bảng màu để đổi / bỏ màu */
    if (c.key === 'maMau' || c.key === 'mau') {
      const suaMau = canE && sua.maMau && catSua('maMau', l) && mauLineOk(l, spOfLine_(l, products))
      const nut = c.key === 'mau' || !visibleCols.some(x => x.key === 'mau')
      return <MauCell l={l} k={c.key} sua={suaMau} nut={nut} onOpen={() => setPop({ kind: 'mau', line: l })} />
    }
    /* Chip ⟳ và nút ⌕ chỉ có ở Bảng thường (cellInput app.js:1919-1922); Bảng tính của bản gốc không vẽ chip */
    if (c.key === 'ten') {
      if (!plain) return undefined
      const d = act.lnDiffQ(l, products)
      return (
        <span className="qs-tk-tencell">
          <span className="qs-tk-tentext">{info.live != null ? info.live : (l.ten || '')}</span>
          {d && canE && (
            <button className="qs-tk-lnupd" title={lnDiffTip_(d)} onMouseDown={ev => ev.stopPropagation()}
              onClick={ev => setPop({ kind: 'lnupd', anchor: ev.currentTarget, line: l })}>
              <svg viewBox="0 0 24 24" width="12" height="12" fill="none" stroke="currentColor" strokeWidth="2.4" strokeLinecap="round" strokeLinejoin="round"><path d="M21 12a9 9 0 1 1-2.6-6.4" /><path d="M21 3v5h-5" /></svg>
            </button>
          )}
          {plain && coPick && (
            <button className="qs-tk-pickb" title="Chọn sản phẩm từ danh mục" onMouseDown={ev => ev.stopPropagation()}
              onClick={ev => setPop({ kind: 'pick', anchor: ev.currentTarget, line: l })}>⌕</button>
          )}
        </span>
      )
    }
    /* Dòng gạch: nút quy đổi m² / hao hụt / hộp ở ô Số lượng (GachPop) */
    if (c.key === 'soLuong' && laGach_(l) && canE && sua.soLuong && catSua('soLuong', l)) {
      const g = l.extra && l.extra.gach
      return (
        <span className="qs-tk-slcell">
          <span>{info.live != null ? info.live : lineText(l, 'soLuong')}</span>
          <button className={`qs-tk-gachbtn${g ? ' on' : ''}`} title={g ? g.dt + ' m² + ' + g.hh + '% hao hụt → ' + g.hop + ' hộp · ' + g.mua + ' m² · ' + g.vien + ' viên (bấm để sửa)' : 'Quy đổi gạch: m² + hao hụt → số hộp / viên'}
            onMouseDown={ev => ev.stopPropagation()} onClick={ev => setPop({ kind: 'gach', anchor: ev.currentTarget, line: l })}>{g && g.hop ? g.hop + ' hộp' : 'm²⇄hộp'}</button>
        </span>
      )
    }
    if (c.key === 'lnPct' && plain && canE && sua.lnPct && catSua('lnPct', l)) {   // nút ▾ chỉ ở Bảng thường như bản gốc
      return (
        <span className="qs-tk-lncell">
          <span>{info.live != null ? info.live : lineText(l, 'lnPct')}</span>
          <button className="qs-tk-lnpickb" title="Chọn nhanh 5 · 10 · 15 · 20 · 30 · 35 · 40 · 45%" onMouseDown={ev => ev.stopPropagation()}
            onClick={ev => setPop({ kind: 'lnpick', anchor: ev.currentTarget, line: l })}>▾</button>
        </span>
      )
    }
    return undefined
  }

  const cfClass = l => {
    const r = cfRules; let s = ''
    if (r.ln0 && okCol.has('lnVnd') && cellOk('boc', l, 'lnVnd') && lnVnd_(l) < 0) s += ' cf-red'
    if (r.noPrice && okCol.has('donGia') && cellOk('boc', l, 'donGia') && !(Number(l.donGiaBan) || 0)) s += ' cf-yellow'
    if (r.sl0 && okCol.has('soLuong') && cellOk('boc', l, 'soLuong') && !(Number(l.soLuong) || 0)) s += ' cf-grey'
    return s
  }
  const rowClass = e => (e.type === 'item' ? cfClass(e.r) + (selSet.has(e.r.lineId) ? ' qs-tk-rowsel' : '') + (e.r.lineId === hitRowId ? ' qs-bd-row-hit' : '') : '')

  /* ---- Chọn dòng cho thanh hàng loạt (tkSelClick_ / tkSelAllVisible_ / tkClearSel / tkSelPrune_ boc.js:914-949) ---- */
  const shownIds = dispItems.map(x => x.r.lineId)
  const selShown = rowSel.filter(id => shownIds.indexOf(id) >= 0)
  const selSet = new Set(selShown)
  function selClick(ev, id) {
    if (!cur) return
    sheetTick.current = false
    tickClick_(ev, cur.maDA, id, shownIds)
  }
  function clearSel() {
    sheetTick.current = false
    tickClear_()
    if (!plain && sheetApi.current) sheetApi.current.clear()
  }
  /* Đổi đề mục / sheet / kiểu bảng NGAY TẠI Bóc tách thì bỏ tick (mmSheet_ / setSheet app.js:1552, boc.js:1742).
     Đề mục đổi từ tab khác (hmNode của Chi phí kéo theo node) không xoá tick đang dùng ở tab đó; đổi dự án: useTicks tự coi là trống. */
  const firstReset = useRef(true)
  useEffect(() => {
    if (firstReset.current) { firstReset.current = false; return }
    if (visible) { sheetTick.current = false; tickClear_() }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [node, sheetF, view])
  /* Bảng tính: chọn cả dòng = tick các dòng đó; vùng chọn khác chỉ bỏ những tick do chính vùng chọn bảng tính đặt */
  function onSheetSel(ids, info) {
    if (plain || !cur) return
    if (info && info.fullRow && ids.length) { tickClear_(); tickSet_(cur.maDA, ids); sheetTick.current = true } else if (sheetTick.current) { sheetTick.current = false; tickClear_() }
  }
  const barOn = visible && !isPT && coBulk && selShown.length > 0
  useEffect(() => {
    if (!barOn) return undefined
    const onKey = ev => { if (ev.key === 'Escape') clearSel() }
    document.addEventListener('keydown', onKey)
    return () => document.removeEventListener('keydown', onKey)
  })

  /* Dán / xoá / điền nhiều ô (btLineGhiO_ bangtinh.js:676-690; Bảng thường rngPasteText_ / rngFill_ boc.js:1343-1363):
     ghi theo lô tkApplyEdits_, vẫn ghi 1 bước hoàn tác cho các trường đã đổi (D12) */
  function applyCells(info, cells) {
    const edits = []
    cells.forEach(c => { const l = lineOf(c.id); const f = l && catSua(c.key, l) && tkFieldsFor_(l, c.key, c.text); if (f) edits.push({ id: c.id, fields: f }) })
    if (!edits.length) {
      if (plain) toast(info.kind === 'paste' ? 'Vùng dán không có ô nào sửa được' : 'Vùng chọn không có ô nào sửa được')
      return
    }
    const by = {}
    edits.forEach(x => { if (!isTmp(x.id)) by[x.id] = { ...(by[x.id] || {}), ...x.fields } })
    const patches = []
    Object.keys(by).forEach(id => {
      const l = lineOf(id)
      Object.keys(by[id]).forEach(f => { if (l && l[f] !== by[id][f]) patches.push({ lineId: id, field: f, old: l[f], new: by[id][f] }) })
    })
    const record = () => {
      if (!cur || !patches.length) return
      const h = histOf(cur.maDA)
      setHist(cur.maDA, { past: [...h.past, { label: info.label, patches, moves: [] }], future: [] })
    }
    if (!plain && edits.length === 1) { mutate.updateLine(edits[0].id, edits[0].fields); record(); return }
    const nhan = !plain ? 'Đã sửa'
      : info.kind === 'paste' ? 'Đã dán ' + edits.length + ' ô vào'
        : info.kind === 'clear' ? 'Đã xoá nội dung' : 'Đã điền “' + String(info.value == null ? '' : info.value).slice(0, 24) + '”'
    act.applyEdits(edits, nhan).then(n => { if (n) record() })
  }
  const delSel = ids => (ids.length ? mutate.deleteLines(ids, { confirm: true }) : toast('Chọn ô ở các dòng cần xoá'))

  /* ---- Thao tác cho menu chuột phải / lọc cột / thanh hàng loạt ---- */
  const lineOf = id => lines.filter(l => l.lineId === id)[0]
  const soO = (l, k) => (cellOk('boc', l, k) ? cellSortVal_(l, k) : '')   // giá trị ô (ô bị che theo hạng mục -> trống)
  const A = {
    copyCell: t => { copyText(String(t || '')); toast('Đã sao chép: ' + String(t || '').slice(0, 40)) },
    copyRow: l => { copyText(visibleCols.map(c => { const v = soO(l, c.key); return v == null ? '' : String(v) }).join('\t')); toast('Đã sao chép cả dòng — dán được thẳng vào Excel') },
    pasteCell: async (l, key) => {
      if (colDenied('boc', key) || !catSua(key, l)) { toast('Bạn chưa được cấp quyền sửa cột này'); return }
      let txt = ''
      try { txt = await navigator.clipboard.readText() } catch (e) { toast('Trình duyệt chặn đọc clipboard — bấm vào ô rồi nhấn Ctrl+V'); return }
      if (!txt) return
      const d = tkFieldsFor_(l, key, String(txt).split('\t')[0].split('\n')[0].trim())
      if (!d) { toast('Cột này tự tính — không sửa trực tiếp được'); return }
      mutate.updateLine(l.lineId, d); toast('Đã dán vào ô')
    },
    clearCell: (l, key) => {
      if (colDenied('boc', key) || !catSua(key, l)) { toast('Bạn chưa được cấp quyền sửa cột này'); return }
      const d = tkFieldsFor_(l, key, '')
      if (!d) { toast('Cột này tự tính — không sửa trực tiếp được'); return }
      mutate.updateLine(l.lineId, d); toast('Đã xoá nội dung ô')
    },
    pick: (l, at) => setPop({ kind: 'pick', anchor: at, line: l }),
    gach: (l, at) => setPop({ kind: 'gach', anchor: at, line: l }),
    selectRow: l => selClick(null, l.lineId),
    selectAll: () => { if (cur) tickSet_(cur.maDA, shownIds); if (!plain && sheetApi.current) sheetApi.current.selectRows(shownIds) },
    dupRow: l => act.dupRows([l.lineId]),
    dupRows: ids => act.dupRows(ids),
    insertRow: l => act.insertRowBelow(l.lineId, node, sheetF),
    delRow: l => mutate.deleteLines([l.lineId]),
    delRows: ids => mutate.deleteLines(ids, { confirm: true }),
    delSel,
    fillDownSheet: (l, key, text, label) => (cellOk('boc', l, key) ? act.fillDownSheet(shownIds.filter(id => id !== l.lineId), key, text, label) : toast('Bạn chưa được cấp quyền xem ô này')),
    openCols: () => setPanel('cols'),
    addFloor: () => setAdderKey(k => k + 1),
    addToFloor: async g => { const l = await act.addItemToFloor(g.id, node, sheetF); if (l) flashTo(l.lineId, false) },
    renameFloor: g => act.renameFloor(g.id),
    sort: (key, dir) => setSort({ key, dir }),
    resetSort: () => setSort({ key: '', dir: 'asc' }),
    fillDown: async (l, key, text) => {
      if (colDenied('boc', key) || !cellOk('boc', l, key)) { toast('Bạn chưa được cấp quyền sửa cột này'); return }
      const rows = dispItems.map(e => e.r).filter(x => x.lineId !== l.lineId && catSua(key, x))
      if (!rows.length) { toast('Không có dòng nào khác trong hạng mục này'); return }
      if (!await confirm('Điền "' + String(text || '').slice(0, 30) + '" cho ' + rows.length + ' dòng còn lại trong cột này?')) return
      if (!tkFieldsFor_(rows[0], key, text)) { toast('Cột này tự tính — không điền được'); return }
      rows.forEach(x => { const d = tkFieldsFor_(x, key, text); if (d) mutate.updateLine(x.lineId, d) })
      toast('Đã điền xuống ' + rows.length + ' dòng')
    },
    sumCol: (key, lbl) => {
      const rows = dispItems.map(e => e.r)
      const sum = rows.reduce((a, l) => a + (Number(soO(l, key)) || 0), 0)
      toast('Tổng cột "' + lbl + '" (' + rows.length + ' dòng): ' + money(sum))
    },
    freezeTo: key => setFreezeN(visibleCols.findIndex(c => c.key === key) + 1),
    unfreeze: () => setFreezeN(0),
    freezeRowTo: l => {
      const i = dispItems.findIndex(e => e.r.lineId === l.lineId)
      const n = i >= 0 ? i + 1 : 0
      setFrzRows(n); toast(n ? ('Đã cố định ' + n + ' hàng đầu') : 'Đã bỏ cố định hàng')
    },
    unfreezeRows: () => { setFrzRows(0); toast('Đã bỏ cố định hàng') },
    /* Hộp "Thay đổi kích thước hàng / cột" (như Google Sheets), mở từ menu chuột phải */
    /* Hộp Thay đổi kích thước hàng & cột (1 hộp): mở từ menu chuột phải; what = phần bật sẵn ('row' | 'col' | 'both') */
    resizeSize: (l, key, label, what) => {
      const tr = l ? document.querySelector(`.qs-tk-grid tr[data-row="${CSS.escape(String(l.lineId))}"]`) : null
      const c = key ? visibleCols.find(x => x.key === key) : null
      setPop({ kind: 'rsz', what: what || 'both', id: l ? l.lineId : null, key, label,
        rowCur: l ? (rowH[l.lineId] || (tr ? tr.offsetHeight : 40)) : 40, colCur: (c && c.w) || 120 })
    },
    hideCol: k => { if (ctxKeys(mauCtx).indexOf(k) < 0) { hideCol(k); return } setMauCols(mauCtx, { [k]: false }); toast('Đã ẩn cột "' + ((columns.find(c => c.key === k) || {}).label || k) + '" — bật lại ở hàng chip phía trên') },
    showAllCols: () => { const on = {}; ctxKeys(mauCtx).forEach(k => { on[k] = true }); setMauCols(mauCtx, on); showAllCols() },
    clearFmt: () => { if (sheetApi.current && sheetApi.current.clearFmt) sheetApi.current.clearFmt() },
    clearAllFmt: () => { if (sheetApi.current && sheetApi.current.clearAllFmt) { sheetApi.current.clearAllFmt(); toast('Đã xoá định dạng cả bảng — chữ về mặc định') } },
    cfToggle: rule => setCfRules(r => { const n = { ...r }; if (n[rule]) delete n[rule]; else n[rule] = 1; return n }),
    findReplace: () => setPanel('find'),
    gotoExport: () => navigate('export'),
    setFilter: (key, v) => setColFilter(f => { const n = { ...f }; if (v == null) delete n[key]; else n[key] = v; return n }),
    applyFields: (edits, nhan) => act.applyEdits(edits, nhan),
    bulkEdit: (ls, k, val, nhan) => act.applyEdits(ls.map(l => {
      if (k === 'tang') return { id: l.lineId, fields: { tang: String(val) } }
      const fl = tkFieldsFor_(l, k, val); return fl ? { id: l.lineId, fields: fl } : null
    }).filter(Boolean), 'Đã đặt “' + nhan + '”'),
    bulkSheet: (ids, v) => act.bulkSheet(ids, v),
    bulkCopy: ls => {
      const head = visibleCols.map(c => c.label).join('\t')
      const rows = ls.map(l => visibleCols.map(c => { if (c.key === 'stt') return ''; const v = soO(l, c.key); return v == null ? '' : String(v) }).join('\t'))
      copyText([head].concat(rows).join('\n'))
      toast('Đã sao chép ' + rows.length + ' dòng')
    },
  }

  /* ---- Hạng mục (cây) + sheet Nhân công / Vật tư ---- */
  /* Thêm / xoá hạng mục tự tạo (ô cây bên dưới) chỉ đặt S.node như addCustomGroup / delCustomGroup app.js:1597-1612:
     không ghi qs_hm, không thêm chip gần đây -> dùng setState({node}) thay cho pickNode.
     fromTree: chọn trên ô Hạng mục -> đề mục có cấp phụ (Phần thô, Nhân công / Vật tư) giữ ô mở để chọn tiếp (mmPick_ app.js:1572-1578) */
  function pickNode(code) {
    setNode(code); setHmNode(code, 'boc')
    setPop(null) // chọn hạng mục nào cũng đóng danh sách; Loại báo giá / Nhân công - Vật tư chọn ở dải chip trên thanh công cụ
  }
  function setSheet(v, close) {
    const nv = close ? (v || '') : (sheetSel === v ? '' : (v || ''))
    setSheetSel(nv); lsSet('qs_sheet', nv)
    if (close) setPop(null)
  }
  /* Phần thô: chip Loại báo giá 1. Khái toán (1.1 · 1.2) · 2. Dự toán (2.1 · 2.2) (tkSheetChips_ boc.js:1752-1760) */
  const ptChips = isPT ? (
    <span className="qs-tk-sheets">
      {PT_LOAI_NHOM.map(g => (
        <Fragment key={g[0]}>
          <span className="qs-tk-shsep">{g[1] + '. ' + g[2]}</span>
          {g[3].map(x => (
            <button key={x[0]} className={`qs-tk-shchip${ptLoai === x[0] ? ' on' : ''}`} title={x[2] + ' — ' + x[3]} onClick={() => ptSheetPick_(x[0])}>
              <span className="qs-tk-shc">{x[1]}</span>{ptLoaiNgan(x[2])}
            </button>
          ))}
        </Fragment>
      ))}
    </span>
  ) : null
  const sheetChips = sheetCo ? (() => {
    const dem = { nc: 0, vt: 0, '': 0 }
    nodeLines.forEach(l => { dem[tkSheetOf_(l)] = (dem[tkSheetOf_(l)] || 0) + 1 })
    return (
      <span className="qs-tk-sheets">
        {TK_SHEETS.map((t, i) => (
          <button key={t[0]} className={`qs-tk-shchip${sheetSel === t[0] ? ' on' : ''}`} title={'Chỉ hiện các dòng ' + t[1] + ' của hạng mục này'} onClick={() => setSheet(t[0])}>
            <span className="qs-tk-shc">{node + '.' + (i + 1) + '.'}</span>{t[1]}<i className="qs-tk-shn">[{pad2(dem[t[0]] || 0)}]</i>
          </button>
        ))}
        {sheetSel && <button className="qs-tk-shchip clr" title="Bỏ lọc, xem tất cả" onClick={() => setSheet(sheetSel)}>✕ Tất cả</button>}
      </span>
    )
  })() : null
  /* Nhãn ô hạng mục (renderTree app.js:1337-1338): mã.tên; hạng mục tự tạo có mã = tên */
  const treeSel = TREE.some(t => t[0] === node && t[0] !== 'X') ? node + '.' + nodeName(node)
    : (customGroups(cur).indexOf(node) >= 0 ? node + '.' + node : 'Chọn hạng mục')

  /* ---- Cập nhật giá theo danh mục ---- */
  const giaLech = useMemo(() => giaLechList_(bocLines.filter(l => cellOk('boc', l, 'giaNCC')), products), [bocLines, products])
  function openGiaSync() {
    if (!cur) { toast('Chưa chọn dự án'); return }
    if (!giaLech.length) { toast('Mọi dòng trong dự án đã khớp giá danh mục'); return }
    setPop({ kind: 'gia', ds: giaLech })
  }
  const recentBtn = useRef(null)
  const recentTool = (
    <button ref={recentBtn} className={`qs-bd-tb-btn${pop && pop.kind === 'recent' ? ' on' : ''}`} title="Vừa thêm vào bảng — xem lại / thêm lại"
      onMouseDown={e => e.preventDefault()} onClick={() => setPop(p => (p && p.kind === 'recent' ? null : { kind: 'recent', anchor: recentBtn.current }))}>
      <Icon name="clock" size={18} />
    </button>
  )
  const giaTool = (
    <button className={`qs-bd-tb-btn badged${giaLech.length ? ' warn' : ''}`} title={giaLech.length ? (giaLech.length + ' dòng đang lệch giá so với Danh sách sản phẩm — bấm để cập nhật') : 'Cập nhật giá dòng theo Danh sách sản phẩm (đang khớp hết)'}
      onMouseDown={e => e.preventDefault()} onClick={openGiaSync}>
      <Icon name="refresh" size={18} />{giaLech.length ? <span className="qs-bd-tb-badge">{giaLech.length}</span> : null}
    </button>
  )
  const giaLead = coGiaMuc && giaTool
  /* Bảng thường: khối "Công cụ bảng" gọn (tkToolsSync_ boc.js:1632-1648) thay cho thanh công cụ bảng tính.
     Nút Bộ lọc / Yêu thích của bản gốc thuộc cột sản phẩm bên trái (CatalogPanel) nên không lặp lại ở đây. */
  const plainTools = (a, st) => (
    <div className="qs-tk-toolbox">
      {/* nhãn "Công cụ bảng" đã bỏ: các nút công cụ đứng đầu khối, nút Thêm tầng / phòng + Thêm hạng mục ở góc phải (st.addTools) */}
      {/* vị trí số 1: nút cập nhật giá theo danh mục (nhóm riêng, có vạch ngăn) */}
      {!catTools && coGiaSync && <><span className="qs-tk-tgrp">{giaTool}</span><span className="qs-tk-tsep" /></>}
      <span className="qs-tk-tgrp">
        <button className={`qs-bd-tb-btn${rowEdit ? ' on' : ''}`} onMouseDown={e => e.preventDefault()} onClick={() => setRowEdit(v => !v)}
          title={rowEdit ? 'Ẩn cột nút xoá / kéo dòng ở mép phải' : 'Hiện cột nút xoá / kéo dòng ở mép phải'}>
          <Icon name="edit" size={18} />
        </button>
        {!catalogOpen && coHist && recentTool}
        {/* vị trí số 4: đóng băng cột STT / Phòng / Tên (cùng nút với Bảng tính) */}
        <button className={`qs-bd-tb-btn${st.frozen ? ' on' : ''}`} title="Đóng băng cột STT / Phòng / Tên" onMouseDown={e => e.preventDefault()} onClick={a.toggleFrozen}>
          <Icon name="table" size={18} />
        </button>
        <button className={`qs-bd-tb-btn${panel === 'find' ? ' on' : ''}`} title="Tìm & thay trong bảng (Ctrl+F)" onMouseDown={e => e.preventDefault()} onClick={() => a.togglePanel('find')}>
          <Icon name="search" size={18} />
        </button>
      </span>
      <span className="qs-tk-tsep" />
      <span className="qs-tk-tgrp">
        <button className={`qs-bd-tb-btn${st.zoom !== 100 ? ' on' : ''}`} onMouseDown={e => e.preventDefault()}
          title={st.zoom !== 100 ? 'Đang co cột vừa khung — bấm để trả về bề rộng đã đặt (có kéo ngang)' : 'Co cột cho vừa bề ngang khung, hết kéo ngang'}
          onClick={() => (st.zoom !== 100 ? a.setZoom(100) : a.fitWidth())}>
          <Icon name="fitWidth" size={18} />
        </button>
        <button className={`qs-bd-tb-btn${st.full ? ' on' : ''}`} title={st.full ? 'Thoát toàn màn hình (Esc)' : 'Chỉ còn bảng, chiếm cả màn hình'}
          onMouseDown={e => e.preventDefault()} onClick={a.toggleFull}>
          <Icon name="maximize" size={18} />
        </button>
      </span>
      <span style={{ flex: 1 }} />
      {st.addTools && <span className="qs-tk-addgrp">{st.addTools}</span>}
    </div>
  )
  /* Bảng thường: nút xoá dòng ở mép phải (renderActGutter boc.js:830-841), xoá 1 dòng không hỏi như delLine */
  // dòng bị ẩn giá theo người tạo / NCC: không xoá được (máy chủ 403) -> nút khoá, title nói lý do
  const rowAction = e => (!canD ? null : lineOwnerAn(e.r) ?
    <button className="qs-tk-agx" disabled title={MSG_AN_DOI} aria-label={'Không xoá được dòng ' + (e.r.ten || '') + ': ' + MSG_AN_DOI}
      onMouseDown={ev => ev.stopPropagation()}>
      <svg viewBox="0 0 24 24" width="12" height="12" fill="none" stroke="currentColor" strokeWidth="2.6" strokeLinecap="round"><path d="M6 6l12 12M18 6L6 18" /></svg>
    </button> :
    <button className="qs-tk-agx" title="Xoá dòng này" aria-label="Xoá dòng này" onMouseDown={ev => ev.stopPropagation()} onClick={() => mutate.deleteLines([e.r.lineId])}>
      <svg viewBox="0 0 24 24" width="12" height="12" fill="none" stroke="currentColor" strokeWidth="2.6" strokeLinecap="round"><path d="M6 6l12 12M18 6L6 18" /></svg>
    </button>
  )

  /* ---- Bảng tính / Bảng thường (nhớ theo máy, qs_bt_mode) ---- */
  function setView(v) {
    if (v === view || !coSheet || !coPlain) return
    setViewState(v); lsSet('qs_bt_mode', v === 'plain' ? 'cu' : 'moi')
    toast(v === 'plain' ? 'Đã chuyển sang Bảng thường' : 'Đã chuyển sang Bảng tính')
  }

  const colMarks = useMemo(() => { const m = {}; Object.keys(colFilter).forEach(k => { m[k] = 'flt' }); if (sort.key) m[sort.key] = 'sort'; return m }, [colFilter, sort.key])
  const bulkLines = barOn ? selShown.map(lineOf).filter(Boolean) : []
  /* Trống: Bảng tính thay cả lưới bằng hướng dẫn (tkSheetTrong_ bangtinh.js:665-671); Bảng thường / chưa có dự án
     giữ tiêu đề cột + 1 dòng chữ (renderTable boc.js:478, 523) */
  const emptyReplace = !plain && !!cur
  const empty = !cur
    ? <div className="qs-tk-emptyrow">Chưa chọn dự án.</div>
    : nodeAn
      ? <div className="qs-tk-emptyrow">Bạn chưa được cấp quyền xem hạng mục này. Chọn hạng mục khác ở ô Hạng mục.</div>
    : plain
      ? <div className="qs-tk-emptyrow">Chưa có tầng/hạng mục. Bấm “＋ Tầng”, rồi “＋ Hạng mục” — hoặc thêm sản phẩm từ danh mục bên trái.</div>
      : <div className="qs-tk-empty"><Icon name="layers" size={30} /><b>Hạng mục này chưa có sản phẩm</b><span>Kéo sản phẩm ở danh mục bên trái thả vào đây, bấm ＋ trên thẻ sản phẩm, hoặc bấm <b>Thêm hạng mục</b> bên dưới.</span></div>

  /* Nút nhanh vị trí số 2 của thanh công cụ: bộ cột gán ở "Chọn nhanh cột" (nút sửa); chưa gán thì giữ nút cột giá */
  const qp = coCols ? quickPreset() : null
  const quickTool = qp ? {
    title: qp.name,   // chú thích = đúng tên bộ đã gán
    count: tkView('boc').keys().filter(k => qp.cols[k]).length, on: sameCols(colState.cols, qp.cols), onClick: toggleQuick,
  } : null
  /* Đầu cột Hạng mục, giữa ô đếm SKU và Bộ lọc: cập nhật giá + bộ cột nhanh + Vừa thêm + Lịch sử thao tác
     (ẩn cột Hạng mục thì các nút về lại thanh công cụ / khối công cụ) */
  const catTools = catalogOpen && !isPT
  /* Bảng thường (dùng chung thanh công cụ Bảng tính): nút bút chì hiện / ẩn cột nút xoá / kéo dòng, đặt đầu thanh */
  const rowEditBtn = (
    <button className={`qs-bd-tb-btn${rowEdit ? ' on' : ''}`} onMouseDown={e => e.preventDefault()} onClick={() => setRowEdit(v => !v)}
      title={rowEdit ? 'Ẩn cột nút xoá / kéo dòng' : 'Hiện cột nút xoá / kéo dòng'}>
      <Icon name="edit" size={18} />
    </button>
  )
  const histBtn = coHist && (
    <span className="qs-bd-hchip">
      <button className={`qs-bd-tb-btn${histDock ? ' on' : ''}`} title="Lịch sử — vừa thêm vào bảng / thao tác" onMouseDown={e => e.preventDefault()} onClick={toggleHist}>
        <Icon name="history" size={18} />
      </button>
    </span>
  )
  const catHistory = (coGiaSync || quickTool || histBtn) && (
    <>
      {(coGiaSync || quickTool) && <span className="qs-bd-hchip">
      {coGiaSync && giaTool}
      {quickTool && (
        <button className={`qs-bd-tb-btn badged${quickTool.on ? ' on' : ''}`} title={quickTool.title} onMouseDown={e => e.preventDefault()} onClick={quickTool.onClick}>
          <Icon name="sliders" size={18} /><span className="qs-bd-tb-badge">{quickTool.count}</span>
        </button>
      )}
      </span>}
      {(coGiaSync || quickTool) && histBtn && <span className="qs-bd-headsep" />}
      {/* 1 nút Lịch sử mở khung dọc "Lịch sử" bên phải cột sản phẩm (HistoryDock: tab Vừa thêm + Thao tác) */}
      {histBtn}
    </>
  )
  /* Phần thô: đầu cột thư viện có nút Lịch sử như các đề mục khác (cập nhật giá theo danh mục không áp dụng) */
  const ptHeadTools = histBtn || null
  const colsStrip = <ColsStrip tab="boc" columns={columns} cols={tkOn} editing={colState.edit} onToggle={k => { if (k === 'ten') { toast('Không thể ẩn cột Tên sản phẩm'); return } setTkOn({ ...tkOn, [k]: !tkOn[k] }) }} />

  return (
    <>
      <div className="qs-bd-body">
        {catalogOpen && (
          <>
            <CatalogPanel
              width={catalogW} headTools={isPT ? ptHeadTools : (catHistory || null)}
              onAdd={(product, opts) => addProduct(product, opts || {})} noAdd={!canC}
              onOpen={(product, opts) => { setDetail(product); setDetailSl((opts && opts.sl) || null) }}
              activeId={detail ? String(detail.recordId || detail.ma) : null}
              locateSp={locateSp}
              dragId={dragProduct ? String(dragProduct.recordId || dragProduct.ma) : null}
              onDragProduct={onDragProduct}
              onDragEnd={endDragProduct}
              ptCount={isPT ? ptCount : undefined}
              ptFilters={isPT ? <PtFilters /> : undefined}
              ptLib={isPT ? <PtLibrary /> : undefined}
            />
            <div
              className={`qs-bd-split${resizing ? ' dragging' : ''}`}
              title="Kéo để đổi bề rộng · bấm đúp để về mặc định"
              onPointerDown={startResize}
              onPointerMove={moveResize}
              onPointerUp={endResize}
              onPointerCancel={endResize}
              onDoubleClick={() => setCatalogW(CATALOG_DEFAULT)}
            />
          </>
        )}
        {catalogOpen && detail && (
          <ProductInfo product={detail} width={catalogW} addSl={detailSl} onClose={() => setDetail(null)} onAdd={canC ? (product, opts) => addProduct(product, opts || {}) : undefined}
            onDragProduct={onDragProduct} onDragEnd={endDragProduct} />
        )}
        {catalogOpen && histDock && (
          <HistoryDock width={catalogW} tab={histDock} onTab={pickHistTab} onClose={() => setHistDock(null)}
            lines={bocLines} labels={facade.labels} onJump={facade.jumpTo}
            onGo={l => { if (l.nhom && l.nhom !== node) pickNode(l.nhom); flashTo(l.lineId, false) }}
            onPlus={l => { mutate.updateLine(l.lineId, { soLuong: (Number(l.soLuong) || 0) + 1 }); toast('+1 số lượng: ' + l.ten) }} />
        )}
        {/* #pdPanel của Phần thô vẫn hiện khi ẩn cột trái như bản gốc (#bocGrid.nocat.detail, PUB/index.html:5786) */}
        {isPT && coInfo && <PtDetail width={catalogW} />}
        {isPT && <PtSecPanel width={catalogW} coInfo={coInfo} />}
        {isPT && coCols && !ptColsFold && <PtPresetDock width={catalogW} onClose={() => foldToggle_('cols')} />}
        {!isPT && !full && presetDock && <PresetDock tab="boc" width={catalogW} cols={colState.cols} onEdit={opts => { setPanel('cols'); startEdit(opts) }} onEndEdit={keep => (keep ? endEdit() : cancelEdit())} onClose={closeColTools} />}
        <div className="qs-bd-right">
          <SheetHeader
            count={isPT ? (nodeAn ? 0 : ptTot.count) : sheetLines.length} treeCount={isPT ? sheetLines.length : undefined} nodeLabel={treeSel}
            onOpenTree={e => { const at = e.currentTarget; setPop(p => (p && p.kind === 'tree' ? null : { kind: 'tree', anchor: at })) }}
            treeOpen={!!pop && pop.kind === 'tree'} sheetChips={isPT ? null : sheetChips}
            subtotal={isPT ? (nodeAn ? 0 : ptTot.grand) : subtotal} anN={isPT ? (nodeAn ? 0 : ptTot.an) : anCount(shownLines)} vat={isPT ? ptTot.vatPct : vatOf_({ vatHm: qs.projData && qs.projData.vatHm, cur }, node)} vatTien={isPT ? null : vatTienDong} onVat={act.setVat}
            vatRieng={!isPT && cur && qs.projData && qs.projData.vatHm && qs.projData.vatHm[node] != null}
            onVatHm={!cur ? null : (isPT ? v => ptSetVat(v) : v => act.setVatHm(node, v))}
            view={view} onView={setView} hideCols={!coCols}
            catalogOpen={catalogOpen} onToggleCatalog={() => setCatalogOpen(o => !o)}
            colsShown={isPT ? ptColsOk().filter(c => ptCols[c[0]]).length : visibleCols.length} colsTotal={isPT ? ptColsOk().length : columns.length}
            colsOpen={isPT ? !ptColsFold : panel === 'cols'} onOpenCols={isPT ? () => foldToggle_('cols') : () => setPanel(p => (p === 'cols' ? null : 'cols'))}
            presetLabel={isPT ? 'Cột Phần thô' : presetLabel(colState.cols, 'boc')} presetOpen={isPT ? !ptColsFold : presetDock}
            onOpenPreset={isPT ? () => foldToggle_('cols') : () => (presetDock ? closeColTools() : (setPresetDock(true), setPanel('cols')))}
          />
          {/* Module chip cột: ngay dưới hàng đầu bảng (toàn màn hình thì vẽ trong bảng như cũ) */}
          {!isPT && !full && panel === 'cols' && (
            <div className="qs-bd-strip qs-bd-colmod">
              {colsStrip}
              <span style={{ flex: 1 }} />
              <button className="qs-bd-strip-close" title={colState.edit ? 'Đóng (huỷ phần đang sửa)' : 'Đóng'} onClick={closeColTools}><Icon name="x" size={15} /></button>
            </div>
          )}
          {isPT && coCols && !ptColsFold && <PtColsModule />}
          {/* Thanh công cụ của bảng thành module riêng (khung riêng, cách bảng 12px); toàn màn hình thì về lại trong khung bảng */}
          {!full && coToolbar && <div className="qs-card qs-bd-toolmod" ref={setToolSlot} />}
          {isPT && nodeAn ? <div className="qs-card qs-bd-sheet"><div className="qs-tk-empty"><Icon name="layers" size={30} /><b>Bạn chưa được cấp quyền xem hạng mục này</b><span>Chọn hạng mục khác ở ô Hạng mục phía trên.</span></div></div>
            : isPT ? <PhanThoPanel tools={catalogOpen || !coHist ? null : recentTool} toolsSlot={toolSlot} view={view} /> : (
            <div
              ref={sheetWrapRef}
              className={`qs-card qs-bd-sheet${dragProduct ? ' drop-active' : ''}${full ? ' full' : ''}`}
              style={{ ...(grpH ? { '--qs-grp-h': grpH + 'px' } : null), ...(headH ? { '--qs-head-h': headH + 'px' } : null) }}
              onDragOver={onDragOver}
              onDrop={onDrop}
              onDragLeave={e => { if (!e.currentTarget.contains(e.relatedTarget)) setDrop(null) }}
            >
              <SheetBody
                sheet={facade}
                plain={plain}
                hiddenCols={hiddenCols} onHiddenCols={onHiddenCols}
                panel={panel} onPanel={setPanel}
                favorites={NO_FAVS}
                targetName={targetFloor} onTarget={id => setTargetId(id)}
                groupNames={floorNames}
                onAddGroup={addGroup} onAddRow={() => {}} onAddBlank={addBlank} addNode={canC ? null : false}
                full={full} onFull={() => setFull(f => !f)}
                dropMark={dropMark}
                flash={flash}
                onClearMark={() => setFlash(f => (f && f.mark ? { ...f, mark: false } : f))}
                dropHint={dragProduct ? `Thả để thêm vào ${dropGroup ? dropGroup.name : CHUA_PHAN_TANG}` : null}
                fileName={`boc-tach-${cur ? cur.maDA : ''}`}
                printTitle={((cur && cur.ten) || '') + ' — ' + (nodeName(node) || 'Bóc tách')}
                columns={columns} flatten={flatten} extraPred={basePred} initialSel={INITIAL_SEL} rowClass={rowClass}
                adapter={adapter} compactDefault={false} wrapKey="wrap" hideTools={[...(catTools ? ['import', 'csv', 'cols', 'history', ...(quickTool ? ['quick'] : [])] : ['import', 'csv', 'cols']), ...(canX ? [] : ['export']), ...(coCols ? [] : ['quick']), ...(coHist ? [] : ['history'])]} extraTools={catTools || !coHist ? null : recentTool} leadTools={(plain || !catTools) && (plain || giaLead) ? <>{!catTools && giaLead}{plain && rowEditBtn}</> : null} quickTool={quickTool} noTools={!coToolbar}
                onRenameGroup={(g, name) => { if (g.id !== CHUA_PHAN_TANG) act.renameFloor(g.id, name) }}
                onInsertRow={e => (e.type === 'item' ? act.insertRowBelow(e.r.lineId, node, sheetF) : A.addToFloor(e.g))}
                onDuplicate={ids => act.dupRows(ids)}
                onSort={(key, dir, label) => { setSort({ key, dir }); toast('Sắp xếp ' + (dir === 'asc' ? 'A → Z' : 'Z → A') + ' theo "' + label + '"') }}
                onDownload={() => canX && act.exportXlsx(tkXlsxBody(dispFlat, visibleCols, 'BÓC TÁCH — ' + (nodeName(node) || 'Bóc tách').toUpperCase() + ' — ' + ((cur && (cur.ten || cur.maDA)) || ''), 'boc'))}
                onReplaceAll={(q, rep) => act.replaceAll(q, rep, node)}
                onCellContext={ctx => setPop({ kind: 'ctx', at: { x: ctx.ev.clientX, y: ctx.ev.clientY }, entry: ctx.entry, col: ctx.col, ids: ctx.ids,
                  text: ctx.entry && ctx.col ? tkEntryText(ctx.entry, ctx.col.key, 'boc') : '' })}
                onSelItems={onSheetSel} apiRef={sheetApi}
                onApplyEdits={applyCells} onDeleteRows={delSel} adderOpenKey={adderKey}
                onColResize={setColW} onColMove={moveCol} footerInTools={coToolbar} rowAction={plain && rowEdit ? rowAction : undefined} fitCols emptyReplace={emptyReplace} plainFmt
                renderCell={renderCell}
                onColMenu={(key, ev) => setPop({ kind: 'flt', anchor: ev.currentTarget, key })} colMarks={colMarks}
                rowDrag={canE ? rowDrag : undefined} rowHeights={rowH} onRowHeight={onRowHeight} frozenRows={frzRows}
                onViewMode={opt => {
                  /* Xem tối ưu (bật): bỏ chiều cao hàng / bề rộng cột tự đặt -> hàng cao theo nội dung, cột cân theo khung + dữ liệu.
                     Tắt: bảng tự thu gọn hàng (SheetBody compact) để thấy được giá */
                  if (!opt) return
                  const base = sizeRef.current
                  if (Object.keys(base.rowH || {}).length || base.grpH) { applySize({ ...base, rowH: {}, grpH: null }); pushSize('Xem tối ưu — chiều cao theo nội dung', base, { ...base, rowH: {}, grpH: null }) }
                  resetColW(visibleCols.map(c => c.key))
                }}
                onGroupHeight={(h, done) => { sizeStep(done, 'Đổi chiều cao dòng tầng', () => ({ grpH: h })); setGrpHS(h); if (done) setGrpH(h) }}
                onHeadHeight={(h, done) => { sizeStep(done, 'Đổi chiều cao hàng tiêu đề', () => ({ headH: h })); setHeadHS(h); if (done) setHeadH(h) }}
                datalists={TK_DATALISTS}
                gridClass={`qs-tk-grid${plain ? ' qs-tk-plain' : ''}`} emptyNode={empty}
                colsPanel={full ? colsStrip : false} toolsSlot={full ? null : toolSlot}
              />
            </div>
          )}
        </div>
      </div>

      {visible && coTree && pop && pop.kind === 'tree' && (
        <TreePopover anchor={pop.anchor} node={node} cur={cur} lines={bocLines} tab="boc" sheet={sheetSel} ptLoai={ptLoai}
          onPick={code => pickNode(code)} onSheet={v => setSheet(v, true)}
          onLoai={v => { if (mmLoai_(v)) setPop(null) }}
          onAdd={async () => { setPop(null); const nm = await act.addCustomGroup(); if (nm) setState({ node: nm }) }}
          onDelete={async code => { setPop(null); if (await act.delCustomGroup(code) && node === code) setState({ node: DEFAULT_NODE }) }}
          onClose={() => setPop(null)} />
      )}
      {visible && pop && pop.kind === 'ctx' && (
        <ContextMenu mode={plain ? 'plain' : 'sheet'} at={pop.at} entry={pop.entry} col={pop.col} text={pop.text} ids={pop.ids} cf={cfRules} sortKey={sort.key} freezeN={freezeN} frzRows={frzRows}
          act={A} onClose={() => setPop(null)} />
      )}
      {visible && pop && pop.kind === 'rsz' && (
        <ResizeDialog
          parts={[
            pop.id != null && { id: 'row', t: 'Hàng', unit: 'chiều cao của hàng', value: pop.rowCur, min: 24, on: pop.what !== 'col',
              scopes: [['one', 'Chỉ hàng này'], ['items', 'Tất cả hàng — chỉ phần nội dung'], ['all', 'Tất cả hàng — gồm cả đề mục lớn (dòng tầng / phòng)'], ['head', 'Hàng tiêu đề cột']] },
            pop.key && { id: 'col', t: 'Cột' + (pop.label ? ' (' + pop.label + ')' : ''), unit: 'độ rộng của cột', value: pop.colCur, min: 40, on: pop.what !== 'row',
              scopes: [['one', 'Chỉ cột này'], ['all', 'Tất cả cột đang hiện'], ['text', 'Tất cả cột chữ (tên, thương hiệu, thông tin…)'], ['num', 'Tất cả cột số (giá, số lượng, %…)']] },
          ].filter(Boolean)}
          onApply={({ row, col }) => {
            if (row) {
              const { px, scope } = row
              if (scope === 'one') onRowHeight(pop.id, px, true)
              else {
                const base = sizeRef.current
                if (scope === 'head') { setHeadH(px); pushSize('Đổi chiều cao hàng tiêu đề', base, { ...base, headH: px || null }) }
                else {
                  const nrh = { ...base.rowH }; lines.forEach(l => { if (px) nrh[l.lineId] = px; else delete nrh[l.lineId] })
                  pushSize('Đổi chiều cao các hàng', base, { ...base, rowH: nrh, grpH: scope === 'all' ? (px || null) : base.grpH })
                  setRowH(nrh); lsSet('qs_rowh', JSON.stringify(nrh))
                  if (scope === 'all') setGrpH(px)
                }
              }
            }
            if (col) {
              const { px, scope } = col
              const grid = document.querySelector('.qs-tk-grid')
              const isNum = c => c.align === 'right' || c.align === 'center'
              const keys = scope === 'all' ? visibleCols.map(c => c.key)
                : scope === 'text' ? visibleCols.filter(c => !isNum(c)).map(c => c.key)
                  : scope === 'num' ? visibleCols.filter(isNum).map(c => c.key) : [pop.key]
              keys.forEach((k, i) => {
                const w = px || measureColW(grid, k)
                if (w) setColW(k, w, i === keys.length - 1)
              })
            }
          }}
          onClose={() => setPop(null)} />
      )}
      {visible && pop && pop.kind === 'flt' && (
        <ColFilterPop anchor={pop.anchor} colKey={pop.key} label={(columns.filter(c => c.key === pop.key)[0] || {}).label || pop.key}
          lines={nodeLines.filter(l => cellOk('boc', l, pop.key))} value={colFilter[pop.key]} sortKey={sort.key} freezeN={freezeN} act={A} onClose={() => setPop(null)} />
      )}
      {visible && pop && pop.kind === 'gach' && <GachPop anchor={pop.anchor} line={lineOf(pop.line.lineId) || pop.line} products={products} onApply={fl => { mutate.updateLine(pop.line.lineId, fl); toast('Đã quy đổi: ' + fl.soLuong + ' ' + fl.dvt) }} onClose={() => setPop(null)} />}
      {visible && pop && pop.kind === 'mau' && lineOf(pop.line.lineId) && (
        <ColorPalette line={lineOf(pop.line.lineId)} add={!!pop.add} onPick={(c, hang) => saveLineMau(pop.line.lineId, c, hang)} onClose={() => setPop(null)} />
      )}
      {visible && pop && pop.kind === 'mauAsk' && lineOf(pop.line.lineId) && (
        <MauAskPop ten={pop.ten} onPick={() => setPop({ kind: 'mau', line: pop.line, add: true })} onClose={() => setPop(null)} />
      )}
      {visible && pop && pop.kind === 'pick' && pop.line &&<LinePicker anchor={pop.anchor} line={pop.line} products={products} onClose={() => setPop(null)} />}
      {visible && pop && pop.kind === 'lnupd' && <LineUpdatePop anchor={pop.anchor} line={lineOf(pop.line.lineId) || pop.line} products={products} onClose={() => setPop(null)} />}
      {visible && pop && pop.kind === 'lnpick' && <LnPickPop anchor={pop.anchor} line={pop.line} onPick={v => mutate.updateLine(pop.line.lineId, { lnPct: v })} onClose={() => setPop(null)} />}
      {visible && coGiaMuc && pop && pop.kind === 'gia' && <PriceSyncModal ds={pop.ds} onClose={() => setPop(null)} />}
      {visible && pop && pop.kind === 'docs' && <DocsPopover anchor={pop.anchor} title={pop.line.ten} docs={pop.docs} onClose={() => setPop(null)} />}
      {visible && coHist && pop && pop.kind === 'recent' && (
        <RecentPop tab="boc" anchor={pop.anchor} lines={bocLines} onClose={() => setPop(null)}
          onGo={l => { if (l.nhom && l.nhom !== node) pickNode(l.nhom); flashTo(l.lineId, false) }}
          onPlus={l => { mutate.updateLine(l.lineId, { soLuong: (Number(l.soLuong) || 0) + 1 }); toast('+1 số lượng: ' + l.ten) }} />
      )}
      {visible && imgView && <ImgViewer src={imgView} onClose={() => setImgView('')} />}
      {visible && coInfo && xemSP && <ProductModal ctx="du-an" tab="boc" line={(lines || []).find(x => x.lineId === xemSP.lineId) || xemSP} products={products} onClose={() => setXemSP(null)}
        onOpenBoc={() => { setXemSP(null); navigate('boc') }} />}
      {bulkLines.length > 0 && (
        <BulkBar tab="boc" lines={bulkLines} floors={floorNames} sheetCo={sheetCo} act={A} onClear={clearSel} />
      )}
    </>
  )
}

