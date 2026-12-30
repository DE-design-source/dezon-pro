import { memo, useLayoutEffect, useRef } from 'react'
import ProductThumb from '../../ui/ProductThumb'
import { imgUrl } from '../../api/files'
import { money } from '../../lib/format'
import ToolIcon from './ToolIcon'
import { NUMS, cellText, fieldOf, qtyView } from './gridModel'

const CENTER = ['stt', 'image', 'unit']
export const roman = n => [[100, 'C'], [90, 'XC'], [50, 'L'], [40, 'XL'], [10, 'X'], [9, 'IX'], [5, 'V'], [4, 'IV'], [1, 'I']].reduce((r, [v, t]) => { while (n >= v) { r += t; n -= v } return r }, '')
/* Lớp của cột c: vị trí (ghim), căn lề. Cột thông số dùng chung lớp c-spec vì khoá có dấu chấm */
export const colCls = c => (c.spec ? 'c-spec' : 'c-' + c.key) + (NUMS.includes(c.key) ? ' a-right' : CENTER.includes(c.key) ? ' a-center' : '')
/* Cột thứ i đang ghim (gridModel.pinPlan): lớp và chỗ dừng */
export const pinCls = (pins, i) => (i < pins.length ? ' bgt-pin' + (i === pins.length - 1 ? ' last' : '') : '')
export const pinAt = (pins, i) => (i < pins.length ? { left: pins[i] } : undefined)
const fmtStyle = f => (f ? { fontWeight: f.b ? 700 : undefined, fontStyle: f.i ? 'italic' : undefined, textDecoration: f.u ? 'underline' : undefined, color: f.color, backgroundColor: f.bg,
  textAlign: f.align, ...(f.nowrap ? { whiteSpace: 'nowrap', textOverflow: 'ellipsis' } : null) } : undefined)

/* Ô đang sửa. Chữ đang gõ nằm ở chính ô nhập nên gõ không vẽ lại bảng. Enter xuống, Tab sang, Shift+Enter xuống dòng, Esc bỏ */
function Editor({ initial, label, acts }) {
  const ref = useRef(null)
  const done = useRef(false)
  /* Chỉ đặt lại chiều cao khi chữ đã tràn: mỗi lần đặt là cả bảng tính lại bố cục */
  const grow = () => { const n = ref.current; if (n.scrollHeight > n.clientHeight) n.style.height = n.scrollHeight + 'px' }
  useLayoutEffect(() => {
    const n = ref.current
    n.focus({ preventScroll: true })
    n.setSelectionRange(n.value.length, n.value.length)
    grow()
  }, [])
  const end = (dr, dc, save = true) => {
    if (done.current) return
    done.current = true
    acts.current.endEdit(save ? ref.current.value : null, dr, dc)
  }
  const key = e => {
    e.stopPropagation()
    if (e.nativeEvent.isComposing) return
    if (e.key === 'Escape') { e.preventDefault(); end(0, 0, false) }
    else if (e.key === 'Tab') { e.preventDefault(); end(0, e.shiftKey ? -1 : 1) }
    else if (e.key === 'Enter' && !e.shiftKey && !e.altKey) { e.preventDefault(); end(1, 0) }
  }
  return <textarea ref={ref} className="qs-bd-editor" rows={1} defaultValue={initial} aria-label={label} onInput={grow} onKeyDown={key} onBlur={() => end(null, null)} onMouseDown={e => e.stopPropagation()} />
}

const From = ({ children }) => <small className="bgt-from">{children}</small>
const Err = ({ children }) => <small className="bgt-err" role="alert">{children}</small>

function content(x, c, p) {
  const long = x.long && x.long[c.key]
  return long ? <>{cell(x, c, p)}<Err>{long}</Err></> : cell(x, c, p)
}
function cell(x, c, p) {
  const { ro, compact, acts } = p, name = x.productName || 'dòng ' + p.stt
  switch (c.key) {
    case 'stt':
      return <span className="bgt-stt">{!ro && <input type="checkbox" checked={p.picked} tabIndex={-1} aria-label={'Chọn dòng ' + p.stt} onMouseDown={e => { e.preventDefault(); e.stopPropagation() }} onChange={() => acts.current.pick(x.key)} />}{!ro && <span className="bgt-grip" title="Kéo để đổi thứ tự dòng" aria-hidden="true">⠿</span>}{p.stt}</span>
    case 'image': {
      const src = x.image ? imgUrl(String(x.image).split('\n')[0].trim()) : ''
      return <ProductThumb product={{ ten: x.productName }} size={compact ? 44 : 104} src={src} onClick={src ? () => acts.current.openImage(src) : undefined} />
    }
    case 'productName':
      return <>{x.productName}{x.added && <span className="bgt-tag" title="Dòng bạn thêm, không có trong yêu cầu của bên gửi">Thêm</span>}{x.nameErr && <Err>{x.nameErr}</Err>}</>
    case 'quantity':
      return <>{cellText(x, c)}{x.qtyErr ? <Err>{x.qtyErr}</Err> : !x.added && x.sentQuantity != null && x.quantity !== x.sentQuantity && <From>Bên gửi: {qtyView(x.sentQuantity)}</From>}</>
    case 'unitPrice':
      if (x.excluded) return <span className="bgt-off">Không báo giá{!ro && <button type="button" title={'Báo giá lại ' + name} aria-label={'Báo giá lại ' + name} onMouseDown={e => e.stopPropagation()} onClick={() => acts.current.restore([x.key])}><ToolIcon name="undo" size={14} />Khôi phục</button>}</span>
      return <>{cellText(x, c) || (ro ? '—' : <span className="bgt-ph">Nhập giá</span>)}{x.priceErr ? <Err>{x.priceErr}</Err> : x.sentPrice != null && x.price !== x.sentPrice && <From>Bên gửi: {money(x.sentPrice)}</From>}</>
    case 'amount': return cellText(x, c) || '—'
    default: return cellText(x, c)
  }
}

