import { useCallback, useMemo, useRef } from 'react'
import Icon from '../../../../components/ui/Icon'
import { useQs } from '../../state/QsData'
import { cpTong_, daScope_ } from '../../lib/totals.js'
import { money, safeUrl_ } from '../../lib/format.js'
import { dezonUrl_, ttChuan_ } from '../../lib/dashModel.js'
import { projOptsCached } from '../common/projOptsCache'
import SearchSelect from '../common/SearchSelect'
import { useFold, foldToggle_, projCtx_, usePdState, pdRetry_ } from './projectShell'
import { projInfoModal, dezonSet_ } from './projectActions'
import { useQsStore, isSharedProj, isPeerProj, sharedPart } from '../../state/store'
import { useItemOff } from './itemAccess'
import { useQsCat } from '../../state/qsAccess'
import { lineVisible, visibleLines } from '../../lib/itemCols.js'
import { anCount } from '../../lib/lineOwner.js'
import { setPcTotalsEl, setPcNodeEl, usePcAlignX } from './pcSlot'
import { setQbSlotEl } from './qbSlot'
import { useFitLevel } from '../common/useFitLevel'
import './project.css'

/* Băng thông tin dự án #pcard (port PUB/index.html:6643-6661, renderCard app.js:424-447; shot tab-boc.png).
   Một bản duy nhất, QS.jsx đặt trên các panel (ẩn ở dash/admin/sanpham/import/congty). Props: không có.
   Bấm băng = mở hộp Thông tin dự án; gập / mở nhớ ở qs_fold.pcard (chung với nút "Mở rộng bảng" của Bóc tách).
   Dạng gập dùng lại thanh .qs-bd-bar của bản clone. Số tiền chỉ hiện khi đã có projData của bản nháp (usePdState).
   Ở tab Bóc tách, băng mở rộng có chỗ trống .qs-pc-totals: SheetHeader đưa dải Chưa VAT / VAT / Tổng lên đây (pcSlot.js). */
