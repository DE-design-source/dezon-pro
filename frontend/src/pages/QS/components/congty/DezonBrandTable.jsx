import { useMemo, useState } from 'react'
import QsIcon from '../common/QsIcon'
import { qbNorm_ } from '../../lib/format'
import { LEVELS, brandNorm, brandLabel, brandList, levelOf } from '../../lib/brandScope'

/* Khối "Nhà cung cấp Dezon" của bước Chia sẻ Dezon: mức của từng thương hiệu Dezon RIÊNG theo 3 nơi (khoá brandNoi của thân chia sẻ):
   ncc = tab Nhà cung cấp (chỉ Ẩn / Hiện), sanpham = tab Danh sách sản phẩm, boc = khung chọn sản phẩm của Bóc tách.
   Giá trị sửa mỗi nơi: {def, map: {khoá brandNorm: {name, level}}}. */

export const CAP_TIP = 'Vượt trần của loại'
export const lvMin = (a, b) => (LEVELS.indexOf(a) <= LEVELS.indexOf(b) ? a : b)
const lvMax = (a, b) => (LEVELS.indexOf(a) >= LEVELS.indexOf(b) ? a : b)
export const lvAbove = cap => new Set(LEVELS.filter(l => LEVELS.indexOf(l) > LEVELS.indexOf(cap)))

const LV_SHORT = { hidden: 'Ẩn', view: 'Không giá', price: 'Có giá' }
const LV_HINT = {
  hidden: 'Không thấy thương hiệu và sản phẩm Dezon của thương hiệu',
  view: 'Thấy sản phẩm Dezon, ẩn mọi giá',
  price: 'Thấy sản phẩm Dezon và giá',
}
const NCC_LV = { hidden: 'Ẩn', price: 'Hiện' }
const NCC_HINT = { hidden: 'Không thấy thương hiệu ở tab Nhà cung cấp', price: 'Thấy thương hiệu ở tab Nhà cung cấp' }
/* [khoá, tên cột, chú thích, mức chọn được, nhãn mức, gợi ý mức] */
export const PLACES = [
  ['ncc', 'Nhà cung cấp', 'Tab Nhà cung cấp', ['hidden', 'price'], NCC_LV, NCC_HINT],
  ['sanpham', 'Danh sách sản phẩm', 'Tab Danh sách sản phẩm', LEVELS, LV_SHORT, LV_HINT],
  ['boc', 'Bóc tách', 'Khung chọn sản phẩm bên trái của Bóc tách', LEVELS, LV_SHORT, LV_HINT],
]
const DEF = '__def__'

const isObj = x => !!x && typeof x === 'object' && !Array.isArray(x)
const lvOf = (x, d) => (LEVELS.indexOf(x) >= 0 ? x : d)
/* Tab Nhà cung cấp chỉ có hiện / ẩn: "view" cũng là hiện */
const nccLv = l => (l === 'hidden' ? 'hidden' : 'price')

function mapOf(obj) {
  const m = {}
  if (isObj(obj)) Object.keys(obj).forEach(name => { if (LEVELS.indexOf(obj[name]) >= 0) m[brandNorm(name)] = { name, level: obj[name] } })
  return m
}

/* Thân chia sẻ -> {ncc, sanpham, boc: {def, map}}. Nơi thiếu trong brandNoi lấy mức chung (brandDefault / brandLevels);
   spNoi tắt ở nơi nào thì nơi đó coi như mặc định Ẩn (máy chủ ẩn hết ở nơi đó) */
export function placesFrom(s) {
  const def0 = lvOf(s.brandDefault, 'price')
  const map0 = mapOf(s.brandLevels)
  const sn = isObj(s.spNoi) ? s.spNoi : {}
  const bn = isObj(s.brandNoi) ? s.brandNoi : {}
  const pl = {}
  PLACES.forEach(([p]) => {
    let v
    if (p !== 'ncc' && sn[p] === false) v = { def: 'hidden', map: {} }
    else if (isObj(bn[p])) v = { def: lvOf(bn[p].default, def0), map: mapOf(bn[p].levels) }
    else v = { def: def0, map: { ...map0 } }
    if (p === 'ncc') {
      const m = {}
      Object.keys(v.map).forEach(k => { m[k] = { name: v.map[k].name, level: nccLv(v.map[k].level) } })
      v = { def: nccLv(v.def), map: m }
    }
    pl[p] = v
  })
  return pl
}

export const ownKeys = v => Object.keys(v.map).filter(k => v.map[k].level !== v.def).sort()

/* Phần thương hiệu của thân PUT: brandNoi đủ 3 nơi; spNoi bật cả hai (nơi tắt hẳn = mặc định Ẩn);
   brandDefault / brandLevels chung = mức cao nhất của 3 nơi cho từng tên (chỗ cũ còn đọc mức chung vẫn đúng) */
