import { useCallback, useEffect, useLayoutEffect, useRef, useState } from 'react'
import { openBugReport } from '../../../components/ui/BugReport'
import { openCapture } from '../../../components/ui/CaptureTools'
import { askDezbot, getDezbotStatus, spellcheckDezbotExcel } from '../api/qsApi'
import { isAbort } from '../api/http'
import { getState, isSharedProj, reloadProducts, SHARE_RO_MSG, useQsStore } from '../state/store'
import { deleteLines } from '../state/qsGuard'
import { projDataFlush_ } from '../state/projData'
import { ptNow, ptPersist } from './phantho/ptActions'
import { addProdObj } from './breakdown/sheet/bocActions'
import { spBocOk_, SP_CHUA_DUYET_BOC } from '../lib/catalogFilters.js'
import { cutRow, placeCfg } from '../lib/dezonPlace.js'
import { prodNode_ } from '../lib/calc.js'
import { spNodeCodeOf_ } from '../lib/tree.js'
import { DEZBOT_PT_SEC, addCongTacOrPtItems, buildCongTacProd, findLiveCongTac } from './dezbot/exec_boc'
import { ctAn_ } from '../lib/phantho.js'
import QsIcon, { QS_ICONS } from './common/QsIcon'
import { qsConfirm, qsToast } from './common/dialogs'
import DezbotText, { mdPlain } from './DezbotText'
import DezbotProducts from './DezbotProducts'
import DezbotProposal, { NHOM_VN, OP_VN, dtLabel } from './DezbotProposal'
import DezbotSpellcheck from './DezbotSpellcheck'
import DezbotCharts from './dezbot/DezbotCharts'
import DezbotTakeoffModal from './dezbot/DezbotTakeoffModal'
import { runProposal } from './dezbot/executors'
import { findLiveProductCard, locateProduct } from './dezbot/locateProduct'
import { locateTarget } from './dezbot/locateTarget'
import { extractProposalTargets, previewProposalTargets, targetForRow } from './dezbot/proposalTargets'
import { splitIds } from './dezbot/registry'
import DezbotProductForm from './dezbot/DezbotProductForm'
import DezbotProductEntry from './dezbot/DezbotProductEntry'
import useProductEntry from './dezbot/useProductEntry'
import { formFromServer, readProductFile } from './dezbot/productEntry'
import { loadSpecs } from '../api/specs'
import { useQsCan } from '../state/qsAccess'

const MIN_W = 320
const MAX_W = 720
/* mặc định rộng bằng cột trái QS trên màn hình (CATALOG_DEFAULT 440 x zoom .75 = 330); khoá _v2 khớp Cài đặt */
const WIDTH_KEY = 'siteflow-ai-panel-width-v2'
/* giới hạn mặc định khi chưa đọc được /assistant/qs/status (khớp máy chủ: 20 tin, 2000 ký tự) */
const MAX_MESSAGES = 20
const MAX_TEXT = 2000
const MAX_EXCEL_BYTES = 30 * 1024 * 1024
/* thẻ đề xuất ghi hết hạn sau 10 phút kể từ lúc nhận (thẻ boc.themLo là 60 phút; máy chủ cũng ghi hetHan) */
const PROP_TTL = 10 * 60 * 1000
const BATCH_PROP_TTL = 60 * 60 * 1000
const propTtlOf = p => (p && p.nhom === 'boc' && p.thaoTac === 'themLo' ? BATCH_PROP_TTL : PROP_TTL)
const msgQuaHan = p => 'Đề xuất đã quá ' + Math.round(propTtlOf(p) / 60000) + ' phút nên hết hiệu lực, không ghi gì. Hãy hỏi lại Dezbot.'
/* tin kết quả ghi từng phần: nêu tối đa 8 đối tượng */
const ACT_MAX_DT = 8
/* số dòng đã ghi của thẻ nhiều đối tượng; câu hết hiệu lực / huỷ khi đã ghi một phần không nói "không ghi gì" */
const soXong = x => Object.values((x && x.rows) || {}).filter(r => r && r.st === 'xong').length
const restMsg = (msg, x) => (soXong(x) ? msg.replace('không ghi gì', 'phần còn lại không ghi') : msg)
/* thẻ thuộc danh mục công ty (nhom === 'sp') không bị hết hạn khi đổi dự án */
const isProjProp = p => !!(p && p.nhom !== 'sp')

export function loadAiPanelWidth() {
  try {
    const saved = parseInt(localStorage.getItem(WIDTH_KEY), 10)
    if (saved) return Math.max(MIN_W, Math.min(MAX_W, saved))
  } catch { /* localStorage không khả dụng */ }
  return 330
}

const Svg = ({ html, size = 14 }) => (
  <svg width={size} height={size} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" dangerouslySetInnerHTML={{ __html: html }} />
)

const ICON_LINES = '<line x1="3" y1="6" x2="21" y2="6"/><line x1="3" y1="12" x2="15" y2="12"/><line x1="3" y1="18" x2="10" y2="18"/>'
const ICON_FOLDER = '<path d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z"/>'