export default function PCard() {
  const { cur, lines, projects, projData, selectProject, status, node, hmNode } = useQs()
  const tab = useQsStore(s => s.tab)
  const alignX = usePcAlignX()
  const pd = usePdState(cur, status)
  /* Phân quyền N21 cấp 4: Lợi nhuận / % Lợi nhuận theo mục của tab đang mở; nút Sửa thông tin theo QS > Dự án > Thông tin dự án */
  const off = useItemOff()
  /* Dự án của Dezon được chia sẻ (ro): nhãn "Dezon · chỉ xem" trên băng; không chia sẻ giá vốn thì không có lợi nhuận để hiện.
     Dự án chung của công ty khác (peer): nhãn "Dự án chung · chỉ xem", không có trạng thái, tiến độ, link Dezon */
  const ro = isSharedProj(cur), peer = isPeerProj(cur), vonOn = sharedPart(cur, 'von')
  const lnOn = vonOn && !off(tab, 'kpiLoiNhuan'), bienOn = vonOn && !off(tab, 'kpiBien'), infoOn = !off('duan', 'info')
  const folded = useFold('pcard')
  const p = cur || {}
  const pct = Math.max(0, Math.min(100, Number(p.tienDo) || 0))
  /* Lợi nhuận / % Lợi nhuận theo hạng mục đang xem, khớp số của tab: Bóc tách theo node, Chi phí / Dự án theo hmNode
     (cpTong_ của đúng phạm vi đó; chưa chọn hạng mục = toàn dự án, gồm Phần thô, đã trừ CK báo giá). Tab khác: toàn dự án */
  const hm = tab === 'boc' ? (node || '') : (tab === 'chiphi' || tab === 'duan' ? (hmNode || '') : '')
  /* Quyền theo hạng mục (tab boc / chiphi / export): bỏ dòng của hạng mục bị ẩn ở tab đang mở, Phần thô (3.1) bị ẩn thì không cộng,
     như số của chính tab đó. Tab khác hoặc không đặt hạng mục: dòng như cũ */
  const cat = useQsCat()
  const catTab = tab === 'boc' || tab === 'chiphi' || tab === 'export' ? tab : ''
  const TT = useMemo(() => {
    if (!cur) return null
    const ctx = projCtx_(cur, projData)
    // an = số dòng bị ẩn giá theo người tạo / NCC trong phạm vi (số 0 giả): lợi nhuận / % thiếu, không hiện
    if (!catTab) { const sc = daScope_(lines || [], hm); const t = cpTong_(sc, hm, ctx); return { ...t, an: anCount(sc) + t.ptAn } }
    const sc = daScope_(visibleLines(catTab, lines), hm)
    const t = cpTong_(sc, hm, lineVisible(catTab, '3.1') ? ctx : { ...ctx, phanTho: [] })
    return { ...t, an: anCount(sc) + t.ptAn }
  }, [cur, lines, projData, hm, catTab, cat])   // eslint-disable-line react-hooks/exhaustive-deps
  /* Băng thiếu chỗ thì gọn dần theo mức data-fit 0..6 (project.css), luôn 1 hàng: đo tràn chữ ở các cụm, nút, tên hạng mục */
  const bandRef = useRef(null)
  useFitLevel(bandRef, 6, '.qs-pc-mod, .qs-pc-main, .qs-pc-node, .qs-bd-node-lbl, .qs-bd-category b, .qs-bd-seg button, .qs-bd-cols-label', [folded, tab])

  /* Chi phí / Dự án: chỗ trống trên băng cho "Hạng mục đã bóc" + kiểu bảng + cột hiển thị (PageHead portal vào, qbSlot 'pc:<tab>') */
  const nodeKey = tab === 'chiphi' || tab === 'duan' ? 'pc:' + tab : ''
  const nodeRef = useCallback(n => { if (nodeKey) setQbSlotEl(nodeKey, n) }, [nodeKey])
  /* Chi phí: chỗ trong khung tiền cho dải Vốn · Giá bán · Lợi nhuận · Biên (PageHead portal vào, qbSlot 'pcm:chiphi');
     có dải thì ẩn Lợi nhuận / % Lợi nhuận của băng (trùng) */
  // Mua hàng: dải NCC đang chọn · Sản phẩm · Trước / Sau giảm · VAT · Tổng cũng lên khung tiền (PurchaseTab portal vào 'pcm:muahang')
  const moneyKey = tab === 'chiphi' ? 'pcm:chiphi' : (tab === 'muahang' ? 'pcm:muahang' : '')
  const moneyRef = useCallback(n => { if (moneyKey) setQbSlotEl(moneyKey, n) }, [moneyKey])
  const openInfo = () => { if (cur) projInfoModal(cur.maDA) }
  const stop = e => e.stopPropagation()
  /* Ô chọn dự án đứng ở đầu băng, thay cho tên dự án (tên đang chọn hiện ngay trong ô) */
  /* gõ chữ để tìm, tên xếp A-Z (phiếu IT #77, #78) */
  /* ô rộng theo tên dự án đang chọn (project.css .qs-pc-ss, có trần), tên dài hơn trần thì rê chuột xem đủ */
  const curLb = cur ? ((projOptsCached(projects).find(o => o[0] === cur.maDA) || [])[1] || cur.maDA) : ''
  const sel = (
    <span title={(curLb ? curLb + '\n' : '') + 'Đổi dự án đang làm việc - gõ tên để tìm'} style={{ '--pc-ss-ch': curLb.length }} onClick={stop}>
      <SearchSelect className={folded ? 'qs-pc-ss f' : 'qs-pc-ss'} allLabel={null} value={cur ? cur.maDA : ''}
        options={projOptsCached(projects)} placeholder={projects.length ? 'Chọn dự án - gõ để tìm' : '— Chưa có dự án —'}
        onChange={v => { if (v) selectProject(v) }} />
    </span>
  )
  const fold = (
    <button type="button" className={folded ? 'qs-bd-bar-toggle' : 'qs-pc-fold'} title="Thu gọn / mở băng thông tin dự án"
      aria-label="Thu gọn băng dự án" onClick={e => { e.stopPropagation(); foldToggle_('pcard') }}>
      <Icon name={folded ? 'chevronDown' : 'chevronUp'} size={14} />
    </button>
  )
  const dz = cur && !peer && !(ro && !cur.linkDezon) ? <DezonChip p={cur} cls={folded ? 'qs-bd-bar-link' : 'qs-pc-dz'} /> : null
  const roTag = ro ? <span className="qs-pc-ro" title={peer ? 'Dự án của công ty khác đã được duyệt vào danh sách chung - chỉ xem, không sửa được' : 'Dự án của Dezon được chia sẻ cho công ty bạn - chỉ xem, không sửa được'}><Icon name="lock" size={11} /><span className="t">{peer ? 'Dự án chung' : 'Dezon'} · chỉ xem</span></span> : null
  const infoTip = ro ? 'Xem thông tin dự án' : 'Sửa thông tin dự án'

  if (folded) {
    return (
      <div className="qs-bd-bar qs-pc-folded">
        <span className="qs-pc-proj-f" onClick={stop}>{sel}</span>
        {infoOn && <button type="button" className="qs-pc-edit" title={infoTip} aria-label={infoTip} onClick={openInfo}><Icon name={ro ? 'fileText' : 'edit'} size={13} /></button>}
        {!peer && <span className="qs-bd-bar-status">{ttChuan_(p.trangThai)}</span>}
        {roTag}
        {dz}
        <span style={{ flex: 1 }} />
        {!peer && <span className="qs-bd-bar-pct">{pct}%</span>}
        {fold}
      </div>
    )
  }

  return (
    <div className="qs-pc" ref={bandRef}>
      {/* Bóc tách: khối tên dự án rộng tới mép trái của bảng bên dưới (trừ đệm trái 14 + khe 23 của .qs-pc, project.css) để các module
          Hạng mục đã bóc · kiểu bảng · cột · tiền nằm gọn trong bề ngang của bảng, thẳng mép bảng */}
      <div className={`qs-pc-main${tab === 'boc' || nodeKey ? ' has-node' : ''}`}
        style={tab === 'boc' && alignX ? { '--pc-align': Math.max(170, alignX - 37) + 'px' } : undefined}>
        <div className="qs-pc-top">
          <span className="qs-pc-proj" onClick={stop}>{sel}</span>
          {!peer && <span className="qs-pc-status">{ttChuan_(p.trangThai)}</span>}
          {roTag}
          {infoOn && <button type="button" className="qs-pc-edit" title={infoTip} aria-label={infoTip} onClick={openInfo}><Icon name={ro ? 'fileText' : 'edit'} size={14} /></button>}
        </div>
      </div>
      {tab === 'boc' && <div className="qs-pc-node" ref={setPcNodeEl} onClick={stop} />}
      {nodeKey && <div className="qs-pc-node" ref={nodeRef} onClick={stop} />}
      {/* Module 4 (tiền): Chưa VAT · Tổng (VAT) (Bóc tách đưa vào .qs-pc-totals) · Lợi nhuận · % Lợi nhuận, chung 1 khung */}
      <div className="qs-pc-mod qs-pc-money">
        {tab === 'boc' && <div className="qs-pc-totals" ref={setPcTotalsEl} onClick={stop} />}
        {moneyKey && <div className="qs-pc-totals qs-pc-cpstats" ref={moneyRef} onClick={stop} />}
        <div className="qs-pc-kpi">
          {TT && (lnOn || bienOn) && (
            <>
              {pd.ready
                ? (
                  <>
                    {!TT.an && lnOn && <div className="qs-pc-k"><span className="kv">{money(TT.net - TT.von) + 'đ'}</span><span className="kl">Lợi nhuận</span></div>}
                    {!TT.an && bienOn && <div className="qs-pc-k" title={hm ? 'Lợi nhuận / doanh thu chưa VAT của hạng mục đang xem' : 'Lợi nhuận / doanh thu chưa VAT toàn dự án (đã trừ chiết khấu báo giá)'}>
                      <span className="kv">{(Math.round(TT.bien * 10) / 10).toLocaleString('vi-VN') + '%'}</span><span className="kl">% Lợi nhuận</span>
                    </div>}
                    {TT.ptErr && <div className="qs-pc-k qs-pc-err" title={TT.ptErr}><span className="kv">!</span><span className="kl">Phần thô lỗi, chưa tính</span></div>}
                  </>
                )
                : (
                  <div className={`qs-pc-k${pd.err ? ' qs-pc-err' : ''}`} title={pd.err || 'Đang tải dữ liệu dự án (Phần thô, chiết khấu báo giá)'}>
                    <span className="kv">{pd.err ? 'Lỗi tải dữ liệu' : 'Đang tải…'}</span>
                    {(pd.err || pd.slow)
                      ? <button type="button" className="qs-pc-retry" onClick={e => { e.stopPropagation(); pdRetry_(cur.maDA) }}>Thử lại</button>
                      : <span className="kl">{lnOn ? 'Lợi nhuận' : '% Lợi nhuận'}</span>}
                  </div>
                )}
            </>
          )}
        </div>
      </div>
      {fold}
    </div>
  )
}

/* Chip link bài dự án trên dezon.vn (port dezonChip_, PUB/dash.js:12-20): đã gắn -> mở bài; chưa -> bấm để dán link */
export function DezonChip({ p, cls, label = true }) {
  const u = String((p && p.linkDezon) || '').trim()
  if (u) {
    return (
      <a className={`${cls} on`} href={safeUrl_(dezonUrl_(u))} target="_blank" rel="noopener noreferrer"
        title={'Mở bài dự án trên dezon.vn — ' + dezonUrl_(u)} onClick={e => e.stopPropagation()}>
        <Icon name="link" size={label ? 10 : 13} />{label && 'Dezon'}
      </a>
    )
  }
  return (
    <button type="button" className={cls} title="Chưa gắn link bài dự án trên dezon.vn — bấm để dán link"
      onClick={e => { e.stopPropagation(); dezonSet_(p.maDA) }}>
      <Icon name="link" size={label ? 10 : 13} />{label && 'Gắn link'}
    </button>
  )
}
