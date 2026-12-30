import { useCallback, useEffect, useLayoutEffect, useMemo, useRef, useState, useSyncExternalStore } from 'react'
import QsIcon from '../../common/QsIcon'
import { useMroot } from '../../common/Mroot'
import { MrootPortal } from '../../common/ModalHost'
import ProductEditModal from '../edit/ProductEditModal'
import ProductsPtMode from '../pt/index.jsx'
import { useQs } from '../../../state/QsData'
import { useQsStore, isAdminRole_, setState as setStore, getState } from '../../../state/store'
import { useQsCan, denyQs, lineTab } from '../../../state/qsAccess'
import { isAbort } from '../../../api/http'
import * as api from '../../../api/qsApi'
import { imgUrl } from '../../../api/files'
import ImgViewer from '../../common/ImgViewer'
import { money, qbNorm_, spNorm_ } from '../../../lib/format.js'
import { nodeName } from '../../../lib/tree.js'
import { csMyCols_, csMyOn_, csMyApply_, csMyKey_, csQuickLabel_, csPresetCols_, csWant_, csPresetList_, csPresetKeys_ } from '../../../lib/columns.js'
import { ctSyncTemplate_, ptTemplateNew_ } from '../../../lib/phantho.js'
import { useSpecs } from '../../breakdown/catalog/useSpecs'
import { useComboCache, loadCombo } from '../../breakdown/catalog/comboCache'
import ProjPanel from './ProjPanel'
import ProductInfo from '../../breakdown/ProductInfo'
import { lineProd_ } from '../../../lib/productFields.js'
import { placeCfg, cutRows, viewRow } from '../../../lib/dezonPlace.js'
import SpTable from './SpTable'
import SpCards from './SpCards'
import { useFitLevel } from '../../common/useFitLevel'
import SpModal, { MultiProjPop } from './SpModal'
import { CatPop, FilterPop, PresetPop, BulkEditPop, MorePop, CopyMenu, ColMenu, OverPop } from './SpPops'
import { useSpUi, getU, setU, setPer, clearSel } from './spStore'
import { spPickOpen_, spOpenPatch_, spOpenNode_, spOpenQ_, spLocatePlan_, scrollToElInWrap_ } from './spOpen'
import { useSpItems, spDeny, spLockItem, spHideCol, spLockCol, spCardDl, spGiaHid } from './spItems'
import {
  lsJson, lsSet, spKey_, spPanelHidden_, foldCols_, foldColsToggle_, spNganhCur_, spPTMode_, spAllCols_, spSkuMap_, spSkuCount_,
  spColsNg_, spColScope_, spColsLoad_, spCfgLoad_, spCfgSave_, spQuickLoad_, spCustoms_, spOrder_, spColOn_, SP_PRICE_COLS, spColList_, spVisCols_, SP_COL_CB, spColset_, spMoveCol_,
  SP_PER, spPageNums_, spNodeCount_, spScopeProducts_, SP_FLT_EMPTY, spFltCount_, spAnyFilter_, spSortNext_,
  spDataList_, spFltAllow_, spVarGroups2_, spNhomBienThe_, spPageRows_, spSelProds_, spBulkFields_, spLabel2Col_, spColsCoData_, spTrungSet_, spTrungK_, spTrungCo_, spDistinctVals_,
} from './spModel'
import {
  spFav, spFavBulk, spDuyet, spDuyetBulk, undoSubscribe, undoGet, spUndo_, spExportXlsx, spAddManyToProject_, spAddToProject,
  spBulkApply, spBulkDelete, spBulkRequest, spDelete, spLoadPerm_,
} from './spActions'
import './list.css'
import { qsConfirm } from '../../common/dialogs'

let selSeq = 0   // thứ tự tick sản phẩm (U.sel[k] = số này)

/* Tab Danh sách sản phẩm (renderSanpham và các hàm sp* của PUB/sanpham.js:1-1130, 1488-1848):
   panel trái "Sản phẩm trong dự án", thanh công cụ (tìm, tab trạng thái duyệt, hạng mục, Hoàn tác, Edit, Bộ lọc, Tải Excel,
   Thêm sản phẩm), hàng chọn cột, bảng (cột theo ngành, biến thể, combo, sửa nhanh), phân trang, thanh chọn nhiều, modal chi tiết.
   Hạng mục của bảng = node trong spStore (S._spFilters.node), chọn ở đây thì đồng bộ hmNode (hmSet_ 'sp'); 3.1 Phần thô hiện products/pt (3B). */
/* Biểu tượng nút thao tác trên băng: cùng bộ nét mảnh (kiểu Lucide), 16px, nét 2 */
const UNDO_IC = <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true"><path d="M3 7v6h6" /><path d="M21 17a9 9 0 0 0-9-9 9 9 0 0 0-6 2.3L3 13" /></svg>
const EDIT_IC = <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true"><path d="M12 20h9" /><path d="M16.38 3.62a2.12 2.12 0 0 1 3 3L7.37 18.64a2 2 0 0 1-.86.5l-3.51 1 1-3.51a2 2 0 0 1 .5-.86z" /></svg>
const DONE_IC = <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.4" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true"><path d="M20 6 9 17l-5-5" /></svg>
const XLS_IC = <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true"><path d="M12 15V3" /><path d="m7 10 5 5 5-5" /><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4" /></svg>
const NEXT_IC = <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><path d="M9 18l6-6-6-6" /></svg>
/* Chế độ xem: Lưới thẻ · Bảng (mặc định) · Danh sách, cùng thứ tự với Danh sách dự án — nhớ trong máy (qs_splayout) */
const LAYOUTS = [
  ['grid', 'Lưới', <svg key="g" width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><rect x="3" y="3" width="7" height="7" rx="1.5" /><rect x="14" y="3" width="7" height="7" rx="1.5" /><rect x="3" y="14" width="7" height="7" rx="1.5" /><rect x="14" y="14" width="7" height="7" rx="1.5" /></svg>],
  ['table', 'Bảng', <svg key="t" width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><rect x="3" y="4" width="18" height="16" rx="2" /><path d="M3 10h18M3 15h18M9 10v10" /></svg>],
  ['list', 'Danh sách', <QsIcon key="l" name="list" size={15} />],
]
const FILTER_IC = <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><path d="M3 4h18l-7 8.5V19l-4 2v-8.5z" /></svg>
const SEARCH_IC = <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><circle cx="11" cy="11" r="8" /><path d="m21 21-4.3-4.3" /></svg>