/* chip chủ đề: gửi câu thật cho trợ lý (5 chip, đổi theo tab đang mở; tab không có bộ riêng dùng TOPICS) */
const tp = (key, label, icon, q) => ({ key, label, icon, q })
const TOPICS = [
  tp('tiendo', 'Tiến độ dự án', ICON_LINES, 'Tiến độ và trạng thái dự án đang mở thế nào?'),
  tp('tongboc', 'Tổng bóc tách', QS_ICONS.layers, 'Tổng thành tiền bóc tách theo hạng mục?'),
  tp('ncc', 'Nhà cung cấp', QS_ICONS.building, 'Nhà cung cấp nào chiếm nhiều tiền nhất trong dự án?'),
  tp('dangLam', 'Dự án đang làm', ICON_FOLDER, 'Liệt kê các dự án đang thực hiện'),
  tp('timsp', 'Tìm sản phẩm', QS_ICONS.search, 'Tìm sản phẩm đèn âm trần'),
]
const TAB_TOPICS = {
  dash: [
    tp('dangLam', 'Dự án đang làm', ICON_FOLDER, 'Liệt kê các dự án đang thực hiện'),
    tp('kpi', 'Doanh thu, lãi', QS_ICONS.money, 'Tổng doanh thu, vốn, lợi nhuận và biên của các dự án?'),
    tp('sapxong', 'Sắp hoàn thành', QS_ICONS.clock, 'Dự án nào sắp hoàn thành?'),
    tp('nhom', 'Theo nhóm hạng mục', QS_ICONS.layers, 'Giá trị bóc tách các dự án chia theo nhóm hạng mục?'),
    tp('hd', 'Cách dùng tab', QS_ICONS.bulb, 'Hướng dẫn dùng tab Bảng điều khiển'),
  ],
  boc: [
    tp('tongboc', 'Tổng bóc tách', QS_ICONS.layers, 'Tổng thành tiền bóc tách theo hạng mục?'),
    tp('ncc', 'Nhà cung cấp', QS_ICONS.building, 'Nhà cung cấp nào chiếm nhiều tiền nhất trong dự án?'),
    tp('hmlon', 'Hạng mục lớn', QS_ICONS.list, 'Hạng mục nào nhiều tiền nhất trong dự án đang mở?'),
    tp('timsp', 'Tìm sản phẩm', QS_ICONS.search, 'Tìm sản phẩm đèn âm trần'),
    tp('hd', 'Cách thêm SP', QS_ICONS.bulb, 'Cách thêm sản phẩm vào bóc tách?'),
  ],
  chiphi: [
    tp('tongcp', 'Tổng chi phí', QS_ICONS.money, 'Tổng vốn, giá bán, lợi nhuận của dự án đang mở?'),
    tp('bien', 'Biên lợi nhuận', QS_ICONS.gauge, 'Biên lợi nhuận của dự án đang mở là bao nhiêu?'),
    tp('hmton', 'Hạng mục tốn nhất', QS_ICONS.layers, 'Hạng mục nào chiếm nhiều chi phí nhất?'),
    tp('phantho', 'Phần thô', QS_ICONS.wrench, 'Tóm tắt chi phí Phần thô của dự án đang mở'),
    tp('hd', 'Đặt biên mục tiêu', QS_ICONS.bulb, 'Cách đặt biên lợi nhuận mục tiêu ở tab Chi phí?'),
  ],
  export: [
    tp('tobia', 'Tờ bìa báo giá', QS_ICONS.doc, 'Tờ bìa báo giá của dự án gồm những mục nào, tổng bao nhiêu?'),
    tp('lichsu', 'Lịch sử báo giá', QS_ICONS.clock, 'Dự án đã xuất báo giá mấy lần, lần gần nhất khi nào?'),
    tp('tongboc', 'Tổng bóc tách', QS_ICONS.layers, 'Tổng thành tiền bóc tách theo hạng mục?'),
    tp('xuat', 'Cách xuất PDF', QS_ICONS.download, 'Cách xuất báo giá ra PDF hoặc Excel?'),
    tp('hd', 'Cập nhật số', QS_ICONS.bulb, 'Làm sao cập nhật tờ bìa theo bóc tách mới nhất?'),
  ],
  muahang: [
    tp('don', 'Đơn đã gửi', QS_ICONS.cart, 'Các đơn mua hàng đã gửi của dự án và trạng thái?'),
    tp('dexuat', 'Đề xuất', QS_ICONS.doc, 'Các đề xuất chiết khấu / thanh toán đang chờ duyệt?'),
    tp('ncc', 'Nhà cung cấp', QS_ICONS.building, 'Nhà cung cấp nào chiếm nhiều tiền nhất trong dự án?'),
    tp('thanhtoan', 'Thanh toán', QS_ICONS.money, 'Tình hình thanh toán nhà cung cấp của dự án?'),
    tp('hd', 'Cách gửi đơn', QS_ICONS.bulb, 'Cách gửi đơn mua hàng cho nhà cung cấp?'),
  ],
  duan: [
    tp('tiendo', 'Tiến độ dự án', ICON_LINES, 'Tiến độ và trạng thái dự án đang mở thế nào?'),
    tp('thongtin', 'Thông tin dự án', QS_ICONS.navDuan, 'Thông tin dự án đang mở: khách hàng, trạng thái, ngày?'),
    tp('tailieu', 'Tài liệu', QS_ICONS.doc, 'Dự án đang mở có những tài liệu nào?'),
    tp('yeucau', 'Yêu cầu sửa', QS_ICONS.edit, 'Có yêu cầu sửa dự án nào đang chờ duyệt?'),
    tp('hd', 'Cách thêm ảnh', QS_ICONS.bulb, 'Cách thêm ảnh và tài liệu cho dự án?'),
  ],
  sanpham: [
    tp('thongke', 'Thống kê SP', QS_ICONS.gauge, 'Có bao nhiêu sản phẩm, đã duyệt và chưa duyệt?'),
    tp('chuaduyet', 'Chưa duyệt', QS_ICONS.clock, 'Liệt kê sản phẩm chưa duyệt'),
    tp('thuonghieu', 'Thương hiệu', QS_ICONS.tag, 'Thương hiệu nào có nhiều sản phẩm nhất?'),
    tp('timsp', 'Tìm sản phẩm', QS_ICONS.search, 'Tìm sản phẩm đèn âm trần'),
    tp('timct', 'Tìm công tác', QS_ICONS.wrench, 'Tìm công tác trát tường'),
  ],
  import: [
    tp('nhapdo', 'Bản nhập dở', QS_ICONS.doc, 'Bản nhập dữ liệu đang dở của tôi có những gì?'),
    tp('themsp', 'Thêm sản phẩm', QS_ICONS.navImport, 'Tôi muốn thêm sản phẩm mới vào danh mục'),
    tp('congtac', 'Thêm công tác', QS_ICONS.wrench, 'Cách thêm công tác Phần thô mới?'),
    tp('chuaduyet', 'Chưa duyệt', QS_ICONS.clock, 'Có bao nhiêu sản phẩm chưa duyệt?'),
    tp('trung', 'Kiểm trùng', QS_ICONS.search, 'Tìm sản phẩm đã có trước khi nhập: đèn âm trần'),
  ],
  dsncc: [
    tp('dsncc', 'Nhà cung cấp', QS_ICONS.building, 'Liệt kê các nhà cung cấp và số sản phẩm của mỗi bên'),
    tp('nhieusp', 'Nhiều SP nhất', QS_ICONS.gauge, 'Nhà cung cấp nào có nhiều sản phẩm nhất?'),
    tp('hoso', 'Chưa có hồ sơ', QS_ICONS.doc, 'Nhà cung cấp nào chưa có hồ sơ?'),
    tp('thuonghieu', 'Thương hiệu', QS_ICONS.tag, 'Thương hiệu nào có nhiều sản phẩm nhất?'),
    tp('timsp', 'Tìm sản phẩm', QS_ICONS.search, 'Tìm sản phẩm đèn âm trần'),
  ],
  dsntk: [
    tp('dsntk', 'Đơn vị thiết kế', QS_ICONS.building, 'Liệt kê các đơn vị thiết kế đang hợp tác'),
    tp('kts', 'Kiến trúc sư', QS_ICONS.edit, 'Có những kiến trúc sư nào?'),
    tp('studio', 'Studio', QS_ICONS.layers, 'Có những studio thiết kế nào?'),
    tp('nhieuda', 'Nhiều dự án nhất', QS_ICONS.gauge, 'Đơn vị thiết kế nào có nhiều dự án nhất?'),
    tp('dangLam', 'Dự án đang làm', ICON_FOLDER, 'Liệt kê các dự án đang thực hiện'),
  ],
}
/* chip công cụ: mở công cụ, không hỏi trợ lý (vẫn bấm được khi trợ lý chưa bật) */
const TOOLS = [
  /* Báo lỗi: mở hộp chụp màn hình + gửi phòng IT (không hỏi trợ lý) */
  { key: 'baoloi', label: 'Báo lỗi', icon: '<path d="M8 2l1.9 1.9M16 2l-1.9 1.9M9 7.1V6a3 3 0 0 1 6 0v1.1"/><path d="M12 20c-3.3 0-6-2.7-6-6v-3a4 4 0 0 1 4-4h4a4 4 0 0 1 4 4v3c0 3.3-2.7 6-6 6z"/><path d="M12 20v-9M6.5 13H3M21 13h-3.5"/>', bug: true },
  { key: 'kiemexcel', label: 'Kiểm tra Excel', icon: '<path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><path d="M14 2v6h6"/><path d="m9 15 2 2 4-4"/>', excel: true },
  { key: 'nhapexcel', label: 'Nhập Excel', icon: '<path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><path d="M14 2v6h6"/><path d="M12 18v-6M9 15h6"/>', excel: true, nhap: true },
  /* Chụp hình / Ảnh -> chữ / Quay màn hình (CaptureTools, MarkUp 2026-11-16 18:51) */
  { key: 'chuphinh', label: 'Chụp hình', icon: '<path d="M14.5 4h-5L7 7H4a2 2 0 0 0-2 2v9a2 2 0 0 0 2 2h16a2 2 0 0 0 2-2V9a2 2 0 0 0-2-2h-3z"/><circle cx="12" cy="13" r="3"/>', cap: 'shot' },
  { key: 'anhchu', label: 'Ảnh → chữ', icon: '<path d="M3 7V5a2 2 0 0 1 2-2h2M17 3h2a2 2 0 0 1 2 2v2M21 17v2a2 2 0 0 1-2 2h-2M7 21H5a2 2 0 0 1-2-2v-2M8 8h8M12 8v8"/>', cap: 'ocr' },
  { key: 'quaymh', label: 'Quay màn hình', icon: '<rect x="2" y="5" width="14" height="14" rx="2"/><path d="m22 8-6 4 6 4z"/>', cap: 'rec' },
]
/* tab quản lý sản phẩm: "thêm sản phẩm" là tạo sản phẩm mới; tab khác là thêm vào bóc tách (khớp tabSanPham ở assistant/product_form.go) */
const TAB_SP = ['sanpham', 'import', 'dsncc']
/* ghi chú kèm file nói rõ là kiểm tra thì không coi là nhập sản phẩm */
const KIEM_RE = /kiểm (tra|lỗi)|chính tả|đối chiếu/i
/* màn chào chia 2 nhóm: chủ đề hỏi trợ lý (theo tab) | công cụ (Báo lỗi, chụp / quay màn hình); dsduan dùng bộ của duan */
const tabKey = tab => (tab === 'dsduan' ? 'duan' : tab)
const topicGroups = tab => [['Chủ đề', TAB_TOPICS[tabKey(tab)] || TOPICS], ['Công cụ', TOOLS]]
const SUGGESTIONS = ['Dự án nào sắp hoàn thành?', 'Hạng mục nào nhiều tiền nhất trong dự án đang mở?', 'Tìm công tác trát tường']
const TAB_SUGGEST = {
  dash: ['Có bao nhiêu dự án đang thực hiện?', 'Tổng giá trị các dự án đang thực hiện?', 'Cách tạo dự án mới?'],
  boc: ['Bóc tách có bao nhiêu dòng?', 'Thương hiệu nào dùng nhiều nhất trong dự án?', 'Cách nhập dòng từ file CSV?'],
  chiphi: ['Tổng tiền đã gồm VAT chưa?', 'Hạng mục nào đang lỗ hoặc biên thấp?', 'Cách xuất Excel chi phí?'],
  export: ['Tổng báo giá chưa VAT là bao nhiêu?', 'Báo giá gồm bao nhiêu mục lớn?', 'Cách thêm đợt thanh toán?'],
  muahang: ['Dòng nào đã quá ngày cần đặt hàng?', 'Đề xuất nào đang chờ duyệt?', 'Cách gửi đề xuất chiết khấu?'],
  duan: ['Dự án đang mở do ai phụ trách?', 'Dự án có bao nhiêu bản nháp?', 'Cách đổi tên bản nháp?'],
  sanpham: ['Hạng mục nào có nhiều sản phẩm nhất?', 'Nhà cung cấp nào có nhiều sản phẩm nhất?', 'Cách duyệt sản phẩm?'],
  import: ['Bản nhập dở có bao nhiêu sản phẩm?', 'Tải file mẫu ở đâu?', 'Sản phẩm mới nhập khi nào được duyệt?'],
  dsncc: ['Nhà cung cấp nào bán đèn?', 'Có bao nhiêu nhà cung cấp?', 'Nhà cung cấp nào có xuất xứ Nhật Bản?'],
  dsntk: ['Có bao nhiêu đơn vị thiết kế?', 'Đơn vị thiết kế nào ở Hà Nội?', 'Studio nào làm phong cách hiện đại?'],
}
const NOTE_OFF = 'Trợ lý AI chưa bật trên máy chủ'
const NOTE_LOGIN = 'Đăng nhập để hỏi Dezbot'

