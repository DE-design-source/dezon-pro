import { useEffect, useLayoutEffect, useMemo, useRef, useState, useSyncExternalStore } from 'react'
import Icon from '../../../components/ui/Icon'
import { useQs } from '../state/QsData'
import { qsHasCats, useQsCan, useQsCat, useQsItem } from '../state/qsAccess'
import { colDenied, colOkAt, lineVisible, visibleLines } from '../lib/itemCols.js'
import { useQsStore } from '../state/store'
import { giaLechList_ } from '../lib/bocSync.js'
import { coverCosts, bgHist_ } from '../lib/quote.js'
import { useTkCols } from './breakdown/sheet/tkCols'
import { PriceSyncModal } from './breakdown/sheet/SyncPops'
import { useQuoteUi, coverEnsure, bgSelAll_ } from './quote/quoteState'
import { quoteModel } from './quote/quoteModel'
import { doExport, printDoc } from './quote/quoteActions'
import QuoteSide from './quote/QuoteSide'
import QuotePreview, { ModeSeg } from './quote/QuotePreview'
import CoverEditor from './quote/CoverEditor'
import DetailEditor, { AreaTable } from './quote/DetailEditor'
import { HistoryModal, VersionView } from './quote/HistoryModal'
import { bgChu_ } from './quote/docCss'
import { qsToast } from './common/dialogs'
import { useTuyMau } from './quote/tuyMau'
import { hDoSub_, hDoVer_ } from './quote/docModel'
import './quote/quote.css'

/* Tab "Xuất báo giá" (PUB/baogia.js): chế độ "Xem trước & Xuất" = 2 cột (5 thẻ thiết lập + trang giấy A4 ngang, renderExport /
   drawBaogia 794-827) và chế độ "Chỉnh sửa" = tờ bìa sửa trực tiếp + bảng diện tích + bảng chi tiết (828-865).
   Dữ liệu: dòng của dự án (store), tờ bìa (API cover), projData bgCfg / bgHist / bgOrg / area; giao diện trong quote/quoteState. */
