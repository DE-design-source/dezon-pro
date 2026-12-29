import { memo, useCallback, useDeferredValue, useEffect, useMemo, useRef } from 'react'
import Icon from '../../../../components/ui/Icon'
import { ptQty, qbNorm_ } from '../../lib/format.js'
import { nodeName } from '../../lib/tree.js'
import { useQsStore } from '../../state/store'
import { hmSpText } from '../breakdown/sheet/son2Cols.js'
import ProductThumb from '../common/ProductThumb'
import RfqColBar from './RfqColBar'
import { NAME, QTY, countOf, groupsOf, headsOf, valuesOf } from './rfqCols'
import { firstImg, groupByCode, groupBySub, has } from './rfqModel'

/* Bước 1 của hộp gửi: chọn dòng theo Hạng mục, Sub, từng dòng, và chọn cột nhà cung cấp được thấy. Bảng hiện đúng các cột sẽ gửi.
   Props: lines, isOn(dòng), setOn(dòng[], bật), view {q, cat, sub} + setView(phần đổi) (hộp gửi giữ để quay lại bước 1 vẫn còn),
   catalog (danh mục cột, rfqCols.js), cols (các cột đang bật) + setKeys(khoá[]), colsState ('loading' | câu lỗi | '') + onRetryCols,
   colsOpen + setColsOpen (hộp gửi giữ để bấm ra nền chỉ đóng dải chọn cột) */

/* Dòng chưa có số lượng (hoặc cột Số lượng bị ẩn): máy chủ không nhận nên không cho chọn */
export const noQty = l => !(Number(l.soLuong) > 0)
/* Sub của dòng = loại sản phẩm (cột Hạng mục SP của Bóc tách); SP không còn trong danh mục thì lấy loại đã lưu trên dòng nếu khác tên hạng mục */
const subOf = l => hmSpText(l) || (l.loai && l.loai !== nodeName(l.nhom) ? l.loai : '')

const CLS = { image: 'im', [NAME]: 'nm', description: 'lg', dimensions: 'lg', floor: 'md', room: 'md', unit: 'c dv', [QTY]: 'r sl' }
const clsOf = c => (c.group ? 'spc' : CLS[c.key])

export default function RfqPickStep({ lines, isOn, setOn, view, setView, catalog, cols, setKeys, colsState, onRetryCols, colsOpen, setColsOpen }) {
  const products = useQsStore(s => s.products)
  const colBtn = useRef(null)
  const { q, cat, sub } = view
  const nq = qbNorm_(q.trim())
  const shown = useMemo(() => {
    const fs = ['ten'].concat(['maSP', 'thuongHieu', 'kichThuoc'].filter(f => catalog.some(c => c.field === f)))   // không tìm trên cột bị bỏ quyền xem
    return lines.filter(l => !nq || has(fs.map(f => l[f]).join(' '), nq))
  }, [lines, nq, catalog])
  const groups = useMemo(() => groupByCode(shown, 'nhom').map(g => ({ ...g, subs: groupBySub(g.list, subOf) })), [shown, products])   // eslint-disable-line react-hooks/exhaustive-deps
  const curCat = groups.find(g => g.code === cat) || groups[0]
  const curSub = curCat && curCat.code === cat ? curCat.subs.find(s => s.name === sub) : undefined
  const seen = curSub ? [curSub] : curCat ? curCat.subs : []
  const nShown = shown.filter(l => !noQty(l)).length
  const nNoQty = lines.filter(noQty).length
  const heads = useDeferredValue(useMemo(() => headsOf(cols), [cols]))   // bảng 200 dòng x 40 cột vẽ sau, chip bấm là đổi ngay
  const keys = useMemo(() => cols.map(c => c.key), [cols])
  const values = useMemo(() => valuesOf(lines, catalog, products), [lines, catalog, products])
  const nganh = useMemo(() => { const n = countOf(lines, values), r = groupsOf(lines); catalog.forEach(c => { if (c.group && n[c.key]) r.add(c.group) }); return r }, [lines, values, catalog])
  const picked = lines.filter(isOn)
  const closeBar = useCallback(() => { setColsOpen(false); if (colBtn.current) colBtn.current.focus() }, [setColsOpen])

  return (
    <>
      <div className="qsrq-tools">
        <label className="qsrq-find"><Icon name="search" size={15} /><input value={q} placeholder="Tìm tên, mã, thương hiệu…" aria-label="Tìm dòng bóc tách" onChange={e => setView({ q: e.target.value })} /></label>
        <button type="button" className="qsc-btn" disabled={!nShown} onClick={() => setOn(shown, true)}>{nq ? 'Chọn ' + nShown + ' kết quả' : 'Chọn tất cả'}</button>
        <button type="button" className="qsc-btn" disabled={!nShown} onClick={() => setOn(shown, false)}>{nq ? 'Bỏ ' + nShown + ' kết quả' : 'Bỏ chọn hết'}</button>
        <button type="button" ref={colBtn} className={'qsc-btn qsrq-cbtn' + (colsOpen ? ' on' : '')} aria-expanded={colsOpen}
          title="Chọn cột nhà cung cấp được thấy" onClick={() => setColsOpen(!colsOpen)}><Icon name="table" size={15} />Cột ({cols.length + 2})</button>
      </div>
      {colsState && colsState !== 'loading' && <div className="qsrq-cerr" role="status">Không tải được các cột thông số, chỉ gửi được các cột cơ bản. {colsState}<button type="button" onClick={onRetryCols}>Thử lại</button></div>}
      <div className="qsrq-pick">
        <PickRow title="Hạng mục" list={groups.map(g => ({ key: g.code, name: g.name, code: g.code, list: g.list }))} cur={curCat && curCat.code} isOn={isOn} setOn={setOn}
          onPick={k => setView({ cat: k, sub: '' })} />
        <PickRow title="Sub" list={(curCat ? curCat.subs : []).map(s => ({ key: s.name, name: s.name, list: s.list }))} cur={curSub && curSub.name} isOn={isOn} setOn={setOn}
          onPick={k => setView({ cat: curCat.code, sub: curSub && curSub.name === k ? '' : k })} />
        {colsOpen && <RfqColBar catalog={catalog} keys={keys} setKeys={setKeys} count={countOf(picked, values)} total={picked.length} groups={nganh}
          loading={colsState === 'loading'} onClose={closeBar} />}
        <div className="qsrq-sc">
          <table className="qsrq-tbl pick">
            <thead><tr><th className="ck" aria-label="Chọn" />{heads.map(c => <th key={c.key} className={clsOf(c)}>{c.label}</th>)}</tr></thead>
            <tbody>
              {seen.map(g => [
                <tr key={'g' + g.name} className="grp"><td colSpan={heads.length + 1}><span>{g.name}<small>{g.list.filter(isOn).length} / {g.list.length} dòng</small></span></td></tr>,
              ].concat(g.list.map(l => <Row key={l.lineId} line={l} on={isOn(l)} heads={heads} val={values.get(l.lineId)} setOn={setOn} />)))}
            </tbody>
          </table>
          {nNoQty > 0 && <div className="qsrq-none">{nNoQty} dòng chưa có số lượng nên không gửi được. Nhập số lượng ở tab Bóc tách nếu cần báo giá các dòng này.</div>}
          {!shown.length && <div className="qsrq-none">Không có dòng nào khớp &quot;{q.trim()}&quot;</div>}
        </div>
      </div>
    </>
  )
}

