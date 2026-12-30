import { useRef } from 'react'
import { useFitLevel } from '../../ui/useFitLevel'
import ToolAddGroup from './ToolAddGroup'
import ToolIcon from './ToolIcon'

const ZOOMS = [50, 75, 90, 100, 110, 125, 150]
const Sep = () => <span className="qs-bd-tb-sep" />
/* preventDefault khi nhấn chuột: giữ tiêu điểm ở bảng để phím tắt vẫn chạy */
const Btn = ({ icon, title, on, className = '', children, ...p }) => (
  <button type="button" className={'qs-bd-tb-btn ' + className + (on ? ' on' : '')} title={title} aria-label={title} aria-pressed={on === undefined ? undefined : !!on} onMouseDown={e => e.preventDefault()} {...p}><ToolIcon name={icon} size={18} />{children}</button>
)
/* Tổng / TB / Đếm của vùng chọn: ở thanh công cụ, thanh thiếu chỗ (data-fit 3) thì chuyển xuống dòng cộng của bảng (takeoff-grid.css) */
export const Stats = ({ stats }) => (
  <>{stats.sum != null && <><span>Tổng: <b>{num(stats.sum)}</b></span><span>TB: <b>{num(stats.avg)}</b></span></>}<span>Đếm: <b>{stats.count}</b></span></>
)
const num = n => n.toLocaleString('vi-VN', { maximumFractionDigits: 2 })

/* Thanh công cụ của bảng, cùng nút và thứ tự với thanh Bóc tách (bỏ các nút không có nghĩa với nhà cung cấp). QuoteGrid vẽ và nối.
   s: ro, canUndo, canRedo, fontSize, zoom, fmt (định dạng ô đang chọn), color, bg, compact, frozen, quick, stats + showStats, panel, filterOn, fitOn, full,
      canRemove, canExport, names (tên nhóm), canAddGroup, canAddRow, target (tên nhóm đang nhận dòng mới)
   a: các thao tác, xem QuoteGrid */