export default function QuoteTab() {
  const { cur, lines, projData, projects, products, node, panelVisible, visibleSeq, consumeIntent, status } = useQs()
  const congTy = useQsStore(s => s.congTy)
  const me = useQsStore(s => s.me)
  const q = useQuoteUi()
  const tk = useTkCols()
  const [pop, setPop] = useState(null)
  const xRef = useRef(null)
  const visible = panelVisible('export')
  /* Phân quyền N21: QS > Xuất báo giá > Sửa (chế độ Chỉnh sửa, Chốt) / Xuất (Excel, PDF / In); quoteActions chặn thêm ở từng hàm ghi */
  const qsCan = useQsCan()
  const canE = qsCan('export', 'edit'), canX = qsCan('export', 'export')
  const qi = useQsItem()   // mục nhỏ (cấp 4): hàm mới khi quyền đổi -> dựng lại trang (deps của m)
  const cat = useQsCat()   // quyền theo hạng mục (dòng / mục tờ bìa / cột bị ẩn): đổi thì dựng lại trang
  const okDoc = qi('export', 'docView'), okEdit = canE && qi('export', 'editView')
  const okGia = !colDenied('export', 'giaNCC') && !colDenied('export', 'chietKhau')
  const seq = visibleSeq('export')
  const maDA = cur ? cur.maDA : ''

  /* renderExport: tờ bìa chưa nạp cho dự án đang mở -> getCoverOrInit (chỉ khi tab đang hiện) */
  useEffect(() => { if (visible && maDA) coverEnsure(maDA) }, [visible, maDA, seq])

  /* Hạng mục đã tích để in (bgNodes) bị ẩn ở Xuất báo giá (quyền theo hạng mục): khi mở tab / quyền đổi bỏ mã đó, thay bằng mã
     của các dòng xem được bên dưới (như doExport); không còn dòng nào thì chỉ bỏ. Không đặt hạng mục: giữ nguyên */
  const bgKey = Object.keys(q.bgNodes || {}).filter(k => q.bgNodes[k]).join('|')
  useEffect(() => {
    if (!visible || !bgKey || !qsHasCats('export')) return
    const ks = bgKey.split('|')
    const an = ks.filter(k => !lineVisible('export', k))
    if (!an.length) return
    const out = ks.filter(k => an.indexOf(k) < 0)
    visibleLines('export', lines).forEach(l => {
      const c = String(l.nhom || '')
      if (c && an.some(k => c.indexOf(k + '.') === 0) && out.indexOf(c) < 0) out.push(c)
    })
    bgSelAll_(out)
  }, [visible, bgKey, lines, cat])

  const tuy = useTuyMau()   // mặc định Tuỳ biến của công ty (gộp vào bgCfg ở projCtx_): tải xong / đổi thì vẽ lại
  const hv = useSyncExternalStore(hDoSub_, hDoVer_)   // số đo chiều cao dòng (bản xem trước) đổi -> chia trang lại
  const m = useMemo(() => quoteModel({ cur, lines, projData, congTy, me, node }, q, tk, null), [cur, lines, projData, congTy, me, node, q, tk, tuy, hv, qi, cat])   // eslint-disable-line react-hooks/exhaustive-deps
  const pages = useMemo(() => (cur && !m.ptErr ? m.pages() : []), [m, cur])

  /* Link "Báo giá khởi tạo trong tuần" của thẻ Lark (qsLink: ý định { ver, da }; null = link không kèm ver, bỏ ý định cũ):
     chờ dữ liệu dự án (bgHist) và tờ bìa nạp xong rồi mở bản xem phiên bản đó như nút Xem của Lịch sử báo giá.
     Phiên bản đang là bản hiện hành (nội dung trùng bản đã chốt cuối) thì ở lại trang hiện hành; không thấy thì báo. */
  const verLink = useRef(null)
  useEffect(() => {
    if (!visible) return
    const it = consumeIntent('export')
    if (it !== undefined) verLink.current = it && it.ver ? it : null
  // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [visible, seq])
  useEffect(() => {
    const it = verLink.current
    if (!it) return
    if (!visible || it.da !== maDA) { verLink.current = null; return }
    const n = Number(it.ver)
    if (status.pdErr && status.pdErr.maDA === maDA) { verLink.current = null; qsToast('Chưa tải được dữ liệu dự án nên chưa mở được phiên bản v' + n + ' của báo giá'); return }
    if (status.pdOk !== maDA || q.cover.maDA !== maDA || q.cover.status === 'loading' || q.cover.status === 'idle') return
    verLink.current = null
    if (q.cover.status !== 'ok' || (!okDoc && !okEdit)) return   // lỗi tờ bìa / không quyền xem: trang đã tự báo
    if (!qi('export', 'ver')) { qsToast('Bạn không có quyền xem phiên bản báo giá'); return }
    const v = bgHist_(projData).filter(x => Number(x.ver) === n).pop()
    if (!v) { qsToast('Không tìm thấy phiên bản v' + n + ' của báo giá'); return }
    if (m.ver && m.ver.trung && Number(m.ver.ver) === n) return
    if (!v.snap) { qsToast('Phiên bản v' + n + ' chỉ còn tóm tắt (10 phiên bản gần nhất mới giữ nội dung đầy đủ) nên không xem lại được'); return }
    setPop({ kind: 'ver', v, link: true })
  }, [visible, maDA, seq, status.pdOk, status.pdErr, q.cover, projData, m, okDoc, okEdit, qi])

  /* Khung 2 cột cao vừa tới đáy vùng cuộn (bgVpApply_ 582-589): cột trái tự cuộn, nút xuất dính đáy */
  useLayoutEffect(() => {
    const x = xRef.current
    if (!x) return undefined
    const sc = x.closest('.qs-scroll')
    const apply = () => {
      if (!x.offsetParent || !sc) return
      const zf = x.getBoundingClientRect().width / (x.offsetWidth || 1) || 1
      const top = (x.getBoundingClientRect().top - sc.getBoundingClientRect().top) / zf + sc.scrollTop
      x.style.height = Math.max(420, Math.floor(sc.clientHeight - top - 10)) + 'px'
    }
    apply()
    window.addEventListener('resize', apply)
    let ro = null
    if (typeof ResizeObserver !== 'undefined' && sc) {
      ro = new ResizeObserver(apply)
      ro.observe(sc)
      if (sc.firstElementChild && sc.firstElementChild !== x.parentElement) ro.observe(sc.firstElementChild)
    }
    return () => { window.removeEventListener('resize', apply); if (ro) ro.disconnect() }
  })

  async function onExport(fmt) {
    if (fmt === 'pdf') { printDoc(); return }
    const lech = giaLechList_(visibleLines('export', lines).filter(l => colOkAt('export', 'giaNCC', l.nhom)), products)   // chỉ dòng xem được
    const r = await doExport('xlsx', lech)
    if (r === 'gia' && okGia) setPop({ kind: 'gia', ds: lech })
  }

  if (!cur) return <div className="qs-card qsq-empty">Chưa chọn dự án.</div>
  if (!okDoc && !okEdit) return <div className="qs-card qsq-empty">Bạn chưa được cấp quyền xem nội dung của tab Xuất báo giá. Liên hệ quản trị công ty để được cấp.</div>
  if (q.cover.maDA === maDA && q.cover.status === 'error') {
    return (
      <div className="qs-card qsq-empty">Lỗi tải tờ bìa: {q.cover.error}<br />
        <button type="button" className="qs-qt-btn" onClick={() => coverEnsure(maDA, true)}><Icon name="refresh" size={13} />Thử lại</button></div>
    )
  }
  if (q.cover.maDA !== maDA || q.cover.status !== 'ok') return <div className="qs-card qsq-empty">Đang tải tờ bìa…</div>
  /* Bảng Phần thô hỏng: bản gốc vỡ cả trang (kẹt "Đang tải tờ bìa…"); ở đây báo rõ như tab Phần thô.
     Cả 2 chế độ đều dựng trang / đếm dòng Phần thô (bgPTSecs_) nên chặn chung ở đây. */
  if (m.ptErr) return <div className="qs-card qsq-empty" role="alert">Bảng Phần thô lưu trên máy chủ bị hỏng: {m.ptErr}</div>

  const modals = (
    <>
      {pop && pop.kind === 'hist' && qi('export', 'ver') && <HistoryModal onClose={() => setPop(null)} onView={v => setPop({ kind: 'ver', v })} />}
      {pop && pop.kind === 'ver' && qi('export', 'ver') && <VersionView v={pop.v} onClose={() => setPop(pop.link ? null : { kind: 'hist' })} />}
      {pop && pop.kind === 'gia' && okGia && <PriceSyncModal ds={pop.ds} onClose={() => setPop(null)} />}
    </>
  )

  const xuat = canX ? onExport : null
  if (okDoc && (q.bgView !== 'edit' || !okEdit)) {
    return (
      <>
        <div className={`qsq-x${q.bgFull ? ' full' : ''}`} key="doc" ref={xRef}>
          <QuoteSide m={m} pages={pages.length} tk={tk} projects={projects} onExport={xuat} onHist={() => setPop({ kind: 'hist' })} canEdit={canE} />
          <QuotePreview pages={pages} mau={m.mau} chu={bgChu_(m.ctx.bgCfg)} vat={cur.vat} onExport={xuat} />
        </div>
        {modals}
      </>
    )
  }
  return (
    <>
      <div className="qsq-segrow" key="edit"><ModeSeg /></div>
      <CoverEditor ctx={m.ctx} comp={coverCosts(m.ctx)} coverMau={q.coverMau} rowsAll={m.full.cover} />
      <AreaTable projData={projData} />
      <DetailEditor ctx={m.ctx} tk={tk} nganh={m.ui.nganh} onExport={xuat} exporting={q.exporting} />
      {modals}
    </>
  )
}