/* 1 dòng sản phẩm. Vùng chọn truyền xuống theo từng dòng (c0..c1, anchor = vị trí cột; -1 = không có) để đổi ô chọn chỉ vẽ lại dòng liên quan.
   Props: x, stt, cols, pins (pinPlan), fmt ({khoá cột: định dạng}), c0, c1, multi, anchor, edit + editAt (chữ mở đầu và cột của ô đang sửa; null, -1 = không sửa), hits (",3,5,"), hitAt,
   picked, compact, ro, flash, drop (lớp CSS khi đang kéo dòng), acts (ref tới hàm mới nhất của QuoteGrid) */
export const GridRow = memo(function GridRow(p) {
  const { x, cols, pins, fmt, c0, c1, multi, anchor, edit, editAt, hits, hitAt, acts, ro } = p
  return (
    <tr data-row={x.key} className={'qs-bd-row' + (x.added ? ' bgt-added' : '') + (x.excluded ? ' bgt-excluded' : '') + (p.picked ? ' bgt-picked' : '') + (p.flash ? ' flash' : '') + (p.drop || '')}>
      {cols.map((c, i) => {
        const editing = editAt === i, hit = hits && hits.includes(',' + i + ',')
        return (
          <td key={c.key} data-c={i} style={fmt || i < pins.length ? { ...(fmt && fmtStyle(fmt[c.key])), ...pinAt(pins, i) } : undefined}
            className={colCls(c) + (c.key === 'stt' && !ro ? ' bgt-grab' : '') + pinCls(pins, i) + (fieldOf(x, c.key, ro) ? ' can' : '') + (multi && i >= c0 && i <= c1 ? ' in-range' : '') + (anchor === i ? ' anchor' : '') + (hit ? ' hit' + (hitAt === i ? ' cur' : '') : '')}>
            {editing ? <Editor initial={edit} label={c.label + ' ' + (x.productName || 'dòng ' + p.stt)} acts={acts} /> : content(x, c, p)}
          </td>
        )
      })}
    </tr>
  )
})

/* Dòng nhóm (tầng / loại): bấm số La Mã để thu gọn, bấm nhãn để chọn nơi nhận sản phẩm mới (không truyền onTarget = không có nhãn) */
export function GridGroup({ g, no, cols, pins, open, active, sum, drop, canMove, onToggle, onTarget }) {
  const at = cols.findIndex(c => c.key === 'quantity'), tip = (open ? 'Thu gọn ' : 'Mở ') + g.name
  return (
    <tr className={'qs-bd-group' + drop} data-group={g.key}>
      <td className={'c-stt' + (canMove ? ' bgt-grab' : '') + (pins.length ? ' bgt-pin last' : '')} title={canMove ? 'Kéo để đổi thứ tự nhóm' : undefined} style={pinAt(pins, 0)}><button type="button" className="qs-bd-group-toggle" title={tip} aria-label={tip} aria-expanded={open} onClick={onToggle}><span className={'qs-bd-tri' + (open ? '' : ' closed')} />{roman(no)}</button></td>
      <td className="bgt-gname" colSpan={at - 1}>
        <span>{g.name}{onTarget && (
          <button type="button" className={'qs-tk-gsel bgt-gsel' + (active ? ' on' : '')} aria-pressed={active} title={active ? 'Sản phẩm mới sẽ vào ' + g.name : 'Chọn ' + g.name + ' để thêm sản phẩm vào đây'} onClick={onTarget}>
            {active ? <><ToolIcon name="check" size={13} stroke={3} />đang thêm</> : 'chọn'}</button>
        )}</span>
      </td>
      {cols.slice(at).map(c => <td key={c.key} className={colCls(c)}>{c.key === 'amount' ? sum : null}</td>)}
    </tr>
  )
}