export default function ProductList() {
  const qs = useQs()
  const { products, cur, lines, congTac, setHmNode, toast, confirm, navigate, consumeIntent } = qs
  const visible = qs.panelVisible('sanpham')
  /* Panel luôn mount: tab đang ẩn thì các phép tính trên danh mục (lọc, nhóm biến thể, đếm trùng...) giữ bản cũ, không chạy lại
     mỗi lần danh mục đổi (vẽ từ bản đệm rồi đồng bộ = 2 lần 4000+ SP); hiện tab thì tính theo danh mục mới nhất ngay lần vẽ đó */
  /* Mức nhà cung cấp Dezon ở nơi "Danh sách sản phẩm" (chia sẻ Dezon, dezonNoi, lib/dezonPlace.js): dòng kho chung mức Ẩn bỏ khỏi
     danh sách và bộ đếm, mức Không giá hiện bản đã ẩn giá. Chỉ là cách hiện; tra cứu, biến thể vẫn dùng products đủ */
  const dzNoi = useQsStore(s => s.dezonNoi)
  const dzCfg = useMemo(() => placeCfg(dzNoi, 'sanpham'), [dzNoi])
  const prodShown = useMemo(() => cutRows(products, dzCfg), [products, dzCfg])
  const prodRef = useRef(prodShown)
  if (visible) prodRef.current = prodShown
  const productsV = prodRef.current
  const seq = useQsStore(s => (s.visSeq && s.visSeq.sanpham) || 0)
  const me = useQsStore(s => s.me)
  // danh mục đã nạp xong (kể cả đồng bộ sau khi vẽ từ bản đệm): ý định mở SP chỉ kết luận "không thấy" sau mốc này
  const boot = useQsStore(s => s.boot)
  const spReady = useQsStore(s => s.boot === 'ready' && !s.syncing)
  const sessKey = useQsStore(s => s.key)
  const U = useSpUi()
  const { specs, error: specErr } = useSpecs()
  const combo = useComboCache()
  const undoSt = useSyncExternalStore(undoSubscribe, undoGet, undoGet)
  const mroot = useMroot()

  const node = U.node || ''
  const PT = spPTMode_(node)
  const ng = spNganhCur_(node)
  const ngCols = spColsNg_(ng)
  const sc = spColScope_(node)
  const isAdmin = isAdminRole_(me)
  /* Phân quyền N21: QS > Danh sách sản phẩm > Thêm / Sửa / Xoá / Xuất (cùng quyền sửa cũ /product-permissions); duyệt SP theo M14.6 */
  const qsCan = useQsCan()
  const canEdit = (U.perm ? !!U.perm.edit : true) && qsCan('sanpham', 'edit')
  /* Mục nhỏ bị bỏ quyền (spItems.js): cột, khối, giá; qSig đổi khi quyền đổi */
  const qSig = useSpItems()
  const hidePanel = spDeny('projPanel'), hideInfo = spDeny('productInfo'), hideFlt = spDeny('filter'), hideBt = spDeny('variants'), hideCb = spDeny('combo')
  const quickOk = canEdit && !spDeny('quickEdit')
  const canAdd = qsCan('sanpham', 'create'), canDel = qsCan('sanpham', 'delete'), canX = qsCan('sanpham', 'export')
  // Duyệt SẢN PHẨM theo phân cấp (M14.6): chỉ khi /product-approval-rights cho phép; chưa tải / lỗi = không được (fail closed)
  const canDuyet = !!(U.perm && U.perm.duyetSp)

  const [panelHidden, setPanelHidden] = useState(spPanelHidden_)
  const [folded, setFolded] = useState(foldCols_)
  const [pop, setPop] = useState(null)          // {kind, anchor, p?}
  const [ppInfo, setPpInfo] = useState(null)   // {lineId, p}: SP đang xem ở cột Thông tin sản phẩm (bấm từ panel trái)
  const [multiP, setMultiP] = useState(null)   // sản phẩm đang mở bảng Ghi danh vào nhiều dự án
  const [dlg, setDlg] = useState(null)          // {kind: 'detail' | 'edit', p, mode?: 'edit' | 'copy' | 'variant' | 'nbt'}
  const [hitSp, setHitSp] = useState(null)      // {key, seq}: dòng / thẻ được highlight khi nhảy từ Dezbot
  const hitTimer = useRef(null)
  const scrolledSeq = useRef(0)
  useEffect(() => () => { if (hitTimer.current) clearTimeout(hitTimer.current) }, [])
  const [xlsBusy, setXlsBusy] = useState(false)
  const [dragOn, setDragOn] = useState(false)
  const [wrapW, setWrapW] = useState(0)
  const [layout, setLayoutSt] = useState(() => { const v = lsJson('qs_splayout', 'table'); return LAYOUTS.some(l => l[0] === v) ? v : 'table' })
  const setLayout = v => { setLayoutSt(v); lsSet('qs_splayout', JSON.stringify(v)) }
  /* Gộp biến thể (mặc định bật): các SP cùng nhóm biến thể / cùng mã thành 1 dòng có chip "Biến thể N"; tắt = mỗi SP 1 dòng. Nhớ trong máy (qs_spgroup) */
  const [gopBT0, setGopBTSt] = useState(() => lsJson('qs_spgroup', true) !== false)
  const gopBT = gopBT0 && !hideBt
  const setGopBT = v => { setGopBTSt(v); lsSet('qs_spgroup', JSON.stringify(v)); setU({ page: 1 }) }
  /* Thanh công cụ luôn 1 dòng; thiếu chỗ thì gọn dần (data-fit, list.css): 1 = nút thao tác chỉ còn biểu tượng, 2 = nút chế độ xem
     chỉ còn biểu tượng, 3 = cho xuống dòng */
  const tbRef = useRef(null)
  // Phần thô (3.1): ô .qspl-toolbar của băng để pt/index.jsx vẽ băng công tác vào (portal), cũng là tbRef cho useFitLevel
  const [ptTb, setPtTb] = useState(null)
  const ptTbRef = useCallback(el => { tbRef.current = el; setPtTb(el) }, [])
  const [ptDock, setPtDock] = useState(false)   // Bộ lọc / Chọn nhanh cột của pt/index.jsx đang mở -> has-dock
  /* Nút bộ cột (như Bóc tách): mở cùng lúc bảng Chọn nhanh cột + dải chip cột; đóng một bên là đóng cả hai.
     stripByPreset = dải chip do nút bộ cột mở (trước đó đang đóng) -> đóng bảng thì gập dải lại */
  const stripByPreset = useRef(false)
  useFitLevel(tbRef, 3, '.qspl-mod', [PT, layout, U.edit])
  const dragList = useRef(null)
  const ghost = useRef(null)
  const wsRef = useRef(null)
  const pendingOpen = useRef(null)

  /* ---------- Quyền sửa / duyệt: tải lại mỗi lần vào tab (renderSanpham -> spLoadPerm_) ---------- */
  useEffect(() => {
    if (!visible) return undefined
    const ctl = new AbortController()
    spLoadPerm_(ctl.signal).then(perm => setU({ perm }), e => { if (!isAbort(e)) setU({ perm: { edit: true, duyet: true, duyetSp: false, giaoDuyet: false } }) })
    return () => ctl.abort()
  }, [visible, seq])

  /* ---------- Cột ---------- */
  const hmLoai = U.f.hangMuc || ''   // lọc "Hạng mục SP": dải chip chỉ còn thông số của loại đó
  const hmLoai0 = hmLoai && (hideFlt || spHideCol('hang_muc')) ? '' : hmLoai
  const allCols = useMemo(() => spAllCols_(node, specs, hmLoai0), [node, specs, hmLoai0])
  // eslint-disable-next-line react-hooks/exhaustive-deps
  const cols = useMemo(() => allCols.filter(c => !spHideCol(c.k)), [allCols, qSig])
  const colOn = (U.colSc === sc && U.colOn) ? U.colOn : spColsLoad_(ngCols, sc)
  const savedOrder = U.order != null ? U.order : spCfgLoad_().order
  const w = U.w != null ? U.w : spCfgLoad_().w
  // thứ tự giữ cả cột bị bỏ quyền: được cấp lại thì hiện đúng chỗ cũ
  const order = useMemo(() => spOrder_(savedOrder, allCols), [savedOrder, allCols])
  const colList = useMemo(() => spColList_(cols, order), [cols, order])
  const visCols = useMemo(() => spVisCols_(cols, order, colOn), [cols, order, colOn])
  const tab = useMemo(() => spColset_(colList, ngCols), [colList, ngCols])

  /* đổi hạng mục (spColsSync_): nạp bộ cột đã lưu của hạng mục đó; đang Edit thì vẫn bật hết cột nhập được */
  useEffect(() => {
    const u = getU()
    if (u.colSc === sc && u.colOn) return
    let on = spColsLoad_(ngCols, sc), bak = null
    if (u.edit) { bak = on; on = { ...on, thumb: 1 }; cols.forEach(c => { if (c.e && !spLockCol(c.k)) on[c.k] = 1 }) }
    setU({ colSc: sc, colOn: on, colBak: bak, order: null, w: null })
  }, [sc, ngCols, cols])

  /* Đăng nhập: bật bộ cột "Của tôi" của tài khoản, chưa lưu thì Mặc định (csMyApplyAll_ trong onAuthed_, app.js:2476).
     Lúc đó chưa lọc hạng mục nên bộ cột là của mọi ngành, lưu vào khoá đèn ('on'). */
  const username = (me && me.username) || ''
  useEffect(() => {
    if (!username || getU().colUser === username) return
    if (!specs && !specErr) return     // chờ thông số ngành: thứ tự cột lưu dưới đây phải có đủ cột mọi ngành như bản gốc
    const all = spAllCols_('', specs)
    const ordAll = spOrder_(spCfgLoad_().order, all)
    const t = spColset_(spColList_(all, ordAll), 'den')
    const mine = csMyCols_(t, me.uiPrefs, lsJson(csMyKey_('sp', username), null))
    const m = csMyApply_(t, mine)
    const on = { ...spColsLoad_('den') }
    t.keys().forEach(k => { on[k] = !!m[k] })
    // COLSET.sp.set -> spSaveCols_ lưu S._spOrder = thứ tự gộp mọi ngành (spOrder_ lúc chưa lọc), không phải bản đã lưu (có thể null).
    // Tải thông số ngành lỗi thì thứ tự gộp thiếu cột ngành: giữ bản đã lưu, không ghi đè bằng bản thiếu
    spCfgSave_(specs ? ordAll : spCfgLoad_().order, spCfgLoad_().w, 'den', on)
    // bộ trên chỉ là dự phòng của hạng mục chưa lưu cột riêng (spColsLoad_): nạp lại cột của hạng mục đang xem
    const u = getU(), sc0 = spColScope_(u.node)
    setU(u.colSc === sc0 ? { colUser: username, colOn: spColsLoad_(spColsNg_(spNganhCur_(u.node)), sc0), colBak: null } : { colUser: username })
  // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [username, specs, specErr])

  function saveCols(patch) {
    const u = getU()
    const next = {
      colOn: patch.colOn || colOn, order: patch.order || order, w: patch.w || w,
    }
    setU({ colSc: sc, ...patch })
    // đang Edit (bật hết cột) -> lưu bộ cột thật của người dùng
    spCfgSave_(next.order, next.w, ngCols, (u.edit && u.colBak) || next.colOn, sc)
  }
  function colSet(m) {
    const on = { ...colOn }
    tab.keys().forEach(k => { on[k] = !!m[k] })
    saveCols({ colOn: on })
  }
  function colToggle(k) {
    if (k === 'ten' || k === 'stt') return
    saveCols({ colOn: { ...colOn, [k]: !colOn[k] } })
  }
  function colAll(on) {
    const m = { ...colOn }
    colList.forEach(c => { if (c.k !== 'ten' && c.k !== 'stt') m[c.k] = !!on })
    saveCols({ colOn: m })
  }
  /* Tìm trường trong dải chip cột (gõ không dấu); Hiện / Ẩn các cột khớp một lần */
  const [colQ, setColQ] = useState('')
  const colKhop_ = c => { const w = qbNorm_(colQ).trim().split(/\s+/).filter(Boolean); const t = qbNorm_(c.label); return w.every(x => t.indexOf(x) >= 0) }
  function colSetMany(ks, on) { const m = { ...colOn }; ks.forEach(k => { m[k] = !!on }); saveCols({ colOn: m }) }
  function colCoBan() { const m = {}; SP_COL_CB.forEach(k => { m[k] = 1 }); colSet(m) }

  /* Bộ cột "Của tôi" (csMyCols_ / csMySave_ / csMyClear_, app.js:1696-1731) */
  const mine = csMyCols_(tab, me && me.uiPrefs, lsJson(csMyKey_('sp', username), null))
  const onMap = useMemo(() => { const m = {}; tab.keys().forEach(k => { m[k] = spColOn_(colOn, k) }); return m }, [tab, colOn])
  const mineOn = csMyOn_(tab, mine, onMap)
  const quick = csQuickLabel_(tab, onMap, mine)
  /* Bộ tự đặt tên chỉ thuộc hạng mục lúc tạo (c.node = khoá hạng mục); bộ cũ chưa có node coi như của "Tất cả hạng mục" */
  const cuKey = 'qs_spcols_custom_' + String(username || '').toLowerCase()
  const [customsAll, setCustomsAll] = useState(() => spCustoms_(lsJson(cuKey, [])))
  useEffect(() => { setCustomsAll(spCustoms_(lsJson(cuKey, []))) }, [cuKey])
  const customs = useMemo(() => (customsAll || []).filter(c => (c.node || '*') === sc), [customsAll, sc])
  // bản để vẽ: bỏ cột không được xem; bản lưu giữ nguyên
  // eslint-disable-next-line react-hooks/exhaustive-deps
  const customsV = useMemo(() => customs.map(c => ({ ...c, keys: (c.keys || []).filter(k => !spHideCol(k)) })), [customs, qSig])
  const keepHidden_ = old => (Array.isArray(old) ? old : []).filter(k => spHideCol(k))   // cột bị bỏ quyền của bộ cũ: giữ khi lưu đè
  const saveCustoms = list => {
    const all = (customsAll || []).filter(c => (c.node || '*') !== sc).concat(list.map(c => ({ ...c, node: sc })))
    setCustomsAll(all); lsSet(cuKey, JSON.stringify(all))
  }
  async function customNew() {
    const r = await qs.ask({ title: 'Lưu bộ cột mới', ok: 'Lưu', fields: [{ key: 'ten', label: 'Tên bộ cột *', placeholder: 'VD: Báo giá nhanh' }] })
    // hộp nhập 1 ô trả về chuỗi (nhiều ô mới trả {key: giá trị}, common/InputDialog)
    const ten = String((r && typeof r === 'object' ? r.ten : r) || '').trim()
    if (!ten) return false
    const keys = tab.keys().filter(k => onMap[k])
    saveCustoms([...customs.filter(c => c.name !== ten), { name: ten, keys }])
    toast('Đã lưu bộ cột "' + ten + '" (' + keys.length + ' cột) cho ' + catLabel)
    return true
  }
  /* Nút nhanh (1)(2) trên băng: gán 1 bộ cột vào mỗi ô ở chế độ sửa của khung Chọn nhanh cột; bấm nút = áp bộ đó.
     id bộ: 'mine' | mã bộ dựng sẵn | 'u:' + tên bộ tự đặt. Lưu trong máy theo tài khoản và hạng mục (qs_spcols_quick_<user>) */
  const qkKey = 'qs_spcols_quick_' + String(username || '').toLowerCase()
  const [quickAll, setQuickAll] = useState(() => spQuickLoad_(qkKey))
  useEffect(() => { setQuickAll(spQuickLoad_(qkKey)) }, [qkKey])
  const quickSlots = quickAll[sc] || [null, null]
  function setQuickSlot(i, id) {
    const n = [0, 1].map(j => (j === i ? id : (quickSlots[j] === id && id ? null : quickSlots[j] || null)))
    const all = { ...quickAll, [sc]: n }
    setQuickAll(all); lsSet(qkKey, JSON.stringify(all))
  }
  function quickPreset(id) {
    if (!id) return null
    if (id === 'mine') return mine ? { name: 'Của tôi', map: csMyApply_(tab, mine) } : null
    if (id.indexOf('u:') === 0) { const c = customs.find(x => x.name === id.slice(2)); return c ? { name: c.name, map: csWant_(tab, c.keys) } : null }
    const ps = csPresetList_(tab).find(x => x[0] === id && id !== 'all')
    return ps ? { name: ps[1], map: csPresetCols_(tab, id) || csWant_(tab, csPresetKeys_(tab, ps)) } : null
  }
  const quickOn = m => tab.keys().every(k => !!onMap[k] === !!m[k])
  const [presetCur, setPresetCur] = useState(null)   // id bộ vừa bấm: khung Chọn nhanh cột chỉ đánh dấu 1 bộ khi nhiều bộ trùng cột
  /* Chế độ sửa của dải chip (như Bóc tách ColsStrip): bật / tắt chip (bảng đổi ngay) rồi Tạo mới / Lưu đè / Huỷ (trả cột cũ).
     stripEdit = {from: tên bộ đang sửa | null, snap: cột lúc bắt đầu} */
  const [stripEdit, setStripEdit] = useState(null)
  const [overAt, setOverAt] = useState(null)
  /* Mở khung Chọn nhanh cột bên trái (nếu đang đóng), neo vào nút bộ cột trên băng */
  const showPresetDock = () => setPop(p => (p && p.kind === 'preset' ? p : { kind: 'preset', anchor: document.querySelector('.qspl-presetbtn') }))
  function startStripEdit(from) {
    if (foldCols_()) setFolded(foldColsToggle_())
    showPresetDock()
    setStripEdit(se => ({ from: from || null, snap: se ? se.snap : colOn }))
  }
  function cancelStripEdit() { if (stripEdit) saveCols({ colOn: stripEdit.snap }); setStripEdit(null) }
  /* Tạo mới xong: bộ mới hiện ngay trong khung Chọn nhanh cột bên trái (mở khung nếu đang đóng) */
  async function stripSaveNew() { if (await customNew()) { setStripEdit(null); showPresetDock() } }
  async function stripSaveOver(name) {
    if (!name) { await mineSave(null, true); setStripEdit(null); return }
    const keys = tab.keys().filter(k => onMap[k])
    saveCustoms(customs.map(c => (c.name === name ? { name, keys: keys.concat(keepHidden_(c.keys)) } : c)))
    toast('Đã lưu đè bộ cột "' + name + '" (' + keys.length + ' cột)')
    setStripEdit(null)
  }
  async function customDel(name) {
    if (!await confirm('Xoá bộ cột "' + name + '"?')) return
    saveCustoms(customs.filter(c => c.name !== name))
  }
  /* Lưu bộ "Của tôi" = cột đang hiện, hoặc keysIn (đặt 1 bộ làm mặc định); keep = giữ khung Chọn nhanh cột mở */
  async function mineSave(keysIn, keep) {
    const keys = Array.isArray(keysIn) ? keysIn : tab.keys().filter(k => onMap[k])
    const cu = (me && me.uiPrefs && me.uiPrefs[tab.pref]) || lsJson(csMyKey_('sp', username), null)
    const luu = keys.concat(keepHidden_(cu).filter(k => keys.indexOf(k) < 0))
    lsSet(csMyKey_('sp', username), JSON.stringify(luu))
    if (!keep) setPop(null)
    try {
      const r = await api.setMyPref(tab.pref, luu)
      const m0 = getState().me
      if (m0) setStore({ me: { ...m0, uiPrefs: (r && r.uiPrefs) || { ...(m0.uiPrefs || {}), [tab.pref]: luu } } })
      toast('Đã lưu ' + keys.length + ' cột làm mặc định của tài khoản ' + username)
    } catch (e) { toast('Đã lưu trên máy này. Lưu theo tài khoản lỗi: ' + ((e && e.message) || e)) }
  }
  async function mineClear() {
    setPop(null)
    if (!await confirm('Xoá bộ cột "Của tôi" của bảng ' + tab.ten + '? Lần sau đăng nhập sẽ dùng bộ Mặc định.')) return
    lsSet(csMyKey_('sp', username), null)
    const m0 = getState().me
    try {
      const r = await api.setMyPref(tab.pref, null)
      if (m0) setStore({ me: { ...m0, uiPrefs: (r && r.uiPrefs) || {} } })
    } catch (e) {
      if (m0 && m0.uiPrefs) { const up = { ...m0.uiPrefs }; delete up[tab.pref]; setStore({ me: { ...m0, uiPrefs: up } }) }
      toast('Lỗi xoá bộ cột theo tài khoản: ' + ((e && e.message) || e))
      return
    }
    toast('Đã xoá bộ cột của tôi')
  }

  /* ---------- Dữ liệu ---------- */
  /* lọc / sắp xếp / tìm theo cột bị bỏ quyền: bỏ qua (lựa chọn đã lưu giữ nguyên) */
  // eslint-disable-next-line react-hooks/exhaustive-deps
  const f = useMemo(() => spFltAllow_({ ...U.f, node }, hideFlt), [U.f, node, hideFlt, qSig])
  const viewU = spDeny('duyet') && (U.view === 'chua' || U.view === 'da') ? 'all' : U.view
  // eslint-disable-next-line react-hooks/exhaustive-deps
  const sortU = useMemo(() => (U.sort.k && spHideCol(U.sort.k) ? { k: '', dir: 'asc' } : U.sort), [U.sort, qSig])
  // eslint-disable-next-line react-hooks/exhaustive-deps
  const anTim = useMemo(() => ({ ma: spHideCol('ma_sp'), th: spHideCol('thuong_hieu'), ncc: spHideCol('nha_cung_cap') }), [qSig])
  const full = useMemo(() => (PT ? [] : spDataList_(productsV, U.q, f, viewU, sortU, cols, anTim)), [PT, productsV, U.q, f, viewU, sortU, cols, anTim])
  const fullKeys = useMemo(() => { const m = {}; full.forEach(p => { m[spKey_(p)] = 1 }); return m }, [full])
  /* dòng đã tick mà lọc / tìm làm khuất thì bỏ chọn (spFilter) */
  useEffect(() => {
    if (PT) return
    const bo = Object.keys(U.sel).filter(k => !fullKeys[k])
    if (bo.length) setU(s => { const sel = { ...s.sel }; bo.forEach(k => { delete sel[k] }); return { sel } })
  }, [PT, fullKeys, U.sel])

  // xem trùng / tắt Gộp biến thể: mỗi bản 1 dòng riêng (xem trùng: để tick xoá bản dư)
  const groups = useMemo(() => (viewU === 'trung' || !gopBT ? full.map(p => ({ key: '', head: p, kids: [] })) : spVarGroups2_(full)), [full, viewU, gopBT])
  const cbData = {}
  Object.keys(U.cbOpen).forEach(k => { const c = combo[k]; if (c && c.list) cbData[k] = c.list; else if (c && c.error) cbData[k] = { err: c.error } })
  const pr = spPageRows_(groups, U.page, U.per, U.btOpen, hideCb ? {} : U.cbOpen, cbData)
  /* Xem ảnh lớn từ bảng / thẻ: bấm ảnh 1 SP -> lướt ←/→ liên tục qua mọi ảnh của các SP trên trang (chú thích tên · mã) */
  const [xemAnh, setXemAnh] = useState('')
  const anhTrang = useMemo(() => {
    const g = [], cap = [], dau = {}
    pr.rows.forEach(r => {
      const p = r.p; if (!p || (r.m && (r.m.k === 'note' || r.m.k === 'sum'))) return
      const ds = String(p.anhTatCa || p.hinhAnh || '').split('\n').map(x => x.trim()).filter(Boolean)
      ds.forEach((x, i) => {
        if (!i) dau[spKey_(p)] = g.length   // ảnh đầu của SP: chỗ mở khi bấm ảnh SP đó
        g.push(imgUrl(x)); cap.push((p.ten || '') + (p.ma && !spHideCol('ma_sp') ? ' · ' + p.ma : '') + (ds.length > 1 ? ' (ảnh ' + (i + 1) + '/' + ds.length + ')' : ''))
      })
    })
    return { g, cap, dau }
  }, [pr.rows])
  useEffect(() => { if (!PT && pr.cur !== U.page) setU({ page: pr.cur }) }, [PT, pr.cur, U.page])
  useEffect(() => { Object.keys(U.cbOpen).forEach(k => { if (!combo[k]) loadCombo(k) }) }, [U.cbOpen, combo])

  const skuMap = useMemo(() => spSkuMap_(productsV), [productsV])
  const scope = useMemo(() => spScopeProducts_(productsV, node), [productsV, node])
  /* Tất cả hạng mục: danh sách chọn cột chỉ còn cột đang bật hoặc có dữ liệu ở các SP đang hiện (phiếu IT #13), không trộn cột mọi ngành */
  /* Cột có dữ liệu: tính theo full + bộ khoá cột (colList, visCols đổi đối tượng mỗi lần vẽ do order / colOn); tab ẩn thì hoãn,
     giữ bản cũ; hiện lại mà full / bộ cột không đổi thì không tính lại */
  const genKey = useMemo(() => colList.filter(c => c.kind === 'gen').map(c => c.k).join(), [colList])
  const coRef = useRef({})
  const coData = useMemo(() => {
    const o = coRef.current
    if (node || U.edit || !visible || (o.full === full && o.key === genKey)) return o.v || null
    const v = spColsCoData_(full, colList)
    coRef.current = { full, key: genKey, v }
    return v
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [node, U.edit, visible, full, genKey])
  const stripCols = useMemo(() => (node || U.edit || !coData ? colList
    : colList.filter(c => c.kind !== 'gen' || visCols.indexOf(c) >= 0 || coData[c.k])), [node, U.edit, colList, visCols, coData])
  const ptCount = useMemo(() => ctSyncTemplate_(ptTemplateNew_(), congTac).tpl.filter(s => !s.an).reduce((a, s) => a + (s.items || []).length, 0), [congTac])
  const nodeCount = code => (code === '3.1' ? ptCount : spNodeCount_(productsV, code))

  const selKeys = Object.keys(U.sel)
  const nSel = selKeys.length
  const selProds = () => spSelProds_(U.sel, pr.rows, full)
  const selNhom = () => {
    const ds = [], da = {}
    selProds().forEach(p => spNhomBienThe_(products, p).forEach(x => { const k = spKey_(x); if (k && !da[k]) { da[k] = 1; ds.push(x) } }))
    return ds
  }

  /* Rời tab (link dự án, thông báo chuyển tab): đóng hộp Thông tin sản phẩm để không phủ lên tab khác; hộp Sửa giữ nguyên để không mất chữ đang gõ */
  useEffect(() => {
    if (!visible && dlg && dlg.kind === 'detail') setDlg(null)
  // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [visible])

  /* ---------- Ý định từ link thẻ Lark / thông báo (qsLink, NotificationBell) ----------
     {spId, spMa}: mở hộp Thông tin sản phẩm của đúng SP (id), lọc bảng về hạng mục của SP + ô tìm = mã để thấy dòng;
     {spMa}: link cũ chỉ có mã, tìm mọi hạng mục (1 SP -> mở, trùng mã -> liệt kê); {spSearch, allNodes}: tìm nhà cung ứng ở
     mọi hạng mục; {spSearch, openFirst}: thông báo cũ, tìm mã rồi mở. Chỉ kết luận sau khi danh mục nạp xong (boot + đồng bộ),
     danh mục = sản phẩm còn trong công ty đang xem và được xem. {spSearch} trơn: chỉ gõ vào ô tìm như cũ */
  useEffect(() => {
    if (!visible) return
    const it = consumeIntent('sanpham')
    if (!it) return
    if (it.locateSp) {
      pendingOpen.current = { ...it, key: sessKey }
    } else if (it.spId || it.spMa || (it.spSearch && (it.openFirst || it.allNodes))) {
      pendingOpen.current = { ...it, key: sessKey }
      if (U.q) setU({ q: '' })
    } else if (it.spSearch) setU({ q: String(it.spSearch), page: 1 })
  // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [visible, seq])
  useEffect(() => {
    const it = pendingOpen.current
    if (!it) return
    if (!visible || it.key !== sessKey) { pendingOpen.current = null; return }
    const nhan = String(it.spMa || it.spSearch || '')
    if (boot === 'error') { pendingOpen.current = null; toast('Chưa tải được danh mục sản phẩm nên chưa mở được ' + (nhan || 'sản phẩm') + '. Tải lại trang rồi thử lại'); return }
    if (!spReady) {
      if (it.locateSp) return
      /* Đang vẽ từ bản đệm (boot xong, còn đồng bộ): SP có đúng 1 bản trong đệm thì mở hộp ngay (chỉ xem: ghi đang bị khoá);
         ý định vẫn chờ, đồng bộ xong thì xét lại trên danh mục mới (openIntent: còn -> hộp theo bản mới, không còn -> đóng + báo) */
      if (boot === 'ready' && !it.early && (it.spId || it.spMa) && !hideInfo) {
        const r = spPickOpen_(products, { spId: it.spId, spMa: it.spMa })
        if (r.kind === 'one') {
          const u0 = getU()   // trạng thái bảng trước khi mở sớm: SP không còn trong danh mục mới thì trả lại
          pendingOpen.current = { ...it, early: true, u0: { node: u0.node, q: u0.q, view: u0.view, page: u0.page, sel: u0.sel, btOpen: u0.btOpen, f: u0.f } }
          setU(u => ({ ...spOpenPatch_([r.p], spOpenNode_(r.p), spOpenQ_(r.p, anTim.ma), u.btOpen), f: SP_FLT_EMPTY() }))
          setDlg({ kind: 'detail', p: r.p, early: true })
        }
      }
      return
    }
    pendingOpen.current = null
    if (it.locateSp) locateIntent(it)
    else openIntent(it, nhan)
  })
  function locateIntent(it) {
    let p = it.spKey ? prodShown.find(x => spKey_(x) === it.spKey) : null
    if (!p && (it.spId || it.spMa)) {
      const r = spPickOpen_(prodShown, { spId: it.spId, spMa: it.spMa })
      if (r.kind === 'one') p = r.p
    }
    if (!p) { toast('Không tìm thấy sản phẩm trong Danh sách sản phẩm'); return }
    const u0 = getU()
    const plan = spLocatePlan_(
      prodShown,
      p,
      { node: u0.node || '', q: u0.q, view: viewU, f: u0.f, sort: sortU, per: u0.per, btOpen: u0.btOpen },
      {
        gopBT,
        hideFlt,
        anTim,
        colsOf: (nd, hm) => spAllCols_(nd, specs, hm && (hideFlt || spHideCol('hang_muc')) ? '' : hm).filter(c => !spHideCol(c.k)),
      },
    )
    if (!plan) { toast('Không tìm thấy sản phẩm trong Danh sách sản phẩm'); return }
    if (dlg && dlg.kind === 'detail') setDlg(null)
    if (plan.nodeChanged) setHmNode(plan.node, 'sp')
    setU({ node: plan.node, q: plan.q, view: plan.view, f: plan.f, page: plan.page, btOpen: plan.btOpen })
    const hSeq = it.seq || Date.now()
    setHitSp({ key: plan.key, seq: hSeq })
    if (hitTimer.current) clearTimeout(hitTimer.current)
    hitTimer.current = setTimeout(() => setHitSp(curH => (curH && curH.seq === hSeq ? null : curH)), 4000)
  }
  function openIntent(it, nhan) {
    // hộp mở sớm từ bản đệm: SP không còn đúng 1 bản trong danh mục mới thì đóng trước khi báo; người dùng đã tự đóng thì không mở lại
    const early = !!it.early, dongSom = early && !(dlg && dlg.kind === 'detail')
    if (early && dlg && dlg.kind === 'detail') setDlg(null)
    const ds = products || []
    if (it.allNodes && !it.spId && !it.spMa) {
      /* Nhà cung ứng mới của báo cáo Lark tính theo thương hiệu: lọc đúng thương hiệu (ô tìm khớp cả tên / NCC nên lẫn hãng khác);
         cột Thương hiệu bị bỏ quyền thì bộ lọc thương hiệu không chạy -> tìm chữ như cũ */
      if (!anTim.th && !hideFlt && nhan) {
        setU(u => ({ ...spOpenPatch_([], '', '', u.btOpen), f: { ...SP_FLT_EMPTY(), brand: nhan } }))
        const k = spNorm_(nhan)
        if (!ds.some(p => spNorm_(p.thuongHieu) === k)) toast('Không có sản phẩm nào của ' + nhan + ' trong công ty đang xem')
        return
      }
      setU(u => ({ ...spOpenPatch_([], '', nhan, u.btOpen), f: SP_FLT_EMPTY() }))
      const q = nhan.toLowerCase()
      const n = q ? ds.filter(p => ((p.ten || '') + ' ' + (anTim.ma ? '' : p.ma || '') + ' ' + (anTim.th ? '' : p.thuongHieu || '') + ' ' + (anTim.ncc ? '' : p.ncc || '')).toLowerCase().indexOf(q) >= 0).length : 0
      if (!n) toast('Không có sản phẩm nào của ' + nhan + ' trong công ty đang xem')
      return
    }
    const r = spPickOpen_(ds, it.spId || it.spMa ? { spId: it.spId, spMa: it.spMa } : { text: it.spSearch })
    /* Ô tìm để thấy các SP cùng mã: cột Mã SP bị bỏ quyền thì tìm theo tên (spOpenQ_), các SP khác tên thì để trống */
    const qList = list => {
      if (!anTim.ma) return nhan
      const ten = [...new Set(list.map(p => spOpenQ_(p, true)))]
      return ten.length === 1 ? ten[0] : ''
    }
    /* Super đang xem dữ liệu một công ty: SP có thể thuộc công ty khác (như projectMissing của qsLink.js) */
    const s0 = getState()
    const goiY = s0.me && s0.me.role === 'super' && s0.viewAs
      ? '. Sản phẩm có thể thuộc công ty khác: bấm "Thoát chế độ xem" hoặc "Xem dữ liệu" của công ty đó ở tab Công ty' : ''
    if (r.kind === 'one') {
      setU(u => ({ ...spOpenPatch_([r.p], spOpenNode_(r.p), spOpenQ_(r.p, anTim.ma), u.btOpen), f: SP_FLT_EMPTY() }))
      if (hideInfo) toast('Bạn chưa được cấp quyền xem Thông tin sản phẩm ở QS > Danh sách sản phẩm, chỉ xem được dòng của sản phẩm trên bảng')
      else if (!dongSom) setDlg({ kind: 'detail', p: r.p })
      return
    }
    if (r.kind === 'many') {
      setU(u => ({ ...spOpenPatch_(r.list, '', qList(r.list), u.btOpen), f: SP_FLT_EMPTY() }))
      toast('Có ' + r.list.length + ' sản phẩm trùng mã ' + nhan + ', chọn đúng sản phẩm trong bảng để xem')
      return
    }
    if (r.kind === 'gone' && r.list.length) {
      setU(u => ({ ...spOpenPatch_(r.list, '', qList(r.list), u.btOpen), f: SP_FLT_EMPTY() }))
      toast('Sản phẩm ' + nhan + ' trong link không còn trong công ty đang xem (đã bị xoá hoặc bạn không được xem)' + goiY + '. Đang hiện ' + r.list.length + ' sản phẩm khác cùng mã')
      return
    }
    if (it.u0) setU(it.u0)
    toast('Không tìm thấy sản phẩm' + (nhan ? ' ' + nhan : '') + ' trong công ty đang xem (đã bị xoá hoặc bạn không được xem)' + goiY)
  }

  /* ---------- Phím: Ctrl+Z hoàn tác (không đang gõ), Esc đóng bảng nổi / bỏ chọn ---------- */
  const keyRef = useRef(null)
  keyRef.current = e => {
    if (!visible) return
    if ((e.key === 'z' || e.key === 'Z') && (e.ctrlKey || e.metaKey) && !e.shiftKey) {
      const a = document.activeElement, tg = a ? a.tagName : ''
      if (tg === 'INPUT' || tg === 'TEXTAREA' || tg === 'SELECT' || (a && a.isContentEditable)) return
      e.preventDefault(); spUndo_()
      return
    }
    if (e.key === 'Escape' && !dlg) {
      if (pop && (pop.kind === 'bbedit' || pop.kind === 'bbmore')) { setPop(null); return }
      if (nSel) clearSel()
    }
  }
  useEffect(() => {
    const h = e => keyRef.current && keyRef.current(e)
    document.addEventListener('keydown', h)
    return () => document.removeEventListener('keydown', h)
  }, [])

  /* ---------- Bảng vừa khít màn hình (spCaoFit_): bảng cuộn bên trong, trang không cuộn ---------- */
  useLayoutEffect(() => {
    const ws = wsRef.current
    if (!ws || !visible) return
    const wrap = ws.querySelector('[data-sp-wrap]')
    const scr = ws.closest('.qs-scroll')
    const padB = scr ? (parseFloat(getComputedStyle(scr).paddingBottom) || 0) : 0
    const zf = (ws.offsetWidth ? ws.getBoundingClientRect().width / ws.offsetWidth : 1) || 1
    if (wrap) {
      if (wrapW !== wrap.clientWidth) setWrapW(wrap.clientWidth)
      if (window.innerWidth <= 900) wrap.style.height = ''
      else {
        let duoi = 0
        for (let e = wrap.nextElementSibling; e; e = e.nextElementSibling) {
          const cs = getComputedStyle(e)
          duoi += e.offsetHeight + (parseFloat(cs.marginTop) || 0) + (parseFloat(cs.marginBottom) || 0)
        }
        const card = wrap.closest('.qspl-card')
        const cardB = card ? (parseFloat(getComputedStyle(card).borderBottomWidth) || 0) : 0
        const h = Math.max(220, Math.floor((window.innerHeight - wrap.getBoundingClientRect().top) / zf - duoi - cardB - padB - 10))
        wrap.style.height = h + 'px'
      }
    }
    const pn = ws.querySelector('.qspl-pp')
    if (pn) {
      if (window.innerWidth <= 900) pn.style.height = ''
      else pn.style.height = Math.max(220, Math.floor((window.innerHeight - pn.getBoundingClientRect().top) / zf - padB - 10)) + 'px'
    }
  })
  const [, bump] = useState(0)
  useEffect(() => {
    let t = 0
    const rs = () => { clearTimeout(t); t = setTimeout(() => bump(x => x + 1), 120) }
    window.addEventListener('resize', rs)
    const ro = window.ResizeObserver ? new ResizeObserver(rs) : null
    if (ro && wsRef.current) ro.observe(wsRef.current)
    return () => { clearTimeout(t); window.removeEventListener('resize', rs); if (ro) ro.disconnect() }
  }, [])

  /* ---------- Kéo dòng thả vào panel trái (spRowDragStart / spRowDragEnd / spPanelDrop) ---------- */
  function dragStart(e, p) {
    const k = spKey_(p)
    let list = U.sel[k] ? selProds() : [p]
    if (!list.length) list = [p]
    dragList.current = list
    const many = list.length > 1
    try {
      e.dataTransfer.effectAllowed = 'copy'
      e.dataTransfer.setData('text/plain', many ? (list.length + ' sản phẩm') : (p.ten || ''))
      const host = mroot || document.querySelector('.qs-page')
      if (host) {
        const g = document.createElement('div')
        g.className = 'qspl-ghost'
        const im = p.hinhAnh && !spHideCol('thumb') ? imgUrl(String(p.hinhAnh).split('\n')[0].trim()) : ''
        const t1 = many ? (list.length + ' sản phẩm đã chọn') : (p.ten || '')
        // giá ẩn theo người tạo: không hiện, không cộng vào tổng
        const t2 = !spCardDl() ? '' : many ? ('Tổng ' + money(list.reduce((a, x) => a + (spGiaHid(x) ? 0 : Number(x.donGiaBan) || 0), 0)) + ' đ') : (spGiaHid(p) ? '' : money(p.donGiaBan) + ' đ')
        if (im) { const i = document.createElement('img'); i.src = im; i.onerror = () => { i.style.visibility = 'hidden' }; g.appendChild(i) } else { const s = document.createElement('span'); s.className = 'img'; g.appendChild(s) }
        const b = document.createElement('span'); b.className = 'b'
        const nm = document.createElement('span'); nm.className = 'nm'; nm.textContent = t1
        const pr2 = document.createElement('span'); pr2.className = 'pr'; pr2.textContent = t2
        b.appendChild(nm); if (t2) b.appendChild(pr2); g.appendChild(b)
        if (many) { const bd = document.createElement('span'); bd.className = 'badge'; bd.textContent = String(list.length); g.appendChild(bd) }
        const ad = document.createElement('span'); ad.className = 'add'; ad.textContent = '+ Thả vào dự án'; g.appendChild(ad)
        host.appendChild(g); ghost.current = g
        e.dataTransfer.setDragImage(g, 24, 28)
      }
    } catch (x) { /* trình duyệt không cho đặt ảnh kéo: vẫn kéo được */ }
    setDragOn(true)
  }
  function dragEnd() {
    if (ghost.current) { try { ghost.current.remove() } catch (x) { /* đã gỡ */ } ghost.current = null }
    setDragOn(false)
  }
  function panelDrop() {
    const list = (dragList.current || []).slice()
    dragList.current = null
    dragEnd()
    if (!list.length) return
    if (!cur) { toast('Chưa chọn dự án — chọn dự án ở ô trên trước'); return }
    spAddManyToProject_(list)
  }
  function panelToggle() {
    const on = !panelHidden
    lsSet('qs_spPanelMo', on ? '0' : '1')
    setPanelHidden(on)
    toast(on ? 'Đã thu gọn panel — bấm nút bên trái để hiện lại' : 'Đã hiện panel Sản phẩm trong dự án')
  }

  /* ---------- Thao tác ---------- */
  const setF = patch => setU(s => ({ f: { ...s.f, ...patch }, page: 1 }))
  function selFilter(key, val) { setU(s => { const n = { ...s.f }; if (!val) delete n[key]; else n[key] = val; return { f: n, page: 1 } }) }
  function fltSpec(fkey, val) {
    setU(s => { const o = { ...(s.f[fkey] || {}) }; if (o[val]) delete o[val]; else o[val] = 1; return { f: { ...s.f, [fkey]: o }, page: 1 } })
  }
  function catPick(code) {
    setPop(null)
    setU({ node: code, f: SP_FLT_EMPTY(), page: 1, sel: {} })
    setHmNode(code, 'sp')                       // đồng bộ sang các tab khác
  }
  function editToggle() {
    const on = !U.edit
    if (on) {
      const n = { ...colOn, thumb: 1 }
      cols.forEach(c => { if (c.e && !spLockCol(c.k)) n[c.k] = 1 })   // hiện TẤT CẢ cột nhập được
      setU({ edit: true, colBak: { ...colOn }, colOn: n, colSc: sc })
    } else setU({ edit: false, colOn: U.colBak || colOn, colBak: null, colSc: sc })
    toast(on ? 'Sửa nhanh: gõ thẳng vào ô, rời ô là tự lưu' : 'Đã tắt chế độ sửa nhanh')
  }
  async function exportXlsx(keysIn) {
    if (denyQs('sanpham', 'export')) return
    const keys = keysIn || (selKeys.length ? selKeys : full.map(spKey_).filter(Boolean))
    setXlsBusy(true)
    try { await spExportXlsx(keys) } finally { setXlsBusy(false) }
  }
  function editP(p, mode) {
    if (denyQs('sanpham', mode === 'copy' || mode === 'variant' || mode === 'nbt' ? 'create' : 'edit')) return
    if ((mode === 'variant' || mode === 'nbt') && spLockItem('variants')) { toast('Bạn chưa được cấp quyền sửa Biến thể ở QS > Danh sách sản phẩm'); return }
    if (!p.ma && (mode === 'copy' || mode === 'variant' || mode === 'nbt')) { toast('Sản phẩm chưa có mã — sửa sản phẩm, nhập mã rồi mới tạo biến thể / sao chép được'); return }
    setDlg({ kind: 'edit', p, mode: mode || 'edit' })
  }
  function cbToggle(p) {
    const k = spKey_(p); if (!k) return
    const mo = !U.cbOpen[k]
    setU(s => { const o = { ...s.cbOpen }; if (mo) o[k] = 1; else delete o[k]; return { cbOpen: o } })
    if (mo && (!combo[k] || combo[k].error)) loadCombo(k, true)
  }
  function btToggle(key) {
    const wrap = wsRef.current && wsRef.current.querySelector('[data-sp-wrap]')
    const t = wrap ? wrap.scrollTop : 0
    setU(s => { const o = { ...s.btOpen }; if (o[key]) delete o[key]; else o[key] = 1; return { btOpen: o } })
    requestAnimationFrame(() => { if (wrap) wrap.scrollTop = t })   // giữ nguyên chỗ đang xem
  }
  // U.sel[k] = số thứ tự lúc tick (tăng dần): "Tạo biến thể" lấy SP tick đầu tiên làm gốc
  function selAll(on) {
    const sel = {}
    if (on) pr.rows.forEach(r => { if (r.m.k === 'cb') return; const k = spKey_(r.p); if (k) sel[k] = ++selSeq })
    setU({ sel })
  }
  function selToggle(k, on) { const n = ++selSeq; setU(s => { const sel = { ...s.sel }; if (on) sel[k] = n; else delete sel[k]; return { sel } }) }
  /* Tạo biến thể: SP tick ĐẦU TIÊN làm gốc, các SP tick sau (kèm biến thể sẵn có của chúng) gộp vào nhóm biến thể của gốc.
     Giữ nguyên biến thể sẵn có của gốc (setBienThe bỏ khỏi nhóm SP nào không có trong danh sách gửi lên). */
  async function bulkVariants() {
    const byKey = {}
    ;(products || []).forEach(p => { const k = spKey_(p); if (k) byKey[k] = p })
    const picked = Object.keys(U.sel).sort((a, b) => (Number(U.sel[a]) || 0) - (Number(U.sel[b]) || 0)).map(k => byKey[k]).filter(Boolean)
    if (picked.length < 2) { toast('Tick ít nhất 2 sản phẩm: sản phẩm tick đầu tiên làm gốc, các sản phẩm tick sau thành biến thể'); return }
    const root = picked[0]
    if (!root.recordId) { toast('Sản phẩm gốc chưa có mã bản ghi, tải lại trang rồi thử lại'); return }
    const seen = { [String(root.recordId)]: 1 }, ids = [], moi = []
    const add = (x, laMoi) => { const id = String(x.recordId || ''); if (id && !seen[id]) { seen[id] = 1; ids.push({ id: x.recordId }); if (laMoi) moi.push(x) } }
    const cu = spNhomBienThe_(products, root)
    cu.forEach(x => add(x, false))
    picked.slice(1).forEach(p => spNhomBienThe_(products, p).forEach(x => add(x, true)))
    if (!moi.length) { toast('Các sản phẩm đã tick đều đã là biến thể của ' + (root.ten || root.ma)); return }
    const ten = x => (x.ten || '') + (x.ma ? ' (' + x.ma + ')' : '')
    const kem = moi.length > picked.length - 1 ? ' (kèm ' + (moi.length - (picked.length - 1)) + ' biến thể sẵn có của chúng)' : ''
    const ok = await qsConfirm({
      title: 'Tạo biến thể cho ' + ten(root) + '?',
      note: 'Gốc: ' + ten(root) + ' - sản phẩm tick đầu tiên. ' + moi.length + ' sản phẩm' + kem + ' sẽ thành biến thể của gốc: '
        + moi.slice(0, 5).map(ten).join('; ') + (moi.length > 5 ? '; …' : '') + '. Sau khi gộp nhóm có ' + (ids.length + 1) + ' sản phẩm, hiện 1 dòng có chip "Biến thể".',
      ok: 'Tạo biến thể',
    })
    if (!ok) return
    try {
      setProg({ t: 'Đang tạo biến thể', i: 0, n: 1 })
      await api.setBienThe(String(root.recordId), ids)
      setStore({ products: (await api.getProducts()) || getState().products })
      clearSel()
      toast('Đã gộp ' + moi.length + ' sản phẩm thành biến thể của ' + ten(root) + (gopBT ? '' : ' - đang tắt Gộp biến thể nên vẫn hiện từng dòng, bật lại để thấy 1 dòng có chip Biến thể'))
    } catch (e) {
      toast('Không tạo được biến thể: ' + String((e && e.message) || e).slice(0, 160))
    } finally { setProg(null) }
  }
  function goPage(n) {
    setU({ page: n })
    const wrap = wsRef.current && wsRef.current.querySelector('[data-sp-wrap]')
    if (wrap) wrap.scrollTop = 0
  }
  function bulkToProject() {
    const list = selProds(); if (!list.length) return
    if (!cur) { toast('Chưa chọn dự án — bấm nút "Sản phẩm trong dự án" ở đầu băng để chọn'); return }
    spAddManyToProject_(list); clearSel()
  }
  // thanh tiến độ sửa / xoá hàng loạt: {t, i, n}; xong (kể cả lỗi) thì tắt
  const [prog, setProg] = useState(null)
  const chay = async (t, fn) => { try { return await fn((i, n) => setProg({ t, i, n })) } finally { setProg(null) } }
  async function bulkDelete() {
    if (denyQs('sanpham', 'delete')) return
    if (isAdmin) { if (await chay('Đang xoá sản phẩm', cb => spBulkDelete(selProds(), nSel, cb))) clearSel() }
    else if (await spBulkRequest(selKeys.filter(k => U.sel[k]))) clearSel()
  }

  const tableOn = {
    sort: k => setU(s => ({ sort: spSortNext_(s.sort, k), page: 1 })),
    move: (from, to, before) => saveCols({ order: spMoveCol_(order, from, to, before) }),
    resize: (k, px, done) => { const nw = { ...w, [k]: px }; if (done) saveCols({ w: nw }); else setU({ w: nw }) },
    selAll, selToggle,
    open: hideInfo ? null : p => setDlg({ kind: 'detail', p }),
    img: spHideCol('thumb') ? null : p => setXemAnh(spKey_(p)),
    dragStart: panelHidden || hidePanel ? null : dragStart, dragEnd,   // panel đang đóng thì không có chỗ thả
    fav: p => spFav(p, !p.yeuThich),
    add: p => spAddToProject(p),
    multi: p => setMultiP(p),
    duyet: p => spDuyet(p, !p.daDuyet),
    editP: p => editP(p),
    copy: (e, p) => { e.stopPropagation(); setPop({ kind: 'copy', anchor: e.currentTarget, p }) },
    del: p => { if (!denyQs('sanpham', 'delete')) spDelete(p) },
    cbToggle, cbIsOpen: p => !!U.cbOpen[spKey_(p)], btToggle,
    colMenu: (c, a) => setPop(p => (p && p.kind === 'colmenu' && p.col.k === c.k ? null : { kind: 'colmenu', anchor: a, col: c })),
  }

  /* ---------- Vẽ ---------- */
  const fltN = spFltCount_(f)
  const chua = scope.filter(p => !p.daDuyet).length
  const trungN = useMemo(() => { const t = spTrungSet_(scope); return scope.filter(p => spTrungCo_(t, p)).length }, [scope])
  const viewTabs = [
    ['all', 'Tất cả', scope.length ? String(scope.length) : ''],
    ...(spDeny('duyet') ? [] : [
      ['chua', 'Chưa duyệt', chua ? String(chua) : ''],
      ['da', 'Đã duyệt', (scope.length - chua) ? String(scope.length - chua) : ''],
    ]),
  ]
  if (trungN || U.view === 'trung') viewTabs.push(['trung', 'Trùng SP', trungN ? String(trungN) : ''])
  const favN = scope.filter(p => p.yeuThich).length
  const catLabel = node ? (node + '.' + nodeName(node)) : 'Tất cả hạng mục'
  const catCnt = node ? nodeCount(node) : (productsV || []).length
  const catBtn = (
    <div className="qspl-scope">
      <button type="button" className="qspl-catbtn" onClick={e => { const a = e.currentTarget; setPop(p => (p && p.kind === 'cat' ? null : { kind: 'cat', anchor: a })) }}>
        <span className="lbl">{catLabel}</span><span className="cnt">{catCnt}</span><span className="caret">▾</span>
      </button>
    </div>
  )
  const tags = [['brand', 'Thương hiệu'], ['hangMuc', 'Hạng mục SP'], ['dong', 'Dòng SP']].filter(t => f[t[0]])
  const totalSP = full.length
  const per = U.per
  const from = groups.length ? ((pr.cur - 1) * (per || groups.length) + 1) : 0
  const to = per ? Math.min(groups.length, pr.cur * per) : groups.length
  const info = (totalSP === groups.length) ? (groups.length + ' sản phẩm') : (groups.length + ' dòng · ' + totalSP + ' sản phẩm')
  const xlsLbl = xlsBusy ? 'Đang tạo file…' : (nSel ? ('Tải Excel (' + nSel + ')') : 'Tải Excel')
  function openColTools(a) {
    setPop({ kind: 'preset', anchor: a })
    if (folded) { stripByPreset.current = true; setFolded(foldColsToggle_()) }
  }
  function closeColTools() {
    setPop(p => (p && p.kind === 'preset' ? null : p))
    if (stripByPreset.current && !foldCols_()) setFolded(foldColsToggle_())
    stripByPreset.current = false
  }
  function closeStrip() {
    if (stripEdit) cancelStripEdit()
    if (pop && pop.kind === 'preset') { closeColTools(); if (!foldCols_()) setFolded(foldColsToggle_()); return }
    setFolded(foldColsToggle_())
  }
  const editOn = U.edit && quickOk
  const showLayout = editOn ? 'table' : layout   // sửa nhanh chỉ có ở dạng Bảng
  /* Cuộn mượt tới đúng dòng / thẻ sản phẩm vừa bấm từ Dezbot (chờ 2 nhịp rAF để layout effect đo xong chiều cao khung) */
  useEffect(() => {
    if (!hitSp || !visible || scrolledSeq.current === hitSp.seq) return undefined
    let f1 = 0, f2 = 0
    f1 = requestAnimationFrame(() => {
      f2 = requestAnimationFrame(() => {
        const wrap = wsRef.current && wsRef.current.querySelector('[data-sp-wrap]')
        const el = wrap && wrap.querySelector('[data-sp-key="' + CSS.escape(hitSp.key) + '"]')
        if (!wrap || !el) return
        scrolledSeq.current = hitSp.seq
        scrollToElInWrap_(wrap, el, showLayout === 'table' ? 'thead' : null)
        el.classList.remove('qspl-hit-pulse')
        void el.offsetWidth
        el.classList.add('qspl-hit-pulse')
      })
    })
    return () => { cancelAnimationFrame(f1); cancelAnimationFrame(f2) }
  }, [hitSp, visible, showLayout, pr.cur, pr.rows])
  /* hộp mở sớm từ bản đệm: đồng bộ xong mà SP không còn trong danh mục mới thì không vẽ bản cũ (openIntent đóng hộp + báo ngay sau đó) */
  // dòng kho chung chưa "Có giá" ở Danh sách sản phẩm: hộp chi tiết cũng ẩn giá (viewRow)
  const live = viewRow(dlg ? ((products || []).filter(x => spKey_(x) === spKey_(dlg.p))[0] || (dlg.early && spReady ? null : dlg.p)) : null, dzCfg)
  /* Bảng / thẻ: tab đang ẩn thì giữ nguyên element lần vẽ trước (React bỏ qua vẽ lại cả khối, không đo lại thanh cuộn ngang);
     hiện tab thì dựng lại theo dữ liệu mới nhất */
  const tblEl = useRef(null)
  if (visible || !tblEl.current) {
    tblEl.current = showLayout === 'table' ? (
      <SpTable cols={visCols} rows={pr.rows} w={w} sel={U.sel} edit={editOn} sort={sortU} wrapW={wrapW} hitKey={hitSp ? hitSp.key : ''}
        skuCount={p => spSkuCount_(skuMap, p)} canEdit={canEdit} quickOk={!spDeny('quickEdit')} canDuyet={canDuyet} isAdmin={isAdmin && canDel} on={tableOn} />
    ) : (
      <SpCards layout={showLayout} cols={visCols} rows={pr.rows} sel={U.sel} hitKey={hitSp ? hitSp.key : ''}
        skuCount={p => spSkuCount_(skuMap, p)} canDuyet={canDuyet} on={tableOn} />
    )
  }

  return (
    <div className={`qspl-ws${panelHidden || hidePanel ? ' panel-hidden' : ''} banded`} ref={wsRef}>
      {/* Băng xanh như băng dự án của Bóc tách: nút chọn hạng mục ở đầu băng (thẳng cột panel, như ô chọn dự án của Bóc tách) + các cụm công cụ */}
      {!PT && (
        <div className="qspl-band">
              <div className="qspl-toolbar" ref={tbRef}>
                {/* panel "Sản phẩm trong dự án" đang thu gọn: nút mở lại đứng đầu băng (biểu tượng + số sản phẩm) */}
                {panelHidden && !hidePanel && (
                  <button type="button" className="qspl-ppbtn" title={'Sản phẩm trong dự án' + (cur ? ' "' + cur.ten + '"' : '') + ' - bấm để mở'} onClick={panelToggle}>
                    <QsIcon name="layers" size={16} /><b>{(cur ? lines : []).length}</b>
                  </button>
                )}
                <div className="qspl-catmod">{catBtn}</div>
                {/* Bộ lọc: vị trí đầu tiên, chỉ biểu tượng phễu (tên ở chú thích khi rê chuột), số bộ lọc đang bật ở góc */}
                {!hideFlt && <button type="button" className={`qspl-fltbtn${fltN ? ' on' : ''}`} title={fltN ? 'Bộ lọc (' + fltN + ' đang bật)' : 'Bộ lọc'} aria-label="Bộ lọc"
                  onClick={e => { const a = e.currentTarget; setPop(p => (p && p.kind === 'flt' ? null : { kind: 'flt', anchor: a })) }}>
                  {FILTER_IC}{fltN > 0 && <span className="qspl-fbadge">{fltN}</span>}
                </button>}
                <div className="qspl-search">{SEARCH_IC}
                  <input placeholder="Tìm theo tên, mã hoặc thương hiệu…" value={U.q} onChange={e => setU({ q: e.target.value, page: 1 })} />
                </div>
                <div className="qspl-vtabs qspl-mod">
                  {viewTabs.map(t => (
                    <button type="button" key={t[0]} className={`qspl-vt${viewU === t[0] ? ' on' : ''}${t[0] === 'chua' ? ' warn' : (t[0] === 'fav' ? ' fav' : (t[0] === 'trung' ? ' trung' : ''))}`}
                      title={t[0] === 'trung' ? 'Sản phẩm trùng: cùng mã + NCC + tên + mọi thông số kỹ thuật (biến thể khác màu / kích thước… không tính) — giữ 1 bản, xoá bản dư' : undefined}
                      onClick={() => { setU({ view: t[0], page: 1 }); if (t[0] === 'trung' && trungN) toast(trungN + ' sản phẩm trùng mã + thông số (các bản trùng xếp cạnh nhau) — tick bản dư rồi bấm Xoá') }}>
                      {t[1]}{t[2] && <span className="n">{t[2]}</span>}
                    </button>
                  ))}
                </div>
                <div className="qspl-favmod qspl-mod">
                  <button type="button" className={`qspl-vt fav${U.view === 'fav' ? ' on' : ''}`} title="Sản phẩm yêu thích" aria-label="Sản phẩm yêu thích"
                    onClick={() => setU({ view: 'fav', page: 1 })}>
                    <QsIcon name="star" size={15} />{favN > 0 && <span className="n">{favN}</span>}
                  </button>
                </div>
                <div className="qspl-lay qspl-viewmod qspl-mod" role="group" aria-label="Chế độ xem">
                  {LAYOUTS.map(l => (
                    <button type="button" key={l[0]} className={showLayout === l[0] ? 'on' : ''} aria-label={'Xem dạng ' + l[1]} aria-pressed={showLayout === l[0]} disabled={editOn && l[0] !== 'table'}
                      title={editOn && l[0] !== 'table' ? 'Đang sửa nhanh — chỉ xem được dạng Bảng' : 'Xem dạng ' + l[1]} onClick={() => { if (l[0] === 'grid' && pop && pop.kind === 'preset') closeColTools(); setLayout(l[0]) }}>
                      {l[2]}
                    </button>
                  ))}
                  {!hideBt && <button type="button" className={`qspl-gop${gopBT ? ' on' : ''}`} aria-pressed={gopBT} disabled={U.view === 'trung'}
                    title={U.view === 'trung' ? 'Xem trùng luôn hiện mỗi sản phẩm 1 dòng'
                      : gopBT ? 'Đang gộp: sản phẩm cùng mã / nhóm biến thể thành 1 dòng (bấm chip Biến thể để xổ ra). Bấm để hiện mỗi sản phẩm 1 dòng'
                        : 'Đang hiện mỗi sản phẩm 1 dòng. Bấm để gộp sản phẩm cùng mã / nhóm biến thể thành 1 dòng'}
                    onClick={() => setGopBT(!gopBT)}>
                    <QsIcon name="layers" size={15} /><span>Gộp biến thể</span>
                  </button>}
                </div>
                {/* Lưới không dùng cột nên không hiện cụm chọn cột */}
                {showLayout !== 'grid' && <div className="qspl-lay qspl-colmod qspl-mod" role="group" aria-label="Cột hiển thị">
                  <button type="button" className={`qspl-colbtn${folded ? '' : ' on'}`} title="Ẩn / hiện các chip cột" onClick={() => (folded ? setFolded(foldColsToggle_()) : closeStrip())}>
                    <span>Cột hiển thị</span><b>{visCols.length}/{stripCols.length}</b><i className="fold-ic" />
                  </button>
                  <button type="button" className={`qspl-presetbtn${pop && pop.kind === 'preset' ? ' on' : ''}`} aria-label="Chọn nhanh bộ cột"
                    title={'Chọn nhanh bộ cột — đang dùng: ' + quick.nhan + ' ' + quick.on + '/' + quick.total}
                    onClick={e => { if (pop && pop.kind === 'preset') closeColTools(); else openColTools(e.currentTarget) }}>
                    <QsIcon name="sliders" size={15} />
                  </button>
                {/* nút nhanh (1)(2) chung khung với Cột hiển thị + bộ cột */}
                {(quickSlots || []).some(id => quickPreset(id)) && (
                  <span className="qspl-qbtns" role="group" aria-label="Nút nhanh bộ cột">
                    {(quickSlots || []).map((id, i) => {
                      const q = quickPreset(id)
                      if (!q) return null
                      const on = quickOn(q.map)
                      return (
                        <button type="button" key={i} className={`qspl-qbtn${on ? ' on' : ''}`} title={'Nút nhanh ' + (i + 1) + ': ' + q.name + (on ? ' (đang dùng)' : '')}
                          onClick={() => { setPresetCur(id); colSet(q.map); toast('Đã bật bộ cột: ' + q.name) }}>{i + 1}</button>
                      )
                    })}
                  </span>
                )}
                </div>}
                <span className="qspl-flex" />
                {(tags.length > 0 || spAnyFilter_(f)) && (
                <div className="qspl-bar qspl-mod">
                  <div className="qspl-filtrow">
                    {tags.length > 0 && (
                      <div className="qspl-fltags">
                        {tags.map(t => (
                          <span key={t[0]} className="qspl-fltag" title={t[1]}><i>{t[1]}</i>{f[t[0]]}<b title="Bỏ lọc này" onClick={() => selFilter(t[0], '')}>✕</b></span>
                        ))}
                      </div>
                    )}
                    {spAnyFilter_(f) && <button type="button" className="qsc-btn qspl-xs" onClick={() => setU({ f: SP_FLT_EMPTY(), page: 1 })}>Xoá lọc</button>}
                  </div>
                </div>
                )}
                <div className="qspl-acts qspl-mod">
                <button type="button" className="qsc-btn qspl-sm" disabled={!undoSt.length} onClick={() => spUndo_()}
                  title={undoSt.length ? ('Hoàn tác: ' + undoSt[undoSt.length - 1].label + ' (Ctrl+Z) — còn ' + undoSt.length + ' bước') : 'Chưa có thao tác nào để hoàn tác'}>
                  {UNDO_IC}<span className="t">Hoàn tác</span>
                </button>
                {quickOk && (
                  <button type="button" className={`qsc-btn qspl-sm${U.edit ? ' on' : ''}`} onClick={editToggle}
                    title={U.edit ? 'Tắt chế độ sửa nhanh' : 'Sửa nhanh ngay trên bảng — hiện tất cả cột nhập liệu'}>
                    {U.edit ? DONE_IC : EDIT_IC}<span className="t">{U.edit ? 'Xong' : 'Edit'}</span>
                  </button>
                )}
                {canX && <button type="button" className="qsc-btn qspl-sm" disabled={xlsBusy} onClick={() => exportXlsx()}
                  title={nSel ? ('Tải ' + nSel + ' sản phẩm đã chọn ra Excel') : 'Tải toàn bộ danh sách đang lọc ra Excel'}>
                  {XLS_IC}<span className="t">{xlsLbl}</span>
                </button>}
                </div>
                {canAdd && <button type="button" className="qspl-addbtn" title="Thêm sản phẩm" aria-label="Thêm sản phẩm" onClick={() => navigate('import')}><QsIcon name="plus" size={20} stroke={2.6} /></button>}
              </div>
        </div>
      )}
      {PT && <div className="qspl-band"><div className="qspl-toolbar" ref={ptTbRef} /></div>}
      {!panelHidden && !hidePanel && <ProjPanel qs={qs} node={node} dragOn={dragOn} onDrop={panelDrop} onHide={panelToggle}
        activeId={ppInfo ? ppInfo.lineId : null} onOpen={hideInfo ? () => {} : l => setPpInfo(v => (v && v.lineId === l.lineId ? null : { lineId: l.lineId, p: lineProd_(l, products) || l }))} />}
      {/* bấm 1 SP trong panel trái: cột Thông tin sản phẩm như tab Bóc tách (ProductInfo); SP không còn trong danh mục thì xem theo dòng */}
      {!panelHidden && !hidePanel && !hideInfo && ppInfo && <ProductInfo product={ppInfo.p} hidePrice={!spCardDl()} hideCombo={hideCb} onClose={() => setPpInfo(null)} onAdd={p => spAddToProject(p)} />}
      {/* Bộ lọc / Chọn nhanh cột đang mở: bảng thu hẹp sang phải nhường chỗ (has-dock), không bị che */}
      <div className={`qspl-main${(pop && ((pop.kind === 'flt' && !hideFlt) || pop.kind === 'preset')) || (PT && ptDock) ? ' has-dock' : ''}`}>
        {/* Chọn nhanh cột: bảng neo như Bộ lọc; chọn bộ thì giữ bảng mở để thấy dấu chọn (như Bóc tách) */}
        {pop && pop.kind === 'preset' && (
          <PresetPop anchor={pop.anchor} top={0} tab={tab} on={onMap} mine={mine} mineOn={mineOn} username={username} cur={presetCur}
            onPreset={ps => { setPresetCur(ps[0]); colSet(csPresetCols_(tab, ps[0]) || csWant_(tab, [])); toast('Đã bật bộ cột: ' + ps[1]) }}
            onMine={() => { if (!mine) return; setPresetCur('mine'); colSet(csMyApply_(tab, mine)); toast('Đã bật bộ cột của tôi') }}
            customs={customsV} onCustom={c => { setPresetCur('u:' + c.name); colSet(csWant_(tab, c.keys)) }} onNewCustom={customNew} onDelCustom={customDel}
            onSetDefault={keys => mineSave(keys, true)}
            onEditCols={startStripEdit} quick={quickSlots} onQuick={setQuickSlot}
            onSaveMine={() => mineSave(null, true)} onClearMine={mineClear} onClose={closeColTools} />
        )}
        {pop && pop.kind === 'flt' && !hideFlt && (
          <FilterPop anchor={pop.anchor} top={0} scope={scope} f={f} fltQ={U.fltQ}
            onSel={selFilter} onSpec={fltSpec} onNhieuXoa={k => setF({ [k]: {} })} onMap={(k, m) => setF({ [k]: m })}
            onTim={(k, v) => setU(s => ({ fltQ: { ...s.fltQ, [k]: v } }))}
            onPrice={(k, v) => setF({ [k]: Number(v) || 0 })}
            onReset={() => setU({ node: '', f: SP_FLT_EMPTY(), fltQ: {}, page: 1 })}
            onClose={() => setPop(null)} />
        )}
        <div className="qspl-card">
          {PT ? (
            <ProductsPtMode catBtn={catBtn} bandEl={ptTb} onAdd={canAdd ? () => navigate('import') : null} onDock={setPtDock}
              lead={panelHidden && !hidePanel ? (
                <button type="button" className="qspl-ppbtn" title={'Sản phẩm trong dự án' + (cur ? ' "' + cur.ten + '"' : '') + ' - bấm để mở'} onClick={panelToggle}>
                  <QsIcon name="layers" size={16} /><b>{(cur ? lines : []).length}</b>
                </button>
              ) : null} />
          ) : (
            <>
              {!canDuyet && <div className="qspl-vt-note">Bạn chỉ được sửa — sản phẩm sửa xong sẽ chờ người có quyền duyệt</div>}
              {/* dải chip cột (mở / đóng bằng nút Cột hiển thị trên thanh công cụ), cuối dải: Hiện tất cả · Cột cơ bản; nút đóng góc phải */}
              {!folded && showLayout !== 'grid' && (
                <div className="qs-bd-strip qs-bd-colmod qspl-colbox">
                  {(() => {
                    const ds = stripCols.filter(c => c.k !== 'stt' && c.k !== 'ten'), khop = colQ.trim() ? ds.filter(colKhop_) : ds
                    return (
                      <div className="qspl-colfind">
                        <span className="in"><QsIcon name="search" size={13} />
                          <input value={colQ} placeholder="Tìm trường dữ liệu…" aria-label="Tìm trường dữ liệu"
                            onChange={e => setColQ(e.target.value)} onKeyDown={e => { if (e.key === 'Escape') setColQ('') }} />
                          {colQ && <button type="button" title="Xoá tìm" onClick={() => setColQ('')}>✕</button>}
                        </span>
                        {colQ.trim() && <>
                          <span className="n">{khop.length} / {ds.length} trường</span>
                          {khop.length > 0 && <button type="button" className="qs-bd-strip-btn qs-colchip-act" onClick={() => colSetMany(khop.map(c => c.k), 1)}>Hiện {khop.length} cột khớp</button>}
                          {khop.length > 0 && <button type="button" className="qs-bd-strip-btn qs-colchip-act" onClick={() => colSetMany(khop.map(c => c.k), 0)}>Ẩn {khop.length} cột khớp</button>}
                        </>}
                      </div>
                    )
                  })()}
                  {stripCols.filter(c => c.k !== 'stt' && c.k !== 'ten' && (!colQ.trim() || colKhop_(c))).map(c => {
                    const on = !!spColOn_(colOn, c.k), gia = SP_PRICE_COLS.indexOf(c.k) >= 0
                    return <button type="button" key={c.k} className={`qs-bd-strip-chip qs-colchip${on ? ' on' : ''}${gia ? ' sp-hl' : ''}${c.k === 'thumb' || c.k === 'thuong_hieu' ? ' sp-hl2' : ''}`}
                      title={on ? 'Đang hiện — bấm để ẩn' : 'Đang ẩn — bấm để hiện'} onClick={() => colToggle(c.k)}>{c.label}</button>
                  })}
                  <span className="qs-colchip-sep" />
                  {(() => {
                    const allOn = tab.keys().every(k => onMap[k])
                    return <button type="button" className={`qs-bd-strip-btn qs-colchip-act${allOn ? ' on' : ''}`} aria-pressed={allOn}
                      title={allOn ? 'Đang hiện tất cả cột — bấm để về bộ mặc định' : 'Hiện tất cả cột'}
                      onClick={() => (allOn ? colSet(csMyApply_(tab, mine)) : colAll(1))}>Hiện tất cả</button>
                  })()}
                  <button type="button" className="qs-bd-strip-btn qs-colchip-act" onClick={colCoBan}>Cột cơ bản</button>
                  {stripEdit ? (
                    <>
                      <button type="button" className="qs-bd-strip-btn qs-colchip-save" title="Lưu các cột đang bật thành bộ mới (đặt tên)" onClick={stripSaveNew}><QsIcon name="plus" size={13} /> Tạo mới</button>
                      {stripEdit.from
                        ? <button type="button" className="qs-bd-strip-btn qs-colchip-save alt" title={'Ghi đè bộ "' + stripEdit.from + '" bằng các cột đang bật'} onClick={() => stripSaveOver(stripEdit.from)}><QsIcon name="check" size={13} /> Lưu đè "{stripEdit.from}"</button>
                        : <button type="button" className="qs-bd-strip-btn qs-colchip-save alt" title="Ghi đè 1 bộ có sẵn bằng các cột đang bật" onClick={e => { const a = e.currentTarget; setOverAt(o => (o ? null : a)) }}><QsIcon name="check" size={13} /> Lưu đè… <i className="qspl-caret">▾</i></button>}
                      <button type="button" className="qs-bd-strip-btn qs-colchip-act" onClick={cancelStripEdit}>Huỷ</button>
                    </>
                  ) : (
                    <button type="button" className="qs-bd-strip-btn qs-colchip-act qs-colchip-edit" title="Sửa bộ cột: bật / tắt chip rồi lưu thành bộ chọn nhanh mới" onClick={() => startStripEdit(null)}><QsIcon name="edit" size={14} /></button>
                  )}
                  <span style={{ flex: 1 }} />
                  <button type="button" className="qs-bd-strip-close" title="Đóng" onClick={closeStrip}><QsIcon name="close" size={15} /></button>
                </div>
              )}
              {/* khối bảng (hoặc thẻ) + phân trang: module riêng, tách khỏi thanh công cụ / hàng chọn cột */}
              <div className="qspl-tblcard">
              {specErr && <div className="qspl-note err">{specErr}: cột thông số của Thiết bị vệ sinh, Sơn nước, Công tắc - ổ cắm, Điện lạnh, Gạch ốp lát không hiện được.</div>}
              {tblEl.current}

              <div className="qspl-pgbar">
                <span className="info">{groups.length ? <>Hiện <b>{from}–{to}</b> / {info}</> : 'Không có sản phẩm'}</span>
                <span className="nav">
                  {pr.pages > 1 && (
                    <>
                      <button type="button" className="qspl-pgb" disabled={pr.cur <= 1} onClick={() => goPage(pr.cur - 1)} title="Trang trước"><QsIcon name="left" size={14} /></button>
                      {spPageNums_(pr.cur, pr.pages).map((n, i) => (n === '…'
                        ? <span key={'d' + i} className="dots">…</span>
                        : <button type="button" key={n} className={`qspl-pgn${n === pr.cur ? ' on' : ''}`} onClick={() => goPage(n)}>{n}</button>))}
                      <button type="button" className="qspl-pgb" disabled={pr.cur >= pr.pages} onClick={() => goPage(pr.cur + 1)} title="Trang sau">{NEXT_IC}</button>
                    </>
                  )}
                </span>
                <select className="qspl-per" value={per} onChange={e => setPer(e.target.value)}>
                  {SP_PER.map(v => <option key={v} value={v}>{v ? v + ' SP/trang' : 'Tất cả'}</option>)}
                </select>
              </div>
              </div>
            </>
          )}
        </div>
      </div>

      {!PT && nSel > 0 && (
        <MrootPortal>
          <div className="qspl-bbar">
            <div className="qspl-bb-count"><b>{nSel}</b><span>sản phẩm đã chọn</span><button type="button" className="qspl-bb-x" title="Bỏ chọn (Esc)" onClick={clearSel}>✕</button></div>
            <div className="qspl-bb-sep" />
            {qsCan(lineTab('create'), 'create') && <button type="button" className="qspl-bb-b primary" onClick={bulkToProject}><QsIcon name="plus" size={15} /> Thêm vào dự án</button>}
            <button type="button" className="qspl-bb-b" onClick={() => spFavBulk(selProds(), 1)} title="Lưu vào danh sách yêu thích"><QsIcon name="star" size={15} /> Yêu thích</button>
            {canDuyet && <button type="button" className="qspl-bb-b" onClick={() => spDuyetBulk(selNhom(), 1)} title="Đánh dấu Đã duyệt"><QsIcon name="check" size={15} /> Duyệt</button>}
            {canEdit && !spDeny('bulkEdit') && <button type="button" className="qspl-bb-b" onClick={e => { const a = e.currentTarget; setPop(p => (p && p.kind === 'bbedit' ? null : { kind: 'bbedit', anchor: a })) }} title="Đổi một trường cho tất cả dòng đã chọn">
              <QsIcon name="edit" size={15} /> Sửa hàng loạt <i className="car">▾</i>
            </button>}
            {canEdit && nSel >= 2 && !spLockItem('variants') && (
              <button type="button" className="qspl-bb-b" onClick={bulkVariants}
                title="Sản phẩm tick ĐẦU TIÊN làm gốc, các sản phẩm tick sau gộp thành biến thể của gốc (1 dòng có chip Biến thể)">
                <QsIcon name="layers" size={15} /> Tạo biến thể
              </button>
            )}
            <div className="qspl-bb-sep" />
            <button type="button" className="qspl-bb-ic" onClick={e => { const a = e.currentTarget; setPop(p => (p && p.kind === 'bbmore' ? null : { kind: 'bbmore', anchor: a })) }} title="Thao tác khác">⋯</button>
          </div>
        </MrootPortal>
      )}

      {overAt && <OverPop anchor={overAt} customs={customsV} onPick={stripSaveOver} onClose={() => setOverAt(null)} />}
      {multiP && (
        <MrootPortal>
          <div className="qsc-ov qspl-ov" onMouseDown={e => { if (e.target === e.currentTarget) setMultiP(null) }}>
            <div className="qspl-pd qspl-mpbox"><MultiProjPop p={multiP} onClose={() => setMultiP(null)} /></div>
          </div>
        </MrootPortal>
      )}
      {pop && pop.kind === 'colmenu' && (
        <ColMenu anchor={pop.anchor} col={pop.col} sort={U.sort} canHide={pop.col.k !== 'ten' && pop.col.k !== 'stt'}
          onSort={so => setU({ sort: so, page: 1 })} onHide={() => colToggle(pop.col.k)} onClose={() => setPop(null)} />
      )}
      {pop && pop.kind === 'cat' && (
        <CatPop anchor={pop.anchor} node={node} total={(productsV || []).length} count={nodeCount} onPick={catPick} onClose={() => setPop(null)}
          top={tbRef.current && tbRef.current.parentElement ? tbRef.current.parentElement.offsetHeight + 12 : 0} />
      )}
      {prog && (
        <MrootPortal>
          <div className="qspl-prog" role="status" aria-live="polite">
            <div className="h"><b>{prog.t}</b><span>{prog.i}/{prog.n} · {prog.n ? Math.round(prog.i * 100 / prog.n) : 0}%</span></div>
            <div className="bar"><i style={{ width: (prog.n ? prog.i * 100 / prog.n : 0) + '%' }} /></div>
            <small>Đừng đóng trang cho tới khi xong.</small>
          </div>
        </MrootPortal>
      )}
      {pop && pop.kind === 'bbedit' && nSel > 0 && !spDeny('bulkEdit') && (
        <BulkEditPop anchor={pop.anchor} fields={spBulkFields_(ng, specs).filter(x => !spLockCol(spLabel2Col_(specs, x[0])))} n={nSel} toast={toast} onClose={() => setPop(null)}
          valsOf={fld => spDistinctVals_(selNhom(), spLabel2Col_(specs, fld))}
          onApply={(fld, val, label, cu) => chay('Đang sửa "' + label + '"', cb => spBulkApply(selNhom(), fld, val, label, spLabel2Col_(specs, fld), cb, cu))} />
      )}
      {pop && pop.kind === 'bbmore' && nSel > 0 && (
        <MorePop anchor={pop.anchor} n={nSel} canDuyet={canDuyet} isAdmin={isAdmin} onClose={() => setPop(null)}
          onXlsx={canX ? () => exportXlsx(selKeys) : null} onUnduyet={() => spDuyetBulk(selNhom(), 0)} onUnfav={() => spFavBulk(selProds(), 0)} onDelete={canDel ? bulkDelete : null} />
      )}
      {pop && pop.kind === 'copy' && (
        <CopyMenu anchor={pop.anchor} p={pop.p} onClose={() => setPop(null)}
          onCopy={() => editP(pop.p, 'copy')} onVariant={spLockItem('variants') ? null : () => editP(pop.p, 'variant')} onQuick={spLockItem('variants') ? null : () => editP(pop.p, 'nbt')} />
      )}

      {xemAnh && anhTrang.dau[xemAnh] != null && <ImgViewer src={anhTrang.g[anhTrang.dau[xemAnh]]} startAt={anhTrang.dau[xemAnh]} gallery={anhTrang.g} captions={anhTrang.cap} onClose={() => setXemAnh('')} />}
      {dlg && dlg.kind === 'detail' && !hideInfo && live && (
        <SpModal product={live} specs={specs} specErr={specErr} canEdit={canEdit} onClose={() => setDlg(null)} onEdit={p => editP(p)} />
      )}
      {dlg && dlg.kind === 'edit' && (
        <ProductEditModal productKey={(dlg.p.recordId != null && dlg.p.recordId !== '') ? String(dlg.p.recordId) : dlg.p.ma} mode={dlg.mode}
          product={live} canDuyet={canDuyet} onClose={() => setDlg(null)} onSaved={() => setDlg(null)} />
      )}
    </div>
  )
}
