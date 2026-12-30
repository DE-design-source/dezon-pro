import { Fragment, memo, useCallback, useDeferredValue, useEffect, useMemo, useRef, useState } from 'react'
import Icon from '../../../../components/ui/Icon'
import { money, ptQty, qbNorm_ } from '../../lib/format.js'
import { nodeName } from '../../lib/tree.js'
import { useQsStore } from '../../state/store'
import { hmSpText } from '../breakdown/sheet/son2Cols.js'
import ProductThumb from '../common/ProductThumb'
import RfqColBar from './RfqColBar'
import { NAME, QTY, countOf, groupsOf, headsOf, priceOf } from './rfqCols'
import { firstImg, groupByCode, groupBySub, has } from './rfqModel'

/* Bước 1 của hộp gửi: chọn dòng cho nhà cung cấp đang mở ở cột trái theo Hạng mục, Sub, từng dòng, và chọn cột nhà cung cấp được thấy.
   Bảng hiện đúng các cột sẽ gửi, thêm cột "Gửi cho" chỉ người gửi thấy.
   Props: lines, target {id, name} | null (chưa mở ai: khoá mọi ô đánh dấu), isOn(dòng), setOn(dòng[], bật) (của target),
   who {mã dòng: 'Tên A, Tên B'} (dòng đã chia cho ai),
   view {q, cat, sub, free: chỉ hiện dòng chưa chia} + setView(phần đổi) (hộp gửi giữ để quay lại bước 1 vẫn còn),
   catalog (danh mục cột, rfqCols.js), values (giá trị từng cột của từng dòng), cols (các cột đang bật) + setKeys(khoá[]), colsState ('loading' | câu lỗi | '') + onRetryCols,
   prices [{key, label}] (loại giá được gửi kèm), price (khoá đang chọn, '' = không gửi giá) + setPrice,
   colsOpen + setColsOpen (hộp gửi giữ để bấm ra nền chỉ đóng dải chọn cột) */

/* Dòng chưa có số lượng (hoặc cột Số lượng bị ẩn): máy chủ không nhận nên không cho chọn */
export const noQty = l => !(Number(l.soLuong) > 0)
/* Sub của dòng = loại sản phẩm (cột Hạng mục SP của Bóc tách); SP không còn trong danh mục thì lấy loại đã lưu trên dòng nếu khác tên hạng mục */
const subOf = l => hmSpText(l) || (l.loai && l.loai !== nodeName(l.nhom) ? l.loai : '')

const CLS = { image: 'im', [NAME]: 'nm', description: 'lg', dimensions: 'lg', floor: 'md', room: 'md', unit: 'c dv', [QTY]: 'r sl' }
const clsOf = c => (c.group ? 'spc' : CLS[c.key])