export function placesBody(pl) {
  const brandNoi = {}
  const names = {}
  let def = 'hidden'
  PLACES.forEach(([p]) => {
    const v = pl[p], levels = {}
    ownKeys(v).forEach(k => { levels[v.map[k].name] = v.map[k].level; names[k] = v.map[k].name })
    brandNoi[p] = { default: v.def, levels }
    def = lvMax(def, v.def)
  })
  const brandLevels = {}
  Object.keys(names).sort().forEach(k => {
    const lv = PLACES.reduce((a, [p]) => lvMax(a, levelOf(pl[p].def, pl[p].map, names[k])), 'hidden')
    if (lv !== def) brandLevels[names[k]] = lv
  })
  return { brandDefault: def, brandLevels, spNoi: { sanpham: true, boc: true }, brandNoi }
}

export const placesKey = pl => PLACES.map(([p]) => [pl[p].def, ownKeys(pl[p]).map(k => [k, pl[p].map[k].level])])

/* Dải chọn (kiểu xem / mức), như LevelSeg của BrandScope; off = Set khoá các mục vượt trần của loại */
export function Seg({ items, value, onPick, label, hint, off }) {
  return (
    <div className="qs-bd-seg qsa-bs-seg" role="radiogroup" aria-label={label}>
      {items.map(([k, ten]) => {
        const lock = !!off && off.has(k)
        return (
          <button key={k} type="button" role="radio" aria-checked={k === value ? 'true' : 'false'} className={k === value ? 'on' : ''}
            disabled={lock} title={lock ? CAP_TIP : hint ? hint[k] : undefined} onClick={() => { if (k !== value && !lock) onPick(k) }}>{ten}</button>
        )
      })}
    </div>
  )
}

/* Props: pl = giá trị sửa theo nơi, setPl(pl mới), cap = trần theo nơi (cùng dạng, null = không trần), opts = thương hiệu Dezon (GET options),
   spOn = công ty bật "Cho dùng danh sách sản phẩm của Dezon", def = chế độ mặc định theo loại (chỉ đổi câu chữ) */