/* Giờ gửi / nhận tin, dạng 09:05 */
const hhmm = d => (d ? String(d.getHours()).padStart(2, '0') + ':' + String(d.getMinutes()).padStart(2, '0') : '')

const ACT_LIST_FOLD = 5
function ActCardMulti({ m, targets, activeNavKey, onLocate }) {
  const [expanded, setExpanded] = useState(false)
  const shown = expanded ? targets : targets.slice(0, ACT_LIST_FOLD)
  const rest = targets.length - shown.length
  return (
    <div className="qs-ai-act-card ok multi" role="status">
      <div className="qs-ai-act-top">
        <QsIcon name="check" size={11} stroke={3} />
        <span className="qs-ai-act-status">{m.summary || m.title}</span>
        <span className="qs-ai-time">{hhmm(m.at)}</span>
      </div>
      <div className="qs-ai-act-list">
        {shown.map(t => (
          <button key={t.navKey} type="button" className={`qs-ai-act-item${activeNavKey === t.navKey ? ' active' : ''}`}
            title={'Mở ' + t.label + ' trên ' + t.tabLabel} onClick={() => onLocate(t)}>
            <span className="qs-ai-act-info">
              <b>{t.label}</b>
              {t.sub && <span className="qs-ai-act-sub">{t.sub}</span>}
            </span>
            <span className="qs-ai-act-go" aria-hidden="true">
              <QsIcon name="left" size={12} stroke={2.4} className="qs-ai-act-arr" />
            </span>
          </button>
        ))}
      </div>
      {targets.length > ACT_LIST_FOLD && (
        <button type="button" className="qs-ai-act-more" onClick={() => setExpanded(v => !v)}>
          {expanded ? 'Thu gọn' : 'Xem thêm ' + rest + ' dòng'}
        </button>
      )}
    </div>
  )
}

/* Chân tin trả lời: cảnh báo lượt (khi < 20) */
function MetaInfo({ m }) {
  if (typeof m.remaining !== 'number' || m.remaining >= 20) return null
  return <span className="qs-ai-left">Còn {m.remaining} lượt</span>
}