export default function RfqPickStep({ lines, target, who, isOn, setOn, view, setView, catalog, values, cols, setKeys, colsState, onRetryCols, colsOpen, setColsOpen, prices, price, setPrice }) {
  const products = useQsStore(s => s.products)
  const colBtn = useRef(null)
  const { q, cat, sub } = view
  const free = !!view.free, locked = !target
  const nq = qbNorm_(q.trim())
  /* Đang lọc Chưa chia: dòng vừa tick ở lại bảng để không giật và không bấm nhầm dòng kế, tới khi đổi nhà cung cấp, từ khoá hoặc bật lại lọc */
  const keptKey = JSON.stringify([target && target.id, nq, free])
  const [kept, setKept] = useState({ key: keptKey, ids: new Set() })
  if (kept.key !== keptKey) setKept({ key: keptKey, ids: new Set() })
  const setRef = useRef(setOn)
  useEffect(() => { setRef.current = setOn }, [setOn])
  const put = useCallback((list, on) => {   // hàm không đổi để Row (memo) không vẽ lại
    const ls = on ? list.filter(l => !noQty(l)) : list
    if (on && free) setKept(k => ({ key: k.key, ids: new Set([...k.ids, ...ls.map(l => l.lineId)]) }))
    setRef.current(ls, on)
  }, [free])
  const found = useMemo(() => {
    const fs = ['ten'].concat(['maSP', 'thuongHieu', 'kichThuoc'].filter(f => catalog.some(c => c.field === f)))   // không tìm trên cột bị bỏ quyền xem
    return lines.filter(l => !nq || has(fs.map(f => l[f]).join(' '), nq))
  }, [lines, nq, catalog])
  const whoF = free ? who : null, keptF = free ? kept.ids : null
  const shown = useMemo(() => (whoF ? found.filter(l => !noQty(l) && (!whoF[l.lineId] || keptF.has(l.lineId))) : found), [found, whoF, keptF])
  const groups = useMemo(() => groupByCode(shown, 'nhom').map(g => ({ ...g, subs: groupBySub(g.list, subOf) })), [shown, products])   // eslint-disable-line react-hooks/exhaustive-deps
  const curCat = groups.find(g => g.code === cat) || groups[0]
  const curSub = curCat && curCat.code === cat ? curCat.subs.find(s => s.name === sub) : undefined
  const seen = curSub ? [curSub] : curCat ? curCat.subs : []
  const nShown = shown.filter(l => !noQty(l)).length
  const nNoQty = lines.filter(noQty).length
  const nFree = lines.filter(l => !noQty(l) && !who[l.lineId]).length
  const loc = !!nq || free
  const mark = locked ? l => !!who[l.lineId] : isOn   // chưa mở ai: số đếm là số dòng đã chia cho bất kỳ ai
  const heads = useDeferredValue(useMemo(() => headsOf(cols), [cols]))   // bảng 200 dòng x 40 cột vẽ sau, chip bấm là đổi ngay
  const keys = useMemo(() => cols.map(c => c.key), [cols])
  const nganh = useMemo(() => { const n = countOf(lines, values), r = groupsOf(lines); catalog.forEach(c => { if (c.group && n[c.key]) r.add(c.group) }); return r }, [lines, values, catalog])
  const given = colsOpen ? lines.filter(l => who[l.lineId]) : []   // cột dùng chung cho mọi nhà cung cấp
  const picked = given.length || !colsOpen ? given : lines.filter(l => !noQty(l))
  const closeBar = useCallback(() => { setColsOpen(false); if (colBtn.current) colBtn.current.focus() }, [setColsOpen])

  return (
    <>
      <div className="qsrq-tools">
        <label className="qsrq-find"><Icon name="search" size={15} /><input value={q} placeholder="Tìm tên, mã, thương hiệu…" aria-label="Tìm dòng bóc tách" onChange={e => setView({ q: e.target.value })} /></label>
        <button type="button" className="qsc-btn" disabled={locked || !nShown} onClick={() => put(shown, true)}>{loc ? 'Chọn ' + nShown + ' kết quả' : 'Chọn tất cả'}</button>
        <button type="button" className="qsc-btn" disabled={locked || !nShown} onClick={() => put(shown, false)}>{loc ? 'Bỏ ' + nShown + ' kết quả' : 'Bỏ chọn hết'}</button>
        <button type="button" className={'qsc-btn qsrq-cbtn' + (free ? ' on' : '')} aria-pressed={free} disabled={!free && !nFree}
          title={free ? 'Hiện lại mọi dòng' : 'Chỉ hiện dòng chưa chia cho nhà cung cấp nào'} onClick={() => setView({ free: !free })}>Chưa chia ({nFree})</button>
        <button type="button" ref={colBtn} className={'qsc-btn qsrq-cbtn' + (colsOpen ? ' on' : '')} aria-expanded={colsOpen}
          title="Chọn cột nhà cung cấp được thấy" onClick={() => setColsOpen(!colsOpen)}><Icon name="table" size={15} />Cột ({cols.length + (price ? 4 : 2)})</button>
        {prices.length > 0 && <label className={'qsrq-gia' + (price ? ' on' : '')} title="Gửi kèm giá thì nhà cung cấp thấy đơn giá điền sẵn và sửa được"><span>Gửi kèm giá</span>
          <select value={price} onChange={e => setPrice(e.target.value)}><option value="">Không gửi</option>{prices.map(p => <option key={p.key} value={p.key}>{p.label}</option>)}</select></label>}
      </div>
      {colsState && colsState !== 'loading' && <div className="qsrq-cerr" role="status">Không tải được các cột thông số, chỉ gửi được các cột cơ bản. {colsState}<button type="button" onClick={onRetryCols}>Thử lại</button></div>}
      <div className="qsrq-pick">
        <PickRow title="Hạng mục" list={groups.map(g => ({ key: g.code, name: g.name, code: g.code, list: g.list }))} cur={curCat && curCat.code} isOn={mark} setOn={put} locked={locked} follow
          onPick={k => setView({ cat: k, sub: '' })} />
        <PickRow title="Sub" list={(curCat ? curCat.subs : []).map(s => ({ key: s.name, name: s.name, list: s.list }))} cur={curSub && curSub.name} isOn={mark} setOn={put} locked={locked}
          onPick={k => setView({ cat: curCat.code, sub: curSub && curSub.name === k ? '' : k })} />
        {colsOpen && <RfqColBar catalog={catalog} keys={keys} setKeys={setKeys} count={countOf(picked, values)} total={picked.length} groups={nganh}
          loading={colsState === 'loading'} onClose={closeBar} />}
        <div className={'qsrq-tgt' + (locked ? '' : ' on')} role="status">{locked ? 'Bấm một nhà cung cấp ở cột trái để chọn dòng cho họ' : <>Đang chọn dòng cho <b>{target.name}</b></>}</div>
        <div className="qsrq-sc">
          <table className={'qsrq-tbl pick' + (locked ? ' lock' : '')}>
            <thead><tr><th className="ck" aria-label="Chọn" />{heads.map(c => <Fragment key={c.key}><th className={clsOf(c)}>{c.label}</th>
              {c.key === NAME && <th className="to" title="Chỉ bạn thấy cột này, nhà cung cấp không thấy">Gửi cho</th>}</Fragment>)}
              {price && <><th className="r sl">Đơn giá</th><th className="r sl">Thành tiền</th></>}</tr></thead>
            <tbody>
              {seen.map(g => [
                <tr key={'g' + g.name} className="grp"><td colSpan={heads.length + (price ? 4 : 2)}><span>{g.name}<small>{g.list.filter(mark).length} / {g.list.length} dòng</small></span></td></tr>,
              ].concat(g.list.map(l => <Row key={l.lineId} line={l} on={!locked && isOn(l)} to={who[l.lineId] || ''} locked={locked} heads={heads} price={price} val={values.get(l.lineId)} setOn={put} />)))}
            </tbody>
          </table>
          {nNoQty > 0 && <div className="qsrq-none">{nNoQty} dòng chưa có số lượng nên không gửi được. Nhập số lượng ở tab Bóc tách nếu cần báo giá các dòng này.</div>}
          {!shown.length && <div className="qsrq-none">{nq ? <>Không có dòng {free ? 'chưa chia ' : ''}nào khớp &quot;{q.trim()}&quot;</> : 'Mọi dòng gửi được đã chia cho nhà cung cấp'}</div>}
        </div>
      </div>
    </>
  )
}