/* 1 dòng của bảng. memo: bật / tắt 1 dòng không vẽ lại các dòng khác */
const Row = memo(function Row({ line, on, heads, val, setOn }) {
  const off = noQty(line)
  return (
    <tr className={on ? '' : 'off'} title={off ? 'Dòng chưa có số lượng, nhập ở tab Bóc tách rồi gửi' : undefined} onClick={() => { if (!off) setOn([line], !on) }}>
      <td className="ck" onClick={e => e.stopPropagation()}><Tick on={on} off={off} label={'Chọn ' + (line.ten || val.productCode || 'dòng chưa có tên')} onChange={v => setOn([line], v)} /></td>
      {heads.map(c => <td key={c.key} className={clsOf(c)}><Cell col={c.key} line={line} val={val} /></td>)}
    </tr>
  )
})
const Cell = memo(function Cell({ col, line, val }) {
  if (col === 'image') return <ProductThumb product={line} src={firstImg(line.hinhAnh)} size={40} />
  if (col === QTY) return ptQty(line.soLuong)
  const v = col === NAME ? String(line.ten || '').trim() : val[col]
  return <span className="qsrq-kt" title={v || undefined}>{v || (col === NAME ? '(chưa có tên)' : '—')}</span>
})

/* 1 hàng chip (Hạng mục | Sub): ô đánh dấu = gửi mọi dòng bên trong, bấm tên = xem các dòng đó.
   Props: title, list [{key, name, code, list: dòng}], cur (key đang xem), isOn(dòng), setOn(dòng[], bật), onPick(key) */
function PickRow({ title, list, cur, isOn, setOn, onPick }) {
  if (!list.length) return null
  return (
    <section className="qsrq-chips" aria-label={title}>
      <h4>{title}</h4>
      <div>
        {list.map(x => {
          const on = x.list.filter(isOn).length, max = x.list.filter(l => !noQty(l)).length
          return (
            <div key={x.key} className={'it' + (x.key === cur ? ' on' : '')}>
              <Tick on={max > 0 && on === max} some={on > 0} off={!max} label={'Chọn cả ' + title.toLowerCase() + ' ' + x.name} onChange={v => setOn(x.list, v)} />
              <button type="button" aria-pressed={x.key === cur} title={'Xem các dòng ' + (x.code ? x.code + ' ' : '') + x.name} onClick={() => onPick(x.key)}><span>{x.code && <i>{x.code}</i>}{x.name}</span><small>{on} / {x.list.length}</small></button>
            </div>
          )
        })}
      </div>
    </section>
  )
}

/* Ô đánh dấu, some = chọn một phần của nhóm, off = không chọn được */
export function Tick({ on, some, off, label, onChange }) {
  const ref = useRef(null)
  useEffect(() => { if (ref.current) ref.current.indeterminate = !on && !!some }, [on, some])
  return <input ref={ref} type="checkbox" checked={on} disabled={off} aria-label={label} onChange={e => onChange(e.target.checked)} />
}
