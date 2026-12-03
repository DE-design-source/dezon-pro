import { useState } from 'react'
import QsIcon from '../common/QsIcon'
import { TREE } from '../../lib/tree'
import { setHas, itemHas, itemDenied, catCols, catDenied, catState, catBranch, setCatRow, setCatItem, clearCat, countCats, catCeilFixed } from './accessUtil'

const CEIL_TIP = 'Bị giới hạn ở cấp trên'
const FIXED_TIP = 'Giới hạn từ cấp trên, không bỏ được'
// Tab của QS không lọc dòng theo hạng mục (máy chủ: chỉ Bóc tách, Chi phí, Xuất báo giá)
const ALL_ROW_TABS = ['duan', 'muahang']
const NODES = TREE.filter(n => n[0] !== 'X')
const nodeLabel = code => { const n = NODES.find(x => x[0] === code); return n ? code + ' ' + n[1] : code }

/* Nhóm "Hạng mục" trong phần mở của 1 tab có "cats": true (AccessMatrix.jsx): mỗi hạng mục của cây TREE một dòng, ô Xem = hiện dòng của
   hạng mục ở tab; mở hạng mục ra các cột (mục nhóm "Cột của bảng") với Xem / Sửa riêng cho hạng mục đó. Con theo cha gần nhất có đặt riêng.
   Props: catalog, m / t (module / tab trong danh mục), acts (thao tác của danh mục), shown (tập đang hiển thị), value (tập đang sửa),
   ceiling (trần, null = không giới hạn), ceilMerge (máy chủ gộp giới hạn hạng mục của trần vào tập lưu: người lưu không phải super),
   edit (bấm được), onChange(next), stash (mã -> mục riêng của chính mã và các hạng mục con bị bỏ khi ẩn mã đó, hiện lại thì đặt lại;
   AccessMatrix giữ theo tab), onStash(fn: stash cũ -> stash mới) */