/* 1 dòng của bảng. to = chữ cột Gửi cho (chuỗi). memo: bật / tắt 1 dòng không vẽ lại các dòng khác */
const Row = memo(function Row({ line, on, to, locked, heads, price, val, setOn }) {
  const no = noQty(line), off = no || locked, gia = price ? priceOf(line, price) : null
  return (
    <tr className={on || (locked && to) ? '' : 'off'} title={no ? 'Dòng chưa có số lượng, nhập ở tab Bóc tách rồi gửi' : locked ? 'Bấm một nhà cung cấp ở cột trái trước' : undefined} onClick={() => { if (!off) setOn([line], !on) }}>
      <td className="ck" onClick={e => e.stopPropagation()}><Tick on={on} off={off} label={'Chọn ' + (line.ten || val.productCode || 'dòng chưa có tên')} onChange={v => setOn([line], v)} /></td>
      {heads.map(c => <Fragment key={c.key}><td className={clsOf(c)}><Cell col={c.key} line={line} val={val} /></td>
        {c.key === NAME && <td className="to"><span className="qsrq-kt" title={to || undefined}>{to || '—'}</span></td>}</Fragment>)}
      {price && <><td className="r">{gia == null ? '—' : money(gia)}</td><td className="r">{gia == null ? '—' : money(Math.round((Number(line.soLuong) || 0) * gia))}</td></>}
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
   Props: title, list [{key, name, code, list: dòng}], cur (key đang xem), isOn(dòng), setOn(dòng[], bật),
   locked (chưa mở nhà cung cấp nào), follow (bật ô thì bảng chuyển sang xem nhóm đó), onPick(key) */
function PickRow({ title, list, cur, isOn, setOn, locked, follow, onPick }) {
  if (!list.length) return null
  return (
    <section className="qsrq-chips" aria-label={title}>
      <h4>{title}</h4>
      <div>
        {list.map(x => {
          const on = x.list.filter(isOn).length, max = x.list.filter(l => !noQty(l)).length
          return (
            <div key={x.key} className={'it' + (x.key === cur ? ' on' : '')}>
              <Tick on={!locked && max > 0 && on === max} some={!locked && on > 0} off={locked || !max} label={'Chọn cả ' + title.toLowerCase() + ' ' + x.name} onChange={v => { setOn(x.list, v); if (v && follow && x.key !== cur) onPick(x.key) }} />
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