export default function DezonBrandTable({ pl, setPl, cap, opts, spOn, def }) {
  const [bq, setBq] = useState('')
  const all = useMemo(() => {
    const m = {}
    PLACES.forEach(([p]) => Object.assign(m, pl[p].map))
    return brandList(opts, m)
  }, [opts, pl])
  const ai = def ? 'công ty loại này' : 'công ty này'
  const optKeys = new Set(opts.map(brandNorm))
  const capL = (p, b) => (cap ? levelOf(cap[p].def, cap[p].map, b) : 'price')
  const capD = p => (cap ? cap[p].def : 'price')
  const eff = (p, b) => lvMin(levelOf(pl[p].def, pl[p].map, b), capL(p, b))
  const defEff = p => lvMin(pl[p].def, capD(p))
  const own = (p, b) => { const e = pl[p].map[brandNorm(b)]; return e && e.level !== pl[p].def ? e.level : '' }
  const setP = (p, v) => setPl({ ...pl, [p]: { ...pl[p], ...v } })
  const pickCell = (p, b, l) => {
    const m = { ...pl[p].map }, k = brandNorm(b)
    if (l === DEF) delete m[k]
    else m[k] = { name: (m[k] && m[k].name) || b, level: l }
    setP(p, { map: m })
  }
  const nOwn = PLACES.reduce((n, [p]) => n + ownKeys(pl[p]).length, 0)
  const bqn = qbNorm_(bq.trim())
  const hits = all.filter(b => !bqn || qbNorm_(brandLabel(b)).indexOf(bqn) >= 0)
  const allHidden = PLACES.every(([p]) => defEff(p) === 'hidden' && all.every(b => eff(p, b) === 'hidden'))

  return (
    <div className="qsco-grp">
      <div className="qsa-bs-def">
        <span className="qsa-bs-def-l"><b>Nhà cung cấp Dezon</b>
          <i>Thương hiệu Dezon nào hiện, ẩn riêng ở từng nơi của {ai}: tab Nhà cung cấp, tab Danh sách sản phẩm, khung chọn sản phẩm của Bóc tách</i></span>
      </div>
      <div className="qsco-fnote qsco-dz-note">Sản phẩm {def ? 'công ty loại này' : 'công ty'} tự nhập luôn hiện. "Không giá": thấy sản phẩm Dezon nhưng ẩn mọi giá.</div>
      {!spOn ? (
        <div className="qsa-am-note qsco-dz-note"><QsIcon name="lock" size={13} />
          <span>{def ? "Bật 'Cho dùng danh sách sản phẩm của Dezon' (mục Tính năng công ty mới của loại này) để nhà cung cấp, sản phẩm Dezon hiện ở công ty loại này."
            : "Bật 'Cho dùng danh sách sản phẩm của Dezon' (bước Tính năng) để nhà cung cấp, sản phẩm Dezon hiện ở công ty này."}</span></div>
      ) : null}
      {allHidden ? (
        <div className="qsa-am-note qsco-dz-note"><QsIcon name="bulb" size={13} />
          <span>Cả ba nơi đang để Ẩn hết: {ai} chưa thấy nhà cung cấp, sản phẩm Dezon nào. Chọn mức khác ở dòng Mặc định hoặc từng thương hiệu.</span></div>
      ) : null}
      <div className="qsco-dz-br">
        <div className="qsa-ls-bar">
          <input className="qsa-ls-q" type="search" value={bq} onChange={e => setBq(e.target.value)} placeholder="Tìm thương hiệu…" autoComplete="off" />
          <button type="button" className="qsa-btn sm" disabled={!nOwn} onClick={() => setPl(PLACES.reduce((o, [p]) => ({ ...o, [p]: { def: pl[p].def, map: {} } }), {}))}
            title="Bỏ mọi mức đặt riêng ở cả ba nơi, mọi thương hiệu theo dòng Mặc định">Đặt tất cả về mặc định</button>
        </div>
        <div className="qsco-dz-cnts" title="Số thương hiệu theo từng mức ở mỗi nơi">
          {PLACES.map(([p, ten, , lvs, lab]) => {
            const n = {}
            lvs.forEach(l => { n[l] = 0 })
            all.forEach(b => { const l = eff(p, b); n[p === 'ncc' ? nccLv(l) : l]++ })
            return (
              <span key={p} className="qsco-dz-cg"><b>{ten}</b>
                {lvs.map(l => <span key={l} className={`qsa-bs-n qsa-bs-${l}`}>{lab[l]} <b>{n[l]}</b></span>)}
              </span>
            )
          })}
        </div>
        <div className="qsco-dz-tw">
          <table className="qsa-tbl qsco-dz-tb">
            <thead>
              <tr>
                <th>Thương hiệu</th>
                {PLACES.map(([p, ten, hint]) => <th key={p} title={hint}>{ten}</th>)}
              </tr>
            </thead>
            <tbody>
              <tr className="qsco-dz-def">
                <td><span className="qsco-dz-bn"><b>Mặc định</b><i>Thương hiệu không đặt riêng, kể cả thêm sau</i></span></td>
                {PLACES.map(([p, ten, , lvs, lab, hint]) => (
                  <td key={p}>
                    <Seg items={lvs.map(l => [l, lab[l]])} value={defEff(p)} onPick={l => setP(p, { def: l })} hint={hint}
                      label={'Mức mặc định ở ' + ten} off={cap ? lvAbove(capD(p)) : null} />
                  </td>
                ))}
              </tr>
              {!hits.length ? <tr><td colSpan={PLACES.length + 1}><div className="qsa-empty qsco-dz-empty">Không có thương hiệu nào khớp</div></td></tr> : null}
              {hits.map(b => (
                <tr key={'b/' + b} className={PLACES.some(([p]) => own(p, b)) ? 'qsco-dz-own' : ''}>
                  <td>
                    <span className="qsco-dz-bn">
                      <span className={`qsa-bs-nm${b === '' ? ' none' : ''}`} title={brandLabel(b)}>{brandLabel(b)}</span>
                      {b !== '' && !optKeys.has(brandNorm(b)) ? <i className="qsa-ns-tag" title="Dezon không còn sản phẩm nào ghi thương hiệu này">không còn sản phẩm</i> : null}
                    </span>
                  </td>
                  {PLACES.map(([p, ten, , lvs, lab, hint]) => {
                    const o = own(p, b), cb = capL(p, b), ef = eff(p, b)
                    return (
                      <td key={p}>
                        <div className="qsco-dz-cell">
                          <Seg items={[[DEF, 'Mặc định']].concat(lvs.map(l => [l, lab[l]]))} value={o ? lvMin(o, cb) : DEF}
                            onPick={l => pickCell(p, b, l)} label={ten + ': mức của thương hiệu ' + brandLabel(b)}
                            hint={{ [DEF]: 'Theo dòng Mặc định', ...hint }} off={cap ? lvAbove(cb) : null} />
                          {!o ? <i className="qsa-bs-dft">{cap && ef !== pl[p].def ? 'theo trần của loại' : 'theo mặc định'}: {lab[p === 'ncc' ? nccLv(ef) : ef]}</i> : null}
                        </div>
                      </td>
                    )
                  })}
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  )
}