export default function AccessCats({ catalog, m, t, acts, shown, value, ceiling, ceilMerge = false, edit, onChange, stash = {}, onStash }) {
  const [open, setOpen] = useState(false)
  const [openN, setOpenN] = useState({})   // hạng mục đang mở các cột
  const cols = catCols(t)
  const mk = m.key, tk = t.key
  const own = countCats(shown, catalog, mk, tk)
  const up = ceiling ? countCats(ceiling, catalog, mk, tk) : null
  const tabView = setHas(shown, mk, tk, 'view') && (!ceiling || setHas(ceiling, mk, tk, 'view'))
  const change = next => { if (edit) onChange(next) }
  const ceilRow = code => !!ceiling && catDenied(ceiling, mk, tk, code)
  const toggleRow = (code, on) => {
    if (!edit) return
    const v = value || {}
    const keep = br => o => { const n = { ...o }; if (br && Object.keys(br).length) n[code] = br; else delete n[code]; return n }
    if (on) {
      onChange(setCatRow(v, catalog, mk, tk, code, true, stash[code]))
      if (onStash) onStash(keep(null))
      return
    }
    if (onStash) onStash(keep(catBranch(v, mk, tk, code, true)))
    onChange(setCatRow(v, catalog, mk, tk, code, false))
  }
  const rowWarn = mk === 'qs' && ALL_ROW_TABS.some(x => setHas(shown, mk, x, 'view') && (!ceiling || setHas(ceiling, mk, x, 'view')))
  const ownTip = own.limited ? 'Giới hạn: ' + own.codes.map(nodeLabel).join(', ') : 'Mọi hạng mục theo quyền của tab'

  const head = (
    <div key="h" className="qsa-am-row qsa-am-ig" role="row">
      <button type="button" className="qsa-am-lbl qsa-am-tg qsa-am-cg" aria-expanded={open} title={t.label + ' > Hạng mục: ' + (open ? 'thu gọn' : 'ẩn / hiện từng hạng mục, cột theo hạng mục')}
        onClick={() => setOpen(o => !o)}>
        <svg className="qsa-am-car2" width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.4" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true"><path d="M9 6l6 6-6 6" /></svg>
        <span>Hạng mục</span>
        <i className={`qsa-am-n${own.limited ? ' warn' : ''}`} title={ownTip}>{own.limited ? own.limited + ' hạng mục giới hạn' : 'Không giới hạn'}</i>
        {up && up.limited ? <i className="qsa-am-n" title={CEIL_TIP + ': ' + up.codes.map(nodeLabel).join(', ')}>{up.limited} giới hạn ở cấp trên</i> : null}
      </button>
      {acts.map(a => <Na key={a.key} />)}
      <Na />
    </div>
  )
  if (!open) return <div className="qsa-am-its" role="presentation">{head}</div>

  const rows = [head, (
    <div key="note" className="qsa-am-row qsa-am-cnote" role="row">
      <span className="qsa-am-hint" role="cell">
        <span>Áp cho dòng của các hạng mục theo cây. Hạng mục tự tạo và dòng chưa có hạng mục không bị giới hạn.</span>
        {rowWarn ? <span className="warn">Tài khoản xem được tab Dự án / Mua hàng vẫn thấy mọi dòng ở hai tab đó.</span> : null}
      </span>
    </div>
  )]
  NODES.forEach(([code, name, lv]) => {
    const st = catState(shown, mk, tk, code)
    const cHid = ceilRow(code)
    // ẩn theo cha: không có mục riêng, hoặc tự ẩn trong nhánh cha cũng ẩn (bật lại vẫn ẩn theo cha: bỏ đặt riêng bằng nút "Theo cha")
    const byParent = st.hidden && (st.kind === 'inherit' || st.upHidden)
    const hid = st.hidden || cHid
    const nOpen = !!openN[code] && cols.length > 0
    const xem = !tabView ? 'dis' : cHid || byParent ? 'dis' : st.hidden ? 'off' : 'on'
    const nBr = xem === 'on' && edit ? Object.keys(catBranch(shown, mk, tk, code)).length : 0
    const why = !tabView ? ' — tab chưa được cấp Xem' : cHid ? ' — ' + CEIL_TIP
      : byParent ? ' — đang ẩn theo hạng mục cha ' + nodeLabel(st.kind === 'inherit' ? st.from : st.upFrom)
        : st.upHidden ? ' — hiện riêng dù hạng mục cha ' + nodeLabel(st.upFrom) + ' đang ẩn'
          : nBr ? ' — bỏ Xem sẽ ẩn cả nhánh và bỏ đặt riêng của ' + nBr + ' hạng mục con' : ''
    const root = lv === 1
    const fixed = edit && st.kind === 'own' && ceilMerge && catCeilFixed(value, catalog, ceiling, mk, tk, code)
    rows.push(
      <div key={code} className={`qsa-am-row qsa-am-item qsa-am-cn${hid ? ' hid' : ''}${st.kind === 'own' ? '' : ' inh'}`} role="row" style={{ '--lv': lv - 1 }}>
        <span className="qsa-am-lbl" role="rowheader">
          {cols.length ? (
            <button type="button" className="qsa-am-cx" aria-expanded={nOpen} title={(nOpen ? 'Thu gọn cột của ' : 'Xem / Sửa từng cột ở ') + nodeLabel(code)}
              onClick={() => setOpenN(o => ({ ...o, [code]: !o[code] }))}>
              <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.4" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true"><path d="M9 6l6 6-6 6" /></svg>
            </button>
          ) : null}
          <span className="qsa-am-il"><b className="qsa-am-cd">{code}</b> {name}</span>
          <i className={`qsa-am-cs ${st.kind}`} title={st.kind === 'inherit' ? 'Theo hạng mục ' + nodeLabel(st.from) : st.kind === 'own' ? 'Đặt riêng cho hạng mục này' : 'Không giới hạn'}>
            {st.kind === 'own' ? 'riêng' : st.kind === 'inherit' ? (byParent ? 'ẩn theo cha' : 'theo cha') : root ? 'mặc định' : 'theo cha'}</i>
          {!hid && st.cols ? <i className="qsa-am-n warn" title="Số cột bị bỏ Xem / Sửa ở hạng mục này">{st.cols} cột</i> : null}
          {edit && st.kind === 'own' ? (
            <button type="button" className="qsa-am-cb" disabled={fixed}
              title={fixed ? FIXED_TIP : root ? 'Bỏ đặt riêng, về mặc định (không giới hạn)' : 'Bỏ đặt riêng, theo hạng mục cha'}
              onClick={() => { if (!fixed) change(clearCat(value || {}, catalog, mk, tk, code)) }}>{root ? 'Mặc định' : 'Theo cha'}</button>
          ) : null}
        </span>
        {acts.map(a => (a.key !== 'view' ? <Na key={a.key} /> : (
          <Cell key={a.key} st={xem} edit={edit} title={t.label + ' > ' + nodeLabel(code) + ' · Xem các dòng' + why}
            onClick={() => toggleRow(code, xem !== 'on')} />
        )))}
        <Na />
      </div>
    )
    if (!nOpen) return
    cols.forEach(it => {
      const cst = a => {
        if (!setHas(shown, mk, tk, a)) return ['dis', ' — tab chưa được cấp thao tác này']
        if (ceiling && (!itemHas(ceiling, mk, tk, it.key, a) || catDenied(ceiling, mk, tk, code, it.key, a))) return ['dis', ' — ' + CEIL_TIP]
        if (itemDenied(shown, mk, tk, it.key, a)) return ['dis', ' — đã bỏ ở cấp tab']
        if (hid) return ['dis', ' — hạng mục đang ẩn']
        return [catDenied(shown, mk, tk, code, it.key, a) ? 'off' : 'on', '']
      }
      const off = hid || itemDenied(shown, mk, tk, it.key) || catDenied(shown, mk, tk, code, it.key)
      rows.push(
        <div key={code + '#' + it.key} className={`qsa-am-row qsa-am-item qsa-am-cc${off ? ' hid' : ''}`} role="row" style={{ '--lv': lv - 1 }}>
          <span className="qsa-am-lbl" role="rowheader"><span className="qsa-am-il">{it.label}</span></span>
          {acts.map(a => {
            if (it.actions.indexOf(a.key) < 0) return <Na key={a.key} />
            const [cs, cw] = cst(a.key)
            return <Cell key={a.key} st={cs} edit={edit} title={nodeLabel(code) + ' > ' + it.label + ' · ' + a.label + cw}
              onClick={() => change(setCatItem(value || {}, catalog, mk, tk, code, it.key, a.key, cs !== 'on', ceiling))} />
          })}
          <Na />
        </div>
      )
    })
  })
  return <div className="qsa-am-its" role="presentation">{rows}</div>
}

/* Ô tích: on / off / mixed (kèm part = số ô bật / tổng) / dis (ngoài phạm vi) / over (đã tích nhưng vượt phạm vi - chỉ bỏ được) */
export function Cell({ st, part, edit, title, onClick }) {
  const can = edit && (st !== 'dis')
  return (
    <span className="qsa-am-c" role="cell">
      <button type="button" className={`qsa-am-ck ${st}`} role="checkbox" aria-checked={st === 'on' || st === 'over' ? 'true' : st === 'mixed' ? 'mixed' : 'false'}
        disabled={!can} title={title + (st === 'mixed' && part ? ': ' + part : '')} onClick={onClick}>
        {st === 'on' || st === 'over' ? <QsIcon name="check" size={16} /> : null}
      </button>
      {st === 'mixed' && part ? <i className="qsa-am-pt" aria-hidden="true">{part}</i> : null}
    </span>
  )
}

/* Tab / phân hệ không có thao tác này */
export function Na() {
  return <span className="qsa-am-c qsa-am-na" role="cell" aria-label="Không có thao tác này">–</span>
}
