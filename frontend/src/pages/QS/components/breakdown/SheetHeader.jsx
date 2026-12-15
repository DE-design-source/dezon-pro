import { Fragment } from 'react'
import { createPortal } from 'react-dom'
import { usePcTotalsEl, usePcNodeEl } from '../project/pcSlot'
import Icon from '../../../../components/ui/Icon'
import { money } from '../../lib/format.js'
import { useQsItem } from '../../state/qsAccess'
import { colDenied, visibleLines } from '../../lib/itemCols.js'
import { anCount, AN_TONG_TIP } from '../../lib/lineOwner.js'
import { useQsStore } from '../../state/store'
import ChangeInput from '../quote/ChangeInput'

const Caret = () => <span className="qs-bd-caret" />
const dong = n => `${money(n)} đ`
const pad2 = n => (n < 10 ? '0' : '') + n

/* Phần đầu bảng bóc tách (port hàng "Hạng mục đã bóc" PUB/index.html:6733-6750 + tkTongTien_ boc.js:583-597):
   hạng mục đang bóc (bấm mở cây hạng mục), chip Nhân công / Vật tư, kiểu bảng, tổng tiền + VAT, cấu hình cột.
   Thu gọn: chỉ còn một hàng (ẩn phần tổng tiền, đưa cấu hình cột lên cùng hàng).
   Băng dự án đang mở rộng (có chỗ .qs-pc-totals / .qs-pc-node, pcSlot.js): tổng tiền và cụm "Hạng mục đã bóc" + nút chọn
   hạng mục vẽ lên băng dự án, cấu hình cột lên cùng hàng.
   Props: count (số dòng đang bóc; 3.1 = số dòng Phần thô), treeCount (tuỳ chọn: số trên nút hạng mục, mặc định = count),
          hideCols (tuỳ chọn: ẩn nút Cột hiển thị / bộ cột, như đề mục 3.1 của bản gốc), nodeLabel ("3.2.6.1.Thiết bị đèn"), onOpenTree(ev), treeOpen, treeAddTitle, sheetChips (node),
          subtotal, vat, onVat(v) (ghi khi rời ô / Enter như onchange của bản gốc), view, onView, catalogOpen, onToggleCatalog,
          colsShown, colsTotal, colsOpen, onOpenCols, presetLabel, onOpenPreset(ev), presetOpen
   Quyền mục nhỏ của tab Bóc tách: kpiChuaVat / kpiVat / kpiTong, viewSheet / viewPlain (thiếu 1 thì bỏ nút chuyển), tree, catalog (nút ẩn / hiện cột hạng mục);
   colTools do BreakdownTab truyền hideCols */