export default function QuoteToolbar({ s, a }) {
  const bar = useRef(null), color = useRef(null), bg = useRef(null)
  useFitLevel(bar, 3, '.qs-tk-addgrp', [s.showStats, s.ro])
  const pickColor = r => { const el = r.current; if (el.showPicker) el.showPicker(); else el.click() }
  const Color = (ref, k, icon, title, v) => (
    <span className="qs-bd-tb-color" style={{ '--sw': v }}>
      <Btn icon={icon} title={title} className="swatch" onClick={() => pickColor(ref)} />
      <input ref={ref} type="color" tabIndex={-1} aria-hidden="true" value={v} onChange={e => a.setColor(k, e.target.value)} />
    </span>
  )
  return (
    <div className="qs-bd-tb qs-bd-tb-one bgt-tb" ref={bar} role="toolbar" aria-label="Công cụ bảng báo giá">
      <Btn icon="wrap" title={s.compact ? 'Xem tối ưu: hiện đủ chữ, hình ảnh' : 'Đang xem đủ nội dung, bấm để thu gọn hàng'} on={!s.compact} className="qs-bd-tb-gon" onClick={a.toggleCompact} />
      <Sep />
      <Btn icon="table" title="Ghim các cột đầu bảng" on={s.frozen} onClick={a.toggleFrozen} />
      <Sep />
      <Btn icon="target" title="Lọc nhanh: chỉ hiện các dòng có cùng giá trị với ô đang chọn" on={s.quick} className="qs-bd-tb-gon" onClick={a.quickFilter} />
      <Sep />
      <span className="qs-bd-tb-kb">
        <Btn icon="undo" title="Hoàn tác (Ctrl+Z)" disabled={!s.canUndo} onClick={a.undo} />
        <Btn icon="redo" title="Làm lại (Ctrl+Y)" disabled={!s.canRedo} onClick={a.redo} />
        <Sep />
        {!s.ro && <Btn icon="scissors" title="Cắt (Ctrl+X)" onClick={a.cut} />}
        <Btn icon="copy" title="Sao chép (Ctrl+C)" onClick={a.copy} />
        {!s.ro && <Btn icon="clipboard" title="Dán (Ctrl+V)" onClick={a.paste} />}
        <Sep />
      </span>
      <Btn icon="minus" title="Giảm cỡ chữ" onClick={() => a.font(-1)} />
      <span className="qs-bd-tb-size" title="Cỡ chữ của bảng">{s.fontSize}</span>
      <Btn icon="plus" title="Tăng cỡ chữ" onClick={() => a.font(1)} />
      <Sep />
      <Btn icon="bold" title="In đậm (Ctrl+B)" on={!!s.fmt.b} onClick={() => a.toggleFmt('b')} />
      <Btn icon="italic" title="In nghiêng (Ctrl+I)" on={!!s.fmt.i} onClick={() => a.toggleFmt('i')} />
      <Btn icon="underline" title="Gạch chân (Ctrl+U)" on={!!s.fmt.u} onClick={() => a.toggleFmt('u')} />
      {Color(color, 'color', 'textColor', 'Màu chữ', s.color)}
      {Color(bg, 'bg', 'droplet', 'Màu nền', s.bg)}
      <Sep />
      <Btn icon="alignLeft" title="Căn trái" on={s.fmt.align === 'left'} onClick={() => a.align('left')} />
      <Btn icon="alignCenter" title="Căn giữa" on={s.fmt.align === 'center'} onClick={() => a.align('center')} />
      <Btn icon="alignRight" title="Căn phải" on={s.fmt.align === 'right'} onClick={() => a.align('right')} />
      <Btn icon="wrap" title="Xuống dòng tự động trong ô" on={!s.fmt.nowrap} onClick={() => a.toggleFmt('nowrap')} />
      <Btn icon="eraser" title="Xoá định dạng ô đang chọn" onClick={a.clearFmt} />
      <Sep />
      <Btn icon="sigma" title="Thống kê vùng đang chọn" on={s.showStats} onClick={a.toggleStats} />
      <Sep />
      <Btn icon="search" title="Tìm trong bảng (Ctrl+F)" on={s.panel === 'find'} onClick={() => a.togglePanel('find')} />
      {s.canRemove && <><Sep /><Btn icon="rowInsert" title="Chèn dòng bên dưới" onClick={a.insertRow} /><Btn icon="rowGroup" title="Nhân bản dòng đang chọn" onClick={a.duplicate} /></>}
      {s.canRemove && <Btn icon="trash" title="Xoá dòng đang chọn (dòng của bên gửi chuyển thành không báo giá)" onClick={a.remove} />}
      <Sep />
      <Btn icon="sortAsc" title="Sắp xếp tăng dần theo cột đang chọn" onClick={() => a.sort(1)} />
      <Btn icon="sortDesc" title="Sắp xếp giảm dần theo cột đang chọn" onClick={() => a.sort(-1)} />
      <Sep />
      <Btn icon="filter" title="Lọc dòng theo từ khoá" on={s.panel === 'filter' || s.filterOn} onClick={() => a.togglePanel('filter')} />
      <label className="qs-bd-tb-zoom" title="Thu phóng bảng">
        <select aria-label="Thu phóng bảng" value={ZOOMS.includes(s.zoom) ? s.zoom : ''} onChange={e => a.setZoom(Number(e.target.value))}>
          {!ZOOMS.includes(s.zoom) && <option value="">{s.zoom}%</option>}
          {ZOOMS.map(z => <option key={z} value={z}>{z}%</option>)}
        </select>
        <ToolIcon name="chevronDown" size={15} />
      </label>
      {s.canExport && <><Sep /><Btn icon="printer" title="In bảng" onClick={a.print} /><Btn icon="download" title="Tải Excel" disabled={s.exporting} onClick={a.download} /></>}
      {s.showStats && s.stats && (
        <span className="qs-bd-tb-stats bgt-stats" title="Vùng đang chọn">
          <Stats stats={s.stats} />
        </span>
      )}
      <span className="bgt-tb-gap" />
      <Btn icon="zoomOut" title="Thu nhỏ bảng" onClick={() => a.setZoom(Math.max(30, s.zoom - 10))} />
      <Sep />
      <Btn icon="fitWidth" title={s.fitOn ? 'Đang vừa chiều rộng, bấm để về 100%' : 'Thu phóng cho vừa chiều rộng'} on={s.fitOn} onClick={a.fitWidth} />
      <Btn icon="maximize" title={s.full ? 'Thoát toàn màn hình (Esc)' : 'Toàn màn hình'} on={s.full} onClick={a.toggleFull} />
      {(s.canAddGroup || s.canAddRow) && (
        <><Sep /><span className="qs-tk-addgrp">
          {s.canAddGroup && <ToolAddGroup names={s.names} onAdd={a.addGroup} />}
          {s.canAddRow && <button type="button" className="qs-bd-add-row" title={'Thêm dòng' + (s.target ? ' vào ' + s.target : '')} aria-label="Thêm dòng" onClick={a.addRow}><ToolIcon name="plusCircle" size={16} />Dòng</button>}
        </span></>
      )}
    </div>
  )
}