export default function Dezbot({ open, onToggle, onClose, onResize, onResizingChange, canAsk }) {
  const [messages, setMessages] = useState([])
  const [input, setInput] = useState('')
  const [excelFile, setExcelFile] = useState(null)
  const [fileMode, setFileMode] = useState('nhap')   // việc làm với file đính kèm: nhap (thêm sản phẩm) | kiem (chính tả)
  const [resizing, setResizing] = useState(false)
  const [status, setStatus] = useState(null)   // kết quả /assistant/qs/status; {failed:true} = không đọc được, vẫn cho hỏi
  const [busy, setBusy] = useState(false)
  const [copied, setCopied] = useState(0)   // id tin vừa sao chép (hiện dấu tích 1,5 giây)
  const [activeNavKey, setActiveNavKey] = useState('')   // khoá thẻ vừa bấm định vị (sp:<key>, boc:..., da:..., mh-...)
  const [pst, setPst] = useState({})        // trạng thái thẻ đề xuất theo id: {st: cho | dang | xong | loi | huy | het, msg, rows?: {tid: {st: dang | xong | loi, msg}}}
  const [batchModalProp, setBatchModalProp] = useState(null)
  const [now, setNow] = useState(() => Date.now())   // đồng hồ cho thẻ hết hạn
  const running = useRef(new Set())         // thẻ đang xác nhận / đang ghi: bấm 2 lần không ghi 2 lần
  const batchDoneRef = useRef({})           // lưu danh sách dòng đã ghi của từng thẻ boc.themLo để tránh stale closure
  const gen = useRef(0)                     // đổi khi Hội thoại mới / đăng xuất: kết quả ghi về sau không thêm vào hội thoại cũ
  const inputRef = useRef(null)
  const fileInputRef = useRef(null)
  const logRef = useRef(null)
  const panelRef = useRef(null)
  const seq = useRef(0)
  const ctrlRef = useRef(null)   // AbortController của câu đang hỏi
  const reqSeq = useRef(0)       // số thứ tự câu hỏi: kết quả về trễ (đã huỷ / đã hỏi câu khác) thì bỏ
  const cur = useQsStore(s => s.cur)
  const tab = useQsStore(s => s.tab)
  const curMa = cur ? cur.maDA : ''
  const canNhap = useQsCan()('import', 'create') && TAB_SP.indexOf(tab) >= 0
  const openRef = useRef(open)
  openRef.current = open
  const entry = useProductEntry((ok, text) => addAct(gen.current, { tieuDe: 'Nhập sản phẩm mới', thaoTac: 'them', nhom: 'sp' }, ok, text))
  const mode = canNhap ? fileMode : 'kiem'

  const aiOff = !!status && status.aiEnabled === false
  const locked = !canAsk || aiOff
  const maxText = (status && status.maxText) || MAX_TEXT
  const maxMessages = (status && status.maxMessages) || MAX_MESSAGES
  const tooLong = input.trim().length > maxText

  /* đóng Dezbot trước khi chụp để khung trợ lý không che màn hình cần báo lỗi */
  function openBug() { onClose(); setTimeout(() => openBugReport('QS'), 280) }
  function openCap(m) { onClose(); setTimeout(() => openCapture(m), 280) }

  async function newChat() {
    if (entry.dirty && !await qsConfirm({ title: 'Bỏ bảng nhập sản phẩm chưa lưu?', note: 'Hội thoại mới sẽ xoá bảng nhập đang điền dở.', ok: 'Bỏ và tạo mới', huy: 'Giữ lại', nguyHiem: true })) return
    cancelAsk()
    gen.current++
    batchDoneRef.current = {}
    setMessages([]); setPst({}); setBatchModalProp(null); setActiveNavKey(''); setExcelFile(null)
    entry.clear()
  }

  /* Huỷ câu đang hỏi: bỏ bong bóng chờ, không báo lỗi */
  function cancelAsk() {
    reqSeq.current++
    if (ctrlRef.current) ctrlRef.current.abort()
    ctrlRef.current = null
    setBusy(false)
  }

  useEffect(() => { if (open) inputRef.current?.focus() }, [open])
  useEffect(() => () => { reqSeq.current++; if (ctrlRef.current) ctrlRef.current.abort() }, [])
  /* Đổi dự án: huỷ câu đang hỏi, đóng modal lô, thẻ đề xuất chưa xác nhận hết hiệu lực (đóng tạm drawer KHÔNG huỷ câu AI đang chạy) */
  useEffect(() => { cancelAsk(); batchDoneRef.current = {}; setBatchModalProp(null); expireAll('Đã đổi dự án nên đề xuất hết hiệu lực, không ghi gì') }, [curMa])   // eslint-disable-line react-hooks/exhaustive-deps
  /* Đăng xuất: quên hội thoại và trạng thái trợ lý của người trước */
  useEffect(() => { if (!canAsk) { cancelAsk(); gen.current++; batchDoneRef.current = {}; setMessages([]); setPst({}); setBatchModalProp(null); setActiveNavKey(''); setExcelFile(null); setStatus(null); entry.clear() } }, [canAsk])   // eslint-disable-line react-hooks/exhaustive-deps
  /* Còn thẻ chờ xác nhận: 15 giây xem lại hạn 1 lần */
  const pendingProps = messages.some(m => (m.props || []).some(p => !pst[p.id] || pst[p.id].st === 'cho'))
  useEffect(() => {
    if (!pendingProps) return
    const t = setInterval(() => setNow(Date.now()), 15000)
    return () => clearInterval(t)
  }, [pendingProps])
  useEffect(() => {
    if (!open || !canAsk || status) return
    const c = new AbortController()
    getDezbotStatus(c.signal).then(r => setStatus(r || { failed: true })).catch(e => { if (!isAbort(e)) setStatus({ failed: true }) })
    return () => c.abort()
  }, [open, canAsk, status])
  /* có hội thoại: cuộn xuống tin mới nhất; màn chào: về đầu để thấy lời chào */
  useEffect(() => {
    const el = logRef.current
    if (el) el.scrollTop = messages.length || busy ? el.scrollHeight : 0
  }, [messages, busy])
  /* Ô nhập tự cao theo nội dung, tối đa max-height trong CSS (~5 dòng) rồi cuộn */
  useLayoutEffect(() => {
    const el = inputRef.current
    if (!el) return
    el.style.height = 'auto'
    el.style.height = Math.max(36, el.scrollHeight) + 'px'
  }, [input, open])
  useEffect(() => {
    if (!copied) return
    const t = setTimeout(() => setCopied(0), 1500)
    return () => clearTimeout(t)
  }, [copied])

  function copyReply(m) {
    const done = () => setCopied(m.id)
    try {
      navigator.clipboard.writeText(mdPlain(m.text)).then(done, () => qsToast('Không sao chép được, hãy bôi đen rồi sao chép'))
    } catch { qsToast('Không sao chép được, hãy bôi đen rồi sao chép') }
  }

  /* Thẻ chưa xác nhận -> hết hiệu lực (đổi dự án); giữ nguyên thẻ danh mục sản phẩm (nhom === 'sp') */
  function expireAll(msg) {
    setPst(prev => {
      const out = { ...prev }
      messages.forEach(m => (m.props || []).forEach(p => { if (isProjProp(p) && (!out[p.id] || out[p.id].st === 'cho')) out[p.id] = { ...(out[p.id] || {}), st: 'het', msg: restMsg(msg, out[p.id]) } }))
      return out
    })
  }
  const propSt = p => {
    const x = pst[p.id]
    if (x && x.st !== 'cho') return x
    if (now > p._exp) return { ...(x || {}), st: 'het', msg: restMsg(msgQuaHan(p), x) }
    return x || { st: 'cho' }
  }
  /* Kết quả ghi / huỷ đề xuất thêm vào hội thoại (role act -> "action" gửi máy chủ) để lượt sau Dezbot biết.
     dts = các đối tượng vừa ghi khi xác nhận từng phần (thẻ nhiều đối tượng) */
  function addAct(g, p, ok, text, dts, meta) {
    if (g !== gen.current) return
    let ai = ''
    if (dts) {
      const ten = dts.slice(0, ACT_MAX_DT).map(dtLabel).join('; ') + (dts.length > ACT_MAX_DT ? '; và ' + (dts.length - ACT_MAX_DT) + ' đối tượng khác' : '')
      ai = ', ' + dts.length + '/' + (p.doiTuong || []).length + ' đối tượng: ' + ten
    }
    const extra = meta && typeof meta === 'object' ? { title: meta.title, tag: meta.tag, summary: meta.summary, targets: meta.targets } : {}
    setMessages(prev => [...prev, { id: ++seq.current, role: 'act', ok, text: 'Đề xuất "' + p.tieuDe + '" (' + (OP_VN[p.thaoTac] || p.thaoTac) + ' · ' + (NHOM_VN[p.nhom] || p.nhom) + ')' + ai + ': ' + text, ...extra, at: new Date() }])
  }
  function cancelProp(p) {
    if (running.current.has(p.id) || propSt(p).st !== 'cho') return
    const k = soXong(pst[p.id])
    setPst(prev => ({ ...prev, [p.id]: { ...(prev[p.id] || {}), st: 'huy', msg: k ? 'Đã huỷ phần còn lại, không ghi thêm' : '' } }))
    addAct(gen.current, p, false, k ? 'người dùng đã huỷ phần còn lại (trước đó đã ghi ' + k + ' đối tượng), không ghi thêm' : 'người dùng đã huỷ, không ghi gì')
  }
  /* tids: thẻ nhiều đối tượng (splitIds) - chỉ ghi các đối tượng này (bỏ dòng đã ghi); thẻ thường: cả thẻ */
  async function confirmProp(p, tids) {
    if (running.current.has(p.id) || propSt(p).st !== 'cho') return
    const ids = splitIds(p)
    let part = null
    if (ids) {
      const rows = (pst[p.id] || {}).rows || {}
      part = (Array.isArray(tids) ? tids.map(String) : ids).filter(t => ids.includes(t) && !(rows[t] && rows[t].st === 'xong'))
      if (!part.length) return
    }
    running.current.add(p.id)
    const g = gen.current
    const upd = fn => { if (g === gen.current) setPst(prev => ({ ...prev, [p.id]: fn(prev[p.id] || { st: 'cho' }) })) }
    const set = x => upd(cur => (cur.rows ? { ...x, rows: cur.rows } : x))
    /* ghi trạng thái các dòng vừa xác nhận; đủ mọi dòng đã ghi -> cả thẻ xong */
    const setRows = (x, rowTargets) => upd(cur => {
      const rows = { ...(cur.rows || {}) }
      part.forEach(t => {
        const tgt = rowTargets ? targetForRow(rowTargets, t) : null
        rows[t] = tgt ? { ...x, target: tgt } : x
      })
      return ids.every(t => rows[t] && rows[t].st === 'xong') ? { st: 'xong', msg: 'Đã ghi hết ' + ids.length + ' đối tượng', rows } : { ...cur, rows }
    })
    const dts = part ? (p.doiTuong || []).filter(d => part.includes(String(d.id))) : p.doiTuong || []
    try {
      if (p.nguyHiem) {
        const ten = dts.map(d => d.ten + (d.chiTiet ? ' (' + d.chiTiet + ')' : d.ma && d.ma !== d.ten ? ' (' + d.ma + ')' : ''))
        const ok = await qsConfirm({
          title: p.tieuDe + '?',
          note: (p.thaoTac === 'xoa' ? 'Sẽ xoá ' : 'Sẽ ' + (OP_VN[p.thaoTac] || p.thaoTac).toLowerCase() + ' ') + (part ? part.length : p.soDong) + ' mục ở ' + (NHOM_VN[p.nhom] || p.nhom)
            + (p.thaoTac === 'xoa' ? '. Dữ liệu bị xoá có thể không lấy lại được.' : '.'),
          dong: ten,
          ok: p.thaoTac === 'xoa' ? 'Xoá' : 'Xác nhận',
          nguyHiem: true,
        })
        if (!ok || g !== gen.current) return
      }
      const st = getState()
      const ma = st.cur ? st.cur.maDA : ''
      if (Date.now() > p._exp) { upd(cur => ({ ...cur, st: 'het', msg: restMsg(msgQuaHan(p), cur) })); return }
      if (isProjProp(p) && (p._maDA || '') !== ma) { upd(cur => ({ ...cur, st: 'het', msg: restMsg('Đã đổi dự án nên đề xuất hết hiệu lực, không ghi gì', cur) })); return }
      if (part) setRows({ st: 'dang' }); else set({ st: 'dang' })
      const r = await runProposal(p, { maDA: ma, tab: st.tab || '' }, part || undefined)
      if (r.ok) {
        const msg = r.msg || 'Đã ghi ' + r.n + ' mục'
        const targets = extractProposalTargets(p, part, r, getState())
        if (part) setRows({ st: 'xong', msg }, targets); else set({ st: 'xong', msg, targets })
        qsToast(msg)
        const actMeta = {
          title: p.tieuDe,
          tag: (OP_VN[p.thaoTac] || p.thaoTac) + ' · ' + (NHOM_VN[p.nhom] || p.nhom),
          summary: msg,
          targets,
        }
        addAct(g, p, true, r.msg ? r.msg.charAt(0).toLowerCase() + r.msg.slice(1) : 'đã ghi ' + r.n + ' mục', part ? dts : null, actMeta)
      } else {
        if (part && Array.isArray(r.okTids) && r.okTids.length > 0) {
          const okSet = new Set(r.okTids.map(String))
          const okTargets = extractProposalTargets(p, r.okTids, r, getState())
          upd(cur => {
            const rows = { ...(cur.rows || {}) }
            part.forEach(t => {
              if (okSet.has(String(t))) {
                const tgt = targetForRow(okTargets, t)
                rows[t] = tgt ? { st: 'xong', msg: 'Đã ghi', target: tgt } : { st: 'xong', msg: 'Đã ghi' }
              } else {
                rows[t] = { st: 'loi', msg: (r.rowErrors && r.rowErrors[t]) || r.error }
              }
            })
            return ids.every(t => rows[t] && rows[t].st === 'xong') ? { st: 'xong', msg: 'Đã ghi hết ' + ids.length + ' đối tượng', rows } : { ...cur, rows }
          })
        } else if (part) setRows({ st: 'loi', msg: r.error }); else set({ st: 'loi', msg: r.error })
        qsToast(r.error)   // câu tổng kết của hàm ghi có thể đã đè câu lỗi máy chủ trên màn hình
        addAct(g, p, false, (r.stale ? 'không ghi vì dữ liệu đã đổi: ' : 'lỗi, chưa ghi: ') + r.error, part ? dts : null)
      }
    } finally {
      running.current.delete(p.id)
    }
  }

  async function applyBatchProp(p, selectedItems) {
    if (!p || running.current.has(p.id) || !Array.isArray(selectedItems) || !selectedItems.length) return { ok: false, error: 'Chưa chọn dòng nào' }
    if (Date.now() > p._exp) {
      setPst(prev => ({ ...prev, [p.id]: { ...(prev[p.id] || {}), st: 'het', msg: restMsg(msgQuaHan(p), prev[p.id]) } }))
      return { ok: false, error: msgQuaHan(p) }
    }
    const st = getState()
    const ma = st.cur ? st.cur.maDA : ''
    if ((p._maDA || '') !== ma) {
      const msg = 'Đã đổi dự án nên đề xuất hết hiệu lực, không ghi gì'
      setPst(prev => ({ ...prev, [p.id]: { ...(prev[p.id] || {}), st: 'het', msg } }))
      return { ok: false, error: msg }
    }
    running.current.add(p.id)
    const g = gen.current
    setPst(prev => ({ ...prev, [p.id]: { ...(prev[p.id] || {}), st: 'dang', msg: 'Đang thêm ' + selectedItems.length + ' dòng...' } }))
    try {
      const patched = { ...p, thucThi: { ...(p.thucThi || {}), items: selectedItems } }
      const r = await runProposal(patched, { maDA: ma, tab: st.tab || '' })
      const newXong = Array.isArray(r.meta && r.meta.xong) ? r.meta.xong : []
      const newLoi = Array.isArray(r.meta && r.meta.loi) ? r.meta.loi : []
      const prevXong = Array.isArray(batchDoneRef.current[p.id]) ? batchDoneRef.current[p.id] : []
      const allXong = [...prevXong, ...newXong]
      if (g === gen.current) {
        batchDoneRef.current[p.id] = allXong
        if (r.ok) {
          const msg = r.msg || 'Đã thêm ' + allXong.length + ' dòng'
          const targets = extractProposalTargets(p, null, { ...r, meta: { ...(r.meta || {}), xong: allXong } }, getState())
          setPst(prev => {
            const pXong = Array.isArray(prev[p.id] && prev[p.id].xong) ? prev[p.id].xong : prevXong
            const merged = pXong.length >= allXong.length ? pXong : allXong
            return { ...prev, [p.id]: { st: 'xong', msg, xong: merged, loi: [], undone: false, targets } }
          })
          qsToast(msg)
          addAct(g, p, true, msg.charAt(0).toLowerCase() + msg.slice(1), null, {
            title: p.tieuDe,
            tag: (OP_VN[p.thaoTac] || p.thaoTac) + ' · ' + (NHOM_VN[p.nhom] || p.nhom),
            summary: msg,
            targets,
          })
          setBatchModalProp(null)
        } else {
          setPst(prev => {
            const pXong = Array.isArray(prev[p.id] && prev[p.id].xong) ? prev[p.id].xong : prevXong
            const merged = pXong.length > prevXong.length ? [...pXong, ...newXong] : allXong
            batchDoneRef.current[p.id] = merged
            return { ...prev, [p.id]: { st: merged.length ? 'cho' : 'loi', msg: r.error, xong: merged, loi: newLoi, undone: false } }
          })
          qsToast(r.error)
          addAct(g, p, false, 'lỗi khi thêm lô: ' + r.error)
        }
      }
      return r
    } finally {
      running.current.delete(p.id)
    }
  }

  async function undoBatchProp(p) {
    if (!p || running.current.has(p.id)) return
    const doneRows = Array.isArray((pst[p.id] || {}).xong) ? pst[p.id].xong : []
    const lineIds = doneRows.map(x => x && x.lineId).filter(Boolean)
    const ptIds = doneRows.map(x => x && x.ptId).filter(Boolean)
    if (!lineIds.length && !ptIds.length) return
    running.current.add(p.id)
    const g = gen.current
    try {
      let removed = 0
      if (lineIds.length) {
        const n = await deleteLines(lineIds, { confirm: true })
        if (!n) return
        removed += n
      } else if (ptIds.length) {
        const ok = await qsConfirm('Gỡ ' + ptIds.length + ' hạng mục Phần thô vừa thêm khỏi dự án?')
        if (!ok) return
      }
      if (ptIds.length) {
        const ptSet = new Set(ptIds)
        const curPT = JSON.parse(JSON.stringify(ptNow().phanTho || []))
        let ptRemoved = 0
        const nextPT = curPT
          .map(sec => {
            if (!sec || !Array.isArray(sec.items)) return sec
            const kept = sec.items.filter(it => {
              if (it && it._dzId && ptSet.has(it._dzId)) {
                ptRemoved++
                return false
              }
              return true
            })
            return { ...sec, items: kept }
          })
          .filter(sec => !(sec && sec.t === DEZBOT_PT_SEC && Array.isArray(sec.items) && sec.items.length === 0))
        if (ptRemoved > 0) {
          ptPersist(nextPT)
          await projDataFlush_()
          removed += ptRemoved
        }
      }
      if (removed > 0 && g === gen.current) {
        delete batchDoneRef.current[p.id]
        setPst(prev => ({ ...prev, [p.id]: { ...(prev[p.id] || {}), undone: true, st: 'huy', msg: 'Đã gỡ ' + removed + ' dòng / hạng mục vừa thêm' } }))
        addAct(g, p, true, 'đã gỡ ' + removed + ' dòng / hạng mục của lô vừa thêm')
      }
    } finally {
      running.current.delete(p.id)
    }
  }

  const handleLocateProduct = useCallback(async card => {
    if (!card) return
    const ok = await locateProduct(card)
    if (ok) setActiveNavKey('sp:' + String(card.key || ''))
  }, [])

  const handleQuickAddProduct = useCallback(async card => {
    if (!card) return false
    const st0 = getState()
    if (st0.boot !== 'ready') {
      qsToast('Danh mục sản phẩm đang tải, thử lại sau giây lát')
      return false
    }
    if (!st0.cur || !st0.cur.maDA) {
      qsToast('Chưa mở dự án nào để thêm sản phẩm')
      return false
    }
    if (isSharedProj(st0.cur)) {
      qsToast(SHARE_RO_MSG)
      return false
    }
    if (st0.syncing) {
      qsToast('QS đang đồng bộ dữ liệu, thử lại sau giây lát')
      return false
    }
    if (card.loai === 'congTac' || card.ctId) {
      const ct = await findLiveCongTac(card.ctId)
      if (!ct) {
        qsToast('Không tìm thấy công tác trong thư viện hiện tại')
        return false
      }
      const node = String(card.maHangMuc || '3.1')
      if (node === '3.1' || node.startsWith('3.1.')) {
        const res = await addCongTacOrPtItems(st0.cur.maDA, [{
          tid: '1',
          ctId: String(ct.id),
          ten: ct.ten || card.ten || '',
          dvt: ct.dvt || card.dvt || 'Gói',
          soLuong: 1,
          donGia: ctAn_(ct, 'dg') ? 0 : (Number(ct.dg) || 0),
          anDg: !!ctAn_(ct, 'dg'),
        }])
        if (!res.ok) { qsToast(res.error); return false }
        qsToast('Đã thêm công tác vào Phần thô: ' + (ct.ten || card.ten || ''))
        return true
      }
      const prod = buildCongTacProd(ct, card)
      const r = await addProdObj(prod, { sl: 1, floor: '', node, noMerge: true })
      return !!(r && r.lineId)
    }
    let live = findLiveProductCard(st0.products, card)
    if (!live) {
      await reloadProducts()
      live = findLiveProductCard(getState().products, card)
    }
    if (!live) {
      qsToast('Không tìm thấy sản phẩm trong danh mục hiện tại')
      return false
    }
    if (!spBocOk_(live)) {
      qsToast(SP_CHUA_DUYET_BOC)
      return false
    }
    const st = getState()
    if (cutRow(live, placeCfg(st.dezonNoi, 'boc')) === null) {
      qsToast('Bạn không có quyền đưa sản phẩm kho chung này vào bóc tách')
      return false
    }
    const node = String(spNodeCodeOf_(live) || prodNode_(live, st.node, false) || st.node || '')
    const r = await addProdObj(live, { sl: 1, floor: '', node })
    return !!(r && r.lineId)
  }, [])

  const handleLocateTarget = useCallback(async target => {
    if (!target) return
    const ok = await locateTarget(target)
    if (ok) setActiveNavKey(String(target.navKey || ''))
  }, [])

  function pickExcelFile(e) {
    const f = e && e.target && e.target.files && e.target.files[0]
    if (e && e.target) e.target.value = ''
    if (!f) return
    const name = String(f.name || '')
    const lower = name.toLowerCase()
    if (lower.endsWith('.xls')) {
      qsToast('Định dạng .xls cũ chưa hỗ trợ — hãy lưu lại thành .xlsx rồi chọn lại')
      return
    }
    if (!lower.endsWith('.xlsx') && !lower.endsWith('.csv')) {
      qsToast('Chỉ hỗ trợ file .xlsx hoặc .csv')
      return
    }
    if (f.size > MAX_EXCEL_BYTES) {
      qsToast('File quá lớn (tối đa 30MB)')
      return
    }
    setExcelFile(f)
    inputRef.current?.focus()
  }

  function pickFile(m) {
    setFileMode(m)
    fileInputRef.current?.click()
  }

  /* gắn bảng nhập vào tin trả lời; đang mở Dezbot thì mở bảng luôn */
  function attachForm(form) {
    const id = entry.add(form)
    if (openRef.current) entry.setOpenId(id)
    return id
  }

  /* File Excel / CSV -> bảng nhập sản phẩm mới (chưa ghi gì) */
  function runImport(file, rawNote, retry) {
    if (busy || locked || !file) return
    const note = (rawNote || '').trim()
    const base = messages.filter(m => m.role !== 'err')
    setMessages(retry ? base : [...base, { id: ++seq.current, role: 'user', text: 'Nhập sản phẩm từ file ' + file.name + (note ? ': ' + note : ''), at: new Date() }])
    setInput('')
    setExcelFile(null)
    const ctrl = new AbortController()
    if (ctrlRef.current) ctrlRef.current.abort()
    ctrlRef.current = ctrl
    const my = ++reqSeq.current
    setBusy(true)
    loadSpecs()
      .then(specs => readProductFile(file, note, tab || '', specs, ctrl.signal))
      .then(({ form, remaining }) => {
        if (my !== reqSeq.current) return
        const n = form.rows.length
        const text = n ? 'Đã đọc ' + n + ' sản phẩm từ file ' + file.name + ', chưa lưu gì. Kiểm lại các ô có dấu * trong bảng rồi bấm **Thêm sản phẩm**.'
          : 'Không tìm thấy sản phẩm nào trong file ' + file.name + '. Hãy kiểm lại file có bảng sản phẩm với cột tên hoặc mã.'
        setMessages(prev => [...prev, { id: ++seq.current, role: 'bot', text, remaining, formId: n ? attachForm(form) : '', at: new Date() }])
        if (typeof remaining === 'number') setStatus(s => (s ? { ...s, remaining } : s))
      })
      .catch(e => {
        if (my !== reqSeq.current || isAbort(e)) return
        if (e && e.status === 503) setStatus(s => ({ ...(s || {}), aiEnabled: false }))
        setMessages(prev => [...prev, { id: ++seq.current, role: 'err', text: String((e && e.message) || 'Không đọc được file'), redo: { file, note } }])
      })
      .finally(() => {
        if (my !== reqSeq.current) return
        ctrlRef.current = null
        setBusy(false)
      })
  }

  function runSpellcheck(file, rawNote) {
    if (busy || locked || !file) return
    const note = (rawNote || '').trim()
    const base = messages.filter(m => m.role !== 'err')
    const userText = note ? 'Kiểm tra file ' + file.name + ': ' + note : 'Kiểm tra lỗi chính tả sản phẩm theo file ' + file.name
    setMessages([...base, { id: ++seq.current, role: 'user', text: userText, at: new Date() }])
    setInput('')
    setExcelFile(null)
    const ctrl = new AbortController()
    if (ctrlRef.current) ctrlRef.current.abort()
    ctrlRef.current = ctrl
    const my = ++reqSeq.current
    setBusy(true)
    spellcheckDezbotExcel(file, note, tab || '', ctrl.signal)
      .then(r => {
        if (my !== reqSeq.current) return
        const x = r || {}
        const nowMs = Date.now()
        const props = (Array.isArray(x.proposals) ? x.proposals : []).filter(p => p && p.id).map(p => ({ ...p, _exp: nowMs + propTtlOf(p), _maDA: isProjProp(p) ? (curMa || '') : '' }))
        setMessages(prev => [...prev, { id: ++seq.current, role: 'bot', text: x.reply || '', engine: x.engine, remaining: x.remaining, spellcheck: x.spellcheck || null, props, at: new Date() }])
        if (typeof x.remaining === 'number') setStatus(s => (s ? { ...s, remaining: x.remaining } : s))
      })
      .catch(e => {
        if (my !== reqSeq.current || isAbort(e)) return
        if (e && e.status === 503) { setStatus(s => ({ ...(s || {}), aiEnabled: false })); return }
        const text = e && e.status === 423 ? 'QS đang tải dữ liệu mới, thử lại sau giây lát' : String((e && e.message) || 'Không kiểm tra được file Excel')
        setMessages(prev => [...prev, { id: ++seq.current, role: 'err', text }])
      })
      .finally(() => {
        if (my !== reqSeq.current) return
        ctrlRef.current = null
        setBusy(false)
      })
  }

  /* retry = gửi lại câu cuối (đã có bong bóng user), bỏ bong bóng lỗi */
  function ask(raw, retry) {
    if (busy || locked) return
    if (!retry && excelFile) {
      if (mode === 'nhap' && !KIEM_RE.test(raw || '')) runImport(excelFile, raw)
      else runSpellcheck(excelFile, raw)
      return
    }
    const base = messages.filter(m => m.role !== 'err')
    let list = base
    if (!retry) {
      const text = (raw || '').trim()
      if (!text || text.length > maxText) return
      list = [...base, { id: ++seq.current, role: 'user', text, at: new Date() }]
      setInput('')
    } else if (!base.length || base[base.length - 1].role !== 'user') return
    setMessages(list)
    const history = list.slice(-maxMessages).map(m => ({ role: m.role === 'bot' ? 'ai' : m.role === 'act' ? 'action' : 'user', text: m.text }))
    const ctrl = new AbortController()
    if (ctrlRef.current) ctrlRef.current.abort()
    ctrlRef.current = ctrl
    const my = ++reqSeq.current
    setBusy(true)
    askDezbot({ projectCode: curMa || '', tab: tab || '', messages: history }, ctrl.signal)
      .then(async r => {
        const x = r || {}
        const specs = x.productForm ? await loadSpecs() : null
        if (my !== reqSeq.current) return
        const formId = specs ? attachForm(formFromServer(x.productForm, specs, list[list.length - 1].text)) : ''
        const nowMs = Date.now()
        const props = (Array.isArray(x.proposals) ? x.proposals : []).filter(p => p && p.id).map(p => ({ ...p, _exp: nowMs + propTtlOf(p), _maDA: isProjProp(p) ? (curMa || '') : '' }))
        const products = (Array.isArray(x.products) ? x.products : []).filter(p => p && p.key)
        const charts = (Array.isArray(x.charts) ? x.charts : []).filter(
          c => c && c.type && Array.isArray(c.labels) && c.labels.length > 0 && Array.isArray(c.series) && c.series.length > 0,
        )
        setMessages(prev => [...prev, { id: ++seq.current, role: 'bot', text: x.reply || '', tools: x.tools, engine: x.engine, remaining: x.remaining, charts, products, props, formId, at: new Date() }])
        if (typeof x.remaining === 'number') setStatus(s => (s ? { ...s, remaining: x.remaining } : s))
      })
      .catch(e => {
        if (my !== reqSeq.current || isAbort(e)) return
        if (e && e.status === 503) { setStatus(s => ({ ...(s || {}), aiEnabled: false })); return }
        const text = e && e.status === 423 ? 'QS đang tải dữ liệu mới, thử lại sau giây lát' : String((e && e.message) || 'Không hỏi được trợ lý')
        setMessages(prev => [...prev, { id: ++seq.current, role: 'err', text }])
      })
      .finally(() => {
        if (my !== reqSeq.current) return
        ctrlRef.current = null
        setBusy(false)
      })
  }

  function startResize(e) {
    e.preventDefault()
    const startX = e.clientX
    const startW = panelRef.current.getBoundingClientRect().width
    let latest = startW
    setResizing(true)
    onResizingChange(true)
    function onMove(ev) {
      latest = Math.max(MIN_W, Math.min(MAX_W, startW + (startX - ev.clientX)))
      onResize(latest)
    }
    function onUp() {
      document.removeEventListener('mousemove', onMove)
      document.removeEventListener('mouseup', onUp)
      setResizing(false)
      onResizingChange(false)
      try { localStorage.setItem(WIDTH_KEY, String(parseInt(latest, 10))) } catch { /* bỏ qua */ }
    }
    document.addEventListener('mousemove', onMove)
    document.addEventListener('mouseup', onUp)
  }

  const lastErr = messages.length ? messages[messages.length - 1].role === 'err' : false
  const groups = topicGroups(tab)
  const suggestions = TAB_SUGGEST[tabKey(tab)] || SUGGESTIONS

  return (
    <>
      <button className="qs-ai-fab" title="Trợ lý ảo Dezbot" onClick={onToggle}>
        <svg width="30" height="30" viewBox="0 0 24 24">
          <defs><linearGradient id="qsDezbotGrad" x1="0" y1="0" x2="0.3" y2="1"><stop offset="0" stopColor="#2FA3E6" /><stop offset="1" stopColor="#8B5CF6" /></linearGradient></defs>
          <path d="M4 12.5a8 8 0 0 1 16 0" fill="none" stroke="url(#qsDezbotGrad)" strokeWidth="1.8" strokeLinecap="round" />
          <rect x="2" y="11.3" width="3.1" height="6.2" rx="1.55" fill="url(#qsDezbotGrad)" />
          <rect x="18.9" y="11.3" width="3.1" height="6.2" rx="1.55" fill="url(#qsDezbotGrad)" />
          <line x1="12" y1="4.6" x2="12" y2="7.6" stroke="url(#qsDezbotGrad)" strokeWidth="1.5" strokeLinecap="round" />
          <circle cx="12" cy="3.3" r="1.5" fill="url(#qsDezbotGrad)" />
          <path d="M7.3 7.6h9.4a2 2 0 0 1 2 2v9a2 2 0 0 1-2 2h-4.1l-2.6 2.4v-2.4H7.3a2 2 0 0 1-2-2v-9a2 2 0 0 1 2-2z" fill="url(#qsDezbotGrad)" />
          <rect x="8.9" y="10.1" width="6.2" height="4.6" rx="1.3" fill="#fff" />
          <circle cx="10.55" cy="12.4" r="0.58" fill="url(#qsDezbotGrad)" />
          <circle cx="13.45" cy="12.4" r="0.58" fill="url(#qsDezbotGrad)" />
          <path d="M10.5 17.1a2.1 2.1 0 0 0 3 0" stroke="#fff" strokeWidth="0.9" fill="none" strokeLinecap="round" />
        </svg>
      </button>

      <div ref={panelRef} className={`qs-ai-panel${open ? ' open' : ''}${resizing ? ' resizing' : ''}`}>
        <div className="qs-ai-resize" title="Kéo để thu hẹp / mở rộng" onMouseDown={startResize} />
        <div className="qs-ai-head">
          <h4>Dezbot</h4>
          <button className="qs-ai-newchat" title="Hội thoại mới" aria-label="Hội thoại mới" onClick={newChat}>Hội thoại mới</button>
          <button className="qs-ai-close" title="Đóng Dezbot" aria-label="Đóng Dezbot" onClick={onClose}>
            <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.4" strokeLinecap="round" strokeLinejoin="round"><line x1="18" y1="6" x2="6" y2="18" /><line x1="6" y1="6" x2="18" y2="18" /></svg>
          </button>
        </div>
        {cur && (
          <div className="qs-ai-ctx" title={curMa + ' - ' + (cur.ten || '')}>
            <span className="qs-ai-ctx-chip">
              <QsIcon name="navDuan" size={12} />
              <b>{curMa}</b>
              {cur.ten && <span className="qs-ai-ctx-name">{cur.ten}</span>}
            </span>
          </div>
        )}
        <div className="qs-ai-body" ref={logRef}>
          {messages.length === 0 ? (
            <div className="qs-ai-welcome">
              <h2>Tôi có thể giúp gì cho bạn! </h2>
              <div className="qs-ai-topic-grid">
                {groups[0][1].map(t => (
                  <div key={t.key} className="qs-ai-topic-chip">
                    <button className="qs-ai-chip" disabled={locked || busy} onClick={() => ask(t.q)}><Svg html={t.icon} />{t.label}</button>
                  </div>
                ))}
                {groups[1][1].filter(t => !t.nhap || canNhap).map(t => (
                  <div key={t.key} className="qs-ai-topic-chip">
                    <button
                      className={`qs-ai-chip${t.bug ? ' qs-ai-bug' : ''}`}
                      disabled={t.excel ? (locked || busy) : false}
                      onClick={() => (t.bug ? openBug() : t.excel ? pickFile(t.nhap ? 'nhap' : 'kiem') : openCap(t.cap))}
                    >
                      <Svg html={t.icon} />{t.label}
                    </button>
                  </div>
                ))}
              </div>
            </div>
          ) : (
            <div className="qs-ai-log" aria-live="polite">
              {messages.map(m => {
                if (m.role === 'err') return (
                  <div key={m.id} className="qs-ai-msg qs-ai-err" role="alert">
                    <span>{m.text}</span>
                    {lastErr && m === messages[messages.length - 1] && (
                      <button className="qsc-btn" disabled={busy || locked} onClick={() => { if (m.redo) runImport(m.redo.file, m.redo.note, true); else ask('', true) }}>
                        <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.4" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true"><path d="M21 12a9 9 0 1 1-2.64-6.36" /><path d="M21 3v6h-6" /></svg>
                        Thử lại
                      </button>
                    )}
                  </div>
                )
                if (m.role === 'bot') {
                  const allProds = Array.isArray(m.products) ? m.products : []
                  const allProps = Array.isArray(m.props) ? m.props : []
                  const prodByKey = {}
                  allProds.forEach(pr => { if (pr && pr.key != null) prodByKey[String(pr.key)] = pr })
                  const coveredSpKeys = new Set()
                  allProps.forEach(p => {
                    previewProposalTargets(p).forEach(t => { if (t && t.key != null) coveredSpKeys.add(String(t.key)) })
                  })
                  if (m.spellcheck && Array.isArray(m.spellcheck.errors)) {
                    m.spellcheck.errors.forEach(it => { if (it && it.key != null) coveredSpKeys.add(String(it.key)) })
                  }
                  if (m.spellcheck && Array.isArray(m.spellcheck.reference)) {
                    m.spellcheck.reference.forEach(it => { if (it && it.key != null) coveredSpKeys.add(String(it.key)) })
                  }
                  const hasCompareProds = allProds.some(pr => pr && (pr.vaiTro === 'hienTai' || pr.vaiTro === 'thayThe'))
                  const hasBocReplace = allProps.some(p => p && p.nhom === 'boc' && p.thaoTac === 'thayThe')
                  const hasBocAddProp = allProps.some(p => p && p.nhom === 'boc' && (p.thaoTac === 'thayThe' || p.thaoTac === 'them' || p.thaoTac === 'themLo'))
                  let visibleProducts
                  if (hasCompareProds) {
                    // Không cắt nửa cặp so sánh: có thẻ đề xuất thay thế gộp thì ẩn cả khối compare trùng lặp
                    visibleProducts = hasBocReplace ? [] : allProds
                  } else if (hasBocAddProp) {
                    // Đã có thẻ đề xuất bóc tách thì ẩn danh sách thẻ tìm kiếm rời thừa phía trên
                    visibleProducts = []
                  } else {
                    visibleProducts = allProds.filter(pr => !coveredSpKeys.has(String(pr.key)))
                  }
                  const scProps = m.spellcheck ? allProps.filter(p => p.nhom === 'sp' && p.thaoTac === 'sua') : []
                  const restProps = m.spellcheck ? allProps.filter(p => !(p.nhom === 'sp' && p.thaoTac === 'sua')) : allProps
                  const activeSpKey = activeNavKey.startsWith('sp:') ? activeNavKey.slice(3) : ''
                  return (
                    <div key={m.id} className="qs-ai-bot">
                      {m.text && <div className="qs-ai-msg bot"><DezbotText text={m.text} products={m.products} onLocateProduct={handleLocateProduct} /></div>}
                      <DezbotCharts charts={m.charts} />
                      <DezbotProducts products={visibleProducts} activeKey={activeSpKey} onSelect={handleLocateProduct} onAddProduct={handleQuickAddProduct} />
                      {m.spellcheck && (
                        <DezbotSpellcheck
                          report={m.spellcheck}
                          activeKey={activeSpKey}
                          onLocateProduct={handleLocateProduct}
                          proposals={scProps}
                          propSt={propSt}
                          onConfirm={confirmProp}
                          onCancel={cancelProp}
                        />
                      )}
                      {m.formId && entry.forms[m.formId] && <DezbotProductForm form={entry.forms[m.formId]} onOpen={() => entry.setOpenId(m.formId)} />}
                      {restProps.map(p => (
                        <DezbotProposal
                          key={p.id}
                          p={p}
                          st={propSt(p)}
                          productsMap={prodByKey}
                          onConfirm={confirmProp}
                          onCancel={cancelProp}
                          onLocate={handleLocateTarget}
                          activeNavKey={activeNavKey}
                          onOpenBatch={p => setBatchModalProp(p)}
                          onUndoBatch={undoBatchProp}
                        />
                      ))}
                      <div className="qs-ai-meta">
                        <MetaInfo m={m} />
                        <span className="qs-ai-time">{hhmm(m.at)}</span>
                        <button className={`qs-ai-copy${copied === m.id ? ' on' : ''}`} title="Sao chép câu trả lời" aria-label="Sao chép câu trả lời" onClick={() => copyReply(m)}>
                          <QsIcon name={copied === m.id ? 'check' : 'copy'} size={12} stroke={copied === m.id ? 3 : 2} />
                        </button>
                      </div>
                    </div>
                  )
                }
                if (m.role === 'act') {
                  const targets = m.ok && Array.isArray(m.targets) ? m.targets : []
                  if (targets.length === 1) {
                    const t = targets[0]
                    return (
                      <button key={m.id} type="button" className={`qs-ai-act-card ok single${activeNavKey === t.navKey ? ' active' : ''}`}
                        title={'Mở ' + t.label + ' trên ' + t.tabLabel} onClick={() => handleLocateTarget(t)}>
                        <span className="qs-ai-act-top">
                          <QsIcon name="check" size={11} stroke={3} />
                          <span className="qs-ai-act-status">{m.summary || m.title}</span>
                          <span className="qs-ai-time">{hhmm(m.at)}</span>
                        </span>
                        <span className="qs-ai-act-main">
                          <span className="qs-ai-act-info">
                            <b>{t.label}</b>
                            {t.sub && <span className="qs-ai-act-sub">{t.sub}</span>}
                          </span>
                          <span className="qs-ai-act-go" aria-hidden="true">
                            <QsIcon name="left" size={12} stroke={2.4} className="qs-ai-act-arr" />
                          </span>
                        </span>
                      </button>
                    )
                  }
                  if (targets.length > 1) {
                    return <ActCardMulti key={m.id} m={m} targets={targets} activeNavKey={activeNavKey} onLocate={handleLocateTarget} />
                  }
                  return (
                    <div key={m.id} className={`qs-ai-act${m.ok ? ' ok' : ''}`} role="status">
                      <QsIcon name={m.ok ? 'check' : 'x'} size={11} stroke={m.ok ? 3 : 2.4} />
                      <span>{m.text}</span>
                      <span className="qs-ai-time">{hhmm(m.at)}</span>
                    </div>
                  )
                }
                return (
                  <div key={m.id} className="qs-ai-urow">
                    <div className="qs-ai-msg user" title={hhmm(m.at)}>{m.text}</div>
                  </div>
                )
              })}
              {busy && (
                <div className="qs-ai-wait" role="status" aria-label="Đang trả lời">
                  <span className="qs-ai-dots" aria-hidden="true"><i /><i /><i /></span>
                  <button type="button" className="qs-ai-stop" onClick={cancelAsk}>Dừng</button>
                </div>
              )}
            </div>
          )}
        </div>
        {locked && <div className="qs-ai-note" role="status">{canAsk ? NOTE_OFF : NOTE_LOGIN}</div>}
        <div className="qs-ai-suggest-row">
          {suggestions.map(s => <button key={s} className="qs-ai-suggest-chip" disabled={locked || busy} onClick={() => ask(s)}>{s}</button>)}
        </div>
        <div className={`qs-ai-input-area${locked ? ' off' : ''}`}>
          {excelFile && (
            <div className="qs-ai-filechip" role="status">
              <QsIcon name="doc" size={13} />
              <span className="qs-ai-filechip-name" title={excelFile.name}>{excelFile.name}</span>
              <span className="qs-ai-filechip-size">{(excelFile.size / 1024 < 1024 ? Math.max(1, Math.round(excelFile.size / 1024)) + ' KB' : (excelFile.size / 1048576).toFixed(1) + ' MB')}</span>
              <button type="button" className="qs-ai-filechip-rm" title="Bỏ chọn file" aria-label="Bỏ chọn file" onClick={() => setExcelFile(null)}>
                <QsIcon name="x" size={11} stroke={2.4} />
              </button>
            </div>
          )}
          {excelFile && canNhap && (
            <div className="qs-ai-fmode" role="group" aria-label="Việc cần làm với file">
              <button type="button" aria-pressed={mode === 'nhap'} onClick={() => setFileMode('nhap')}>Thêm sản phẩm</button>
              <button type="button" aria-pressed={mode === 'kiem'} onClick={() => setFileMode('kiem')}>Kiểm tra chính tả</button>
            </div>
          )}
          <input type="file" accept=".xlsx,.csv" hidden ref={fileInputRef} onChange={pickExcelFile} />
          <textarea
            ref={inputRef}
            placeholder={excelFile ? (mode === 'nhap' ? 'Thêm ghi chú về file (tuỳ chọn), Enter để đọc…' : 'Thêm ghi chú kiểm tra (tuỳ chọn), Enter để chạy…') : 'Hỏi sản phẩm, dự án, chi phí, vẽ biểu đồ…'}
            aria-label="Câu hỏi cho Dezbot"
            value={input}
            disabled={locked}
            onChange={e => setInput(e.target.value)}
            onKeyDown={e => { if (e.key === 'Enter' && !e.shiftKey && !e.nativeEvent.isComposing) { e.preventDefault(); ask(input) } }}
          />
          <div className="qs-ai-input-row">
            <button
              type="button"
              className="qs-ai-tool-btn"
              disabled={locked || busy}
              title={canNhap ? 'Đính kèm file Excel / CSV để thêm sản phẩm hoặc kiểm tra chính tả' : 'Đính kèm file Excel / CSV để kiểm tra lỗi chính tả sản phẩm'}
              aria-label="Đính kèm file Excel"
              onClick={() => pickFile('nhap')}
            >
              <QsIcon name="navImport" size={13} stroke={2.2} />
            </button>
            <button
              type="button"
              className="qs-ai-tool-btn"
              title="Chụp hình màn hình"
              aria-label="Chụp hình màn hình"
              onClick={() => openCap('shot')}
            >
              <Svg html={TOOLS.find(t => t.cap === 'shot').icon} size={13} />
            </button>
            <button
              type="button"
              className="qs-ai-tool-btn"
              title="Báo lỗi gửi phòng IT"
              aria-label="Báo lỗi gửi phòng IT"
              onClick={openBug}
            >
              <Svg html={TOOLS[0].icon} size={13} />
            </button>
            <button className="qs-ai-send" title="Gửi câu hỏi (Enter · Shift+Enter xuống dòng)" disabled={locked || busy || tooLong || (!excelFile && !input.trim())} onClick={() => ask(input)}>Gửi</button>
          </div>
          {tooLong && <div className="qs-ai-note qs-ai-toolong" role="alert">Quá dài ({input.trim().length}/{maxText} ký tự)</div>}
        </div>
      </div>
      {entry.openId && entry.forms[entry.openId] && (
        <DezbotProductEntry
          key={entry.openId}
          form={entry.forms[entry.openId]}
          onPatch={fn => entry.patch(entry.openId, fn)}
          onSave={() => entry.save(entry.openId)}
          onClose={() => entry.setOpenId('')}
        />
      )}
      {batchModalProp && (
        <DezbotTakeoffModal
          p={batchModalProp}
          st={propSt(batchModalProp)}
          onClose={() => setBatchModalProp(null)}
          onApply={selected => applyBatchProp(batchModalProp, selected)}
          onRefine={text => { setBatchModalProp(null); ask(text) }}
        />
      )}
    </>
  )
}