export default function SheetHeader({
  count, treeCount, hideCols, nodeLabel, onOpenTree, treeOpen, sheetChips, subtotal, vat, vatTien, onVat, onVatHm, vatRieng, view, onView, catalogOpen, onToggleCatalog,
  colsShown, colsTotal, colsOpen, onOpenCols, presetLabel, onOpenPreset, presetOpen, anN,
}) {
  /* anN (tuỳ chọn): số dòng bị ẩn giá (N47, "_an") trong các dòng đang cộng; thiếu thì đếm dòng của hạng mục đang xem
     (bỏ qua lọc sheet / cột). Có dòng ẩn: tổng thiếu, hiện "—" kèm chú thích như băng dự án (PCard), không hiện như số đủ */
  const lines = useQsStore(s => s.lines)
  const node = useQsStore(s => s.node)
  const anDem = anN != null ? anN
    : node === '3.1' ? 0
      : anCount(visibleLines('boc', lines).filter(l => l.nhom === node || String(l.nhom || '').indexOf(node + '.') === 0))
  const anTip = anDem ? AN_TONG_TIP(anDem) : ''
  // vatTien (tuỳ chọn, phiếu IT #63): tiền VAT đã tính theo % từng dòng khi có dòng đặt VAT riêng
  /* Nút gập dải tổng tiền (^) đã bỏ: tổng tiền nằm trên băng dự án (có nút gập riêng); trạng thái qs_fold.totals cũ bỏ qua */
  const collapsed = false
  const qi = useQsItem()
  const coTree = qi('boc', 'tree'), coCatalog = qi('boc', 'catalog'), coVat = qi('boc', 'kpiVat')
  const pcSlot = usePcTotalsEl()
  const pcNode = usePcNodeEl()
  const oneRow = collapsed || !!pcSlot
  const vatAmount = vatTien != null ? vatTien : Math.round(subtotal * (Number(vat) || 0) / 100)
  const preset = `${colsShown}/${colsTotal}`
  /* Cột hiển thị + chọn nhanh bộ cột chung 1 khung (.qs-colmod); trên băng dự án nút bộ cột chỉ còn biểu tượng
     (tên bộ đang bật + số cột ở chú thích khi rê chuột) */
  const colTools = hideCols ? null : (
    <span className="qs-colmod" role="group" aria-label="Cột hiển thị">
      <button className={`qs-bd-cols-label${colsOpen ? ' on' : ''}`} title="Ẩn / hiện các chip cột" onClick={onOpenCols}><span className="qs-bd-cols-t">Cột hiển thị</span><span>{preset}</span><Icon name="chevronDown" size={16} /></button>
      <button className={`qs-bd-preset${presetOpen ? ' on' : ''}${pcNode ? ' icon-only' : ''}`} onClick={onOpenPreset}
        title={'Chọn nhanh bộ cột — đang dùng: ' + presetLabel + ' ' + preset} aria-label="Chọn nhanh bộ cột">
        <Icon name="sliders" size={pcNode ? 15 : 13} />{!pcNode && <>{presetLabel} {preset}<Caret /></>}
      </button>
    </span>
  )
  /* Mỗi nhóm .qs-bd-tg = nhãn (.qs-bd-tl) + số. Tại chỗ (đầu bảng) nhóm "trải phẳng" thành một hàng như cũ;
     trên băng dự án (.qs-pc-totals, project.css) mỗi nhóm thành ô số trên / nhãn dưới như các KPI của băng */
  /* Ô VAT riêng đã bỏ: "Tổng (VAT)" = chưa VAT + VAT; % VAT sửa ở Thông tin dự án > Thông tin bản nháp */
  const tien = [
    qi('boc', 'kpiChuaVat') && <span className="qs-bd-tg" title={anTip || undefined}><span className="qs-bd-tl"><span className="qs-bd-muted">Chưa VAT</span></span><b>{anDem ? '—' : dong(subtotal)}</b></span>,
    /* VAT riêng của hạng mục đang xem (báo giá cộng VAT theo % từng hạng mục); trống / bằng VAT dự án = theo VAT dự án */
    onVatHm && coVat && (
      <span className={'qs-bd-tg qs-bd-vathm' + (vatRieng ? ' rieng' : '')} title={vatRieng ? 'VAT riêng của hạng mục này (xoá trống = theo VAT dự án)' : 'Đang theo VAT dự án - nhập % để đặt VAT riêng cho hạng mục này'}>
        <span className="qs-bd-tl"><span className="qs-bd-muted">VAT</span></span>
        <b>{colDenied('boc', 'kpiVat') ? (Number(vat) || 0) : <ChangeInput className="qs-bd-vatin" type="number" step="any" min="0" max="100" value={Number(vat) || 0} onCommit={onVatHm} />}%</b>
      </span>
    ),
    qi('boc', 'kpiTong') && <span className="qs-bd-tg" title={anTip ? anTip : coVat ? (vatTien != null ? 'Đã gồm VAT theo từng dòng (cột VAT (%))' : 'Đã gồm VAT ' + (Number(vat) || 0) + '%') + ' = ' + dong(vatAmount) + ' — sửa % VAT ở Thông tin dự án' : undefined}>
      <span className="qs-bd-tl"><span className="qs-bd-total-label">Tổng (VAT)</span></span><b className="qs-bd-total">{anDem ? '—' : dong(subtotal + vatAmount)}</b>
    </span>,
  ].filter(Boolean)
  const totals = tien.length ? <div className="qs-bd-totals">{tien.map((x, i) => <Fragment key={i}>{i > 0 && <span className="qs-bd-vsep" />}{x}</Fragment>)}</div> : null
  const seg = qi('boc', 'viewSheet') && qi('boc', 'viewPlain') && (
    <div className="qs-bd-seg" title="Chọn kiểu bảng — máy sẽ nhớ">
      <button className={view === 'sheet' ? 'on' : ''} title="Bảng tính" onClick={() => onView('sheet')}><Icon name="table" size={15} /><span className="qs-bd-seg-t">Bảng tính</span></button>
      <button className={view === 'plain' ? 'on' : ''} title="Bảng thường" onClick={() => onView('plain')}><Icon name="listLines" size={15} /><span className="qs-bd-seg-t">Bảng thường</span></button>
    </div>
  )
  /* Nút ẩn/hiện cột hạng mục + "Hạng mục đã bóc" + nút chọn hạng mục: băng dự án đang mở rộng thì lên băng (.qs-pc-node),
     kèm luôn nút kiểu bảng (Bảng tính / Bảng thường) ngay sau nút chọn hạng mục */
  /* Trên băng: 3 phần bằng nhau, mỗi phần 1 khung (.qs-pc-mod): 1 hạng mục đã bóc · 2 kiểu bảng + cột hiển thị (phần 3 tiền ở PCard) */
  const mod = (cls, c) => (pcNode ? <span className={'qs-pc-mod ' + cls}>{c}</span> : c)
  const nodeTools = (
    <span className="qs-bd-node">
      {(coCatalog || coTree) && mod('m-node', (
        <>
          <span className="qs-bd-node-lbl">
            {coCatalog && <button className="qs-bd-icon-btn" title={catalogOpen ? 'Ẩn cột hạng mục' : 'Hiện cột hạng mục'} onClick={onToggleCatalog}><Icon name="panelLeft" size={17} /></button>}
            {coTree && <span className="qs-bd-h">Hạng mục đã bóc</span>}
            {coTree && <span className="qs-bd-count">[{pad2(count)}]</span>}
          </span>
          {coTree && <button className={`qs-bd-category${treeOpen ? ' on' : ''}`} title={'Chọn hạng mục — ' + nodeLabel} onClick={onOpenTree}>
            <b>{nodeLabel}</b>
            <span className="qs-bd-count">[{pad2(treeCount == null ? count : treeCount)}]</span>
            <span style={{ flex: 1 }} />
            <span className="qs-bd-acc-plus"><Icon name="plus" size={10} stroke={3} /></span>
          </button>}
        </>
      ))}
      {pcNode && (seg || !hideCols) && mod('m-view', <>{seg}{!hideCols && <span className="qs-bd-head-cols">{colTools}</span>}</>)}
    </span>
  )
  /* Trên băng dự án: kiểu bảng + cấu hình cột lên băng luôn; đầu bảng chỉ còn chip Nhân công / Vật tư (nếu có), không có thì bỏ cả thẻ */
  const portals = (
    <>
      {pcNode && createPortal(nodeTools, pcNode)}
      {pcSlot && !collapsed && createPortal(totals, pcSlot)}
    </>
  )
  /* portals luôn đứng cùng một chỗ trong cây React: đổi hạng mục có / không có chip Nhân công / Vật tư không dựng lại nút chọn hạng mục
     (ô Hạng mục đang mở neo vào nút đó, dựng lại thì ô nhảy lên góc màn hình) */
  return (
    <>
      {portals}
      {!(pcNode && !sheetChips) && (
        <div className={`qs-card qs-bd-head${oneRow ? ' collapsed' : ''}`}>
          <div className="qs-bd-head-row">
            {!pcNode && nodeTools}
            {sheetChips}
            <span style={{ flex: 1 }} />
            {!pcNode && seg}
            {pcNode ? null : (oneRow ? <div className="qs-bd-head-cols">{colTools}</div> : totals)}
          </div>
          {!oneRow && colTools && <div className="qs-bd-head-row second">{colTools}</div>}
        </div>
      )}
    </>
  )
}
